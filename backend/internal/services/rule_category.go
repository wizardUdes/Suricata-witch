package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"netwatch/internal/models"

	"gorm.io/gorm"
)

// getParentID 辅助函数，安全地获取ParentID的值
func getParentID(parentID *string) string {
	if parentID != nil {
		return *parentID
	}
	return ""
}

// 规则消息提取正则表达式 - 与daily_rule.go保持一致
var msgPatternCategory = regexp.MustCompile(`msg:"([^"]+)"`)

// RuleCategoryService 规则分类服务
type RuleCategoryService struct {
	db                 *gorm.DB
	enableAutoCategory bool // 是否启用自动分类
}

// NewRuleCategoryService 创建规则分类服务
func NewRuleCategoryService(db *gorm.DB) *RuleCategoryService {
	return &RuleCategoryService{
		db:                 db,
		enableAutoCategory: true, // 默认启用自动分类
	}
}

// Create 创建规则分类
func (s *RuleCategoryService) Create(ctx context.Context, category *models.RuleCategory) error {
	// 检查分类名称是否已存在
	var count int64
	if err := s.db.WithContext(ctx).Model(&models.RuleCategory{}).Where("name = ?", category.Name).Count(&count).Error; err != nil {
		return fmt.Errorf("检查分类名称失败: %w", err)
	}
	if count > 0 {
		return errors.New("分类名称已存在")
	}

	// 如果指定了父分类，检查父分类是否存在
	if category.ParentID != nil && *category.ParentID != "" {
		var parent models.RuleCategory
		if err := s.db.WithContext(ctx).First(&parent, "id = ?", *category.ParentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("父分类不存在")
			}
			return fmt.Errorf("检查父分类失败: %w", err)
		}
	}

	// 创建分类
	if err := s.db.WithContext(ctx).Create(category).Error; err != nil {
		return fmt.Errorf("创建分类失败: %w", err)
	}

	return nil
}

// GetByID 根据ID获取规则分类
func (s *RuleCategoryService) GetByID(ctx context.Context, id string) (*models.RuleCategory, error) {
	var category models.RuleCategory
	if err := s.db.WithContext(ctx).First(&category, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("分类不存在")
		}
		return nil, fmt.Errorf("获取分类失败: %w", err)
	}
	return &category, nil
}

// List 获取分类列表
func (s *RuleCategoryService) List(ctx context.Context, page, pageSize int, filters map[string]interface{}) ([]models.RuleCategory, int64, error) {
	var categories []models.RuleCategory
	var total int64

	// 构建查询条件
	query := s.db.WithContext(ctx).Model(&models.RuleCategory{})

	// 添加过滤条件
	if enabled, ok := filters["enabled"].(bool); ok {
		query = query.Where("enabled = ?", enabled)
	}
	if parentID, ok := filters["parent_id"].(string); ok {
		if parentID == "" {
			query = query.Where("parent_id IS NULL OR parent_id = ''")
		} else {
			query = query.Where("parent_id = ?", parentID)
		}
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取分类总数失败: %w", err)
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Find(&categories).Error; err != nil {
		return nil, 0, fmt.Errorf("获取分类列表失败: %w", err)
	}

	return categories, total, nil
}

// GetAll 获取所有分类
func (s *RuleCategoryService) GetAll(ctx context.Context) ([]models.RuleCategory, error) {
	var categories []models.RuleCategory
	if err := s.db.WithContext(ctx).Find(&categories).Error; err != nil {
		return nil, fmt.Errorf("获取所有分类失败: %w", err)
	}
	return categories, nil
}

// GetEnabled 获取启用的分类
func (s *RuleCategoryService) GetEnabled(ctx context.Context) ([]models.RuleCategory, error) {
	var categories []models.RuleCategory
	if err := s.db.WithContext(ctx).Where("enabled = ?", true).Find(&categories).Error; err != nil {
		return nil, fmt.Errorf("获取启用分类失败: %w", err)
	}
	return categories, nil
}

// GetTree 获取分类树
func (s *RuleCategoryService) GetTree(ctx context.Context) ([]CategoryNode, error) {
	categories, err := s.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	// 构建分类树
	categoryMap := make(map[string]*CategoryNode)
	var roots []CategoryNode

	// 先创建所有节点
	for _, cat := range categories {
		node := &CategoryNode{
			ID:          cat.ID,
			Name:        cat.Name,
			Description: cat.Description,
			ParentID:    getParentID(cat.ParentID),
			Enabled:     cat.Enabled,
			Children:    []CategoryNode{},
		}
		categoryMap[cat.ID] = node
	}

	// 构建树结构
	for _, cat := range categories {
		node := categoryMap[cat.ID]
		if cat.ParentID == nil || *cat.ParentID == "" {
			// 根节点
			roots = append(roots, *node)
		} else {
			// 子节点
			if parent, exists := categoryMap[*cat.ParentID]; exists {
				parent.Children = append(parent.Children, *node)
			}
		}
	}

	return roots, nil
}

// GetTopLevel 获取顶级分类
func (s *RuleCategoryService) GetTopLevel(ctx context.Context) ([]models.RuleCategory, error) {
	var categories []models.RuleCategory
	if err := s.db.WithContext(ctx).Where("parent_id IS NULL OR parent_id = ''").Find(&categories).Error; err != nil {
		return nil, fmt.Errorf("获取顶级分类失败: %w", err)
	}
	return categories, nil
}

// GetChildren 获取子分类
func (s *RuleCategoryService) GetChildren(ctx context.Context, parentID string) ([]models.RuleCategory, error) {
	var categories []models.RuleCategory
	if err := s.db.WithContext(ctx).Where("parent_id = ?", parentID).Find(&categories).Error; err != nil {
		return nil, fmt.Errorf("获取子分类失败: %w", err)
	}
	return categories, nil
}

// Update 更新分类
func (s *RuleCategoryService) Update(ctx context.Context, id string, category *models.RuleCategory) error {
	// 检查分类是否存在
	var existingCategory models.RuleCategory
	if err := s.db.WithContext(ctx).First(&existingCategory, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("分类不存在")
		}
		return fmt.Errorf("获取分类失败: %w", err)
	}

	// 检查名称是否被其他分类使用
	if category.Name != existingCategory.Name {
		var count int64
		if err := s.db.WithContext(ctx).Model(&models.RuleCategory{}).Where("name = ? AND id != ?", category.Name, id).Count(&count).Error; err != nil {
			return fmt.Errorf("检查分类名称失败: %w", err)
		}
		if count > 0 {
			return errors.New("分类名称已存在")
		}
	}

	// 更新分类
	if err := s.db.WithContext(ctx).Model(&existingCategory).Updates(category).Error; err != nil {
		return fmt.Errorf("更新分类失败: %w", err)
	}

	return nil
}

