package handlers

import (
	"fmt"
	"strconv"
	"time"

	"netwatch/pkg/logger"

	"github.com/gin-gonic/gin"
)

// SystemHandler 系统管理相关处理器
type SystemHandler struct {
	*BaseHandler
}

// NewSystemHandler 创建系统处理器
func NewSystemHandler(base *BaseHandler) *SystemHandler {
	return &SystemHandler{BaseHandler: base}
}

// 系统配置管理

// GetSystemConfig 获取系统配置
func (h *SystemHandler) GetSystemConfig(c *gin.Context) {
	info := h.GetHandlerInfo(c, "system", "get_system_config")
	
	defer h.RecoverPanic(c, info)

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		// 获取系统配置
		configs, err := h.SystemService.GetSystemConfig(ctx)
		if err != nil {
			return nil, fmt.Errorf("获取系统配置失败: %w", err)
		}

		return map[string]interface{}{
			"configs": configs,
		}, nil
	}, "获取系统配置成功")
}

// UpdateSystemConfig 更新系统配置
func (h *SystemHandler) UpdateSystemConfig(c *gin.Context) {
	info := h.GetHandlerInfo(c, "system", "update_system_config")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		Configs map[string]interface{} `json:"configs" binding:"required"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("operator", userID),
		logger.Any("config_keys", getMapKeys(req.Configs)))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()

		// 更新系统配置
		if err := h.SystemService.UpdateSystemConfig(ctx, req.Configs); err != nil {
			return nil, fmt.Errorf("更新系统配置失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "系统配置更新成功",
			"updated_at": time.Now(),
			"operator":   userID,
		}, nil
	}, "更新系统配置成功")
}

// 系统信息

// GetSystemInfo 获取系统信息
func (h *SystemHandler) GetSystemInfo(c *gin.Context) {
	info := h.GetHandlerInfo(c, "system", "get_system_info")
	
	defer h.RecoverPanic(c, info)

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		// 获取系统信息
		systemInfo, err := h.SystemService.GetSystemInfo(ctx)
		if err != nil {
			return nil, fmt.Errorf("获取系统信息失败: %w", err)
		}

		// 获取系统统计
		stats, err := h.SystemService.GetSystemStats(ctx)
		if err != nil {
			h.LogWarning(info, "获取系统统计失败", logger.Err(err))
			stats = map[string]interface{}{}
		}

		return map[string]interface{}{
			"system_info": systemInfo,
			"statistics":  stats,
		}, nil
	}, "获取系统信息成功")
}

// 系统日志管理

// GetSystemLogs 获取系统日志
func (h *SystemHandler) GetSystemLogs(c *gin.Context) {
	info := h.GetHandlerInfo(c, "system", "get_system_logs")
	
	defer h.RecoverPanic(c, info)

	page, pageSize := h.GetPaginationParams(c)
	level := c.Query("level")
	keyword := c.Query("keyword")

	h.LogRequest(c, info, 
		logger.Int("page", page),
		logger.Int("page_size", pageSize),
		logger.String("level", level),
		logger.String("keyword", keyword))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()

		// 获取系统日志
		logs, total, err := h.SystemService.GetSystemLogs(ctx, page, pageSize, level, keyword)
		if err != nil {
			return nil, fmt.Errorf("获取系统日志失败: %w", err)
		}

		return map[string]interface{}{
			"logs":      logs,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
			"filters": map[string]string{
				"level":   level,
				"keyword": keyword,
			},
		}, nil
	}, "获取系统日志成功")
}

// 备份恢复管理

// CreateBackup 创建备份
func (h *SystemHandler) CreateBackup(c *gin.Context) {
	info := h.GetHandlerInfo(c, "system", "create_backup")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		Type        string `json:"type" binding:"required"`        // database, full
		Description string `json:"description"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("backup_type", req.Type),
		logger.String("description", req.Description),
		logger.String("operator", userID))

	h.SafeExecuteWithTimeout(c, info, 300*time.Second, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 270*time.Second)
		defer cancel()

		// 验证备份类型
		if req.Type != "database" && req.Type != "full" {
			return nil, fmt.Errorf("不支持的备份类型: %s", req.Type)
		}

		// 创建备份
		backup, err := h.SystemService.CreateBackup(ctx, req.Type)
		if err != nil {
			return nil, fmt.Errorf("创建备份失败: %w", err)
		}

		return map[string]interface{}{
			"message":     "备份创建成功",
			"backup_info": backup,
			"created_at":  time.Now(),
			"operator":    userID,
		}, nil
	}, "创建系统备份成功")
}

// RestoreBackup 恢复备份
func (h *SystemHandler) RestoreBackup(c *gin.Context) {
	info := h.GetHandlerInfo(c, "system", "restore_backup")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		BackupFile string `json:"backup_file" binding:"required"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("backup_file", req.BackupFile),
		logger.String("operator", userID))

	h.SafeExecuteWithTimeout(c, info, 300*time.Second, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 270*time.Second)
		defer cancel()

		// 恢复备份
		if err := h.SystemService.RestoreBackup(ctx, req.BackupFile); err != nil {
			return nil, fmt.Errorf("恢复备份失败: %w", err)
		}

		return map[string]interface{}{
			"message":      "备份恢复成功",
			"backup_file":  req.BackupFile,
			"restored_at":  time.Now(),
			"operator":     userID,
		}, nil
	}, "恢复系统备份成功")
}

// ListBackups 获取备份列表
func (h *SystemHandler) ListBackups(c *gin.Context) {
	info := h.GetHandlerInfo(c, "system", "list_backups")
	
	defer h.RecoverPanic(c, info)

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		// 获取备份列表
		backups, err := h.SystemService.ListBackups(ctx)
		if err != nil {
			return nil, fmt.Errorf("获取备份列表失败: %w", err)
		}

		return map[string]interface{}{
			"backups": backups,
			"total":   len(backups),
		}, nil
	}, "获取备份列表成功")
}

// CleanupData 清理旧数据
func (h *SystemHandler) CleanupData(c *gin.Context) {
	info := h.GetHandlerInfo(c, "system", "cleanup_data")
	
	defer h.RecoverPanic(c, info)

	retentionDaysStr := c.Query("retention_days")
	if retentionDaysStr == "" {
		retentionDaysStr = "30" // 默认保留30天
	}

	retentionDays, err := strconv.Atoi(retentionDaysStr)
	if err != nil || retentionDays <= 0 {
		h.HandleError(c, info, fmt.Errorf("invalid retention_days: %s", retentionDaysStr), "保留天数参数无效", 400)
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.Int("retention_days", retentionDays),
		logger.String("operator", userID))

	h.SafeExecuteWithTimeout(c, info, 120*time.Second, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 90*time.Second)
		defer cancel()

		// 执行数据清理
		if err := h.SystemService.CleanupOldData(ctx, retentionDays); err != nil {
			return nil, fmt.Errorf("数据清理失败: %w", err)
		}

		return map[string]interface{}{
			"message":        "数据清理完成",
			"retention_days": retentionDays,
			"cleaned_at":     time.Now(),
			"operator":       userID,
		}, nil
	}, "数据清理完成")
}

// 辅助函数

// getMapKeys 获取map的所有键
func getMapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}