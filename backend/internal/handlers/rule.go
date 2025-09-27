package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"netwatch/internal/models"
	"netwatch/pkg/logger"
	"netwatch/pkg/response"

	"github.com/gin-gonic/gin"
)

// RuleHandler 规则管理相关处理器
type RuleHandler struct {
	*BaseHandler
}

// NewRuleHandler 创建规则处理器
func NewRuleHandler(base *BaseHandler) *RuleHandler {
	return &RuleHandler{BaseHandler: base}
}

// ListRules 获取规则列表
func (h *RuleHandler) ListRules(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	category := c.Query("category")
	status, _ := strconv.Atoi(c.DefaultQuery("status", "1"))
	keyword := c.Query("keyword")

	rules, total, err := h.RuleService.List(c.Request.Context(), page, pageSize, map[string]interface{}{
		"category": category,
		"status":   status,
		"keyword":  keyword,
	})
	if err != nil {
		logger.Error("获取规则列表失败", logger.Err(err))
		response.Error(c, http.StatusInternalServerError, 500, "获取规则列表失败", nil)
		return
	}

	response.Success(c, map[string]interface{}{
		"rules":     rules,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetRuleStatistics 获取规则统计信息
func (h *RuleHandler) GetRuleStatistics(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule", "get_rule_statistics")
	defer h.RecoverPanic(c, info)

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 获取规则总数
		totalRules, err := h.RuleService.GetTotalRules(c.Request.Context())
		if err != nil {
			return nil, fmt.Errorf("获取规则总数失败: %w", err)
		}

		// 获取启用规则数量
		enabledCount, err := h.RuleService.GetEnabledRulesCount(c.Request.Context())
		if err != nil {
			return nil, fmt.Errorf("获取启用规则数量失败: %w", err)
		}

		// 获取禁用规则数量
		disabledCount, err := h.RuleService.GetDisabledRulesCount(c.Request.Context())
		if err != nil {
			return nil, fmt.Errorf("获取禁用规则数量失败: %w", err)
		}

		return map[string]interface{}{
			"total_rules":    totalRules,
			"enabled_rules":  enabledCount,
			"disabled_rules": disabledCount,
		}, nil
	}, "获取规则统计成功")
}

// GetRule 获取规则详情
func (h *RuleHandler) GetRule(c *gin.Context) {
	id := c.Param("id")

	rule, err := h.RuleService.GetByID(c.Request.Context(), id)
	if err != nil {
		logger.Error("获取规则详情失败", logger.String("id", id), logger.Err(err))
		response.Error(c, http.StatusNotFound, 404, "规则不存在", nil)
		return
	}

	response.Success(c, rule)
}

// CreateRule 创建规则
func (h *RuleHandler) CreateRule(c *gin.Context) {
	var rule models.Rule
	if err := c.ShouldBindJSON(&rule); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误", err.Error())
		return
	}

	if err := h.RuleService.Create(c.Request.Context(), &rule); err != nil {
		logger.Error("创建规则失败", logger.Err(err))

		// 根据错误类型返回不同的状态码和消息
		if strings.Contains(err.Error(), "规则SID已存在") {
			response.Error(c, http.StatusConflict, 409, "创建规则失败", "规则SID已存在，请使用不同的SID")
			return
		}
		if strings.Contains(err.Error(), "规则分类不存在") || strings.Contains(err.Error(), "已被禁用") {
			response.Error(c, http.StatusBadRequest, 400, "创建规则失败", "指定的规则分类不存在或已被禁用，请选择有效的分类")
			return
		}
		if strings.Contains(err.Error(), "外键约束") || strings.Contains(err.Error(), "foreign key constraint") {
			response.Error(c, http.StatusBadRequest, 400, "创建规则失败", "规则分类关联错误，请检查分类是否存在")
			return
		}

		response.Error(c, http.StatusInternalServerError, 500, "创建规则失败", "系统内部错误")
		return
	}

	response.Success(c, rule)
}

