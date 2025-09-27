package services

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"netwatch/internal/models"

	"gorm.io/gorm"
)

// DailyRuleService 每日新增规则服务
type DailyRuleService struct {
	db                  *gorm.DB
	rulesDownloadURL    string
	batchSize           int
	ruleCategoryService *RuleCategoryService
	categoryCache       map[string]string // 分类名称缓存：name -> id
	cacheTime           time.Time         // 缓存时间
}

// 规则SID提取正则表达式
var sidPattern = regexp.MustCompile(`sid:(\d+);`)

// 规则消息提取正则表达式
var msgPattern = regexp.MustCompile(`msg:"([^"]+)"`)

// 规则classtype提取正则表达式
var classtypePattern = regexp.MustCompile(`classtype:([^;]+);`)

// NewDailyRuleService 创建每日新增规则服务
func NewDailyRuleService(db *gorm.DB, ruleCategoryService *RuleCategoryService) *DailyRuleService {
	return &DailyRuleService{
		db:                  db,
		rulesDownloadURL:    "https://rules.emergingthreats.net/open/suricata-7.0.3/emerging-all.rules",
		batchSize:           1000,
		ruleCategoryService: ruleCategoryService,
		categoryCache:       make(map[string]string),
	}
}

// refreshCategoryCache 刷新分类缓存
func (s *DailyRuleService) refreshCategoryCache(ctx context.Context) error {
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
func (s *DailyRuleService) findBestCategoryMatch(ctx context.Context, content string) (string, string) {
	// 刷新缓存
	if err := s.refreshCategoryCache(ctx); err != nil {
		return "", ""
	}

	// 从消息中提取的category
	extractedCategory := s.extractCategoryFromMsg(content)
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

// Create 创建每日规则
func (s *DailyRuleService) Create(ctx context.Context, rule *models.DailyRule) error {
	// 检查SID是否已存在
	var count int64
	if err := s.db.WithContext(ctx).Model(&models.DailyRule{}).Where("sid = ?", rule.Sid).Count(&count).Error; err != nil {
		return fmt.Errorf("检查规则SID失败: %w", err)
	}
	if count > 0 {
		return errors.New("规则SID已存在")
	}

	// 创建规则
	if err := s.db.WithContext(ctx).Create(rule).Error; err != nil {
		return fmt.Errorf("创建每日规则失败: %w", err)
	}

	return nil
}

// GetByID 根据ID获取每日规则
func (s *DailyRuleService) GetByID(ctx context.Context, id string) (*models.DailyRule, error) {
	var rule models.DailyRule
	if err := s.db.WithContext(ctx).First(&rule, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("规则不存在")
		}
		return nil, fmt.Errorf("获取规则失败: %w", err)
	}
	return &rule, nil
}

// GetBySID 根据SID获取每日规则
func (s *DailyRuleService) GetBySID(ctx context.Context, sid int) (*models.DailyRule, error) {
	var rule models.DailyRule
	if err := s.db.WithContext(ctx).First(&rule, "sid = ?", sid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("规则不存在")
		}
		return nil, fmt.Errorf("获取规则失败: %w", err)
	}
	return &rule, nil
}

// List 获取每日规则列表
func (s *DailyRuleService) List(ctx context.Context, page, pageSize int, filters map[string]interface{}) ([]models.DailyRule, int64, error) {
	var rules []models.DailyRule
	var total int64

	// 构建查询条件
	query := s.db.WithContext(ctx).Model(&models.DailyRule{})

	// 添加过滤条件
	if status, ok := filters["status"].(int); ok {
		query = query.Where("status = ?", status)
	}
	if categoryID, ok := filters["category_id"].(string); ok && categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}
	if startDate, ok := filters["start_date"].(string); ok && startDate != "" {
		query = query.Where("download_date >= ?", startDate)
	}
	if endDate, ok := filters["end_date"].(string); ok && endDate != "" {
		query = query.Where("download_date <= ?", endDate)
	}
	if keyword, ok := filters["keyword"].(string); ok && keyword != "" {
		searchPattern := "%" + keyword + "%"
		query = query.Where("message LIKE ?", searchPattern)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取规则总数失败: %w", err)
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	if err := query.Order("download_date DESC").Offset(offset).Limit(pageSize).Find(&rules).Error; err != nil {
		return nil, 0, fmt.Errorf("获取规则列表失败: %w", err)
	}

	return rules, total, nil
}

