package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"netwatch/internal/models"
	"netwatch/pkg/logger"

	"gorm.io/gorm"
)

// ResponseService 响应服务
type ResponseService struct {
	db               *gorm.DB
	nodeService      *NodeService
	ruleService      *RuleService
	whitelistService *WhitelistService
	alertService     *AlertService
}

// NewResponseService 创建响应服务
func NewResponseService(db *gorm.DB, nodeService *NodeService, ruleService *RuleService, whitelistService *WhitelistService, alertService *AlertService) *ResponseService {
	return &ResponseService{
		db:               db,
		nodeService:      nodeService,
		ruleService:      ruleService,
		whitelistService: whitelistService,
		alertService:     alertService,
	}
}

// ResponseExecutor 响应执行器
type ResponseExecutor struct {
	service *ResponseService
}

// NewResponseExecutor 创建响应执行器
func NewResponseExecutor(service *ResponseService) *ResponseExecutor {
	return &ResponseExecutor{
		service: service,
	}
}

// ExecuteResponse 执行响应动作
func (re *ResponseExecutor) ExecuteResponse(ctx context.Context, alert *models.Alert, policy *models.ResponsePolicy, userID string) (*models.ResponseExecution, error) {
	// 解析策略的动作列表
	var actions []models.ResponseAction
	if err := json.Unmarshal([]byte(policy.Actions), &actions); err != nil {
		return nil, fmt.Errorf("解析响应动作失败: %w", err)
	}

	// 创建执行记录
	execution := &models.ResponseExecution{
		AlertID:    alert.ID,
		PolicyID:   policy.ID,
		Status:     models.ExecutionStatusPending,
		ExecutedAt: time.Now(),
		ExecutedBy: userID,
	}

	if err := re.service.db.WithContext(ctx).Create(execution).Error; err != nil {
		return nil, fmt.Errorf("创建执行记录失败: %w", err)
	}

	// 执行每个动作
	var results []string
	var errors []string
	successCount := 0

	for _, action := range actions {
		if !action.Enabled {
			continue
		}

		result, err := re.executeAction(ctx, alert, action, execution.ID)
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", action.Type, err))
			logger.Error("响应动作执行失败",
				logger.String("execution_id", execution.ID),
				logger.String("action_type", string(action.Type)),
				logger.Err(err))
		} else {
			results = append(results, fmt.Sprintf("%s: %s", action.Type, result))
			successCount++
		}
	}

	// 更新执行记录
	now := time.Now()
	execution.CompletedAt = &now
	execution.Duration = int(now.Sub(execution.ExecutedAt).Milliseconds())

	if len(errors) == 0 {
		execution.Status = models.ExecutionStatusSuccess
		execution.Result = strings.Join(results, "; ")
	} else if successCount > 0 {
		execution.Status = models.ExecutionStatusSuccess
		execution.Result = strings.Join(results, "; ")
		execution.Error = strings.Join(errors, "; ")
	} else {
		execution.Status = models.ExecutionStatusFailed
		execution.Error = strings.Join(errors, "; ")
	}

	if err := re.service.db.WithContext(ctx).Save(execution).Error; err != nil {
		logger.Error("更新执行记录失败", logger.Err(err))
	}

	// 更新策略执行统计
	re.updatePolicyStatistics(ctx, policy.ID)

	return execution, nil
}

// executeAction 执行单个响应动作
func (re *ResponseExecutor) executeAction(ctx context.Context, alert *models.Alert, action models.ResponseAction, executionID string) (string, error) {
	switch action.Type {
	case models.ActionTypeBlockIP:
		return re.executeBlockIP(ctx, alert, action)
	case models.ActionTypeAddWhitelist:
		return re.executeAddWhitelist(ctx, alert, action)
	case models.ActionTypeDisableRule:
		return re.executeDisableRule(ctx, alert, action)
	case models.ActionTypeEnableRule:
		return re.executeEnableRule(ctx, alert, action)
	case models.ActionTypeNotify:
		return re.executeNotify(ctx, alert, action)
	case models.ActionTypeLog:
		return re.executeLog(ctx, alert, action, executionID)
	default:
		return "", fmt.Errorf("不支持的动作类型: %s", action.Type)
	}
}