// UpdateRule 更新规则
func (h *RuleHandler) UpdateRule(c *gin.Context) {
	id := c.Param("id")

	var rule models.Rule
	if err := c.ShouldBindJSON(&rule); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误", err.Error())
		return
	}

	if err := h.RuleService.Update(c.Request.Context(), id, &rule); err != nil {
		logger.Error("更新规则失败", logger.String("id", id), logger.Err(err))

		// 根据错误类型返回不同的状态码和消息
		if strings.Contains(err.Error(), "规则不存在") {
			response.Error(c, http.StatusNotFound, 404, "更新规则失败", "指定的规则不存在")
			return
		}
		if strings.Contains(err.Error(), "规则SID已存在") {
			response.Error(c, http.StatusConflict, 409, "更新规则失败", "规则SID已存在，请使用不同的SID")
			return
		}
		if strings.Contains(err.Error(), "规则分类不存在") || strings.Contains(err.Error(), "已被禁用") {
			response.Error(c, http.StatusBadRequest, 400, "更新规则失败", "指定的规则分类不存在或已被禁用，请选择有效的分类")
			return
		}
		if strings.Contains(err.Error(), "外键约束") || strings.Contains(err.Error(), "foreign key constraint") {
			response.Error(c, http.StatusBadRequest, 400, "更新规则失败", "规则分类关联错误，请检查分类是否存在")
			return
		}

		response.Error(c, http.StatusInternalServerError, 500, "更新规则失败", "系统内部错误")
		return
	}

	response.Success(c, nil)
}

// DeleteRule 删除规则
func (h *RuleHandler) DeleteRule(c *gin.Context) {
	id := c.Param("id")

	if err := h.RuleService.Delete(c.Request.Context(), id); err != nil {
		logger.Error("删除规则失败", logger.String("id", id), logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "删除规则失败", err.Error())
		return
	}

	response.Success(c, nil)
}