// Delete 删除分类
func (s *RuleCategoryService) Delete(ctx context.Context, id string) error {
	// 检查是否有子分类
	var childCount int64
	if err := s.db.WithContext(ctx).Model(&models.RuleCategory{}).Where("parent_id = ?", id).Count(&childCount).Error; err != nil {
		return fmt.Errorf("检查子分类失败: %w", err)
	}
	if childCount > 0 {
		return errors.New("存在子分类，无法删除")
	}

	// 检查是否有关联的规则
	var ruleCount int64
	if err := s.db.WithContext(ctx).Model(&models.Rule{}).Where("category_id = ?", id).Count(&ruleCount).Error; err != nil {
		return fmt.Errorf("检查关联规则失败: %w", err)
	}
	if ruleCount > 0 {
		return errors.New("存在关联规则，无法删除")
	}

	// 删除分类
	if err := s.db.WithContext(ctx).Delete(&models.RuleCategory{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("删除分类失败: %w", err)
	}

	return nil
}

// Enable 启用分类
func (s *RuleCategoryService) Enable(ctx context.Context, id string) error {
	return s.updateEnabled(ctx, id, true)
}

// Disable 禁用分类
func (s *RuleCategoryService) Disable(ctx context.Context, id string) error {
	return s.updateEnabled(ctx, id, false)
}

// BatchEnable 批量启用分类
func (s *RuleCategoryService) BatchEnable(ctx context.Context, ids []string) error {
	return s.batchUpdateEnabled(ctx, ids, true)
}

// BatchDisable 批量禁用分类
func (s *RuleCategoryService) BatchDisable(ctx context.Context, ids []string) error {
	return s.batchUpdateEnabled(ctx, ids, false)
}

// updateEnabled 更新启用状态
func (s *RuleCategoryService) updateEnabled(ctx context.Context, id string, enabled bool) error {
	if err := s.db.WithContext(ctx).Model(&models.RuleCategory{}).Where("id = ?", id).Update("enabled", enabled).Error; err != nil {
		return fmt.Errorf("更新分类状态失败: %w", err)
	}
	return nil
}

// batchUpdateEnabled 批量更新启用状态
func (s *RuleCategoryService) batchUpdateEnabled(ctx context.Context, ids []string, enabled bool) error {
	if len(ids) == 0 {
		return errors.New("分类ID列表不能为空")
	}

	if err := s.db.WithContext(ctx).Model(&models.RuleCategory{}).Where("id IN ?", ids).Update("enabled", enabled).Error; err != nil {
		return fmt.Errorf("批量更新分类状态失败: %w", err)
	}
	return nil
}

// CategoryNode 分类树节点
type CategoryNode struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	ParentID    string         `json:"parent_id"`
	Enabled     bool           `json:"enabled"`
	Children    []CategoryNode `json:"children"`
}

