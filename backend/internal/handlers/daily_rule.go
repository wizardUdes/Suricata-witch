package handlers

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"netwatch/pkg/logger"

	"github.com/gin-gonic/gin"
)

// DailyRuleHandler 每日新增规则管理相关处理器
type DailyRuleHandler struct {
	*BaseHandler
}

// NewDailyRuleHandler 创建每日规则处理器
func NewDailyRuleHandler(base *BaseHandler) *DailyRuleHandler {
	return &DailyRuleHandler{BaseHandler: base}
}

// ListDailyRules 获取每日规则列表
func (h *DailyRuleHandler) ListDailyRules(c *gin.Context) {
	info := h.GetHandlerInfo(c, "daily_rule", "list_daily_rules")
	
	defer h.RecoverPanic(c, info)

	page, pageSize := h.GetPaginationParams(c)
	status := c.Query("status")
	categoryID := c.Query("category_id")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	keyword := c.Query("keyword")

	h.LogRequest(c, info, 
		logger.Int("page", page),
		logger.Int("page_size", pageSize),
		logger.String("status", status),
		logger.String("category_id", categoryID),
		logger.String("start_date", startDate),
		logger.String("end_date", endDate),
		logger.String("keyword", keyword))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()

		// 构建过滤条件
		filters := make(map[string]interface{})
		if status != "" {
			if statusInt, err := strconv.Atoi(status); err == nil {
				filters["status"] = statusInt
			}
		}
		if categoryID != "" {
			filters["category_id"] = categoryID
		}
		if startDate != "" {
			filters["start_date"] = startDate
		}
		if endDate != "" {
			filters["end_date"] = endDate
		}
		if keyword != "" {
			filters["keyword"] = keyword
		}

		// 获取规则列表
		rules, total, err := h.DailyRuleService.List(ctx, page, pageSize, filters)
		if err != nil {
			return nil, fmt.Errorf("获取每日规则列表失败: %w", err)
		}

		return map[string]interface{}{
			"rules":     rules,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
			"filters":   filters,
		}, nil
	}, "获取每日规则列表成功")
}

// GetDailyRule 获取每日规则详情
func (h *DailyRuleHandler) GetDailyRule(c *gin.Context) {
	info := h.GetHandlerInfo(c, "daily_rule", "get_daily_rule")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	
	h.LogRequest(c, info, logger.String("rule_id", id))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("规则ID不能为空")
		}

		rule, err := h.DailyRuleService.GetByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("获取规则详情失败: %w", err)
		}

		return map[string]interface{}{
			"rule": rule,
		}, nil
	}, fmt.Sprintf("获取每日规则 %s 详情成功", id))
}

// DownloadDailyRules 下载每日新增规则
func (h *DailyRuleHandler) DownloadDailyRules(c *gin.Context) {
	info := h.GetHandlerInfo(c, "daily_rule", "download_daily_rules")
	
	defer h.RecoverPanic(c, info)

	userID := c.GetString("user_id")
	h.LogRequest(c, info, logger.String("operator", userID))

	h.SafeExecuteWithTimeout(c, info, 600*time.Second, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 570*time.Second)
		defer cancel()

		// 执行规则下载和比对
		newRulesCount, err := h.DailyRuleService.DownloadAndCompareRules(ctx)
		if err != nil {
			return nil, fmt.Errorf("下载和比对规则失败: %w", err)
		}

		// 获取下载后的统计信息
		stats, err := h.DailyRuleService.GetStatistics(ctx)
		if err != nil {
			// 如果获取统计失败，不影响主要操作
			h.LogWarning(info, "获取统计信息失败", logger.Err(err))
			stats = map[string]interface{}{"message": "下载完成，但统计信息获取失败"}
		}

		return map[string]interface{}{
			"message":       "规则下载和比对完成",
			"new_rules_count": newRulesCount,
			"downloaded_at": time.Now(),
			"operator":      userID,
			"statistics":    stats,
		}, nil
	}, "下载和比对每日规则成功")
}

