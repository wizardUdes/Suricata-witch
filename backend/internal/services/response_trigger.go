package services

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"netwatch/internal/models"
	"netwatch/pkg/logger"

	"gorm.io/gorm"
)

// ResponseTrigger 响应触发器
type ResponseTrigger struct {
	responseService *ResponseService
	executor        *ResponseExecutor
	db              *gorm.DB
}

// NewResponseTrigger 创建响应触发器
func NewResponseTrigger(responseService *ResponseService, executor *ResponseExecutor, db *gorm.DB) *ResponseTrigger {
	return &ResponseTrigger{
		responseService: responseService,
		executor:        executor,
		db:              db,
	}
}

// TriggerCondition 触发条件
type TriggerCondition struct {
	Field    string      `json:"field"`    // 字段名
	Operator string      `json:"operator"` // 操作符: eq, ne, gt, lt, contains, regex
	Value    interface{} `json:"value"`    // 比较值
}

// PolicyConditions 策略条件集合
type PolicyConditions struct {
	Logic      string             `json:"logic"`      // 逻辑关系: AND, OR
	Conditions []TriggerCondition `json:"conditions"` // 条件列表
	TimeWindow int                `json:"time_window"` // 时间窗口(分钟)，用于频率限制
	MaxCount   int                `json:"max_count"`   // 最大触发次数，用于频率限制
}

// ProcessAlert 处理告警，检查是否需要触发响应
func (rt *ResponseTrigger) ProcessAlert(ctx context.Context, alert *models.Alert) error {
	// 获取所有启用的响应策略
	var policies []models.ResponsePolicy
	if err := rt.db.WithContext(ctx).Where("enabled = ?", true).
		Order("priority DESC").Find(&policies).Error; err != nil {
		return fmt.Errorf("获取响应策略失败: %w", err)
	}

	if len(policies) == 0 {
		logger.Debug("没有启用的响应策略")
		return nil
	}

	logger.Debug("开始检查响应策略", 
		logger.String("alert_id", alert.ID),
		logger.Int("policy_count", len(policies)))

	// 检查每个策略是否匹配
	for _, policy := range policies {
		matched, err := rt.checkPolicyMatch(ctx, alert, &policy)
		if err != nil {
			logger.Error("检查策略匹配失败",
				logger.String("policy_id", policy.ID),
				logger.String("policy_name", policy.Name),
				logger.Err(err))
			continue
		}

		if matched {
			logger.Info("策略匹配，准备执行响应",
				logger.String("policy_id", policy.ID),
				logger.String("policy_name", policy.Name),
				logger.String("alert_id", alert.ID))

			// 检查频率限制
			if rt.checkRateLimit(ctx, &policy, alert) {
				logger.Info("策略触发频率限制，跳过执行",
					logger.String("policy_id", policy.ID))
				continue
			}

			// 执行响应
			go rt.executeAsyncResponse(ctx, alert, &policy)

			// 如果策略配置为只匹配第一个，则停止检查其他策略
			// 这里可以在策略中添加一个字段来控制是否继续检查后续策略
			break
		}
	}

	return nil
}

// checkPolicyMatch 检查策略是否匹配告警
func (rt *ResponseTrigger) checkPolicyMatch(ctx context.Context, alert *models.Alert, policy *models.ResponsePolicy) (bool, error) {
	// 首先检查基本触发类型匹配
	if !rt.checkBasicTriggerMatch(alert, policy) {
		return false, nil
	}

	// 检查高级条件（如果配置了）
	if policy.Conditions != "" {
		return rt.checkAdvancedConditions(ctx, alert, policy)
	}

	return true, nil
}

// checkBasicTriggerMatch 检查基本触发条件匹配
func (rt *ResponseTrigger) checkBasicTriggerMatch(alert *models.Alert, policy *models.ResponsePolicy) bool {
	switch policy.TriggerType {
	case models.TriggerTypeIP:
		return rt.matchIP(alert.SrcIP, policy.TriggerValue)
	case models.TriggerTypeSID:
		triggerSID, _ := strconv.Atoi(policy.TriggerValue)
		return alert.Sid == triggerSID
	case models.TriggerTypeCategory:
		return strings.EqualFold(alert.Category, policy.TriggerValue)
	case models.TriggerTypeSeverity:
		triggerSeverity, _ := strconv.Atoi(policy.TriggerValue)
		return alert.Severity == triggerSeverity
	case models.TriggerTypePattern:
		return rt.matchPattern(alert, policy.TriggerValue)
	case models.TriggerTypeFrequency:
		// 频率触发需要特殊处理，这里返回true，具体逻辑在checkAdvancedConditions中处理
		return true
	default:
		return false
	}
}