// UpdateRuleStatus 更新规则状态
func (h *RuleHandler) UpdateRuleStatus(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Enabled bool `json:"enabled"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误", err.Error())
		return
	}

	var status models.RuleStatus
	if req.Enabled {
		status = models.RuleStatusActive
	} else {
		status = models.RuleStatusInactive
	}

	if err := h.RuleService.UpdateStatus(c.Request.Context(), id, status); err != nil {
		logger.Error("更新规则状态失败", logger.String("id", id), logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "更新规则状态失败", err.Error())
		return
	}

	response.Success(c, nil)
}

// EnableRule 启用规则
func (h *RuleHandler) EnableRule(c *gin.Context) {
	id := c.Param("id")

	if err := h.RuleService.UpdateStatus(c.Request.Context(), id, models.RuleStatusActive); err != nil {
		logger.Error("启用规则失败", logger.String("id", id), logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "启用规则失败", err.Error())
		return
	}

	response.Success(c, nil)
}

// DisableRule 禁用规则
func (h *RuleHandler) DisableRule(c *gin.Context) {
	id := c.Param("id")

	if err := h.RuleService.UpdateStatus(c.Request.Context(), id, models.RuleStatusInactive); err != nil {
		logger.Error("禁用规则失败", logger.String("id", id), logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "禁用规则失败", err.Error())
		return
	}

	response.Success(c, nil)
}

// BatchEnableRules 批量启用规则
func (h *RuleHandler) BatchEnableRules(c *gin.Context) {
	var ids []string
	if err := c.ShouldBindJSON(&ids); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误", err.Error())
		return
	}

	if err := h.RuleService.BatchUpdateStatus(c.Request.Context(), ids, models.RuleStatusActive); err != nil {
		logger.Error("批量启用规则失败", logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "批量启用规则失败", err.Error())
		return
	}

	response.Success(c, nil)
}

// BatchDisableRules 批量禁用规则
func (h *RuleHandler) BatchDisableRules(c *gin.Context) {
	var ids []string
	if err := c.ShouldBindJSON(&ids); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误", err.Error())
		return
	}

	if err := h.RuleService.BatchUpdateStatus(c.Request.Context(), ids, models.RuleStatusInactive); err != nil {
		logger.Error("批量禁用规则失败", logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "批量禁用规则失败", err.Error())
		return
	}

	response.Success(c, nil)
}

// GetRuleBySid 根据SID获取规则
func (h *RuleHandler) GetRuleBySid(c *gin.Context) {
	sidStr := c.Param("sid")

	sid, err := strconv.Atoi(sidStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "无效的SID参数", nil)
		return
	}

	rule, err := h.RuleService.GetBySID(c.Request.Context(), sid)
	if err != nil {
		logger.Error("根据SID获取规则失败", logger.String("sid", sidStr), logger.Err(err))
		response.Error(c, http.StatusNotFound, 404, "规则不存在", nil)
		return
	}

	response.Success(c, rule)
}

// ReloadRules 重载规则
func (h *RuleHandler) ReloadRules(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule", "reload_rules")

	defer h.RecoverPanic(c, info)

	// 验证权限
	userID := c.GetString("user_id")
	if userID == "" {
		h.HandleError(c, info, fmt.Errorf("用户未认证"), "用户未认证", http.StatusUnauthorized)
		return
	}

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 执行规则重载
		ctx, cancel := h.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()

		// 调用服务层进行规则重载
		if err := h.RuleService.ReloadRules(ctx); err != nil {
			return nil, fmt.Errorf("重载规则失败: %w", err)
		}

		// 记录操作日志
		h.LogWarning(info, "重载规则操作",
			logger.String("operator", userID),
			logger.String("action", "reload_rules"))

		return map[string]interface{}{
			"message":     "规则重载成功",
			"reloaded_at": time.Now(),
			"operator":    userID,
		}, nil
	}, "规则重载成功")
}

// ImportRules 导入规则
func (h *RuleHandler) ImportRules(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule", "import_rules")

	defer h.RecoverPanic(c, info)

	userID := c.GetString("user_id")
	if userID == "" {
		h.HandleError(c, info, fmt.Errorf("用户未认证"), "用户未认证", http.StatusUnauthorized)
		return
	}

	h.SafeExecuteWithTimeout(c, info, 60*time.Second, func() (interface{}, error) {
		// 获取上传的文件
		file, header, err := c.Request.FormFile("file")
		if err != nil {
			return nil, fmt.Errorf("获取上传文件失败: %w", err)
		}
		defer file.Close()

		// 获取分类ID（可选）
		categoryID := c.PostForm("categoryId")

		// 验证文件类型
		allowedExts := []string{".rules", ".txt"}
		filename := header.Filename
		isValid := false
		for _, ext := range allowedExts {
			if strings.HasSuffix(strings.ToLower(filename), ext) {
				isValid = true
				break
			}
		}
		if !isValid {
			return nil, fmt.Errorf("不支持的文件类型: %s", filename)
		}

		// 检查文件大小（最大10MB）
		if header.Size > 10*1024*1024 {
			return nil, fmt.Errorf("文件过大，最大支持10MB")
		}

		// 读取文件内容
		content, err := io.ReadAll(file)
		if err != nil {
			return nil, fmt.Errorf("读取文件内容失败: %w", err)
		}

		// 解析规则内容
		rules, err := h.RuleService.ParseRulesFromContent(string(content))
		if err != nil {
			return nil, fmt.Errorf("解析规则内容失败: %w", err)
		}

		// 如果指定了分类ID，为所有规则设置分类
		if categoryID != "" {
			for _, rule := range rules {
				rule.CategoryID = &categoryID
			}
		}

		// 导入规则到数据库
		ctx, cancel := h.WithTimeout(c.Request.Context(), 45*time.Second)
		defer cancel()

		importResult, err := h.RuleService.ImportRules(ctx, rules, userID)
		if err != nil {
			return nil, fmt.Errorf("导入规则失败: %w", err)
		}

		// 记录操作日志
		h.LogWarning(info, "导入规则操作",
			logger.String("operator", userID),
			logger.String("filename", filename),
			logger.String("categoryId", categoryID),
			logger.Int("total_rules", len(rules)),
			logger.Int("imported_count", importResult.ImportedCount),
			logger.Int("skipped_count", importResult.SkippedCount))

		return map[string]interface{}{
			"message":        "规则导入完成",
			"total_rules":    len(rules),
			"imported_count": importResult.ImportedCount,
			"skipped_count":  importResult.SkippedCount,
			"errors":         importResult.Errors,
			"imported_at":    time.Now(),
			"operator":       userID,
		}, nil
	}, "规则导入成功")
}

// ExportRules 导出规则
func (h *RuleHandler) ExportRules(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule", "export_rules")

	defer h.RecoverPanic(c, info)

	userID := c.GetString("user_id")
	if userID == "" {
		h.HandleError(c, info, fmt.Errorf("用户未认证"), "用户未认证", http.StatusUnauthorized)
		return
	}

	h.SafeExecuteWithTimeout(c, info, 30*time.Second, func() (interface{}, error) {
		// 获取查询参数
		category := c.Query("category")
		enabled := c.Query("enabled")
		format := c.DefaultQuery("format", "rules") // rules, json, csv

		// 构建过滤条件
		filters := map[string]interface{}{
			"category": category,
			"enabled":  enabled,
		}

		// 获取规则数据
		ctx, cancel := h.WithTimeout(c.Request.Context(), 25*time.Second)
		defer cancel()

		rules, err := h.RuleService.ExportRules(ctx, filters)
		if err != nil {
			return nil, fmt.Errorf("导出规则失败: %w", err)
		}

		// 根据格式生成内容
		var content []byte
		var filename string
		var contentType string

		switch format {
		case "json":
			content, err = json.Marshal(rules)
			filename = fmt.Sprintf("rules_export_%s.json", time.Now().Format("20060102_150405"))
			contentType = "application/json"
		case "csv":
			csvContent, err := h.RuleService.ExportRulesToCSV(ctx, rules)
			if err != nil {
				return nil, fmt.Errorf("导出CSV失败: %w", err)
			}
			content = []byte(csvContent)
			filename = fmt.Sprintf("rules_export_%s.csv", time.Now().Format("20060102_150405"))
			contentType = "text/csv"
		default: // rules
			rulesContent, err := h.RuleService.ExportRulesToRulesFormat(ctx, rules)
			if err != nil {
				return nil, fmt.Errorf("导出规则文件失败: %w", err)
			}
			content = []byte(rulesContent)
			filename = fmt.Sprintf("rules_export_%s.rules", time.Now().Format("20060102_150405"))
			contentType = "text/plain"
		}

		if err != nil {
			return nil, fmt.Errorf("生成导出内容失败: %w", err)
		}

		// 设置响应头
		c.Header("Content-Type", contentType)
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
		c.Header("Content-Length", strconv.Itoa(len(content)))

		// 记录操作日志
		h.LogWarning(info, "导出规则操作",
			logger.String("operator", userID),
			logger.String("format", format),
			logger.String("filename", filename),
			logger.Int("rule_count", len(rules)))

		// 写入响应
		c.Data(http.StatusOK, contentType, content)
		return nil, nil
	}, "规则导出成功")
}

// DeployRules 规则下发
func (h *RuleHandler) DeployRules(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule", "deploy_rules")

	defer h.RecoverPanic(c, info)

	userID := c.GetString("user_id")
	if userID == "" {
		h.HandleError(c, info, fmt.Errorf("用户未认证"), "用户未认证", http.StatusUnauthorized)
		return
	}

	var req struct {
		NodeIDs   []string `json:"node_ids" binding:"required"`
		RuleIDs   []string `json:"rule_ids"`
		Category  string   `json:"category"`
		ForceSync bool     `json:"force_sync"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	h.SafeExecuteWithTimeout(c, info, 120*time.Second, func() (interface{}, error) {
		// 验证节点ID
		if len(req.NodeIDs) == 0 {
			return nil, fmt.Errorf("至少需要选择一个节点")
		}

		// 获取要下发的规则
		ctx, cancel := h.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()

		var rules []*models.Rule
		var err error

		if len(req.RuleIDs) > 0 {
			// 下发指定规则
			rules, err = h.RuleService.GetRulesByIDs(ctx, req.RuleIDs)
		} else if req.Category != "" {
			// 下发指定分类的规则
			categoryRules, err := h.RuleService.GetRulesByCategory(ctx, req.Category)
			if err == nil {
				// 转换类型从 []models.Rule 到 []*models.Rule
				rules = make([]*models.Rule, len(categoryRules))
				for i := range categoryRules {
					rules[i] = &categoryRules[i]
				}
			}
		} else {
			// 下发所有启用的规则
			rules, err = h.RuleService.GetAllEnabledRules(ctx)
		}

		if err != nil {
			return nil, fmt.Errorf("获取规则失败: %w", err)
		}

		if len(rules) == 0 {
			return nil, fmt.Errorf("没有找到要下发的规则")
		}

		// 验证节点状态
		nodes, err := h.NodeService.GetNodesByIDs(ctx, req.NodeIDs)
		if err != nil {
			return nil, fmt.Errorf("获取节点信息失败: %w", err)
		}

		// 执行规则下发
		deployResult, err := h.RuleService.DeployRulesToNodes(ctx, rules, nodes, req.ForceSync, userID)
		if err != nil {
			return nil, fmt.Errorf("规则下发失败: %w", err)
		}

		// 记录操作日志
		h.LogWarning(info, "规则下发操作",
			logger.String("operator", userID),
			logger.Strings("node_ids", req.NodeIDs),
			logger.Int("rule_count", len(rules)),
			logger.Int("success_count", deployResult.SuccessNodes),
			logger.Int("failed_count", deployResult.FailedNodes),
			logger.Bool("force_sync", req.ForceSync))

		return map[string]interface{}{
			"message":        "规则下发完成",
			"total_nodes":    len(req.NodeIDs),
			"total_rules":    len(rules),
			"success_count":  deployResult.SuccessNodes,
			"failed_count":   deployResult.FailedNodes,
			"deploy_details": deployResult.NodeResults,
			"deployed_at":    time.Now(),
			"operator":       userID,
		}, nil
	}, "规则下发成功")
}