// GetByStatus 根据状态获取规则
func (s *DailyRuleService) GetByStatus(ctx context.Context, status int) ([]models.DailyRule, error) {
	var rules []models.DailyRule
	if err := s.db.WithContext(ctx).Where("status = ?", status).Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("获取规则失败: %w", err)
	}
	return rules, nil
}

// GetByDateRange 根据日期范围获取规则
func (s *DailyRuleService) GetByDateRange(ctx context.Context, startDate, endDate time.Time) ([]models.DailyRule, error) {
	var rules []models.DailyRule
	if err := s.db.WithContext(ctx).Where("download_date BETWEEN ? AND ?", startDate, endDate).Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("获取规则失败: %w", err)
	}
	return rules, nil
}

// ReviewRule 审核规则
func (s *DailyRuleService) ReviewRule(ctx context.Context, id string, status int, reviewerID, reviewComment string) (*models.DailyRule, error) {
	// 检查规则是否存在
	rule, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 更新审核信息
	now := time.Now()
	rule.Status = status
	rule.ReviewerID = reviewerID
	rule.ReviewComment = reviewComment
	rule.ReviewedAt = &now

	if err := s.db.WithContext(ctx).Save(rule).Error; err != nil {
		return nil, fmt.Errorf("更新审核信息失败: %w", err)
	}

	return rule, nil
}

// BatchReview 批量审核规则
func (s *DailyRuleService) BatchReview(ctx context.Context, ids []string, status int, reviewerID, reviewComment string) error {
	if len(ids) == 0 {
		return errors.New("规则ID列表不能为空")
	}

	now := time.Now()
	updates := map[string]interface{}{
		"status":         status,
		"reviewer_id":    reviewerID,
		"review_comment": reviewComment,
		"reviewed_at":    now,
		"updated_at":     now,
	}

	if err := s.db.WithContext(ctx).Model(&models.DailyRule{}).Where("id IN ?", ids).Updates(updates).Error; err != nil {
		return fmt.Errorf("批量审核规则失败: %w", err)
	}

	return nil
}

// AddToLibrary 将每日规则添加到规则库
func (s *DailyRuleService) AddToLibrary(ctx context.Context, dailyRuleID string, userID string) (*models.Rule, error) {
	// 获取每日规则
	dailyRule, err := s.GetByID(ctx, dailyRuleID)
	if err != nil {
		return nil, err
	}

	// 检查状态是否为已通过
	if dailyRule.Status != 1 {
		return nil, errors.New("只有审核通过的规则才能添加到规则库")
	}

	// 检查规则库中是否已存在相同SID的规则
	var existingRule models.Rule
	err = s.db.WithContext(ctx).Where("sid = ?", dailyRule.Sid).First(&existingRule).Error
	if err == nil {
		return nil, errors.New("规则库中已存在相同SID的规则")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("检查规则库失败: %w", err)
	}

	// 处理CategoryID - 自动分类或验证存在性
	var categoryID *string = nil
	if dailyRule.CategoryID != "" {
		// 验证分类是否存在且启用
		var categoryCount int64
		if err := s.db.WithContext(ctx).Model(&models.RuleCategory{}).
			Where("id = ? AND enabled = ?", dailyRule.CategoryID, true).
			Count(&categoryCount).Error; err != nil {
			return nil, fmt.Errorf("检查规则分类失败: %w", err)
		}

		if categoryCount == 0 {
			return nil, errors.New("指定的规则分类不存在或已被禁用")
		}

		// 分类存在且启用，设置CategoryID
		categoryID = &dailyRule.CategoryID
	} else {
		// 如果CategoryID为空，尝试自动分类
		if s.ruleCategoryService != nil {
			if id, err := s.ruleCategoryService.CategorizeRule(ctx, dailyRule.Content); err == nil && id != "" {
				categoryID = &id
				log.Printf("为规则 SID:%d 自动分配分类: %s", dailyRule.Sid, id)
			} else {
				log.Printf("为规则 SID:%d 自动分类失败: %v", dailyRule.Sid, err)
			}
		}
	}

	// 提取classtype和智能匹配category信息
	classtype := s.extractClasstype(dailyRule.Content)
	category, smartCategoryID := s.findBestCategoryMatch(ctx, dailyRule.Content)

	// 如果智能匹配找到了更好的分类，使用智能匹配的结果
	if smartCategoryID != "" {
		categoryID = &smartCategoryID
	}

	// 如果category为空，fallback到消息提取
	if category == "" {
		category = s.extractCategoryFromMsg(dailyRule.Content)
	}

	// 创建新的规则
	newRule := &models.Rule{
		Sid:        dailyRule.Sid,
		Message:    dailyRule.Message,
		Content:    dailyRule.Content,
		Classtype:  classtype,
		Category:   category,
		CategoryID: categoryID,
		Enabled:    true,
		Status:     models.RuleStatusActive,
		UpdatedBy:  userID,
	}

	if err := s.db.WithContext(ctx).Create(newRule).Error; err != nil {
		return nil, fmt.Errorf("添加规则到规则库失败: %w", err)
	}

	return newRule, nil
}

