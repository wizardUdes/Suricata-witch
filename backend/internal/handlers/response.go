package handlers

import (
	"encoding/json"
	"strconv"
	"time"

	"netwatch/internal/models"
	"netwatch/pkg/response"

	"github.com/gin-gonic/gin"
)

// ResponseHandler 响应策略处理器
type ResponseHandler struct {
	*BaseHandler
}

// NewResponseHandler 创建响应策略处理器
func NewResponseHandler(base *BaseHandler) *ResponseHandler {
	return &ResponseHandler{BaseHandler: base}
}

// CreatePolicyRequest 创建策略请求
type CreatePolicyRequest struct {
	Name         string                   `json:"name" binding:"required"`
	Description  string                   `json:"description"`
	TriggerType  models.TriggerType       `json:"trigger_type" binding:"required"`
	TriggerValue string                   `json:"trigger_value" binding:"required"`
	Conditions   *PolicyConditionsRequest `json:"conditions,omitempty"`
	Actions      []ResponseActionRequest  `json:"actions" binding:"required,min=1"`
	Enabled      bool                     `json:"enabled"`
	Priority     int                      `json:"priority"`
}

// PolicyConditionsRequest 策略条件请求
type PolicyConditionsRequest struct {
	Logic      string                      `json:"logic"`      // AND, OR
	Conditions []TriggerConditionRequest   `json:"conditions"`
	TimeWindow int                         `json:"time_window,omitempty"` // 分钟
	MaxCount   int                         `json:"max_count,omitempty"`   // 最大触发次数
}

// TriggerConditionRequest 触发条件请求
type TriggerConditionRequest struct {
	Field    string      `json:"field" binding:"required"`
	Operator string      `json:"operator" binding:"required"`
	Value    interface{} `json:"value" binding:"required"`
}

// ResponseActionRequest 响应动作请求
type ResponseActionRequest struct {
	Type       models.ActionType          `json:"type" binding:"required"`
	Parameters map[string]interface{}     `json:"parameters,omitempty"`
	Timeout    int                        `json:"timeout,omitempty"`
	Enabled    bool                       `json:"enabled"`
}

// UpdatePolicyRequest 更新策略请求
type UpdatePolicyRequest struct {
	Name         string                   `json:"name"`
	Description  string                   `json:"description"`
	TriggerType  models.TriggerType       `json:"trigger_type"`
	TriggerValue string                   `json:"trigger_value"`
	Conditions   *PolicyConditionsRequest `json:"conditions,omitempty"`
	Actions      []ResponseActionRequest  `json:"actions"`
	Enabled      *bool                    `json:"enabled"`
	Priority     *int                     `json:"priority"`
}

// ExecuteResponseRequest 执行响应请求
type ExecuteResponseRequest struct {
	AlertID  string `json:"alert_id" binding:"required"`
	PolicyID string `json:"policy_id" binding:"required"`
}

// CreatePolicy 创建响应策略
func (h *ResponseHandler) CreatePolicy(c *gin.Context) {
	info := h.GetHandlerInfo(c, "response", "create_policy")
	
	defer h.RecoverPanic(c, info)
	
	var req CreatePolicyRequest
	if !h.ValidateRequest(c, info, &req) {
		return
	}

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 序列化条件和动作
		var conditionsJson string
		if req.Conditions != nil {
			conditionsBytes, err := json.Marshal(req.Conditions)
			if err != nil {
				return nil, err
			}
			conditionsJson = string(conditionsBytes)
		}

		actionsBytes, err := json.Marshal(req.Actions)
		if err != nil {
			return nil, err
		}
		actionsJson := string(actionsBytes)

		policy := &models.ResponsePolicy{
			Name:         req.Name,
			Description:  req.Description,
			TriggerType:  req.TriggerType,
			TriggerValue: req.TriggerValue,
			Conditions:   conditionsJson,
			Actions:      actionsJson,
			Enabled:      req.Enabled,
			Priority:     req.Priority,
			CreatedBy:    info.UserID,
			UpdatedBy:    info.UserID,
		}

		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if err := h.ResponseService.CreatePolicy(ctx, policy); err != nil {
			return nil, err
		}

		return map[string]interface{}{
			"id":         policy.ID,
			"name":       policy.Name,
			"created_at": policy.CreatedAt,
		}, nil
	}, "创建响应策略成功")
}

// GetPolicy 获取单个响应策略
func (h *ResponseHandler) GetPolicy(c *gin.Context) {
	info := h.GetHandlerInfo(c, "response", "get_policy")
	
	defer h.RecoverPanic(c, info)
	
	policyID := c.Param("id")
	if policyID == "" {
		response.BadRequest(c, "策略ID不能为空", nil)
		return
	}

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		policy, err := h.ResponseService.GetPolicy(ctx, policyID)
		if err != nil {
			return nil, err
		}

		// 解析条件和动作
		result := h.formatPolicyResponse(policy)
		return result, nil
	}, "获取响应策略成功")
}