// executeBlockIP 执行IP阻断动作
func (re *ResponseExecutor) executeBlockIP(ctx context.Context, alert *models.Alert, action models.ResponseAction) (string, error) {
	// 获取要阻断的IP
	var targetIP string
	if ipParam, ok := action.Parameters["ip"]; ok {
		targetIP = ipParam.(string)
	} else {
		// 默认阻断源IP
		targetIP = alert.SrcIP
	}

	if targetIP == "" {
		return "", fmt.Errorf("未指定要阻断的IP")
	}

	// 创建黑名单白名单项（这里复用白名单表，通过类型区分）
	whitelist := &models.Whitelist{
		Type:        models.WhitelistTypeIP,
		Value:       targetIP,
		Description: fmt.Sprintf("自动响应阻断 - 告警ID: %s", alert.ID),
		Status:      models.WhitelistStatusActive,
		CreatedBy:   "system",
		CreatedByUsername: "系统自动响应",
	}

	// 设置过期时间
	if timeout, ok := action.Parameters["timeout"]; ok && action.Timeout > 0 {
		expiresAt := time.Now().Add(time.Duration(action.Timeout) * time.Minute)
		whitelist.ExpiresAt = &expiresAt
	} else if action.Timeout > 0 {
		expiresAt := time.Now().Add(time.Duration(action.Timeout) * time.Minute)
		whitelist.ExpiresAt = &expiresAt
	}

	// 这里应该调用防火墙或网络设备API实现真正的IP阻断
	// 目前先记录到数据库作为阻断列表
	if err := re.service.db.WithContext(ctx).Create(whitelist).Error; err != nil {
		return "", fmt.Errorf("创建IP阻断记录失败: %w", err)
	}

	// 同步到Redis
	if err := re.service.whitelistService.SyncToRedis(ctx, whitelist); err != nil {
		logger.Warn("同步IP阻断到Redis失败", logger.Err(err))
	}

	return fmt.Sprintf("已阻断IP %s", targetIP), nil
}

// executeAddWhitelist 执行添加白名单动作
func (re *ResponseExecutor) executeAddWhitelist(ctx context.Context, alert *models.Alert, action models.ResponseAction) (string, error) {
	whitelistType := models.WhitelistTypeIP
	var value string

	// 解析参数
	if typeParam, ok := action.Parameters["type"]; ok {
		switch typeParam.(string) {
		case "ip":
			whitelistType = models.WhitelistTypeIP
			value = alert.SrcIP
		case "sid":
			whitelistType = models.WhitelistTypeSID
			value = fmt.Sprintf("%d", alert.Sid)
		default:
			return "", fmt.Errorf("不支持的白名单类型: %s", typeParam)
		}
	} else {
		// 默认添加源IP到白名单
		value = alert.SrcIP
	}

	if value == "" {
		return "", fmt.Errorf("白名单值为空")
	}

	whitelist := &models.Whitelist{
		Type:        whitelistType,
		Value:       value,
		Description: fmt.Sprintf("自动响应添加 - 告警ID: %s", alert.ID),
		Status:      models.WhitelistStatusActive,
		CreatedBy:   "system",
		CreatedByUsername: "系统自动响应",
	}

	// 设置过期时间
	if action.Timeout > 0 {
		expiresAt := time.Now().Add(time.Duration(action.Timeout) * time.Minute)
		whitelist.ExpiresAt = &expiresAt
	}

	if err := re.service.whitelistService.Create(ctx, whitelist); err != nil {
		return "", fmt.Errorf("添加白名单失败: %w", err)
	}

	return fmt.Sprintf("已添加%s到白名单: %s", whitelistType.String(), value), nil
}