// BatchAddResult 批量添加结果
type BatchAddResult struct {
	SuccessIDs   []string        `json:"success_ids"`
	FailedItems  []FailedAddItem `json:"failed_items"`
	SuccessCount int             `json:"success_count"`
	FailedCount  int             `json:"failed_count"`
	TotalCount   int             `json:"total_count"`
}

// FailedAddItem 失败的添加项
type FailedAddItem struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

// BatchAddToLibrary 批量添加规则到规则库
func (s *DailyRuleService) BatchAddToLibrary(ctx context.Context, dailyRuleIDs []string, userID string) (*BatchAddResult, error) {
	if len(dailyRuleIDs) == 0 {
		return nil, errors.New("规则ID列表不能为空")
	}

	result := &BatchAddResult{
		SuccessIDs:  []string{},
		FailedItems: []FailedAddItem{},
		TotalCount:  len(dailyRuleIDs),
	}

	for _, id := range dailyRuleIDs {
		_, err := s.AddToLibrary(ctx, id, userID)
		if err != nil {
			result.FailedItems = append(result.FailedItems, FailedAddItem{
				ID:     id,
				Reason: err.Error(),
			})
			result.FailedCount++
		} else {
			result.SuccessIDs = append(result.SuccessIDs, id)
			result.SuccessCount++
		}
	}

	return result, nil
}