// ListPolicies 获取响应策略列表
func (h *ResponseHandler) ListPolicies(c *gin.Context) {
	info := h.GetHandlerInfo(c, "response", "list_policies")
	
	defer h.RecoverPanic(c, info)
	
	page, pageSize := h.GetPaginationParams(c)

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		policies, total, err := h.ResponseService.ListPolicies(ctx, page, pageSize)
		if err != nil {
			return nil, err
		}

		// 格式化响应数据
		result := make([]interface{}, len(policies))
		for i, policy := range policies {
			result[i] = h.formatPolicyResponse(&policy)
		}

		return map[string]interface{}{
			"policies":   result,
			"total":      total,
			"page":       page,
			"page_size":  pageSize,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
		}, nil
	}, "获取响应策略列表成功")
}

// UpdatePolicy 更新响应策略
func (h *ResponseHandler) UpdatePolicy(c *gin.Context) {
	info := h.GetHandlerInfo(c, "response", "update_policy")
	
	defer h.RecoverPanic(c, info)
	
	policyID := c.Param("id")
	if policyID == "" {
		response.BadRequest(c, "策略ID不能为空", nil)
		return
	}

	var req UpdatePolicyRequest
	if !h.ValidateRequest(c, info, &req) {
		return
	}

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		// 获取现有策略
		existingPolicy, err := h.ResponseService.GetPolicy(ctx, policyID)
		if err != nil {
			return nil, err
		}

		// 更新字段
		updates := &models.ResponsePolicy{}
		if req.Name != "" {
			updates.Name = req.Name
		}
		if req.Description != "" {
			updates.Description = req.Description
		}
		if req.TriggerType != 0 {
			updates.TriggerType = req.TriggerType
		}
		if req.TriggerValue != "" {
			updates.TriggerValue = req.TriggerValue
		}
		if req.Conditions != nil {
			conditionsBytes, err := json.Marshal(req.Conditions)
			if err != nil {
				return nil, err
			}
			updates.Conditions = string(conditionsBytes)
		}
		if len(req.Actions) > 0 {
			actionsBytes, err := json.Marshal(req.Actions)
			if err != nil {
				return nil, err
			}
			updates.Actions = string(actionsBytes)
		}
		if req.Enabled != nil {
			updates.Enabled = *req.Enabled
		}
		if req.Priority != nil {
			updates.Priority = *req.Priority
		}
		updates.UpdatedBy = info.UserID

		if err := h.ResponseService.UpdatePolicy(ctx, policyID, updates); err != nil {
			return nil, err
		}

		// 返回更新后的策略
		updatedPolicy, err := h.ResponseService.GetPolicy(ctx, policyID)
		if err != nil {
			return nil, err
		}

		return h.formatPolicyResponse(updatedPolicy), nil
	}, "更新响应策略成功")
}

// DeletePolicy 删除响应策略
func (h *ResponseHandler) DeletePolicy(c *gin.Context) {
	info := h.GetHandlerInfo(c, "response", "delete_policy")
	
	defer h.RecoverPanic(c, info)
	
	policyID := c.Param("id")
	if policyID == "" {
		response.BadRequest(c, "策略ID不能为空", nil)
		return
	}

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		if err := h.ResponseService.DeletePolicy(ctx, policyID); err != nil {
			return nil, err
		}

		return map[string]interface{}{
			"deleted_id": policyID,
		}, nil
	}, "删除响应策略成功")
}

// ExecuteResponse 手动执行响应
func (h *ResponseHandler) ExecuteResponse(c *gin.Context) {
	info := h.GetHandlerInfo(c, "response", "execute_response")
	
	defer h.RecoverPanic(c, info)
	
	var req ExecuteResponseRequest
	if !h.ValidateRequest(c, info, &req) {
		return
	}

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()

		// 获取告警和策略
		alert, err := h.AlertService.GetAlert(ctx, req.AlertID)
		if err != nil {
			return nil, err
		}

		policy, err := h.ResponseService.GetPolicy(ctx, req.PolicyID)
		if err != nil {
			return nil, err
		}

		// TODO: 创建响应执行器并执行
		// 这里需要在服务中实现执行器
		return map[string]interface{}{
			"alert_id":  req.AlertID,
			"policy_id": req.PolicyID,
			"status":    "executed",
			"message":   "响应已执行",
		}, nil
	}, "执行响应成功")
}

