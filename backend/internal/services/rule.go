package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"netwatch/internal/config"
	"netwatch/internal/models"
	"netwatch/pkg/logger"

	"gorm.io/gorm"
)

// RuleService 规则服务
type RuleService struct {
	db                  *gorm.DB
	categoryCache       map[string]string    // 分类名称缓存：name -> id
	cacheTime           time.Time            // 缓存时间
	ruleCategoryService *RuleCategoryService // 规则分类服务
	config              *config.Config       // 配置信息
}

// 规则解析正则表达式
var (
	sidRegex       = regexp.MustCompile(`sid:(\d+);`)
	msgRegex       = regexp.MustCompile(`msg:"([^"]+)"`)
	classtypeRegex = regexp.MustCompile(`classtype:([^;]+);`)
)

// extractCategoryFromMessage 从消息中提取category
func extractCategoryFromMessage(content string) string {
	matches := msgRegex.FindStringSubmatch(content)
	if len(matches) < 2 {
		return ""
	}

	msg := matches[1]
	words := strings.Fields(msg)

	if len(words) < 2 {
		return ""
	}

	return words[1] // 返回第二个单词作为category
}

// NewRuleService 创建规则服务
func NewRuleService(db *gorm.DB, ruleCategoryService *RuleCategoryService, config *config.Config) *RuleService {
	return &RuleService{
		db:                  db,
		categoryCache:       make(map[string]string),
		ruleCategoryService: ruleCategoryService,
		config:              config,
	}
}

// refreshCategoryCache 刷新分类缓存
func (s *RuleService) refreshCategoryCache(ctx context.Context) error {
	// 缓存5分钟内有效
	if time.Since(s.cacheTime) < 5*time.Minute && len(s.categoryCache) > 0 {
		return nil
	}

	var categories []models.RuleCategory
	if err := s.db.WithContext(ctx).Where("enabled = ?", true).Find(&categories).Error; err != nil {
		return fmt.Errorf("获取规则分类失败: %w", err)
	}

	// 重建缓存
	s.categoryCache = make(map[string]string)
	for _, category := range categories {
		// 存储原始名称
		s.categoryCache[category.Name] = category.ID
		// 存储大写版本用于匹配
		s.categoryCache[strings.ToUpper(category.Name)] = category.ID
	}

	s.cacheTime = time.Now()
	return nil
}

// findBestCategoryMatch 智能匹配最佳分类
func (s *RuleService) findBestCategoryMatch(ctx context.Context, content string) (string, string) {
	// 刷新缓存
	if err := s.refreshCategoryCache(ctx); err != nil {
		return "", ""
	}

	// 从消息中提取的category
	extractedCategory := extractCategoryFromMessage(content)
	if extractedCategory == "" {
		return "", ""
	}

	// 1. 精确匹配（忽略大小写）
	upperExtracted := strings.ToUpper(extractedCategory)
	if categoryID, exists := s.categoryCache[upperExtracted]; exists {
		return extractedCategory, categoryID
	}

	// 2. 部分匹配：检查是否有分类名称包含提取的category
	for categoryName, categoryID := range s.categoryCache {
		if strings.Contains(strings.ToUpper(categoryName), upperExtracted) {
			return extractedCategory, categoryID
		}
	}

	// 3. 反向匹配：检查提取的category是否包含分类名称
	for categoryName, categoryID := range s.categoryCache {
		upperCategoryName := strings.ToUpper(categoryName)
		if strings.Contains(upperExtracted, upperCategoryName) {
			return extractedCategory, categoryID
		}
	}

	// 4. 模糊匹配：检查关键词
	keywords := map[string][]string{
		"MALWARE":    {"malware", "trojan", "virus", "worm"},
		"EXPLOIT":    {"exploit", "attack", "vulnerability"},
		"PHISHING":   {"phish", "fraud", "scam"},
		"BOTNET":     {"botnet", "bot", "c2", "cnc"},
		"SCAN":       {"scan", "probe", "recon"},
		"DOS":        {"dos", "ddos", "flood"},
		"POLICY":     {"policy", "violation"},
		"SUSPICIOUS": {"suspicious", "anomaly", "unusual"},
	}

	for keyword, synonyms := range keywords {
		for _, synonym := range synonyms {
			if strings.Contains(upperExtracted, strings.ToUpper(synonym)) {
				if categoryID, exists := s.categoryCache[keyword]; exists {
					return extractedCategory, categoryID
				}
			}
		}
	}

	// 没有找到匹配的分类
	return extractedCategory, ""
}