// DownloadAndCompareRules 下载并比对最新规则（优化版本）
func (s *DailyRuleService) DownloadAndCompareRules(ctx context.Context) (int, error) {
	log.Println("开始下载和比对最新规则（异步执行）")
	newRulesCount := 0

	// TODO: 发送WebSocket通知 - 下载开始
	// webSocketService.SendRuleDownloadStatus("downloading", "正在下载最新规则...", nil)

	try := func() (int, error) {
		// 下载最新规则
		newRules, err := s.downloadRules(ctx)
		if err != nil {
			return 0, fmt.Errorf("下载规则失败: %w", err)
		}
		log.Printf("成功下载规则，共 %d 条", len(newRules))

		// 获取现有规则的SID集合
		existingSids, err := s.getExistingSids(ctx)
		if err != nil {
			return 0, fmt.Errorf("获取现有SID失败: %w", err)
		}
		log.Printf("现有规则SID数量: %d", len(existingSids))

		// 获取现有每日规则的SID集合
		existingDailyRuleSids, err := s.getExistingDailyRuleSids(ctx)
		if err != nil {
			return 0, fmt.Errorf("获取现有每日规则SID失败: %w", err)
		}
		log.Printf("现有每日规则SID数量: %d", len(existingDailyRuleSids))

		// 预加载所有现有分类到缓存
		var allCategories []models.RuleCategory
		if s.ruleCategoryService != nil {
			allCategories, err = s.ruleCategoryService.GetAll(ctx) // 一次性获取所有分类
			if err != nil {
				log.Printf("预加载分类失败: %v，将使用动态创建策略", err)
			} else {
				log.Printf("成功预加载 %d 个分类", len(allCategories))
			}
		}

		// 全局分类缓存，避免重复创建分类
		categoryMap := make(map[string]string) // categoryName -> categoryID
		for _, cat := range allCategories {
			categoryMap[cat.Name] = cat.ID
		}

		// 当前下载时间
		now := time.Now()

		// 分批处理规则
		batch := make([]string, 0, s.batchSize)
		for i, ruleContent := range newRules {
			batch = append(batch, ruleContent)

			// 当批次达到指定大小时处理
			if len(batch) >= s.batchSize {
				count, err := s.processBatch(ctx, batch, existingSids, existingDailyRuleSids, now, categoryMap)
				if err != nil {
					return newRulesCount, fmt.Errorf("处理批次失败: %w", err)
				}
				newRulesCount += count
				batch = batch[:0] // 清空切片但保留容量
				log.Printf("已处理 %d 条规则，新增 %d 条", i+1, newRulesCount)
			}
		}

		// 处理剩余的规则
		if len(batch) > 0 {
			count, err := s.processBatch(ctx, batch, existingSids, existingDailyRuleSids, now, categoryMap)
			if err != nil {
				return newRulesCount, fmt.Errorf("处理剩余批次失败: %w", err)
			}
			newRulesCount += count
			log.Printf("处理完成，共处理 %d 条规则，新增 %d 条", len(newRules), newRulesCount)
		}

		return newRulesCount, nil
	}

	count, err := try()
	if err != nil {
		log.Printf("下载和比对规则失败: %v", err)
		// TODO: 发送WebSocket通知 - 错误
		// webSocketService.SendRuleDownloadStatus("error", "下载和比对规则失败: "+err.Error(), nil)
		return 0, err
	}

	// TODO: 发送WebSocket通知 - 完成
	// resultData := map[string]interface{}{"count": count}
	// webSocketService.SendRuleDownloadStatus("completed", fmt.Sprintf("成功下载并保存%d条新规则", count), resultData)

	return count, nil
}

