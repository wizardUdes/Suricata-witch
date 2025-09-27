package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	"netwatch/internal/models"
	"netwatch/pkg/logger"
	"netwatch/pkg/redis"

	"gorm.io/gorm"
)

// WhitelistService 白名单服务
type WhitelistService struct {
	db          *gorm.DB
	redisClient *redis.Client
}

// NewWhitelistService 创建白名单服务
func NewWhitelistService(db *gorm.DB, redisClient *redis.Client) *WhitelistService {
	return &WhitelistService{
		db:          db,
		redisClient: redisClient,
	}
}

// Create 创建白名单
func (s *WhitelistService) Create(ctx context.Context, whitelist *models.Whitelist) error {
	// 验证输入
	if err := s.validateWhitelist(whitelist); err != nil {
		return err
	}

	// 检查是否已存在相同的白名单规则
	if exists, err := s.checkDuplicate(ctx, whitelist); err != nil {
		return fmt.Errorf("检查重复规则失败: %w", err)
	} else if exists {
		return errors.New("白名单规则已存在")
	}

	// 保存到数据库
	if err := s.db.WithContext(ctx).Create(whitelist).Error; err != nil {
		return fmt.Errorf("创建白名单失败: %w", err)
	}

	// 同步到Redis
	if err := s.syncToRedis(ctx, whitelist); err != nil {
		logger.Error("同步白名单到Redis失败", logger.Err(err))
		// 不返回错误，因为已经保存到数据库
	}

	logger.Info("创建白名单成功", 
		logger.String("id", whitelist.ID),
		logger.String("type", whitelist.Type.String()),
		logger.String("value", whitelist.Value))

	return nil
}

// GetByID 根据ID获取白名单
func (s *WhitelistService) GetByID(ctx context.Context, id string) (*models.Whitelist, error) {
	var whitelist models.Whitelist
	if err := s.db.WithContext(ctx).First(&whitelist, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("白名单不存在")
		}
		return nil, fmt.Errorf("获取白名单失败: %w", err)
	}
	return &whitelist, nil
}