// findCategoryIDByName 根据分类名称查找分类ID
func (s *RuleService) findCategoryIDByName(ctx context.Context, categoryName string) (string, error) {
	// 刷新缓存
	if err := s.refreshCategoryCache(ctx); err != nil {
		return "", err
	}

	// 精确匹配（忽略大小写）
	upperCategoryName := strings.ToUpper(categoryName)
	if categoryID, exists := s.categoryCache[upperCategoryName]; exists {
		return categoryID, nil
	}

	// 原始名称匹配
	if categoryID, exists := s.categoryCache[categoryName]; exists {
		return categoryID, nil
	}

	return "", fmt.Errorf("分类 %s 不存在", categoryName)
}

// Create 创建规则
func (s *RuleService) Create(ctx context.Context, rule *models.Rule) error {
	// 检查SID是否已存在
	var count int64
	if err := s.db.WithContext(ctx).Model(&models.Rule{}).Where("sid = ?", rule.Sid).Count(&count).Error; err != nil {
		return fmt.Errorf("检查规则SID失败: %w", err)
	}
	if count > 0 {
		return errors.New("规则SID已存在")
	}

	// 验证规则分类ID存在性
	if err := s.validateCategoryID(ctx, rule.CategoryID); err != nil {
		return err
	}

	// 如果Classtype为空，尝试从规则内容中提取
	if rule.Classtype == "" && rule.Content != "" {
		if matches := classtypeRegex.FindStringSubmatch(rule.Content); len(matches) >= 2 {
			rule.Classtype = strings.TrimSpace(matches[1])
		}
	}

	// 如果Category或CategoryID为空，尝试智能匹配
	if (rule.Category == "" || rule.CategoryID == nil) && rule.Content != "" {
		category, categoryID := s.findBestCategoryMatch(ctx, rule.Content)

		if rule.Category == "" {
			rule.Category = category
		}

		if rule.CategoryID == nil && categoryID != "" {
			rule.CategoryID = &categoryID
		}

		// 如果智能匹配失败，使用fallback逻辑
		if rule.Category == "" {
			parts := strings.Fields(rule.Content)
			if len(parts) > 0 {
				rule.Category = parts[0] // action作为category
			}
		}
	}

	// 创建规则
	if err := s.db.WithContext(ctx).Create(rule).Error; err != nil {
		return fmt.Errorf("创建规则失败: %w", err)
	}

	return nil
}

// GetByID 根据ID获取规则
func (s *RuleService) GetByID(ctx context.Context, id string) (*models.Rule, error) {
	var rule models.Rule
	if err := s.db.WithContext(ctx).First(&rule, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("规则不存在")
		}
		return nil, fmt.Errorf("获取规则失败: %w", err)
	}
	return &rule, nil
}

// GetBySID 根据SID获取规则
func (s *RuleService) GetBySID(ctx context.Context, sid int) (*models.Rule, error) {
	var rule models.Rule
	if err := s.db.WithContext(ctx).First(&rule, "sid = ?", sid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("规则不存在")
		}
		return nil, fmt.Errorf("获取规则失败: %w", err)
	}
	return &rule, nil
}