// downloadRules 下载最新规则
func (s *DailyRuleService) downloadRules(ctx context.Context) ([]string, error) {
	resp, err := http.Get(s.rulesDownloadURL)
	if err != nil {
		return nil, fmt.Errorf("HTTP请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP状态错误: %d", resp.StatusCode)
	}

	rules := make([]string, 0)
	scanner := bufio.NewScanner(resp.Body)

	// 增加缓冲区大小以处理长规则行
	buf := make([]byte, 0, 64*1024) // 64KB buffer
	scanner.Buffer(buf, 1024*1024)  // 1MB max token size

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// 跳过空行和注释行
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// 只处理alert开头的规则
		if strings.HasPrefix(line, "alert") {
			rules = append(rules, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	return rules, nil
}

// getExistingSids 获取现有规则的SID集合（优化版本）
func (s *DailyRuleService) getExistingSids(ctx context.Context) (map[int]bool, error) {
	// 使用更高效的查询方式，只获取SID字段
	var sids []int
	if err := s.db.WithContext(ctx).Model(&models.Rule{}).Pluck("sid", &sids).Error; err != nil {
		return nil, fmt.Errorf("查询现有规则SID失败: %w", err)
	}

	// 转换为map以提高查找效率
	sidMap := make(map[int]bool, len(sids))
	for _, sid := range sids {
		sidMap[sid] = true
	}

	return sidMap, nil
}

// getExistingDailyRuleSids 获取现有每日规则的SID集合（优化版本）
func (s *DailyRuleService) getExistingDailyRuleSids(ctx context.Context) (map[int]bool, error) {
	// 使用更高效的查询方式，只获取SID字段
	var sids []int
	if err := s.db.WithContext(ctx).Model(&models.DailyRule{}).Pluck("sid", &sids).Error; err != nil {
		return nil, fmt.Errorf("查询现有每日规则SID失败: %w", err)
	}

	// 转换为map以提高查找效率
	sidMap := make(map[int]bool, len(sids))
	for _, sid := range sids {
		sidMap[sid] = true
	}

	return sidMap, nil
}

// processBatch 处理一批规则（优化版本：先批量处理分类，再处理规则）
func (s *DailyRuleService) processBatch(ctx context.Context, batch []string, existingSids map[int]bool, existingDailyRuleSids map[int]bool, downloadTime time.Time, categoryMap map[string]string) (int, error) {
	count := 0
	rulesToInsert := make([]*models.DailyRule, 0, len(batch))

	// 第一步：提取所有规则需要的分类名称并去重
	categoryNames := make(map[string]bool)
	for _, ruleContent := range batch {
		if strings.TrimSpace(ruleContent) == "" || strings.HasPrefix(strings.TrimSpace(ruleContent), "#") {
			continue
		}
		categoryName := s.extractCategoryName(ruleContent)
		if categoryName != "" {
			categoryNames[categoryName] = true
		}
	}

	// 第二步：批量处理分类（只处理缓存中不存在的分类）
	if s.ruleCategoryService != nil && len(categoryNames) > 0 {
		for categoryName := range categoryNames {
			// 如果缓存中不存在，则创建分类
			if _, exists := categoryMap[categoryName]; !exists {
				log.Printf("发现不存在的分类:%s", categoryName)
				if id, err := s.ruleCategoryService.createCategoryWithFallback(ctx, categoryName); err == nil {
					categoryMap[categoryName] = id // 更新缓存
					log.Printf("成功创建分类: %s (ID: %s)", categoryName, id)
				} else {
					log.Printf("创建分类 %s 失败: %v", categoryName, err)
					// 创建失败时，从待处理列表中移除该分类
					delete(categoryNames, categoryName)
				}
			}
		}
	}

	// 第三步：处理规则（使用已缓存的分类信息和SID集合）
	for _, ruleContent := range batch {
		// 跳过注释行
		if strings.TrimSpace(ruleContent) == "" || strings.HasPrefix(strings.TrimSpace(ruleContent), "#") {
			continue
		}

		// 提取SID
		sid := s.extractSid(ruleContent)
		if sid == 0 {
			continue
		}

		// 检查规则是否需要过滤（根据分类启用状态）
		if s.ruleCategoryService != nil && s.ruleCategoryService.FilterRuleByCategory(ctx, ruleContent) {
			log.Printf("规则被过滤 (SID: %d): 分类被禁用", sid)
			continue
		}

		// 检查是否为新规则（使用预加载的SID集合，避免数据库查询）
		if !existingSids[sid] && !existingDailyRuleSids[sid] {
			// 提取消息
			msg := s.extractMsg(ruleContent)

			// 使用预处理的分类信息
			var categoryID string
			if s.ruleCategoryService != nil {
				categoryName := s.extractCategoryName(ruleContent)
				if categoryName != "" {
					if cachedID, exists := categoryMap[categoryName]; exists {
						categoryID = cachedID
					}
				}
			}

			// 创建新增规则对象
			dailyRule := &models.DailyRule{
				Sid:          sid,
				Message:      msg,
				Content:      ruleContent,
				Status:       0, // 待审核
				DownloadDate: downloadTime,
				CategoryID:   categoryID,
			}

			rulesToInsert = append(rulesToInsert, dailyRule)
			count++
		}
	}

	// 第四步：批量插入规则
	if len(rulesToInsert) > 0 {
		// 使用较长的超时时间进行批量插入
		batchCtx, batchCancel := context.WithTimeout(ctx, 60*time.Second)
		defer batchCancel()

		if err := s.db.WithContext(batchCtx).CreateInBatches(rulesToInsert, 500).Error; err != nil {
			log.Printf("批量保存规则失败: %v", err)
			// 如果批量插入失败，尝试逐条插入
			count = 0 // 重置计数
			for _, rule := range rulesToInsert {
				if err := s.db.WithContext(ctx).Create(rule).Error; err != nil {
					log.Printf("保存规则失败 (SID: %d): %v", rule.Sid, err)
				} else {
					count++
				}
			}
		}
	}

	return count, nil
}

// extractCategoryName 提取分类名称（辅助方法）
func (s *DailyRuleService) extractCategoryName(ruleContent string) string {
	matches := msgPattern.FindStringSubmatch(ruleContent)
	if len(matches) < 2 {
		return ""
	}

	msg := matches[1]
	words := strings.Fields(msg)

	if len(words) < 2 {
		return ""
	}

	return words[1] // 返回第二个单词作为分类名称
}

// extractCategoryFromMsg 从消息中提取category（用于数据库存储）
func (s *DailyRuleService) extractCategoryFromMsg(ruleContent string) string {
	matches := msgPattern.FindStringSubmatch(ruleContent)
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

// extractSid 从规则内容中提取SID
func (s *DailyRuleService) extractSid(ruleContent string) int {
	matches := sidPattern.FindStringSubmatch(ruleContent)
	if len(matches) >= 2 {
		if sid, err := strconv.Atoi(matches[1]); err == nil {
			return sid
		}
	}
	return 0
}

// extractMsg 从规则内容中提取消息
func (s *DailyRuleService) extractMsg(ruleContent string) string {
	matches := msgPattern.FindStringSubmatch(ruleContent)
	if len(matches) >= 2 {
		return matches[1]
	}
	return ""
}

// extractClasstype 从规则内容中提取classtype
func (s *DailyRuleService) extractClasstype(ruleContent string) string {
	matches := classtypePattern.FindStringSubmatch(ruleContent)
	if len(matches) >= 2 {
		return strings.TrimSpace(matches[1])
	}
	return ""
}

// GetStatistics 获取每日规则统计信息（优化版本）
func (s *DailyRuleService) GetStatistics(ctx context.Context) (map[string]interface{}, error) {
	// 使用较长的超时时间
	statsCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var totalRules int64
	var pendingRules int64
	var approvedRules int64
	var rejectedRules int64

	// 并发查询统计信息
	type statResult struct {
		name  string
		count int64
		err   error
	}

	resultChan := make(chan statResult, 4)

	// 并发执行查询
	go func() {
		var count int64
		err := s.db.WithContext(statsCtx).Model(&models.DailyRule{}).Count(&count).Error
		resultChan <- statResult{"total", count, err}
	}()

	go func() {
		var count int64
		err := s.db.WithContext(statsCtx).Model(&models.DailyRule{}).Where("status = ?", 0).Count(&count).Error
		resultChan <- statResult{"pending", count, err}
	}()

	go func() {
		var count int64
		err := s.db.WithContext(statsCtx).Model(&models.DailyRule{}).Where("status = ?", 1).Count(&count).Error
		resultChan <- statResult{"approved", count, err}
	}()

	go func() {
		var count int64
		err := s.db.WithContext(statsCtx).Model(&models.DailyRule{}).Where("status = ?", 2).Count(&count).Error
		resultChan <- statResult{"rejected", count, err}
	}()

	// 收集结果
	for i := 0; i < 4; i++ {
		result := <-resultChan
		if result.err != nil {
			log.Printf("获取%s统计失败: %v", result.name, result.err)
			// 如果某个查询失败，继续处理其他查询
			continue
		}

		switch result.name {
		case "total":
			totalRules = result.count
		case "pending":
			pendingRules = result.count
		case "approved":
			approvedRules = result.count
		case "rejected":
			rejectedRules = result.count
		}
	}

	return map[string]interface{}{
		"total":    totalRules,
		"pending":  pendingRules,
		"approved": approvedRules,
		"rejected": rejectedRules,
	}, nil
}