// CategorizeRule 自动分类规则 - 从msg字段提取第二个单词作为分类（优化版本）
func (s *RuleCategoryService) CategorizeRule(ctx context.Context, ruleContent string) (string, error) {
	if !s.enableAutoCategory {
		return "", nil
	}

	// 从规则内容中提取msg字段
	matches := msgPatternCategory.FindStringSubmatch(ruleContent)
	if len(matches) < 2 {
		return "", nil
	}

	msg := matches[1]
	words := strings.Fields(msg) // 按空白字符分割

	// 确保msg至少有两个单词
	if len(words) < 2 {
		return "", nil
	}

	categoryName := words[1] // 提取第二个单词作为分类名称

	// 先尝试查找现有分类（使用较短超时）
	quickCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	category, err := s.GetByName(quickCtx, categoryName)
	if err == nil && category != nil {
		return category.ID, nil
	}

	// 使用"先插入，失败则查询"的策略避免并发问题
	return s.createCategoryWithFallback(ctx, categoryName)
}

// createCategoryWithFallback 使用fallback策略创建分类
func (s *RuleCategoryService) createCategoryWithFallback(ctx context.Context, categoryName string) (string, error) {
	// 尝试创建新分类
	newCategory := &models.RuleCategory{
		Name:        categoryName,
		Description: "Auto-created category for " + categoryName,
		Enabled:     true,
	}

	// 使用更长超时进行创建，避免context deadline exceeded
	createCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := s.CreateWithoutDuplicateCheck(createCtx, newCategory); err != nil {
		// 如果创建失败（可能是重复），尝试查询现有的
		if strings.Contains(err.Error(), "Duplicate") ||
			strings.Contains(err.Error(), "duplicate") ||
			strings.Contains(err.Error(), "already exists") ||
			strings.Contains(err.Error(), "UNIQUE constraint") {

			// 再次查询现有分类（使用较长超时）
			queryCtx, queryCancel := context.WithTimeout(ctx, 5*time.Second)
			defer queryCancel()

			category, queryErr := s.GetByName(queryCtx, categoryName)
			if queryErr == nil && category != nil {
				log.Printf("使用现有分类: %s (ID: %s)", categoryName, category.ID)
				return category.ID, nil
			}

			log.Printf("查询现有分类失败: %v", queryErr)
		}

		log.Printf("Failed to create category %s: %v", categoryName, err)
		return "", err
	}

	log.Printf("Auto-created new category: %s (ID: %s)", categoryName, newCategory.ID)
	return newCategory.ID, nil
}

// CreateWithoutDuplicateCheck 创建分类但不检查重复（用于高并发场景）
func (s *RuleCategoryService) CreateWithoutDuplicateCheck(ctx context.Context, category *models.RuleCategory) error {
	// 如果指定了父分类，检查父分类是否存在
	if category.ParentID != nil && *category.ParentID != "" {
		var parent models.RuleCategory
		if err := s.db.WithContext(ctx).First(&parent, "id = ?", *category.ParentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("父分类不存在")
			}
			return fmt.Errorf("检查父分类失败: %w", err)
		}
	}

	// 直接创建分类，依靠数据库唯一约束防止重复
	if err := s.db.WithContext(ctx).Create(category).Error; err != nil {
		return fmt.Errorf("创建分类失败: %w", err)
	}

	return nil
}

// FilterRuleByCategory 根据分类过滤规则 - 返回true表示应该过滤掉（不保存），false表示通过过滤
func (s *RuleCategoryService) FilterRuleByCategory(ctx context.Context, ruleContent string) bool {
	// 获取规则的分类ID
	categoryID, err := s.CategorizeRule(ctx, ruleContent)
	if err != nil || categoryID == "" {
		// 如果无法分类，默认通过过滤（不过滤掉）
		return false
	}

	// 检查该分类是否启用
	category, err := s.GetByID(ctx, categoryID)
	if err != nil {
		// 如果查询失败，默认通过过滤
		fmt.Printf("查询分类失败: %v", err)
		return false
	}

	// 如果分类被禁用，则过滤掉该规则
	return !category.Enabled
}

// GetByName 根据名称获取规则分类
func (s *RuleCategoryService) GetByName(ctx context.Context, name string) (*models.RuleCategory, error) {
	var category models.RuleCategory
	if err := s.db.WithContext(ctx).Where("name = ?", name).First(&category).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // 返回nil表示未找到，不是错误
		}
		return nil, fmt.Errorf("查询分类失败: %w", err)
	}
	return &category, nil
}

// GetEnabledCategories 获取所有启用的分类
func (s *RuleCategoryService) GetEnabledCategories(ctx context.Context) ([]models.RuleCategory, error) {
	var categories []models.RuleCategory
	if err := s.db.WithContext(ctx).Where("enabled = ?", true).Find(&categories).Error; err != nil {
		return nil, fmt.Errorf("获取启用分类失败: %w", err)
	}
	return categories, nil
}

// SetAutoCategory 设置是否启用自动分类
func (s *RuleCategoryService) SetAutoCategory(enabled bool) {
	s.enableAutoCategory = enabled
}