// List 获取规则列表（只展示启用分类的规则）
func (s *RuleService) List(ctx context.Context, page, pageSize int, filters map[string]interface{}) ([]models.Rule, int64, error) {
	var rules []models.Rule
	var total int64

	// 构建查询条件，关联规则分类表
	query := s.db.WithContext(ctx).Model(&models.Rule{}).
		Joins("LEFT JOIN rule_categories ON rules.category_id = rule_categories.id").
		Where("rule_categories.enabled = ? OR rules.category_id IS NULL OR rule_categories.id IS NULL", true)

	// 添加过滤条件
	if categoryID, ok := filters["category_id"].(string); ok && categoryID != "" {
		// 指定分类ID时，还要检查该分类是否启用
		query = query.Where("rules.category_id = ?", categoryID)
	}
	if category, ok := filters["category"].(string); ok && category != "" {
		query = query.Where("rules.category = ?", category)
	}
	if enabled, ok := filters["enabled"].(bool); ok {
		query = query.Where("rules.enabled = ?", enabled)
	}
	if status, ok := filters["status"].(int); ok {
		query = query.Where("rules.status = ?", status)
	}
	if keyword, ok := filters["keyword"].(string); ok && keyword != "" {
		searchPattern := "%" + keyword + "%"
		query = query.Where("rules.content LIKE ? OR rules.message LIKE ?", searchPattern, searchPattern)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取规则总数失败: %w", err)
	}

	// 获取分页数据，预加载分类信息
	offset := (page - 1) * pageSize
	if err := query.Preload("RuleCategory").Offset(offset).Limit(pageSize).Find(&rules).Error; err != nil {
		return nil, 0, fmt.Errorf("获取规则列表失败: %w", err)
	}

	return rules, total, nil
}

// Update 更新规则
func (s *RuleService) Update(ctx context.Context, id string, rule *models.Rule) error {
	// 检查规则是否存在
	var existingRule models.Rule
	if err := s.db.WithContext(ctx).First(&existingRule, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("规则不存在")
		}
		return fmt.Errorf("获取规则失败: %w", err)
	}

	// 检查SID是否被其他规则使用
	if rule.Sid != existingRule.Sid {
		var count int64
		if err := s.db.WithContext(ctx).Model(&models.Rule{}).Where("sid = ? AND id != ?", rule.Sid, id).Count(&count).Error; err != nil {
			return fmt.Errorf("检查规则SID失败: %w", err)
		}
		if count > 0 {
			return errors.New("规则SID已存在")
		}
	}

	// 验证规则分类ID存在性（如果分类发生变化）
	if rule.CategoryID != existingRule.CategoryID {
		if err := s.validateCategoryID(ctx, rule.CategoryID); err != nil {
			return err
		}
	}

	// 如果Classtype为空，尝试从规则内容中提取
	if rule.Classtype == "" && rule.Content != "" {
		if matches := classtypeRegex.FindStringSubmatch(rule.Content); len(matches) >= 2 {
			rule.Classtype = strings.TrimSpace(matches[1])
		}
	}

	// 如果Category或CategoryID为空，尝试智能匹配
	if (rule.Category == "" || rule.CategoryID == nil) && rule.Content != "" {
		category, categoryID := s.findBestCategoryMatch(ctx, rule.Content)

		if rule.Category == "" {
			rule.Category = category
		}

		if rule.CategoryID == nil && categoryID != "" {
			rule.CategoryID = &categoryID
		}

		// 如果智能匹配失败，使用fallback逻辑
		if rule.Category == "" {
			parts := strings.Fields(rule.Content)
			if len(parts) > 0 {
				rule.Category = parts[0] // action作为category
			}
		}
	}

	// 更新规则
	if err := s.db.WithContext(ctx).Model(&existingRule).Updates(rule).Error; err != nil {
		return fmt.Errorf("更新规则失败: %w", err)
	}

	return nil
}

// Delete 删除规则
func (s *RuleService) Delete(ctx context.Context, id string) error {
	// 检查规则是否存在
	var rule models.Rule
	if err := s.db.WithContext(ctx).First(&rule, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("规则不存在")
		}
		return fmt.Errorf("获取规则失败: %w", err)
	}

	// 删除规则
	if err := s.db.WithContext(ctx).Delete(&rule).Error; err != nil {
		return fmt.Errorf("删除规则失败: %w", err)
	}

	return nil
}

