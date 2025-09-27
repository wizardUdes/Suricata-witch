package handlers

import (
	"fmt"
	"time"

	"netwatch/internal/models"
	"netwatch/pkg/logger"

	"github.com/gin-gonic/gin"
)

// getParentIDString 辅助函数，安全地获取ParentID的字符串值
func getParentIDString(parentID *string) string {
	if parentID != nil {
		return *parentID
	}
	return ""
}

// RuleCategoryHandler 规则分类管理相关处理器
type RuleCategoryHandler struct {
	*BaseHandler
}

// NewRuleCategoryHandler 创建规则分类处理器
func NewRuleCategoryHandler(base *BaseHandler) *RuleCategoryHandler {
	return &RuleCategoryHandler{BaseHandler: base}
}

// ListCategories 获取规则分类列表
func (h *RuleCategoryHandler) ListCategories(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule_category", "list_categories")
	
	defer h.RecoverPanic(c, info)

	page, pageSize := h.GetPaginationParams(c)
	enabled := c.Query("enabled")
	parentID := c.Query("parent_id")

	h.LogRequest(c, info, 
		logger.Int("page", page),
		logger.Int("page_size", pageSize),
		logger.String("enabled", enabled),
		logger.String("parent_id", parentID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		// 构建过滤条件
		filters := make(map[string]interface{})
		if enabled == "true" {
			filters["enabled"] = true
		} else if enabled == "false" {
			filters["enabled"] = false
		}
		if parentID != "" {
			filters["parent_id"] = parentID
		}

		// 获取分类列表
		categories, total, err := h.RuleCategoryService.List(ctx, page, pageSize, filters)
		if err != nil {
			return nil, fmt.Errorf("获取分类列表失败: %w", err)
		}

		return map[string]interface{}{
			"categories": categories,
			"total":      total,
			"page":       page,
			"page_size":  pageSize,
		}, nil
	}, "获取规则分类列表成功")
}

// GetAllCategories 获取所有分类
func (h *RuleCategoryHandler) GetAllCategories(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule_category", "get_all_categories")
	
	defer h.RecoverPanic(c, info)

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		categories, err := h.RuleCategoryService.GetAll(ctx)
		if err != nil {
			return nil, fmt.Errorf("获取所有分类失败: %w", err)
		}

		return map[string]interface{}{
			"categories": categories,
			"total":      len(categories),
		}, nil
	}, "获取所有规则分类成功")
}

// GetEnabledCategories 获取启用的分类
func (h *RuleCategoryHandler) GetEnabledCategories(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule_category", "get_enabled_categories")
	
	defer h.RecoverPanic(c, info)

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		categories, err := h.RuleCategoryService.GetEnabled(ctx)
		if err != nil {
			return nil, fmt.Errorf("获取启用分类失败: %w", err)
		}

		return map[string]interface{}{
			"categories": categories,
			"total":      len(categories),
		}, nil
	}, "获取启用规则分类成功")
}

// GetCategoryTree 获取分类树
func (h *RuleCategoryHandler) GetCategoryTree(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule_category", "get_category_tree")
	
	defer h.RecoverPanic(c, info)

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		tree, err := h.RuleCategoryService.GetTree(ctx)
		if err != nil {
			return nil, fmt.Errorf("获取分类树失败: %w", err)
		}

		return map[string]interface{}{
			"tree": tree,
		}, nil
	}, "获取规则分类树成功")
}

// GetTopLevelCategories 获取顶级分类
func (h *RuleCategoryHandler) GetTopLevelCategories(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule_category", "get_top_level_categories")
	
	defer h.RecoverPanic(c, info)

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		categories, err := h.RuleCategoryService.GetTopLevel(ctx)
		if err != nil {
			return nil, fmt.Errorf("获取顶级分类失败: %w", err)
		}

		return map[string]interface{}{
			"categories": categories,
			"total":      len(categories),
		}, nil
	}, "获取顶级分类成功")
}

// GetChildrenCategories 获取子分类
func (h *RuleCategoryHandler) GetChildrenCategories(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule_category", "get_children_categories")
	
	defer h.RecoverPanic(c, info)

	parentID := c.Param("parentId")
	
	h.LogRequest(c, info, logger.String("parent_id", parentID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if parentID == "" {
			return nil, fmt.Errorf("父分类ID不能为空")
		}

		categories, err := h.RuleCategoryService.GetChildren(ctx, parentID)
		if err != nil {
			return nil, fmt.Errorf("获取子分类失败: %w", err)
		}

		return map[string]interface{}{
			"categories": categories,
			"parent_id":  parentID,
			"total":      len(categories),
		}, nil
	}, fmt.Sprintf("获取分类 %s 的子分类成功", parentID))
}

// GetCategory 获取分类详情
func (h *RuleCategoryHandler) GetCategory(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule_category", "get_category")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	
	h.LogRequest(c, info, logger.String("category_id", id))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("分类ID不能为空")
		}

		category, err := h.RuleCategoryService.GetByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("获取分类详情失败: %w", err)
		}

		return map[string]interface{}{
			"category": category,
		}, nil
	}, fmt.Sprintf("获取分类 %s 详情成功", id))
}

