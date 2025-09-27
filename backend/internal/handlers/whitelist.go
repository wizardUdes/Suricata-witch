package handlers

import (
	"fmt"
	"strconv"
	"time"

	"netwatch/internal/models"
	"netwatch/pkg/logger"

	"github.com/gin-gonic/gin"
)

// WhitelistHandler 白名单管理相关处理器
type WhitelistHandler struct {
	*BaseHandler
}

// NewWhitelistHandler 创建白名单处理器
func NewWhitelistHandler(base *BaseHandler) *WhitelistHandler {
	return &WhitelistHandler{BaseHandler: base}
}

// 白名单管理API

// ListWhitelist 获取白名单列表
func (h *WhitelistHandler) ListWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "list_whitelist")
	
	defer h.RecoverPanic(c, info)

	page, pageSize := h.GetPaginationParams(c)
	whitelistType := c.Query("type") // ip, sid, domain
	status := c.Query("status")

	h.LogRequest(c, info, 
		logger.String("type", whitelistType),
		logger.String("status", status),
		logger.Int("page", page),
		logger.Int("page_size", pageSize))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		// 构建查询条件
		filters := map[string]interface{}{
			"type":   whitelistType,
			"status": status,
		}

		// 获取白名单列表
		whitelists, total, err := h.WhitelistService.List(ctx, page, pageSize, filters)
		if err != nil {
			return nil, fmt.Errorf("获取白名单列表失败: %w", err)
		}

		return map[string]interface{}{
			"whitelists": whitelists,
			"total":      total,
			"page":       page,
			"page_size":  pageSize,
		}, nil
	}, "获取白名单列表成功")
}

// CreateWhitelist 创建白名单
func (h *WhitelistHandler) CreateWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "create_whitelist")
	
	defer h.RecoverPanic(c, info)

	var whitelist models.Whitelist
	if !h.ValidateRequest(c, info, &whitelist) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.Int("type", int(whitelist.Type)),
		logger.String("value", whitelist.Value),
		logger.String("creator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		// 验证参数
		if whitelist.Value == "" {
			return nil, fmt.Errorf("白名单值不能为空")
		}

		// 设置创建者
		whitelist.CreatedBy = userID
		whitelist.Status = models.WhitelistStatusActive

		// 创建白名单
		if err := h.WhitelistService.Create(ctx, &whitelist); err != nil {
			return nil, fmt.Errorf("创建白名单失败: %w", err)
		}

		return whitelist, nil
	}, fmt.Sprintf("创建白名单 %s 成功", whitelist.Value))
}

// GetWhitelist 获取白名单详情
func (h *WhitelistHandler) GetWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "get_whitelist")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	h.LogRequest(c, info, logger.String("whitelist_id", id))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("白名单ID不能为空")
		}

		// 获取白名单详情
		whitelist, err := h.WhitelistService.GetByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("获取白名单详情失败: %w", err)
		}

		return whitelist, nil
	}, fmt.Sprintf("获取白名单 %s 详情成功", id))
}

// UpdateWhitelist 更新白名单
func (h *WhitelistHandler) UpdateWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "update_whitelist")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	var whitelist models.Whitelist
	if !h.ValidateRequest(c, info, &whitelist) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("whitelist_id", id),
		logger.String("value", whitelist.Value),
		logger.String("updater", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("白名单ID不能为空")
		}

		// 设置更新者
		whitelist.UpdatedBy = userID

		// 更新白名单
		if err := h.WhitelistService.Update(ctx, id, &whitelist); err != nil {
			return nil, fmt.Errorf("更新白名单失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "白名单更新成功",
			"updated_at": time.Now(),
		}, nil
	}, fmt.Sprintf("更新白名单 %s 成功", id))
}

// DeleteWhitelist 删除白名单
func (h *WhitelistHandler) DeleteWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "delete_whitelist")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("whitelist_id", id),
		logger.String("deleter", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("白名单ID不能为空")
		}

		// 删除白名单
		if err := h.WhitelistService.Delete(ctx, id); err != nil {
			return nil, fmt.Errorf("删除白名单失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "白名单删除成功",
			"deleted_at": time.Now(),
		}, nil
	}, fmt.Sprintf("删除白名单 %s 成功", id))
}

// IP白名单管理