// ReviewDailyRule 审核每日规则
func (h *DailyRuleHandler) ReviewDailyRule(c *gin.Context) {
	info := h.GetHandlerInfo(c, "daily_rule", "review_daily_rule")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	var req struct {
		Status        int    `json:"status" binding:"required"`        // 1-通过, 2-拒绝
		ReviewComment string `json:"review_comment"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("rule_id", id),
		logger.Int("status", req.Status),
		logger.String("comment", req.ReviewComment),
		logger.String("reviewer", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("规则ID不能为空")
		}

		// 验证状态值
		if req.Status < 1 || req.Status > 2 {
			return nil, fmt.Errorf("无效的审核状态: %d", req.Status)
		}

		// 执行审核
		rule, err := h.DailyRuleService.ReviewRule(ctx, id, req.Status, userID, req.ReviewComment)
		if err != nil {
			return nil, fmt.Errorf("审核规则失败: %w", err)
		}

		statusText := "拒绝"
		if req.Status == 1 {
			statusText = "通过"
		}

		return map[string]interface{}{
			"rule":        rule,
			"status_text": statusText,
			"reviewed_at": time.Now(),
			"reviewer":    userID,
		}, nil
	}, fmt.Sprintf("审核规则 %s 成功", id))
}

// BatchReviewDailyRules 批量审核每日规则
func (h *DailyRuleHandler) BatchReviewDailyRules(c *gin.Context) {
	info := h.GetHandlerInfo(c, "daily_rule", "batch_review_daily_rules")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		RuleIDs       []string `json:"rule_ids" binding:"required"`
		Status        int      `json:"status" binding:"required"`    // 1-通过, 2-拒绝
		ReviewComment string   `json:"review_comment"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.Strings("rule_ids", req.RuleIDs),
		logger.Int("status", req.Status),
		logger.String("comment", req.ReviewComment),
		logger.String("reviewer", userID))

	h.SafeExecuteWithTimeout(c, info, 60*time.Second, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 45*time.Second)
		defer cancel()

		if len(req.RuleIDs) == 0 {
			return nil, fmt.Errorf("规则ID列表不能为空")
		}

		// 验证状态值
		if req.Status < 1 || req.Status > 2 {
			return nil, fmt.Errorf("无效的审核状态: %d", req.Status)
		}

		// 执行批量审核
		if err := h.DailyRuleService.BatchReview(ctx, req.RuleIDs, req.Status, userID, req.ReviewComment); err != nil {
			return nil, fmt.Errorf("批量审核规则失败: %w", err)
		}

		statusText := "拒绝"
		if req.Status == 1 {
			statusText = "通过"
		}

		return map[string]interface{}{
			"message":     "批量审核完成",
			"rule_ids":    req.RuleIDs,
			"count":       len(req.RuleIDs),
			"status_text": statusText,
			"reviewed_at": time.Now(),
			"reviewer":    userID,
		}, nil
	}, fmt.Sprintf("批量审核%d条规则成功", len(req.RuleIDs)))
}

// AddDailyRuleToLibrary 将每日规则添加到规则库
func (h *DailyRuleHandler) AddDailyRuleToLibrary(c *gin.Context) {
	info := h.GetHandlerInfo(c, "daily_rule", "add_to_library")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	userID := c.GetString("user_id")
	
	h.LogRequest(c, info, 
		logger.String("rule_id", id),
		logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("规则ID不能为空")
		}

		// 添加到规则库
		rule, err := h.DailyRuleService.AddToLibrary(ctx, id, userID)
		if err != nil {
			// 根据错误类型提供更友好的错误消息
			if strings.Contains(err.Error(), "规则分类不存在") || strings.Contains(err.Error(), "已被禁用") {
				return nil, fmt.Errorf("添加规则到规则库失败: 规则的分类不存在或已被禁用，请先为规则分配有效的分类")
			}
			if strings.Contains(err.Error(), "只有审核通过") {
				return nil, fmt.Errorf("添加规则到规则库失败: 只有审核通过的规则才能添加到规则库")
			}
			if strings.Contains(err.Error(), "已存在相同SID") {
				return nil, fmt.Errorf("添加规则到规则库失败: 规则库中已存在相同SID的规则")
			}
			return nil, fmt.Errorf("添加规则到规则库失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "规则已添加到规则库",
			"rule":       rule,
			"added_at":   time.Now(),
			"operator":   userID,
		}, nil
	}, fmt.Sprintf("将规则 %s 添加到规则库成功", id))
}