// List 获取白名单列表
func (s *WhitelistService) List(ctx context.Context, page, pageSize int, filters map[string]interface{}) ([]models.Whitelist, int64, error) {
	var whitelists []models.Whitelist
	var total int64

	// 构建查询条件
	query := s.db.WithContext(ctx).Model(&models.Whitelist{})
	
	// 添加过滤条件
	if wType, ok := filters["type"].(models.WhitelistType); ok {
		query = query.Where("type = ?", wType)
	}
	if status, ok := filters["status"].(models.WhitelistStatus); ok {
		query = query.Where("status = ?", status)
	}
	if statusStr, ok := filters["status"].(string); ok && statusStr != "" {
		if statusInt, err := strconv.Atoi(statusStr); err == nil {
			query = query.Where("status = ?", statusInt)
		}
	}
	if value, ok := filters["value"].(string); ok && value != "" {
		query = query.Where("value LIKE ?", "%"+value+"%")
	}
	if keyword, ok := filters["keyword"].(string); ok && keyword != "" {
		query = query.Where("value LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if createdBy, ok := filters["created_by"].(string); ok && createdBy != "" {
		query = query.Where("created_by = ?", createdBy)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取白名单总数失败: %w", err)
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&whitelists).Error; err != nil {
		return nil, 0, fmt.Errorf("获取白名单列表失败: %w", err)
	}

	return whitelists, total, nil
}

// Update 更新白名单
func (s *WhitelistService) Update(ctx context.Context, id string, whitelist *models.Whitelist) error {
	// 检查白名单是否存在
	existingWhitelist, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 验证输入
	if err := s.validateWhitelist(whitelist); err != nil {
		return err
	}

	// 检查是否已存在相同的白名单规则（排除当前规则）
	if exists, err := s.checkDuplicateExcluding(ctx, whitelist, id); err != nil {
		return fmt.Errorf("检查重复规则失败: %w", err)
	} else if exists {
		return errors.New("白名单规则已存在")
	}

	// 更新数据库
	if err := s.db.WithContext(ctx).Model(existingWhitelist).Updates(whitelist).Error; err != nil {
		return fmt.Errorf("更新白名单失败: %w", err)
	}

	// 删除旧的Redis缓存
	oldKey := existingWhitelist.GetRedisKey()
	s.redisClient.Delete(ctx, oldKey)

	// 重新加载更新后的数据
	updatedWhitelist, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 同步到Redis
	if err := s.syncToRedis(ctx, updatedWhitelist); err != nil {
		logger.Error("同步更新的白名单到Redis失败", logger.Err(err))
	}

	logger.Info("更新白名单成功", 
		logger.String("id", id),
		logger.String("type", updatedWhitelist.Type.String()))

	return nil
}

// Delete 删除白名单
func (s *WhitelistService) Delete(ctx context.Context, id string) error {
	// 检查白名单是否存在
	whitelist, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 从数据库删除
	if err := s.db.WithContext(ctx).Delete(whitelist).Error; err != nil {
		return fmt.Errorf("删除白名单失败: %w", err)
	}

	// 从Redis删除
	redisKey := whitelist.GetRedisKey()
	if err := s.redisClient.Delete(ctx, redisKey); err != nil {
		logger.Error("从Redis删除白名单失败", logger.Err(err))
	}

	logger.Info("删除白名单成功", 
		logger.String("id", id),
		logger.String("type", whitelist.Type.String()),
		logger.String("value", whitelist.Value))

	return nil
}

// CheckAlert 检查告警是否在白名单中
func (s *WhitelistService) CheckAlert(ctx context.Context, alert *models.Alert) (bool, *models.Whitelist, error) {
	// 按优先级检查不同类型的白名单
	
	// 1. 检查IP+SID关联白名单（优先级最高）
	if inWhitelist, whitelist, err := s.checkIPSIDWhitelist(ctx, alert.SrcIP, alert.Sid); err != nil {
		return false, nil, err
	} else if inWhitelist {
		return true, whitelist, nil
	}

	// 2. 检查源IP白名单
	if inWhitelist, whitelist, err := s.checkIPWhitelist(ctx, alert.SrcIP); err != nil {
		return false, nil, err
	} else if inWhitelist {
		return true, whitelist, nil
	}

	// 3. 检查目标IP白名单
	if inWhitelist, whitelist, err := s.checkIPWhitelist(ctx, alert.DestIP); err != nil {
		return false, nil, err
	} else if inWhitelist {
		return true, whitelist, nil
	}

	// 4. 检查SID白名单
	if inWhitelist, whitelist, err := s.checkSIDWhitelist(ctx, alert.Sid); err != nil {
		return false, nil, err
	} else if inWhitelist {
		return true, whitelist, nil
	}

	// 5. 检查UID白名单（如果告警包含UID信息）
	if alert.FlowID > 0 {
		if inWhitelist, whitelist, err := s.checkUIDWhitelist(ctx, alert.FlowID); err != nil {
			return false, nil, err
		} else if inWhitelist {
			return true, whitelist, nil
		}
	}

	return false, nil, nil
}

// checkIPWhitelist 检查IP白名单
func (s *WhitelistService) checkIPWhitelist(ctx context.Context, ip string) (bool, *models.Whitelist, error) {
	if ip == "" {
		return false, nil, nil
	}

	// 先从Redis检查
	redisKey := fmt.Sprintf("whitelist:ip:%s", ip)
	if rule, err := s.getFromRedis(ctx, redisKey); err == nil && rule != nil {
		if rule.ExpiresAt == nil || time.Now().Unix() < *rule.ExpiresAt {
			// 更新命中统计
			s.updateHitStatistics(ctx, rule.ID)
			return true, s.redisRuleToWhitelist(rule), nil
		}
	}

	// 检查IP段白名单（CIDR格式）
	return s.checkIPRangeWhitelist(ctx, ip)
}

// checkSIDWhitelist 检查SID白名单
func (s *WhitelistService) checkSIDWhitelist(ctx context.Context, sid int) (bool, *models.Whitelist, error) {
	if sid <= 0 {
		return false, nil, nil
	}

	redisKey := fmt.Sprintf("whitelist:sid:%d", sid)
	if rule, err := s.getFromRedis(ctx, redisKey); err == nil && rule != nil {
		if rule.ExpiresAt == nil || time.Now().Unix() < *rule.ExpiresAt {
			s.updateHitStatistics(ctx, rule.ID)
			return true, s.redisRuleToWhitelist(rule), nil
		}
	}

	return false, nil, nil
}

// checkIPSIDWhitelist 检查IP+SID关联白名单
func (s *WhitelistService) checkIPSIDWhitelist(ctx context.Context, ip string, sid int) (bool, *models.Whitelist, error) {
	if ip == "" || sid <= 0 {
		return false, nil, nil
	}

	redisKey := fmt.Sprintf("whitelist:ip_sid:%s:%d", ip, sid)
	if rule, err := s.getFromRedis(ctx, redisKey); err == nil && rule != nil {
		if rule.ExpiresAt == nil || time.Now().Unix() < *rule.ExpiresAt {
			s.updateHitStatistics(ctx, rule.ID)
			return true, s.redisRuleToWhitelist(rule), nil
		}
	}

	return false, nil, nil
}

// checkUIDWhitelist 检查UID白名单
func (s *WhitelistService) checkUIDWhitelist(ctx context.Context, uid int64) (bool, *models.Whitelist, error) {
	if uid <= 0 {
		return false, nil, nil
	}

	redisKey := fmt.Sprintf("whitelist:uid:%d", uid)
	if rule, err := s.getFromRedis(ctx, redisKey); err == nil && rule != nil {
		if rule.ExpiresAt == nil || time.Now().Unix() < *rule.ExpiresAt {
			s.updateHitStatistics(ctx, rule.ID)
			return true, s.redisRuleToWhitelist(rule), nil
		}
	}

	return false, nil, nil
}

// checkIPRangeWhitelist 检查IP段白名单
func (s *WhitelistService) checkIPRangeWhitelist(ctx context.Context, ip string) (bool, *models.Whitelist, error) {
	// 从数据库查询CIDR格式的IP白名单
	var whitelists []models.Whitelist
	if err := s.db.WithContext(ctx).
		Where("type = ? AND status = ? AND value LIKE '%/%'", models.WhitelistTypeIP, models.WhitelistStatusActive).
		Find(&whitelists).Error; err != nil {
		return false, nil, fmt.Errorf("查询IP段白名单失败: %w", err)
	}

	targetIP := net.ParseIP(ip)
	if targetIP == nil {
		return false, nil, nil
	}

	for _, whitelist := range whitelists {
		// 检查是否过期
		if whitelist.IsExpired() {
			continue
		}

		_, network, err := net.ParseCIDR(whitelist.Value)
		if err != nil {
			continue
		}

		if network.Contains(targetIP) {
			// 更新命中统计
			s.updateHitStatistics(ctx, whitelist.ID)
			return true, &whitelist, nil
		}
	}

	return false, nil, nil
}

// SyncAllToRedis 将所有活跃的白名单同步到Redis
func (s *WhitelistService) SyncAllToRedis(ctx context.Context) error {
	// 获取所有活跃的白名单
	var whitelists []models.Whitelist
	if err := s.db.WithContext(ctx).
		Where("status = ?", models.WhitelistStatusActive).
		Find(&whitelists).Error; err != nil {
		return fmt.Errorf("获取白名单失败: %w", err)
	}

	// 清空现有的白名单缓存
	if err := s.clearRedisWhitelists(ctx); err != nil {
		logger.Error("清空Redis白名单缓存失败", logger.Err(err))
	}

	// 逐个同步到Redis
	var successCount, errorCount int
	for _, whitelist := range whitelists {
		if err := s.syncToRedis(ctx, &whitelist); err != nil {
			logger.Error("同步白名单到Redis失败", 
				logger.String("id", whitelist.ID),
				logger.Err(err))
			errorCount++
		} else {
			successCount++
		}
	}

	logger.Info("白名单同步完成", 
		logger.Int("success", successCount),
		logger.Int("error", errorCount))

	return nil
}

// CleanExpiredRules 清理过期的白名单规则
func (s *WhitelistService) CleanExpiredRules(ctx context.Context) error {
	// 清理数据库中过期的规则
	result := s.db.WithContext(ctx).
		Where("expires_at IS NOT NULL AND expires_at < ?", time.Now()).
		Delete(&models.Whitelist{})
	
	if result.Error != nil {
		return fmt.Errorf("清理过期白名单失败: %w", result.Error)
	}

	logger.Info("清理过期白名单完成", logger.Int64("count", result.RowsAffected))

	// 清理Redis中过期的规则
	return s.cleanExpiredRedisRules(ctx)
}

// GetStatistics 获取白名单统计信息
func (s *WhitelistService) GetStatistics(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 按类型统计
	var typeStats []struct {
		Type  models.WhitelistType `json:"type"`
		Count int64                `json:"count"`
	}
	if err := s.db.WithContext(ctx).Model(&models.Whitelist{}).
		Select("type, COUNT(*) as count").
		Where("status = ?", models.WhitelistStatusActive).
		Group("type").
		Find(&typeStats).Error; err != nil {
		return nil, fmt.Errorf("获取类型统计失败: %w", err)
	}

	typeStatsMap := make(map[string]int64)
	for _, stat := range typeStats {
		typeStatsMap[stat.Type.String()] = stat.Count
	}
	stats["by_type"] = typeStatsMap

	// 总数统计
	var totalActive, totalExpired, totalHits int64
	s.db.WithContext(ctx).Model(&models.Whitelist{}).Where("status = ?", models.WhitelistStatusActive).Count(&totalActive)
	s.db.WithContext(ctx).Model(&models.Whitelist{}).Where("expires_at IS NOT NULL AND expires_at < ?", time.Now()).Count(&totalExpired)
	s.db.WithContext(ctx).Model(&models.Whitelist{}).Select("SUM(hit_count)").Row().Scan(&totalHits)

	stats["total_active"] = totalActive
	stats["total_expired"] = totalExpired
	stats["total_hits"] = totalHits

	// Top命中规则
	var topHitRules []models.Whitelist
	if err := s.db.WithContext(ctx).
		Where("status = ? AND hit_count > 0", models.WhitelistStatusActive).
		Order("hit_count DESC").
		Limit(10).
		Find(&topHitRules).Error; err == nil {
		stats["top_hit_rules"] = topHitRules
	}

	return stats, nil
}

// 私有方法

// validateWhitelist 验证白名单数据
func (s *WhitelistService) validateWhitelist(whitelist *models.Whitelist) error {
	if whitelist.Value == "" {
		return errors.New("白名单值不能为空")
	}

	switch whitelist.Type {
	case models.WhitelistTypeIP:
		// 验证IP地址或CIDR
		if ip := net.ParseIP(whitelist.Value); ip == nil {
			if _, _, err := net.ParseCIDR(whitelist.Value); err != nil {
				return errors.New("无效的IP地址或CIDR格式")
			}
		}
	case models.WhitelistTypeSID:
		// 验证SID是否为数字
		if _, err := strconv.Atoi(whitelist.Value); err != nil {
			return errors.New("SID必须为数字")
		}
	case models.WhitelistTypeIPSID:
		// 验证IP和SID
		if whitelist.SecondValue == "" {
			return errors.New("IP+SID白名单需要提供SID值")
		}
		if ip := net.ParseIP(whitelist.Value); ip == nil {
			return errors.New("无效的IP地址")
		}
		if _, err := strconv.Atoi(whitelist.SecondValue); err != nil {
			return errors.New("SID必须为数字")
		}
	case models.WhitelistTypeUID:
		// 验证UID是否为数字
		if _, err := strconv.ParseInt(whitelist.Value, 10, 64); err != nil {
			return errors.New("UID必须为数字")
		}
	}

	return nil
}

// checkDuplicate 检查重复规则
func (s *WhitelistService) checkDuplicate(ctx context.Context, whitelist *models.Whitelist) (bool, error) {
	var count int64
	query := s.db.WithContext(ctx).Model(&models.Whitelist{}).
		Where("type = ? AND value = ?", whitelist.Type, whitelist.Value)
	
	if whitelist.Type == models.WhitelistTypeIPSID {
		query = query.Where("second_value = ?", whitelist.SecondValue)
	}
	
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	
	return count > 0, nil
}

// checkDuplicateExcluding 检查重复规则（排除指定ID）
func (s *WhitelistService) checkDuplicateExcluding(ctx context.Context, whitelist *models.Whitelist, excludeID string) (bool, error) {
	var count int64
	query := s.db.WithContext(ctx).Model(&models.Whitelist{}).
		Where("type = ? AND value = ? AND id != ?", whitelist.Type, whitelist.Value, excludeID)
	
	if whitelist.Type == models.WhitelistTypeIPSID {
		query = query.Where("second_value = ?", whitelist.SecondValue)
	}
	
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	
	return count > 0, nil
}

// syncToRedis 同步白名单到Redis
func (s *WhitelistService) syncToRedis(ctx context.Context, whitelist *models.Whitelist) error {
	if whitelist.Status != models.WhitelistStatusActive {
		return nil // 不同步非活跃的规则
	}

	redisKey := whitelist.GetRedisKey()
	rule := whitelist.ToRedisRule()
	
	ruleJSON, err := json.Marshal(rule)
	if err != nil {
		return fmt.Errorf("序列化白名单规则失败: %w", err)
	}

	// 设置过期时间
	var expiration time.Duration
	if whitelist.ExpiresAt != nil {
		expiration = time.Until(*whitelist.ExpiresAt)
		if expiration <= 0 {
			return nil // 已过期，不需要同步
		}
	} else {
		expiration = 0 // 永不过期
	}

	return s.redisClient.Set(ctx, redisKey, string(ruleJSON), expiration)
}

// getFromRedis 从Redis获取白名单规则
func (s *WhitelistService) getFromRedis(ctx context.Context, key string) (*models.WhitelistRule, error) {
	value, err := s.redisClient.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	var rule models.WhitelistRule
	if err := json.Unmarshal([]byte(value), &rule); err != nil {
		return nil, fmt.Errorf("反序列化白名单规则失败: %w", err)
	}

	return &rule, nil
}

// redisRuleToWhitelist 将Redis规则转换为白名单模型
func (s *WhitelistService) redisRuleToWhitelist(rule *models.WhitelistRule) *models.Whitelist {
	whitelist := &models.Whitelist{
		Type:        models.WhitelistType(rule.Type),
		Value:       rule.Value,
		SecondValue: rule.SecondValue,
		Description: rule.Description,
		Status:      models.WhitelistStatusActive,
		CreatedBy:   rule.CreatedBy,
		HitCount:    rule.HitCount,
	}
	
	whitelist.ID = rule.ID
	whitelist.CreatedAt = time.Unix(rule.CreatedAt, 0)
	
	if rule.ExpiresAt != nil {
		expiresAt := time.Unix(*rule.ExpiresAt, 0)
		whitelist.ExpiresAt = &expiresAt
	}
	
	if rule.LastHitAt != nil {
		lastHitAt := time.Unix(*rule.LastHitAt, 0)
		whitelist.LastHitAt = &lastHitAt
	}
	
	return whitelist
}

// updateHitStatistics 更新命中统计
func (s *WhitelistService) updateHitStatistics(ctx context.Context, whitelistID string) {
	now := time.Now()
	go func() {
		// 异步更新数据库统计
		s.db.Model(&models.Whitelist{}).
			Where("id = ?", whitelistID).
			Updates(map[string]interface{}{
				"hit_count":   gorm.Expr("hit_count + 1"),
				"last_hit_at": now,
			})
	}()
}

// clearRedisWhitelists 清空Redis中的白名单
func (s *WhitelistService) clearRedisWhitelists(ctx context.Context) error {
	patterns := []string{
		"whitelist:ip:*",
		"whitelist:sid:*", 
		"whitelist:ip_sid:*",
		"whitelist:uid:*",
		"whitelist:domain:*",
		"whitelist:url:*",
	}

	for _, pattern := range patterns {
		keys, err := s.redisClient.Keys(ctx, pattern)
		if err != nil {
			continue
		}
		if len(keys) > 0 {
			s.redisClient.Delete(ctx, keys...)
		}
	}

	return nil
}

// cleanExpiredRedisRules 清理Redis中过期的规则
func (s *WhitelistService) cleanExpiredRedisRules(ctx context.Context) error {
	patterns := []string{
		"whitelist:*",
	}

	now := time.Now().Unix()
	for _, pattern := range patterns {
		keys, err := s.redisClient.Keys(ctx, pattern)
		if err != nil {
			continue
		}

		for _, key := range keys {
			if rule, err := s.getFromRedis(ctx, key); err == nil {
				if rule.ExpiresAt != nil && *rule.ExpiresAt < now {
					s.redisClient.Delete(ctx, key)
				}
			}
		}
	}

	return nil
}