// ListIpWhitelist 获取IP白名单列表
func (h *WhitelistHandler) ListIpWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "list_ip_whitelist")
	
	defer h.RecoverPanic(c, info)

	page, pageSize := h.GetPaginationParams(c)
	status := c.Query("status")
	keyword := c.Query("keyword")

	h.LogRequest(c, info, 
		logger.String("status", status),
		logger.String("keyword", keyword),
		logger.Int("page", page),
		logger.Int("page_size", pageSize))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		// 构建查询条件
		filters := map[string]interface{}{
			"type":    models.WhitelistTypeIP,
			"status":  status,
			"keyword": keyword,
		}

		// 获取IP白名单列表
		whitelists, total, err := h.WhitelistService.List(ctx, page, pageSize, filters)
		if err != nil {
			return nil, fmt.Errorf("获取IP白名单列表失败: %w", err)
		}

		return map[string]interface{}{
			"ip_whitelists": whitelists,
			"total":         total,
			"page":          page,
			"page_size":     pageSize,
		}, nil
	}, "获取IP白名单列表成功")
}

// CreateIpWhitelist 创建IP白名单
func (h *WhitelistHandler) CreateIpWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "create_ip_whitelist")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		IP          string `json:"ip" binding:"required"`
		Description string `json:"description"`
		ExpiredAt   *time.Time `json:"expired_at"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("ip", req.IP),
		logger.String("description", req.Description),
		logger.String("creator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		// 创建IP白名单
		whitelist := &models.Whitelist{
			Type:        models.WhitelistTypeIP,
			Value:       req.IP,
			Description: req.Description,
			Status:      models.WhitelistStatusActive,
			CreatedBy:   userID,
			ExpiresAt:   req.ExpiredAt,
		}

		if err := h.WhitelistService.Create(ctx, whitelist); err != nil {
			return nil, fmt.Errorf("创建IP白名单失败: %w", err)
		}

		return whitelist, nil
	}, fmt.Sprintf("创建IP白名单 %s 成功", req.IP))
}

// GetIpWhitelist 获取IP白名单详情
func (h *WhitelistHandler) GetIpWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "get_ip_whitelist")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("ip_id")
	h.LogRequest(c, info, logger.String("ip_whitelist_id", id))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("IP白名单ID不能为空")
		}

		// 获取IP白名单详情
		whitelist, err := h.WhitelistService.GetByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("获取IP白名单详情失败: %w", err)
		}

		if whitelist.Type != models.WhitelistTypeIP {
			return nil, fmt.Errorf("该白名单不是IP类型")
		}

		return whitelist, nil
	}, fmt.Sprintf("获取IP白名单 %s 详情成功", id))
}

// UpdateIpWhitelist 更新IP白名单
func (h *WhitelistHandler) UpdateIpWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "update_ip_whitelist")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("ip_id")
	var req struct {
		IP          string     `json:"ip" binding:"required"`
		Description string     `json:"description"`
		ExpiredAt   *time.Time `json:"expired_at"`
		Status      int        `json:"status"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("ip_whitelist_id", id),
		logger.String("ip", req.IP),
		logger.String("updater", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("IP白名单ID不能为空")
		}

		// 更新IP白名单
		whitelist := &models.Whitelist{
			Type:        models.WhitelistTypeIP,
			Value:       req.IP,
			Description: req.Description,
			UpdatedBy:   userID,
			ExpiresAt:   req.ExpiredAt,
		}

		if req.Status != 0 {
			whitelist.Status = models.WhitelistStatus(req.Status)
		}

		if err := h.WhitelistService.Update(ctx, id, whitelist); err != nil {
			return nil, fmt.Errorf("更新IP白名单失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "IP白名单更新成功",
			"updated_at": time.Now(),
		}, nil
	}, fmt.Sprintf("更新IP白名单 %s 成功", id))
}

// DeleteIpWhitelist 删除IP白名单
func (h *WhitelistHandler) DeleteIpWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "delete_ip_whitelist")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("ip_id")
	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("ip_whitelist_id", id),
		logger.String("deleter", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("IP白名单ID不能为空")
		}

		// 验证是否为IP白名单
		whitelist, err := h.WhitelistService.GetByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("获取IP白名单失败: %w", err)
		}

		if whitelist.Type != models.WhitelistTypeIP {
			return nil, fmt.Errorf("该白名单不是IP类型")
		}

		// 删除IP白名单
		if err := h.WhitelistService.Delete(ctx, id); err != nil {
			return nil, fmt.Errorf("删除IP白名单失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "IP白名单删除成功",
			"deleted_at": time.Now(),
		}, nil
	}, fmt.Sprintf("删除IP白名单 %s 成功", id))
}