// UpdateStatus 更新规则状态
func (s *RuleService) UpdateStatus(ctx context.Context, id string, status models.RuleStatus) error {
	// 检查规则是否存在
	var rule models.Rule
	if err := s.db.WithContext(ctx).First(&rule, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("规则不存在")
		}
		return fmt.Errorf("获取规则失败: %w", err)
	}

	// 更新状态
	if err := s.db.WithContext(ctx).Model(&rule).Update("status", status).Error; err != nil {
		return fmt.Errorf("更新规则状态失败: %w", err)
	}

	return nil
}

// EnableRule 启用规则
func (s *RuleService) EnableRule(ctx context.Context, id string) error {
	return s.UpdateStatus(ctx, id, models.RuleStatusActive)
}

// DisableRule 禁用规则
func (s *RuleService) DisableRule(ctx context.Context, id string) error {
	return s.UpdateStatus(ctx, id, models.RuleStatusInactive)
}

// BatchUpdateStatus 批量更新规则状态
func (s *RuleService) BatchUpdateStatus(ctx context.Context, ids []string, status models.RuleStatus) error {
	if len(ids) == 0 {
		return errors.New("规则ID列表不能为空")
	}

	// 批量更新状态
	if err := s.db.WithContext(ctx).Model(&models.Rule{}).Where("id IN ?", ids).Update("status", status).Error; err != nil {
		return fmt.Errorf("批量更新规则状态失败: %w", err)
	}

	return nil
}

// GetRulesByCategory 根据分类获取规则
func (s *RuleService) GetRulesByCategory(ctx context.Context, category string) ([]models.Rule, error) {
	var rules []models.Rule
	if err := s.db.WithContext(ctx).Where("category = ?", category).Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("获取分类规则失败: %w", err)
	}
	return rules, nil
}

// GetActiveRules 获取活跃规则
func (s *RuleService) GetActiveRules(ctx context.Context) ([]models.Rule, error) {
	var rules []models.Rule
	if err := s.db.WithContext(ctx).Where("status = ? AND enabled = ?", models.RuleStatusActive, true).Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("获取活跃规则失败: %w", err)
	}
	return rules, nil
}