// BatchAddDailyRulesToLibrary 批量将每日规则添加到规则库
func (h *DailyRuleHandler) BatchAddDailyRulesToLibrary(c *gin.Context) {
	info := h.GetHandlerInfo(c, "daily_rule", "batch_add_to_library")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		RuleIDs []string `json:"rule_ids" binding:"required"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.Strings("rule_ids", req.RuleIDs),
		logger.String("operator", userID))

	h.SafeExecuteWithTimeout(c, info, 120*time.Second, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 90*time.Second)
		defer cancel()

		if len(req.RuleIDs) == 0 {
			return nil, fmt.Errorf("规则ID列表不能为空")
		}

		// 批量添加到规则库
		result, err := h.DailyRuleService.BatchAddToLibrary(ctx, req.RuleIDs, userID)
		if err != nil {
			return nil, fmt.Errorf("批量添加规则到规则库失败: %w", err)
		}

		return map[string]interface{}{
			"message":       "批量添加完成",
			"total_count":   result.TotalCount,
			"success_count": result.SuccessCount,
			"failed_count":  result.FailedCount,
			"success_ids":   result.SuccessIDs,
			"failed_items":  result.FailedItems,
			"added_at":      time.Now(),
			"operator":      userID,
		}, nil
	}, fmt.Sprintf("批量添加%d条规则到规则库完成", len(req.RuleIDs)))
}

// GetDailyRuleStatistics 获取每日规则统计信息
func (h *DailyRuleHandler) GetDailyRuleStatistics(c *gin.Context) {
	info := h.GetHandlerInfo(c, "daily_rule", "get_statistics")
	
	defer h.RecoverPanic(c, info)

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		// 获取统计信息
		stats, err := h.DailyRuleService.GetStatistics(ctx)
		if err != nil {
			return nil, fmt.Errorf("获取统计信息失败: %w", err)
		}

		return map[string]interface{}{
			"statistics":   stats,
			"generated_at": time.Now(),
		}, nil
	}, "获取每日规则统计信息成功")
}

// GetDailyRulesByStatus 根据状态获取每日规则
func (h *DailyRuleHandler) GetDailyRulesByStatus(c *gin.Context) {
	info := h.GetHandlerInfo(c, "daily_rule", "get_by_status")
	
	defer h.RecoverPanic(c, info)

	statusParam := c.Param("status")
	
	h.LogRequest(c, info, logger.String("status", statusParam))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()

		status, err := strconv.Atoi(statusParam)
		if err != nil {
			return nil, fmt.Errorf("无效的状态参数: %s", statusParam)
		}

		rules, err := h.DailyRuleService.GetByStatus(ctx, status)
		if err != nil {
			return nil, fmt.Errorf("获取规则失败: %w", err)
		}

		statusText := ""
		switch status {
		case 0:
			statusText = "待审核"
		case 1:
			statusText = "已通过"
		case 2:
			statusText = "已拒绝"
		default:
			statusText = "未知状态"
		}

		return map[string]interface{}{
			"rules":       rules,
			"status":      status,
			"status_text": statusText,
			"total":       len(rules),
		}, nil
	}, fmt.Sprintf("获取状态为 %s 的规则成功", statusParam))
}