// SID白名单管理

// ListSidWhitelist 获取SID白名单列表
func (h *WhitelistHandler) ListSidWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "list_sid_whitelist")
	
	defer h.RecoverPanic(c, info)

	page, pageSize := h.GetPaginationParams(c)
	status := c.Query("status")
	keyword := c.Query("keyword")

	h.LogRequest(c, info, 
		logger.String("status", status),
		logger.String("keyword", keyword),
		logger.Int("page", page),
		logger.Int("page_size", pageSize))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		// 构建查询条件
		filters := map[string]interface{}{
			"type":    models.WhitelistTypeSID,
			"status":  status,
			"keyword": keyword,
		}

		// 获取SID白名单列表
		whitelists, total, err := h.WhitelistService.List(ctx, page, pageSize, filters)
		if err != nil {
			return nil, fmt.Errorf("获取SID白名单列表失败: %w", err)
		}

		return map[string]interface{}{
			"sid_whitelists": whitelists,
			"total":          total,
			"page":           page,
			"page_size":      pageSize,
		}, nil
	}, "获取SID白名单列表成功")
}

// CreateSidWhitelist 创建SID白名单
func (h *WhitelistHandler) CreateSidWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "create_sid_whitelist")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		SID         string     `json:"sid" binding:"required"`
		Description string     `json:"description"`
		ExpiredAt   *time.Time `json:"expired_at"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("sid", req.SID),
		logger.String("description", req.Description),
		logger.String("creator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		// 验证SID格式
		if _, err := strconv.Atoi(req.SID); err != nil {
			return nil, fmt.Errorf("无效的SID格式: %s", req.SID)
		}

		// 创建SID白名单
		whitelist := &models.Whitelist{
			Type:        models.WhitelistTypeSID,
			Value:       req.SID,
			Description: req.Description,
			Status:      models.WhitelistStatusActive,
			CreatedBy:   userID,
			ExpiresAt:   req.ExpiredAt,
		}

		if err := h.WhitelistService.Create(ctx, whitelist); err != nil {
			return nil, fmt.Errorf("创建SID白名单失败: %w", err)
		}

		return whitelist, nil
	}, fmt.Sprintf("创建SID白名单 %s 成功", req.SID))
}

// GetSidWhitelist 获取SID白名单详情
func (h *WhitelistHandler) GetSidWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "get_sid_whitelist")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	h.LogRequest(c, info, logger.String("sid_whitelist_id", id))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("SID白名单ID不能为空")
		}

		// 获取SID白名单详情
		whitelist, err := h.WhitelistService.GetByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("获取SID白名单详情失败: %w", err)
		}

		if whitelist.Type != models.WhitelistTypeSID {
			return nil, fmt.Errorf("该白名单不是SID类型")
		}

		return whitelist, nil
	}, fmt.Sprintf("获取SID白名单 %s 详情成功", id))
}

// UpdateSidWhitelist 更新SID白名单
func (h *WhitelistHandler) UpdateSidWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "update_sid_whitelist")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	var req struct {
		SID         string     `json:"sid" binding:"required"`
		Description string     `json:"description"`
		ExpiredAt   *time.Time `json:"expired_at"`
		Status      int        `json:"status"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("sid_whitelist_id", id),
		logger.String("sid", req.SID),
		logger.String("updater", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("SID白名单ID不能为空")
		}

		// 验证SID格式
		if _, err := strconv.Atoi(req.SID); err != nil {
			return nil, fmt.Errorf("无效的SID格式: %s", req.SID)
		}

		// 更新SID白名单
		whitelist := &models.Whitelist{
			Type:        models.WhitelistTypeSID,
			Value:       req.SID,
			Description: req.Description,
			UpdatedBy:   userID,
			ExpiresAt:   req.ExpiredAt,
		}

		if req.Status != 0 {
			whitelist.Status = models.WhitelistStatus(req.Status)
		}

		if err := h.WhitelistService.Update(ctx, id, whitelist); err != nil {
			return nil, fmt.Errorf("更新SID白名单失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "SID白名单更新成功",
			"updated_at": time.Now(),
		}, nil
	}, fmt.Sprintf("更新SID白名单 %s 成功", id))
}