// SearchRules 搜索规则
func (s *RuleService) SearchRules(ctx context.Context, keyword string, page, pageSize int) ([]models.Rule, int64, error) {
	var rules []models.Rule
	var total int64

	// 构建搜索查询
	query := s.db.WithContext(ctx).Model(&models.Rule{})
	if keyword != "" {
		searchPattern := "%" + keyword + "%"
		query = query.Where("message LIKE ? OR content LIKE ? OR category LIKE ?", searchPattern, searchPattern, searchPattern)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取搜索结果总数失败: %w", err)
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Find(&rules).Error; err != nil {
		return nil, 0, fmt.Errorf("搜索规则失败: %w", err)
	}

	return rules, total, nil
}

// GetRuleStatistics 获取规则统计信息
func (s *RuleService) GetRuleStatistics(ctx context.Context) (map[string]interface{}, error) {
	var totalRules int64
	var activeRules int64
	var enabledRules int64

	// 获取总规则数
	if err := s.db.WithContext(ctx).Model(&models.Rule{}).Count(&totalRules).Error; err != nil {
		return nil, fmt.Errorf("获取规则总数失败: %w", err)
	}

	// 获取活跃规则数
	if err := s.db.WithContext(ctx).Model(&models.Rule{}).Where("status = ?", models.RuleStatusActive).Count(&activeRules).Error; err != nil {
		return nil, fmt.Errorf("获取活跃规则数失败: %w", err)
	}

	// 获取启用规则数
	if err := s.db.WithContext(ctx).Model(&models.Rule{}).Where("enabled = ?", true).Count(&enabledRules).Error; err != nil {
		return nil, fmt.Errorf("获取启用规则数失败: %w", err)
	}

	// 获取按分类统计的规则数
	var categoryStats []struct {
		Category string `json:"category"`
		Count    int64  `json:"count"`
	}
	if err := s.db.WithContext(ctx).Model(&models.Rule{}).
		Select("category, COUNT(*) as count").
		Group("category").
		Find(&categoryStats).Error; err != nil {
		return nil, fmt.Errorf("获取分类统计失败: %w", err)
	}

	return map[string]interface{}{
		"total":               totalRules,
		"active":              activeRules,
		"enabled":             enabledRules,
		"category_statistics": categoryStats,
	}, nil
}

// ReloadRules 重载规则
func (s *RuleService) ReloadRules(ctx context.Context) error {
	// 这里应该调用Suricata的reload规则API
	// 暂时返回成功，实际应该与Suricata通信
	return nil
}

// ParseRulesFromContent 从内容解析规则
func (s *RuleService) ParseRulesFromContent(content string) ([]*models.Rule, error) {
	var rules []*models.Rule
	lines := strings.Split(content, "\n")

	for lineNum, line := range lines {
		line = strings.TrimSpace(line)
		// 跳过空行和注释行
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// 简单的规则解析（实际应该使用更复杂的解析器）
		if strings.Contains(line, "alert ") || strings.Contains(line, "drop ") || strings.Contains(line, "pass ") {
			rule, err := s.parseRuleLine(line, lineNum+1)
			if err != nil {
				return nil, fmt.Errorf("解析第%d行规则失败: %w", lineNum+1, err)
			}
			rules = append(rules, rule)
		}
	}

	return rules, nil
}

// parseRuleLine 解析单行规则
func (s *RuleService) parseRuleLine(line string, lineNum int) (*models.Rule, error) {
	// 基本的规则解析
	parts := strings.Fields(line)
	if len(parts) < 3 {
		return nil, fmt.Errorf("规则格式不正确")
	}

	rule := &models.Rule{
		Content: line,
		Line:    lineNum,
		Enabled: true,
		Status:  models.RuleStatusActive,
	}

	// 提取action
	action := parts[0] // 保存action (alert, drop, pass等)

	// 使用正则表达式提取msg
	if matches := msgRegex.FindStringSubmatch(line); len(matches) >= 2 {
		rule.Message = matches[1]
	}

	// 使用正则表达式提取sid
	if matches := sidRegex.FindStringSubmatch(line); len(matches) >= 2 {
		if sid, err := strconv.Atoi(matches[1]); err == nil {
			rule.Sid = sid
		}
	}

	// 使用正则表达式提取classtype
	if matches := classtypeRegex.FindStringSubmatch(line); len(matches) >= 2 {
		rule.Classtype = strings.TrimSpace(matches[1])
	}

	// 从msg字段提取第二个单词作为分类名称
	if rule.Message != "" {
		words := strings.Fields(rule.Message)
		if len(words) >= 2 {
			categoryName := words[1] // 提取第二个单词作为分类名称
			rule.Category = categoryName

			// 尝试查找现有分类ID（可选，不强制要求）
			ctx := context.Background()
			if categoryID, err := s.findCategoryIDByName(ctx, categoryName); err == nil && categoryID != "" {
				rule.CategoryID = &categoryID
			}
		}
	}

	// 如果无法提取分类，使用action作为fallback
	if rule.Category == "" {
		rule.Category = action
	}

	return rule, nil
}

// ImportRules 导入规则
func (s *RuleService) ImportRules(ctx context.Context, rules []*models.Rule, userID string) (*ImportResult, error) {
	result := &ImportResult{
		ImportedCount: 0,
		SkippedCount:  0,
		Errors:        []string{},
	}

	for _, rule := range rules {
		// 验证规则分类ID存在性（如果提供了分类ID）
		if rule.CategoryID != nil && *rule.CategoryID != "" {
			if err := s.validateCategoryID(ctx, rule.CategoryID); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("SID %d 分类验证失败: %v", rule.Sid, err))
				continue
			}

		} else {
			// 检查规则是否在启用规则分类中
			isEnabled, err := s.IsRuleInEnabledCategory(ctx, rule)
			if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("SID %d 检查启用分类失败: %v", rule.Sid, err))
				continue
			}

			if !isEnabled {
				result.SkippedCount++
				result.Errors = append(result.Errors, fmt.Sprintf("SID %d 的分类未启用，跳过", rule.Sid))
				continue
			}
		}
		// 检查SID是否已存在
		var existingRule models.Rule
		err := s.db.WithContext(ctx).Where("sid = ?", rule.Sid).First(&existingRule).Error

		if err == nil {
			// 规则已存在，跳过
			result.SkippedCount++
			result.Errors = append(result.Errors, fmt.Sprintf("SID %d 已存在，跳过", rule.Sid))
			continue
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			// 数据库错误
			result.Errors = append(result.Errors, fmt.Sprintf("检查SID %d 失败: %v", rule.Sid, err))
			continue
		}

		// 设置导入者
		rule.UpdatedBy = userID

		// 创建规则
		if err := s.db.WithContext(ctx).Create(rule).Error; err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("导入SID %d 失败: %v", rule.Sid, err))
			continue
		}

		result.ImportedCount++
	}

	return result, nil
}