// executeDisableRule 执行禁用规则动作
func (re *ResponseExecutor) executeDisableRule(ctx context.Context, alert *models.Alert, action models.ResponseAction) (string, error) {
	var sid int
	if sidParam, ok := action.Parameters["sid"]; ok {
		sid = int(sidParam.(float64))
	} else {
		sid = alert.Sid
	}

	if sid <= 0 {
		return "", fmt.Errorf("无效的规则SID: %d", sid)
	}

	// 更新数据库中的规则状态
	if err := re.service.db.WithContext(ctx).Model(&models.Rule{}).
		Where("sid = ?", sid).
		Update("enabled", false).Error; err != nil {
		return "", fmt.Errorf("禁用规则失败: %w", err)
	}

	// TODO: 这里应该通知所有节点更新规则状态
	// 可以通过nodeService向各个节点发送规则更新指令

	return fmt.Sprintf("已禁用规则 SID %d", sid), nil
}

// executeEnableRule 执行启用规则动作
func (re *ResponseExecutor) executeEnableRule(ctx context.Context, alert *models.Alert, action models.ResponseAction) (string, error) {
	var sid int
	if sidParam, ok := action.Parameters["sid"]; ok {
		sid = int(sidParam.(float64))
	} else {
		sid = alert.Sid
	}

	if sid <= 0 {
		return "", fmt.Errorf("无效的规则SID: %d", sid)
	}

	// 更新数据库中的规则状态
	if err := re.service.db.WithContext(ctx).Model(&models.Rule{}).
		Where("sid = ?", sid).
		Update("enabled", true).Error; err != nil {
		return "", fmt.Errorf("启用规则失败: %w", err)
	}

	return fmt.Sprintf("已启用规则 SID %d", sid), nil
}

// executeNotify 执行通知动作
func (re *ResponseExecutor) executeNotify(ctx context.Context, alert *models.Alert, action models.ResponseAction) (string, error) {
	// 获取通知方式和目标
	notifyType, ok := action.Parameters["type"].(string)
	if !ok {
		notifyType = "log" // 默认记录日志
	}

	message := fmt.Sprintf("响应动作通知: 检测到告警 %s (源IP: %s, 规则: %s)", 
		alert.ID, alert.SrcIP, alert.Signature)

	switch notifyType {
	case "log":
		logger.Info("响应通知", 
			logger.String("alert_id", alert.ID),
			logger.String("src_ip", alert.SrcIP),
			logger.String("signature", alert.Signature))
		return "已记录通知日志", nil
	case "email":
		// TODO: 实现邮件通知
		return "邮件通知暂未实现", nil
	case "webhook":
		// TODO: 实现webhook通知
		return "Webhook通知暂未实现", nil
	default:
		return "", fmt.Errorf("不支持的通知类型: %s", notifyType)
	}
}

// executeLog 执行日志记录动作
func (re *ResponseExecutor) executeLog(ctx context.Context, alert *models.Alert, action models.ResponseAction, executionID string) (string, error) {
	logLevel, ok := action.Parameters["level"].(string)
	if !ok {
		logLevel = "info"
	}

	message := fmt.Sprintf("响应执行记录: 执行ID=%s, 告警ID=%s, 源IP=%s, 规则=%s", 
		executionID, alert.ID, alert.SrcIP, alert.Signature)

	switch logLevel {
	case "debug":
		logger.Debug(message)
	case "info":
		logger.Info(message)
	case "warn":
		logger.Warn(message)
	case "error":
		logger.Error(message)
	default:
		logger.Info(message)
	}

	return "已记录响应日志", nil
}

// updatePolicyStatistics 更新策略统计信息
func (re *ResponseExecutor) updatePolicyStatistics(ctx context.Context, policyID string) {
	today := time.Now().Truncate(24 * time.Hour)

	// 查找今日统计记录
	var stats models.ResponseStatistics
	err := re.service.db.WithContext(ctx).Where("policy_id = ? AND date = ?", policyID, today).First(&stats).Error

	if err == gorm.ErrRecordNotFound {
		// 创建新的统计记录
		stats = models.ResponseStatistics{
			PolicyID:     policyID,
			Date:         today,
			ExecuteCount: 1,
			SuccessCount: 1,
		}
		re.service.db.WithContext(ctx).Create(&stats)
	} else if err == nil {
		// 更新现有统计记录
		re.service.db.WithContext(ctx).Model(&stats).Updates(map[string]interface{}{
			"execute_count": gorm.Expr("execute_count + 1"),
			"success_count": gorm.Expr("success_count + 1"),
		})
	}

	// 更新策略的执行次数和最后执行时间
	now := time.Now()
	re.service.db.WithContext(ctx).Model(&models.ResponsePolicy{}).Where("id = ?", policyID).Updates(map[string]interface{}{
		"execute_count": gorm.Expr("execute_count + 1"),
		"last_executed": now,
	})
}