// GetExecutions 获取响应执行记录
func (h *ResponseHandler) GetExecutions(c *gin.Context) {
	info := h.GetHandlerInfo(c, "response", "get_executions")
	
	defer h.RecoverPanic(c, info)
	
	page, pageSize := h.GetPaginationParams(c)
	
	// 可选过滤参数
	policyID := c.Query("policy_id")
	alertID := c.Query("alert_id")
	statusStr := c.Query("status")

	h.SafeExecute(c, info, func() (interface{}, error) {
		// TODO: 实现获取执行记录的逻辑
		// 目前返回模拟数据
		return map[string]interface{}{
			"executions": []map[string]interface{}{},
			"total":      0,
			"page":       page,
			"page_size":  pageSize,
		}, nil
	}, "获取响应执行记录成功")
}

// GetStatistics 获取响应统计信息
func (h *ResponseHandler) GetStatistics(c *gin.Context) {
	info := h.GetHandlerInfo(c, "response", "get_statistics")
	
	defer h.RecoverPanic(c, info)
	
	timeRange := c.DefaultQuery("time_range", "24h")

	h.SafeExecute(c, info, func() (interface{}, error) {
		// TODO: 实现统计信息获取逻辑
		// 目前返回模拟数据
		return map[string]interface{}{
			"total_policies":     0,
			"active_policies":    0,
			"total_executions":   0,
			"success_executions": 0,
			"failed_executions":  0,
			"blocked_ips":        0,
			"disabled_rules":     0,
		}, nil
	}, "获取响应统计信息成功")
}

// GetTriggerTypes 获取触发类型列表
func (h *ResponseHandler) GetTriggerTypes(c *gin.Context) {
	info := h.GetHandlerInfo(c, "response", "get_trigger_types")
	
	types := []map[string]interface{}{
		{"value": int(models.TriggerTypeIP), "label": "IP触发", "description": "基于源IP地址触发"},
		{"value": int(models.TriggerTypeSID), "label": "SID触发", "description": "基于规则SID触发"},
		{"value": int(models.TriggerTypeCategory), "label": "类别触发", "description": "基于告警类别触发"},
		{"value": int(models.TriggerTypeSeverity), "label": "严重程度触发", "description": "基于严重程度触发"},
		{"value": int(models.TriggerTypePattern), "label": "模式匹配触发", "description": "基于模式匹配触发"},
		{"value": int(models.TriggerTypeFrequency), "label": "频率触发", "description": "基于频率阈值触发"},
	}

	h.HandleSuccess(c, info, types, "获取触发类型成功", 0)
}

// GetActionTypes 获取动作类型列表
func (h *ResponseHandler) GetActionTypes(c *gin.Context) {
	info := h.GetHandlerInfo(c, "response", "get_action_types")
	
	actions := []map[string]interface{}{
		{"value": string(models.ActionTypeBlockIP), "label": "阻断IP", "description": "将IP添加到阻断列表"},
		{"value": string(models.ActionTypeAddWhitelist), "label": "添加白名单", "description": "将IP或SID添加到白名单"},
		{"value": string(models.ActionTypeDisableRule), "label": "禁用规则", "description": "禁用指定的检测规则"},
		{"value": string(models.ActionTypeEnableRule), "label": "启用规则", "description": "启用指定的检测规则"},
		{"value": string(models.ActionTypeNotify), "label": "通知", "description": "发送通知消息"},
		{"value": string(models.ActionTypeLog), "label": "记录日志", "description": "记录响应日志"},
	}

	h.HandleSuccess(c, info, actions, "获取动作类型成功", 0)
}

// formatPolicyResponse 格式化策略响应数据
func (h *ResponseHandler) formatPolicyResponse(policy *models.ResponsePolicy) map[string]interface{} {
	result := map[string]interface{}{
		"id":             policy.ID,
		"name":           policy.Name,
		"description":    policy.Description,
		"trigger_type":   policy.TriggerType,
		"trigger_value":  policy.TriggerValue,
		"enabled":        policy.Enabled,
		"priority":       policy.Priority,
		"execute_count":  policy.ExecuteCount,
		"last_executed":  policy.LastExecuted,
		"created_by":     policy.CreatedBy,
		"updated_by":     policy.UpdatedBy,
		"created_at":     policy.CreatedAt,
		"updated_at":     policy.UpdatedAt,
	}

	// 解析条件
	if policy.Conditions != "" {
		var conditions interface{}
		if err := json.Unmarshal([]byte(policy.Conditions), &conditions); err == nil {
			result["conditions"] = conditions
		}
	}

	// 解析动作
	if policy.Actions != "" {
		var actions interface{}
		if err := json.Unmarshal([]byte(policy.Actions), &actions); err == nil {
			result["actions"] = actions
		}
	}

	return result
}