// ExportRules 导出规则
func (s *RuleService) ExportRules(ctx context.Context, filters map[string]interface{}) ([]models.Rule, error) {
	query := s.db.WithContext(ctx).Model(&models.Rule{})

	// 应用过滤条件
	if category, ok := filters["category"].(string); ok && category != "" {
		query = query.Where("category = ?", category)
	}
	if enabled, ok := filters["enabled"].(bool); ok {
		query = query.Where("enabled = ?", enabled)
	}
	if status, ok := filters["status"].(int); ok {
		query = query.Where("status = ?", status)
	}

	var rules []models.Rule
	if err := query.Order("sid ASC").Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("导出规则失败: %w", err)
	}

	return rules, nil
}

// ExportRulesToCSV 导出规则为CSV格式
func (s *RuleService) ExportRulesToCSV(ctx context.Context, rules []models.Rule) (string, error) {
	var csvContent strings.Builder

	// CSV头部
	csvContent.WriteString("SID,Message,Category,Action,Enabled,Status\n")

	// 数据行
	for _, rule := range rules {
		line := fmt.Sprintf("%d,\"%s\",\"%s\",\"%s\",%t,%d\n",
			rule.Sid,
			strings.ReplaceAll(rule.Message, "\"", "\\\""),
			strings.ReplaceAll(rule.Category, "\"", "\\\""),
			strings.ReplaceAll(rule.Classtype, "\"", "\\\""), // 使用Classtype代替Action
			rule.Enabled,
			int(rule.Status))
		csvContent.WriteString(line)
	}

	return csvContent.String(), nil
}

// ExportRulesToRulesFormat 导出规则为规则文件格式
func (s *RuleService) ExportRulesToRulesFormat(ctx context.Context, rules []models.Rule) (string, error) {
	var rulesContent strings.Builder

	// 添加文件头注释
	rulesContent.WriteString("# Suricata Rules Export\n")
	rulesContent.WriteString(fmt.Sprintf("# Generated at: %s\n", time.Now().Format("2006-01-02 15:04:05")))
	rulesContent.WriteString("\n")

	// 规则内容
	for _, rule := range rules {
		if !rule.Enabled {
			rulesContent.WriteString("# [DISABLED] ")
		}
		rulesContent.WriteString(rule.Content)
		rulesContent.WriteString("\n")
	}

	return rulesContent.String(), nil
}

// GetRulesByIDs 根据ID列表获取规则
func (s *RuleService) GetRulesByIDs(ctx context.Context, ids []string) ([]*models.Rule, error) {
	var rules []*models.Rule
	if err := s.db.WithContext(ctx).Where("id IN ?", ids).Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("根据ID获取规则失败: %w", err)
	}
	return rules, nil
}

// GetAllEnabledRules 获取所有启用的规则
func (s *RuleService) GetAllEnabledRules(ctx context.Context) ([]*models.Rule, error) {
	var rules []*models.Rule
	if err := s.db.WithContext(ctx).Where("enabled = ? AND status = ?", true, models.RuleStatusActive).Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("获取启用规则失败: %w", err)
	}
	return rules, nil
}