// CreateCategory 创建规则分类
func (h *RuleCategoryHandler) CreateCategory(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule_category", "create_category")
	
	defer h.RecoverPanic(c, info)

	var category models.RuleCategory
	if !h.ValidateRequest(c, info, &category) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("category_name", category.Name),
		logger.String("parent_id", getParentIDString(category.ParentID)),
		logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if err := h.RuleCategoryService.Create(ctx, &category); err != nil {
			return nil, fmt.Errorf("创建分类失败: %w", err)
		}

		return map[string]interface{}{
			"category":   category,
			"created_at": time.Now(),
			"operator":   userID,
		}, nil
	}, fmt.Sprintf("创建分类 %s 成功", category.Name))
}

// UpdateCategory 更新规则分类
func (h *RuleCategoryHandler) UpdateCategory(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule_category", "update_category")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	var category models.RuleCategory
	if !h.ValidateRequest(c, info, &category) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("category_id", id),
		logger.String("category_name", category.Name),
		logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("分类ID不能为空")
		}

		if err := h.RuleCategoryService.Update(ctx, id, &category); err != nil {
			return nil, fmt.Errorf("更新分类失败: %w", err)
		}

		return map[string]interface{}{
			"category_id": id,
			"updated_at":  time.Now(),
			"operator":    userID,
		}, nil
	}, fmt.Sprintf("更新分类 %s 成功", id))
}

// DeleteCategory 删除规则分类
func (h *RuleCategoryHandler) DeleteCategory(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule_category", "delete_category")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	userID := c.GetString("user_id")
	
	h.LogRequest(c, info, 
		logger.String("category_id", id),
		logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("分类ID不能为空")
		}

		if err := h.RuleCategoryService.Delete(ctx, id); err != nil {
			return nil, fmt.Errorf("删除分类失败: %w", err)
		}

		return map[string]interface{}{
			"category_id": id,
			"deleted_at":  time.Now(),
			"operator":    userID,
		}, nil
	}, fmt.Sprintf("删除分类 %s 成功", id))
}

// EnableCategory 启用规则分类
func (h *RuleCategoryHandler) EnableCategory(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule_category", "enable_category")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	userID := c.GetString("user_id")
	
	h.LogRequest(c, info, 
		logger.String("category_id", id),
		logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("分类ID不能为空")
		}

		if err := h.RuleCategoryService.Enable(ctx, id); err != nil {
			return nil, fmt.Errorf("启用分类失败: %w", err)
		}

		return map[string]interface{}{
			"category_id": id,
			"enabled":     true,
			"updated_at":  time.Now(),
			"operator":    userID,
		}, nil
	}, fmt.Sprintf("启用分类 %s 成功", id))
}

// DisableCategory 禁用规则分类
func (h *RuleCategoryHandler) DisableCategory(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule_category", "disable_category")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	userID := c.GetString("user_id")
	
	h.LogRequest(c, info, 
		logger.String("category_id", id),
		logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("分类ID不能为空")
		}

		if err := h.RuleCategoryService.Disable(ctx, id); err != nil {
			return nil, fmt.Errorf("禁用分类失败: %w", err)
		}

		return map[string]interface{}{
			"category_id": id,
			"enabled":     false,
			"updated_at":  time.Now(),
			"operator":    userID,
		}, nil
	}, fmt.Sprintf("禁用分类 %s 成功", id))
}

// BatchEnableCategories 批量启用规则分类
func (h *RuleCategoryHandler) BatchEnableCategories(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule_category", "batch_enable_categories")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		CategoryIDs []string `json:"category_ids" binding:"required"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.Strings("category_ids", req.CategoryIDs),
		logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()

		if len(req.CategoryIDs) == 0 {
			return nil, fmt.Errorf("分类ID列表不能为空")
		}

		if err := h.RuleCategoryService.BatchEnable(ctx, req.CategoryIDs); err != nil {
			return nil, fmt.Errorf("批量启用分类失败: %w", err)
		}

		return map[string]interface{}{
			"category_ids": req.CategoryIDs,
			"enabled":      true,
			"count":        len(req.CategoryIDs),
			"updated_at":   time.Now(),
			"operator":     userID,
		}, nil
	}, fmt.Sprintf("批量启用%d个分类成功", len(req.CategoryIDs)))
}

// BatchDisableCategories 批量禁用规则分类
func (h *RuleCategoryHandler) BatchDisableCategories(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule_category", "batch_disable_categories")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		CategoryIDs []string `json:"category_ids" binding:"required"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.Strings("category_ids", req.CategoryIDs),
		logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()

		if len(req.CategoryIDs) == 0 {
			return nil, fmt.Errorf("分类ID列表不能为空")
		}

		if err := h.RuleCategoryService.BatchDisable(ctx, req.CategoryIDs); err != nil {
			return nil, fmt.Errorf("批量禁用分类失败: %w", err)
		}

		return map[string]interface{}{
			"category_ids": req.CategoryIDs,
			"enabled":      false,
			"count":        len(req.CategoryIDs),
			"updated_at":   time.Now(),
			"operator":     userID,
		}, nil
	}, fmt.Sprintf("批量禁用%d个分类成功", len(req.CategoryIDs)))
}