// CreatePolicy 创建响应策略
func (rs *ResponseService) CreatePolicy(ctx context.Context, policy *models.ResponsePolicy) error {
	// 验证触发条件和动作
	if err := rs.validatePolicy(policy); err != nil {
		return fmt.Errorf("策略验证失败: %w", err)
	}

	if err := rs.db.WithContext(ctx).Create(policy).Error; err != nil {
		return fmt.Errorf("创建响应策略失败: %w", err)
	}

	logger.Info("创建响应策略成功",
		logger.String("policy_id", policy.ID),
		logger.String("policy_name", policy.Name))

	return nil
}

// GetPolicy 获取响应策略
func (rs *ResponseService) GetPolicy(ctx context.Context, id string) (*models.ResponsePolicy, error) {
	var policy models.ResponsePolicy
	if err := rs.db.WithContext(ctx).First(&policy, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("响应策略不存在")
		}
		return nil, fmt.Errorf("获取响应策略失败: %w", err)
	}
	return &policy, nil
}

// ListPolicies 获取响应策略列表
func (rs *ResponseService) ListPolicies(ctx context.Context, page, pageSize int) ([]models.ResponsePolicy, int64, error) {
	var policies []models.ResponsePolicy
	var total int64

	// 获取总数
	if err := rs.db.WithContext(ctx).Model(&models.ResponsePolicy{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取策略总数失败: %w", err)
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	if err := rs.db.WithContext(ctx).
		Order("priority DESC, created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&policies).Error; err != nil {
		return nil, 0, fmt.Errorf("获取策略列表失败: %w", err)
	}

	return policies, total, nil
}

// UpdatePolicy 更新响应策略
func (rs *ResponseService) UpdatePolicy(ctx context.Context, id string, policy *models.ResponsePolicy) error {
	// 验证策略
	if err := rs.validatePolicy(policy); err != nil {
		return fmt.Errorf("策略验证失败: %w", err)
	}

	if err := rs.db.WithContext(ctx).Model(&models.ResponsePolicy{}).Where("id = ?", id).Updates(policy).Error; err != nil {
		return fmt.Errorf("更新响应策略失败: %w", err)
	}

	return nil
}

// DeletePolicy 删除响应策略
func (rs *ResponseService) DeletePolicy(ctx context.Context, id string) error {
	// 检查策略是否存在
	var count int64
	if err := rs.db.WithContext(ctx).Model(&models.ResponsePolicy{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("检查策略失败: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("响应策略不存在")
	}

	// 软删除策略
	if err := rs.db.WithContext(ctx).Where("id = ?", id).Delete(&models.ResponsePolicy{}).Error; err != nil {
		return fmt.Errorf("删除响应策略失败: %w", err)
	}

	return nil
}

// validatePolicy 验证策略配置
func (rs *ResponseService) validatePolicy(policy *models.ResponsePolicy) error {
	if policy.Name == "" {
		return fmt.Errorf("策略名称不能为空")
	}

	if policy.TriggerValue == "" {
		return fmt.Errorf("触发值不能为空")
	}

	// 验证动作配置
	var actions []models.ResponseAction
	if policy.Actions != "" {
		if err := json.Unmarshal([]byte(policy.Actions), &actions); err != nil {
			return fmt.Errorf("动作配置格式错误: %w", err)
		}

		if len(actions) == 0 {
			return fmt.Errorf("至少需要配置一个响应动作")
		}

		for _, action := range actions {
			if action.Type == "" {
				return fmt.Errorf("动作类型不能为空")
			}
		}
	}

	return nil
}