// DeployRulesToNodes 将规则下发到指定节点
func (s *RuleService) DeployRulesToNodes(ctx context.Context, rules []*models.Rule, nodes []*models.Node, forceSync bool, userID string) (*DeployResult, error) {
	result := &DeployResult{
		TotalRules:   len(rules),
		TotalNodes:   len(nodes),
		SuccessNodes: 0,
		FailedNodes:  0,
		DeployedAt:   time.Now(),
		DeployedBy:   userID,
		NodeResults:  make(map[string]NodeDeployResult),
		Errors:       []string{},
	}

	// 验证规则
	if len(rules) == 0 {
		return result, fmt.Errorf("没有规则需要下发")
	}

	// 构建规则内容
	var ruleContent strings.Builder
	for _, rule := range rules {
		if rule.Enabled && rule.Content != "" {
			ruleContent.WriteString(rule.Content)
			ruleContent.WriteString("\n")
		}
	}

	if ruleContent.Len() == 0 {
		return result, fmt.Errorf("没有可下发的有效规则")
	}

	// 同步下发到各个节点
	for _, node := range nodes {
		nodeResult := NodeDeployResult{
			NodeID:   node.ID,
			NodeName: node.Name,
			NodeIP:   node.IP,
			Success:  false,
			Message:  "",
		}

		// 检查节点状态
		if node.Status != models.NodeStatusOnline {
			nodeResult.Message = "节点离线，无法下发规则"
			result.FailedNodes++
			result.Errors = append(result.Errors, fmt.Sprintf("节点 %s 离线", node.Name))
			result.NodeResults[node.ID] = nodeResult
			continue
		}

		// 尝试下发规则到节点
		if err := s.deployRulesToNode(ctx, node, ruleContent.String(), forceSync); err != nil {
			nodeResult.Message = fmt.Sprintf("规则下发失败: %v", err)
			result.FailedNodes++
			result.Errors = append(result.Errors, fmt.Sprintf("节点 %s 下发失败: %v", node.Name, err))
			result.NodeResults[node.ID] = nodeResult
			continue
		}

		// 下发成功
		nodeResult.Success = true
		nodeResult.Message = "规则下发成功"
		result.SuccessNodes++
		result.NodeResults[node.ID] = nodeResult
	}
	return result, nil
}

// deployRulesToNode 将规则下发到指定节点
func (s *RuleService) deployRulesToNode(ctx context.Context, node *models.Node, ruleContent string, forceSync bool) error {
	// 构建请求数据
	requestData := map[string]interface{}{
		// "file_name":  fmt.Sprintf("deploy_%d.rules", time.Now().Unix()),
		"file_name":  "custom.rules",
		"content":    ruleContent,
		"force_sync": forceSync,
	}

	// 序列化请求数据
	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return fmt.Errorf("序列化请求数据失败: %w", err)
	}

	// 构建HTTP请求
	url := fmt.Sprintf("http://%s:%d/api/rules/upload", node.IP, node.Port)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("创建HTTP请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	// 从配置中获取认证令牌
	authToken := s.config.Nodes.DefaultAuthToken
	req.Header.Set("X-Auth-Token", authToken)

	// 发送请求
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		logger.Error("发送HTTP请求失败", logger.String("url", url), logger.String("error", err.Error()))
		return fmt.Errorf("发送HTTP请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("节点响应错误 (状态码: %d): %s", resp.StatusCode, string(body))
	}

	// 解析响应 - 使用通用的map结构来解析suricata-api的响应
	var response map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	// 检查响应状态
	if code, exists := response["code"]; exists {
		if codeFloat, ok := code.(float64); ok && codeFloat != 200 {
			if msg, exists := response["message"]; exists {
				return fmt.Errorf("节点处理失败: %v", msg)
			}
			return fmt.Errorf("节点处理失败: 状态码 %v", code)
		}
	}

	return nil
}

// ImportResult 导入结果
type ImportResult struct {
	ImportedCount int      `json:"imported_count"`
	SkippedCount  int      `json:"skipped_count"`
	Errors        []string `json:"errors"`
}