// ImportRulesByText 通过文本导入规则
func (h *RuleHandler) ImportRulesByText(c *gin.Context) {
	info := h.GetHandlerInfo(c, "rule", "import_rules_by_text")
	defer h.RecoverPanic(c, info)
	userID := c.GetString("user_id")
	if userID == "" {
		h.HandleError(c, info, fmt.Errorf("用户未认证"), "用户未认证", http.StatusUnauthorized)
		return
	}
	var requestBody struct {
		Content    string `json:"content" binding:"required"`
		CategoryID string `json:"categoryId,omitempty"`
	}
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		h.HandleError(c, info, fmt.Errorf("请求参数错误: %w", err), "请求参数错误", http.StatusBadRequest)
		return
	}
	h.SafeExecuteWithTimeout(c, info, 60*time.Second, func() (interface{}, error) {
		rules, err := h.RuleService.ParseRulesFromContent(requestBody.Content)
		if err != nil {
			return nil, fmt.Errorf("解析规则内容失败: %w", err)
		}
		if requestBody.CategoryID != "" {
			for _, rule := range rules {
				rule.CategoryID = &requestBody.CategoryID
			}
		}
		ctx, cancel := h.WithTimeout(c.Request.Context(), 45*time.Second)
		defer cancel()
		importResult, err := h.RuleService.ImportRules(ctx, rules, userID)
		if err != nil {
			return nil, fmt.Errorf("导入规则失败: %w", err)
		}
		h.LogWarning(info, "导入规则操作",
			logger.String("operator", userID),
			logger.String("method", "text"),
			logger.Int("total_rules", len(rules)),
			logger.Int("imported_count", importResult.ImportedCount),
			logger.Int("skipped_count", importResult.SkippedCount))
		return map[string]interface{}{
			"message":        "规则导入完成",
			"total_rules":    len(rules),
			"imported_count": importResult.ImportedCount,
			"skipped_count":  importResult.SkippedCount,
			"errors":         importResult.Errors,
			"imported_at":    time.Now(),
			"operator":       userID,
		}, nil
	}, "规则导入成功")
}

// 规则分类管理API

// ListRuleCategories 获取规则分类列表