// DeleteSidWhitelist 删除SID白名单
func (h *WhitelistHandler) DeleteSidWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "delete_sid_whitelist")
	
	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("sid_whitelist_id", id),
		logger.String("deleter", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("SID白名单ID不能为空")
		}

		// 验证是否为SID白名单
		whitelist, err := h.WhitelistService.GetByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("获取SID白名单失败: %w", err)
		}

		if whitelist.Type != models.WhitelistTypeSID {
			return nil, fmt.Errorf("该白名单不是SID类型")
		}

		// 删除SID白名单
		if err := h.WhitelistService.Delete(ctx, id); err != nil {
			return nil, fmt.Errorf("删除SID白名单失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "SID白名单删除成功",
			"deleted_at": time.Now(),
		}, nil
	}, fmt.Sprintf("删除SID白名单 %s 成功", id))
}

// IP-SID关联管理

// AddIpSidWhitelist 添加IP-SID关联
func (h *WhitelistHandler) AddIpSidWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "add_ip_sid_whitelist")
	
	defer h.RecoverPanic(c, info)

	ip := c.Param("ip_id")
	sid := c.Param("sid_id")

	var req struct {
		Description string `json:"description"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("ip", ip),
		logger.String("sid", sid),
		logger.String("description", req.Description),
		logger.String("creator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if ip == "" || sid == "" {
			return nil, fmt.Errorf("IP和SID参数不能为空")
		}

		// 验证SID格式
		_, err := strconv.Atoi(sid)
		if err != nil {
			return nil, fmt.Errorf("无效的SID格式: %s", sid)
		}

		// 添加IP-SID关联
		association := &models.Whitelist{
			Type:        models.WhitelistTypeIPSID,
			Value:       ip,
			SecondValue: sid,
			Description: req.Description,
			Status:      models.WhitelistStatusActive,
			CreatedBy:   userID,
		}

		if err := h.WhitelistService.Create(ctx, association); err != nil {
			return nil, fmt.Errorf("添加IP-SID关联失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "IP-SID关联添加成功",
			"ip":         ip,
			"sid":        sid,
			"created_at": time.Now(),
		}, nil
	}, fmt.Sprintf("添加IP %s 与 SID %s 关联成功", ip, sid))
}

// DeleteIpSidWhitelist 删除IP-SID关联
func (h *WhitelistHandler) DeleteIpSidWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "delete_ip_sid_whitelist")
	
	defer h.RecoverPanic(c, info)

	ip := c.Param("ip_id")
	sid := c.Param("sid_id")
	userID := c.GetString("user_id")
	
	h.LogRequest(c, info, 
		logger.String("ip", ip),
		logger.String("sid", sid),
		logger.String("deleter", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if ip == "" || sid == "" {
			return nil, fmt.Errorf("IP和SID参数不能为空")
		}

		// 查找IP-SID关联白名单 - 使用更精确的查询
		filters := map[string]interface{}{
			"type": models.WhitelistTypeIPSID,
		}
		whitelists, _, err := h.WhitelistService.List(ctx, 1, 1000, filters)
		if err != nil {
			return nil, fmt.Errorf("查询IP-SID关联失败: %w", err)
		}

		var targetWhitelist *models.Whitelist
		for _, whitelist := range whitelists {
			if whitelist.Value == ip && whitelist.SecondValue == sid {
				targetWhitelist = &whitelist
				break
			}
		}

		if targetWhitelist == nil {
			return nil, fmt.Errorf("未找到IP %s 与 SID %s 的关联", ip, sid)
		}

		// 删除IP-SID关联
		if err := h.WhitelistService.Delete(ctx, targetWhitelist.ID); err != nil {
			return nil, fmt.Errorf("删除IP-SID关联失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "IP-SID关联删除成功",
			"ip":         ip,
			"sid":        sid,
			"deleted_at": time.Now(),
		}, nil
	}, fmt.Sprintf("删除IP %s 与 SID %s 关联成功", ip, sid))
}

// GetIpSidList 获取IP关联的SID列表
func (h *WhitelistHandler) GetIpSidList(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "get_ip_sid_list")
	
	defer h.RecoverPanic(c, info)

	ip := c.Param("ip_id")
	page, pageSize := h.GetPaginationParams(c)

	h.LogRequest(c, info, 
		logger.String("ip", ip),
		logger.Int("page", page),
		logger.Int("page_size", pageSize))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if ip == "" {
			return nil, fmt.Errorf("IP参数不能为空")
		}

		// 查找IP关联的SID白名单
		filters := map[string]interface{}{
			"type": models.WhitelistTypeIPSID,
			"value": ip,
		}
		whitelists, total, err := h.WhitelistService.List(ctx, page, pageSize, filters)
		if err != nil {
			return nil, fmt.Errorf("获取IP关联的SID列表失败: %w", err)
		}

		// 提取SID信息
		sidList := make([]map[string]interface{}, 0, len(whitelists))
		for _, whitelist := range whitelists {
			sidInfo := map[string]interface{}{
				"id":          whitelist.ID,
				"sid":         whitelist.SecondValue,
				"description": whitelist.Description,
				"status":      whitelist.Status,
				"expires_at":  whitelist.ExpiresAt,
				"created_at":  whitelist.CreatedAt,
				"hit_count":   whitelist.HitCount,
				"last_hit_at": whitelist.LastHitAt,
			}
			sidList = append(sidList, sidInfo)
		}

		return map[string]interface{}{
			"ip":           ip,
			"sid_list":     sidList,
			"total":        total,
			"page":         page,
			"page_size":    pageSize,
		}, nil
	}, fmt.Sprintf("获取IP %s 关联的SID列表成功", ip))
}

// 白名单统计和管理功能

// GetWhitelistStatistics 获取白名单统计信息
func (h *WhitelistHandler) GetWhitelistStatistics(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "get_whitelist_statistics")
	
	defer h.RecoverPanic(c, info)

	h.LogRequest(c, info)

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		// 获取白名单统计信息
		stats, err := h.WhitelistService.GetStatistics(ctx)
		if err != nil {
			return nil, fmt.Errorf("获取白名单统计信息失败: %w", err)
		}

		return stats, nil
	}, "获取白名单统计信息成功")
}

// SyncWhitelistToRedis 同步白名单到Redis
func (h *WhitelistHandler) SyncWhitelistToRedis(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "sync_whitelist_to_redis")
	
	defer h.RecoverPanic(c, info)

	userID := c.GetString("user_id")
	h.LogRequest(c, info, logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()

		// 同步所有白名单到Redis
		if err := h.WhitelistService.SyncAllToRedis(ctx); err != nil {
			return nil, fmt.Errorf("同步白名单到Redis失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "白名单同步到Redis成功",
			"synced_at":  time.Now(),
			"operator":   userID,
		}, nil
	}, "同步白名单到Redis成功")
}

// CleanExpiredWhitelist 清理过期白名单
func (h *WhitelistHandler) CleanExpiredWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "clean_expired_whitelist")
	
	defer h.RecoverPanic(c, info)

	userID := c.GetString("user_id")
	h.LogRequest(c, info, logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()

		// 清理过期白名单
		if err := h.WhitelistService.CleanExpiredRules(ctx); err != nil {
			return nil, fmt.Errorf("清理过期白名单失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "过期白名单清理成功",
			"cleaned_at": time.Now(),
			"operator":   userID,
		}, nil
	}, "清理过期白名单成功")
}

// CheckAlertWhitelist 检查告警是否在白名单中
func (h *WhitelistHandler) CheckAlertWhitelist(c *gin.Context) {
	info := h.GetHandlerInfo(c, "whitelist", "check_alert_whitelist")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		SrcIP   string `json:"src_ip" binding:"required"`
		DestIP  string `json:"dest_ip"`
		SID     int    `json:"sid"`
		FlowID  int64  `json:"flow_id"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	h.LogRequest(c, info, 
		logger.String("src_ip", req.SrcIP),
		logger.String("dest_ip", req.DestIP),
		logger.Int("sid", req.SID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		// 构造告警对象
		alert := &models.Alert{
			SrcIP:   req.SrcIP,
			DestIP:  req.DestIP,
			Sid:     req.SID,
			FlowID:  req.FlowID,
		}

		// 检查白名单
		inWhitelist, whitelist, err := h.WhitelistService.CheckAlert(ctx, alert)
		if err != nil {
			return nil, fmt.Errorf("检查告警白名单失败: %w", err)
		}

		result := map[string]interface{}{
			"in_whitelist": inWhitelist,
			"checked_at":   time.Now(),
		}

		if inWhitelist && whitelist != nil {
			result["whitelist"] = map[string]interface{}{
				"id":          whitelist.ID,
				"type":        whitelist.Type.String(),
				"value":       whitelist.Value,
				"description": whitelist.Description,
				"hit_count":   whitelist.HitCount,
			}
		}

		return result, nil
	}, "检查告警白名单成功")
}