// DeployResult 部署结果
type DeployResult struct {
	TotalRules   int                         `json:"total_rules"`
	TotalNodes   int                         `json:"total_nodes"`
	SuccessNodes int                         `json:"success_nodes"`
	FailedNodes  int                         `json:"failed_nodes"`
	DeployedAt   time.Time                   `json:"deployed_at"`
	DeployedBy   string                      `json:"deployed_by"`
	NodeResults  map[string]NodeDeployResult `json:"node_results"`
	Errors       []string                    `json:"errors"`
}

// NodeDeployResult 节点部署结果
type NodeDeployResult struct {
	NodeID   string `json:"node_id"`
	NodeName string `json:"node_name"`
	NodeIP   string `json:"node_ip"`
	Success  bool   `json:"success"`
	Message  string `json:"message"`
}

// validateCategoryID 验证规则分类ID是否存在
func (s *RuleService) validateCategoryID(ctx context.Context, categoryID *string) error {
	if categoryID == nil || *categoryID == "" {
		// 允许空分类ID
		return nil
	}

	var count int64
	if err := s.db.WithContext(ctx).Model(&models.RuleCategory{}).Where("id = ? AND enabled = ?", *categoryID, true).Count(&count).Error; err != nil {
		return fmt.Errorf("检查规则分类失败: %w", err)
	}

	if count == 0 {
		return errors.New("指定的规则分类不存在或已被禁用")
	}

	return nil
}

// GetStatistics 获取规则统计信息
func (s *RuleService) GetStatistics(ctx context.Context) (map[string]interface{}, error) {
	var totalRules int64
	var activeRules int64

	// 获取总规则数
	if err := s.db.WithContext(ctx).Model(&models.Rule{}).Count(&totalRules).Error; err != nil {
		return nil, fmt.Errorf("获取规则总数失败: %w", err)
	}

	// 获取启用的规则数
	if err := s.db.WithContext(ctx).Model(&models.Rule{}).Where("enabled = ?", true).Count(&activeRules).Error; err != nil {
		return nil, fmt.Errorf("获取启用规则数失败: %w", err)
	}

	return map[string]interface{}{
		"total":  totalRules,
		"active": activeRules,
	}, nil
}

// GetEnabledCategories 获取启用的规则分类数据
func (s *RuleService) GetEnabledCategories(ctx context.Context) ([]models.RuleCategory, error) {
	return s.ruleCategoryService.GetEnabled(ctx)
}

// IsRuleInEnabledCategory 检查规则是否在启用规则分类中
func (s *RuleService) IsRuleInEnabledCategory(ctx context.Context, rule *models.Rule) (bool, error) {

	// 获取启用的规则分类
	enabledCategories, err := s.ruleCategoryService.GetEnabled(ctx)
	if err != nil {
		return false, fmt.Errorf("获取启用规则分类失败: %w", err)
	}

	// 检查规则的分类ID是否在启用分类列表中
	for _, category := range enabledCategories {
		if category.Name == rule.Category {
			return true, nil
		}
	}

	return false, nil
}

// GetTotalRules 获取规则总数（不受分类筛选影响）
func (s *RuleService) GetTotalRules(ctx context.Context) (int64, error) {
	var total int64
	if err := s.db.WithContext(ctx).Model(&models.Rule{}).Count(&total).Error; err != nil {
		return 0, fmt.Errorf("获取规则总数失败: %w", err)
	}
	return total, nil
}

func (s *RuleService) GetEnabledRulesCount(ctx context.Context) (int64, error) {
	var count int64
	if err := s.db.WithContext(ctx).Model(&models.Rule{}).Where("status = ?", 1).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("获取启用规则数量失败: %w", err)
	}
	return count, nil
}

// GetDisabledRulesCount 获取禁用规则数量
func (s *RuleService) GetDisabledRulesCount(ctx context.Context) (int64, error) {
	var count int64
	if err := s.db.WithContext(ctx).Model(&models.Rule{}).Where("status = ?", 0).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("获取禁用规则数量失败: %w", err)
	}
	return count, nil
}