// matchIP 匹配IP地址（支持CIDR格式）
func (rt *ResponseTrigger) matchIP(alertIP, triggerValue string) bool {
	// 精确匹配
	if alertIP == triggerValue {
		return true
	}

	// TODO: 实现CIDR匹配
	// 这里可以添加IP段匹配逻辑
	
	return false
}

// matchPattern 匹配模式（支持正则表达式）
func (rt *ResponseTrigger) matchPattern(alert *models.Alert, pattern string) bool {
	// 在告警签名中搜索模式
	if strings.Contains(strings.ToLower(alert.Signature), strings.ToLower(pattern)) {
		return true
	}

	// 尝试正则表达式匹配
	if regexp.MustCompile(pattern).MatchString(alert.Signature) {
		return true
	}

	return false
}

// checkAdvancedConditions 检查高级条件
func (rt *ResponseTrigger) checkAdvancedConditions(ctx context.Context, alert *models.Alert, policy *models.ResponsePolicy) (bool, error) {
	var conditions PolicyConditions
	if err := json.Unmarshal([]byte(policy.Conditions), &conditions); err != nil {
		return false, fmt.Errorf("解析策略条件失败: %w", err)
	}

	// 处理频率触发
	if policy.TriggerType == models.TriggerTypeFrequency {
		return rt.checkFrequencyTrigger(ctx, alert, policy, &conditions)
	}

	// 检查普通条件
	return rt.evaluateConditions(alert, &conditions), nil
}

// checkFrequencyTrigger 检查频率触发条件
func (rt *ResponseTrigger) checkFrequencyTrigger(ctx context.Context, alert *models.Alert, policy *models.ResponsePolicy, conditions *PolicyConditions) (bool, error) {
	timeWindow := time.Duration(conditions.TimeWindow) * time.Minute
	startTime := time.Now().Add(-timeWindow)

	// 构建查询条件
	query := rt.db.WithContext(ctx).Model(&models.Alert{}).
		Where("timestamp >= ?", startTime)

	// 根据触发值确定统计维度
	switch policy.TriggerValue {
	case "src_ip":
		query = query.Where("src_ip = ?", alert.SrcIP)
	case "dest_ip":
		query = query.Where("dest_ip = ?", alert.DestIP)
	case "sid":
		query = query.Where("sid = ?", alert.Sid)
	case "category":
		query = query.Where("category = ?", alert.Category)
	default:
		// 默认统计相同源IP的告警
		query = query.Where("src_ip = ?", alert.SrcIP)
	}

	// 添加额外的条件过滤
	for _, condition := range conditions.Conditions {
		query = rt.applyConditionToQuery(query, condition)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, fmt.Errorf("统计告警频率失败: %w", err)
	}

	return int(count) >= conditions.MaxCount, nil
}

// evaluateConditions 评估条件集合
func (rt *ResponseTrigger) evaluateConditions(alert *models.Alert, conditions *PolicyConditions) bool {
	if len(conditions.Conditions) == 0 {
		return true
	}

	results := make([]bool, len(conditions.Conditions))
	for i, condition := range conditions.Conditions {
		results[i] = rt.evaluateCondition(alert, condition)
	}

	// 根据逻辑关系计算最终结果
	if strings.ToUpper(conditions.Logic) == "OR" {
		for _, result := range results {
			if result {
				return true
			}
		}
		return false
	} else {
		// 默认AND逻辑
		for _, result := range results {
			if !result {
				return false
			}
		}
		return true
	}
}

// evaluateCondition 评估单个条件
func (rt *ResponseTrigger) evaluateCondition(alert *models.Alert, condition TriggerCondition) bool {
	alertValue := rt.getAlertFieldValue(alert, condition.Field)
	if alertValue == nil {
		return false
	}

	switch condition.Operator {
	case "eq":
		return rt.compareEqual(alertValue, condition.Value)
	case "ne":
		return !rt.compareEqual(alertValue, condition.Value)
	case "gt":
		return rt.compareGreater(alertValue, condition.Value)
	case "lt":
		return rt.compareLess(alertValue, condition.Value)
	case "contains":
		return rt.compareContains(alertValue, condition.Value)
	case "regex":
		return rt.compareRegex(alertValue, condition.Value)
	default:
		logger.Warn("不支持的操作符", logger.String("operator", condition.Operator))
		return false
	}
}

// getAlertFieldValue 获取告警字段值
func (rt *ResponseTrigger) getAlertFieldValue(alert *models.Alert, field string) interface{} {
	switch field {
	case "src_ip":
		return alert.SrcIP
	case "dest_ip":
		return alert.DestIP
	case "src_port":
		return alert.SrcPort
	case "dest_port":
		return alert.DestPort
	case "protocol":
		return alert.Protocol
	case "app_protocol":
		return alert.AppProtocol
	case "sid":
		return alert.Sid
	case "signature":
		return alert.Signature
	case "category":
		return alert.Category
	case "severity":
		return alert.Severity
	case "action":
		return alert.Action
	case "threat_level":
		return alert.ThreatLevel
	case "is_anomaly":
		return alert.IsAnomaly
	case "ml_score":
		return alert.MLScore
	default:
		return nil
	}
}

// 比较函数实现
func (rt *ResponseTrigger) compareEqual(a, b interface{}) bool {
	return fmt.Sprintf("%v", a) == fmt.Sprintf("%v", b)
}

func (rt *ResponseTrigger) compareGreater(a, b interface{}) bool {
	aFloat, aOk := rt.toFloat64(a)
	bFloat, bOk := rt.toFloat64(b)
	if aOk && bOk {
		return aFloat > bFloat
	}
	return false
}

func (rt *ResponseTrigger) compareLess(a, b interface{}) bool {
	aFloat, aOk := rt.toFloat64(a)
	bFloat, bOk := rt.toFloat64(b)
	if aOk && bOk {
		return aFloat < bFloat
	}
	return false
}

func (rt *ResponseTrigger) compareContains(a, b interface{}) bool {
	aStr := fmt.Sprintf("%v", a)
	bStr := fmt.Sprintf("%v", b)
	return strings.Contains(strings.ToLower(aStr), strings.ToLower(bStr))
}

func (rt *ResponseTrigger) compareRegex(a, b interface{}) bool {
	aStr := fmt.Sprintf("%v", a)
	pattern := fmt.Sprintf("%v", b)
	matched, err := regexp.MatchString(pattern, aStr)
	if err != nil {
		logger.Warn("正则表达式匹配失败", logger.String("pattern", pattern), logger.Err(err))
		return false
	}
	return matched
}

func (rt *ResponseTrigger) toFloat64(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	case float64:
		return val, true
	case string:
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

func (rt *ResponseTrigger) applyConditionToQuery(query *gorm.DB, condition TriggerCondition) *gorm.DB {
	switch condition.Operator {
	case "eq":
		return query.Where(fmt.Sprintf("%s = ?", condition.Field), condition.Value)
	case "ne":
		return query.Where(fmt.Sprintf("%s != ?", condition.Field), condition.Value)
	case "gt":
		return query.Where(fmt.Sprintf("%s > ?", condition.Field), condition.Value)
	case "lt":
		return query.Where(fmt.Sprintf("%s < ?", condition.Field), condition.Value)
	case "contains":
		return query.Where(fmt.Sprintf("%s LIKE ?", condition.Field), fmt.Sprintf("%%%v%%", condition.Value))
	default:
		return query
	}
}

// checkRateLimit 检查频率限制
func (rt *ResponseTrigger) checkRateLimit(ctx context.Context, policy *models.ResponsePolicy, alert *models.Alert) bool {
	// 检查策略在最近时间窗口内的执行次数
	timeWindow := 10 * time.Minute // 默认10分钟窗口
	maxExecutions := 5             // 默认最多执行5次

	startTime := time.Now().Add(-timeWindow)
	var count int64

	if err := rt.db.WithContext(ctx).Model(&models.ResponseExecution{}).
		Where("policy_id = ? AND executed_at >= ? AND status = ?", 
			policy.ID, startTime, models.ExecutionStatusSuccess).
		Count(&count).Error; err != nil {
		logger.Error("检查执行频率失败", logger.Err(err))
		return false
	}

	if count >= int64(maxExecutions) {
		logger.Warn("策略执行频率超限",
			logger.String("policy_id", policy.ID),
			logger.Int64("count", count),
			logger.Int("max", maxExecutions))
		return true
	}

	return false
}

// executeAsyncResponse 异步执行响应
func (rt *ResponseTrigger) executeAsyncResponse(ctx context.Context, alert *models.Alert, policy *models.ResponsePolicy) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error("异步执行响应时发生panic",
				logger.Any("recover", r),
				logger.String("policy_id", policy.ID),
				logger.String("alert_id", alert.ID))
		}
	}()

	// 创建新的context，避免父context取消影响执行
	execCtx := context.Background()
	
	// 设置执行超时
	execCtx, cancel := context.WithTimeout(execCtx, 5*time.Minute)
	defer cancel()

	execution, err := rt.executor.ExecuteResponse(execCtx, alert, policy, "system")
	if err != nil {
		logger.Error("执行响应失败",
			logger.String("policy_id", policy.ID),
			logger.String("alert_id", alert.ID),
			logger.Err(err))
		return
	}

	logger.Info("响应执行完成",
		logger.String("execution_id", execution.ID),
		logger.String("policy_id", policy.ID),
		logger.String("alert_id", alert.ID),
		logger.String("status", execution.Status.String()))
}