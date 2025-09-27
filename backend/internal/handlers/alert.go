package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"netwatch/internal/models"
	"netwatch/internal/services"
	"netwatch/pkg/logger"

	"github.com/gin-gonic/gin"
)

// AlertHandler 告警管理相关处理器
type AlertHandler struct {
	*BaseHandler
}

// NewAlertHandler 创建告警处理器
func NewAlertHandler(base *BaseHandler) *AlertHandler {
	return &AlertHandler{BaseHandler: base}
}

// ListAlerts 获取告警列表
func (h *AlertHandler) ListAlerts(c *gin.Context) {
	info := h.GetHandlerInfo(c, "alert", "list_alerts")

	defer h.RecoverPanic(c, info)

	// 解析查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10")) // 兼容limit参数

	// 优先使用size，如果没有则使用limit
	if size == 10 && limit != 10 {
		size = limit
	}

	// 限制最大返回数量
	if size > 100 {
		h.LogWarning(info, "请求的size过大", logger.Int("size", size))
		size = 100
	}

	sourceIP := c.Query("sourceIp")
	destIP := c.Query("destIp")
	category := c.Query("category")
	severity, _ := strconv.Atoi(c.Query("severity"))
	status, _ := strconv.Atoi(c.Query("status"))

	// 解析时间范围
	var startTime, endTime *time.Time
	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			startTime = &t
		}
	}
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			endTime = &t
		}
	}

	// 记录请求详情
	h.LogRequest(c, info,
		logger.Int("page", page),
		logger.Int("size", size),
		logger.String("source_ip", sourceIP),
		logger.String("dest_ip", destIP),
		logger.String("category", category),
		logger.Int("severity", severity))

	// 构建过滤器
	filter := services.AlertFilter{
		Page:      page,
		PageSize:  size,
		SrcIP:     sourceIP,
		DestIP:    destIP,
		Category:  category,
		Severity:  severity,
		Status:    models.AlertStatus(status),
		StartTime: startTime,
		EndTime:   endTime,
	}

	// 使用安全执行包装器
	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()

		// 调用真实的服务层方法
		result, err := h.AlertService.GetAlerts(ctx, filter)
		if err != nil {
			return nil, fmt.Errorf("获取告警列表失败: %w", err)
		}

		// 转换为前端期望的格式
		apiResult := map[string]interface{}{
			"records": h.convertAlertsToAPIFormat(result.Alerts),
			"total":   result.Total,
			"pages":   (result.Total + int64(size) - 1) / int64(size),
			"current": page,
			"size":    size,
		}

		return apiResult, nil
	}, fmt.Sprintf("获取告警列表成功，返回 %d 条记录", size))
}

// convertAlertsToAPIFormat 转换告警数据为API格式
func (h *AlertHandler) convertAlertsToAPIFormat(alerts []models.Alert) []map[string]interface{} {
	result := make([]map[string]interface{}, len(alerts))
	for i, alert := range alerts {
		result[i] = map[string]interface{}{
			"id":             alert.ID,
			"timestamp":      alert.Timestamp.Format("2006-01-02 15:04:05"),
			"source_ip":      alert.SrcIP,
			"destination_ip": alert.DestIP,
			"alert_type":     alert.Category,
			"severity":       h.convertSeverityToText(alert.Severity),
			"message":        alert.Signature,
			"status":         alert.Status,
			"src_port":       alert.SrcPort,
			"dest_port":      alert.DestPort,
			"protocol":       alert.Protocol,
			"sid":            alert.Sid,
			"gid":            alert.GID,
			"action":         alert.Action,
		}
	}
	return result
}

// convertSeverityToText 转换严重程度数字到文本
func (h *AlertHandler) convertSeverityToText(severity int) string {
	switch severity {
	case 1:
		return "高"
	case 2:
		return "中"
	case 3:
		return "低"
	default:
		return "中"
	}
}

// GetAlert 获取告警详情
func (h *AlertHandler) GetAlert(c *gin.Context) {
	info := h.GetHandlerInfo(c, "alert", "get_alert")

	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	h.LogRequest(c, info, logger.String("alert_id", id))

	// 使用带超时的安全执行
	h.SafeExecuteWithTimeout(c, info, 10*time.Second, func() (interface{}, error) {
		if id == "" {
			return nil, fmt.Errorf("告警ID不能为空")
		}

		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		alert, err := h.AlertService.GetAlert(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("获取告警失败: %w", err)
		}

		// 将 http_info 从字符串解析为 JSON 对象（如果可解析）
		var httpInfo interface{}
		if alert.HTTPInfo != "" {
			var httpMap map[string]interface{}
			if err := json.Unmarshal([]byte(alert.HTTPInfo), &httpMap); err == nil {
				httpInfo = httpMap
			} else {
				httpInfo = alert.HTTPInfo
			}
		}

		api := map[string]interface{}{
			"id":             alert.ID,
			"timestamp":      alert.Timestamp.Format("2006-01-02 15:04:05"),
			"source_ip":      alert.SrcIP,
			"destination_ip": alert.DestIP,
			"alert_type":     alert.Category,
			"severity":       h.convertSeverityToText(alert.Severity),
			"message":        alert.Signature,
			"src_port":       alert.SrcPort,
			"app_protocol":   alert.AppProtocol,
			"sid":            alert.Sid,
			"action":         alert.Action,
			"details": map[string]interface{}{
				"protocol": alert.Protocol,
				"port":     fmt.Sprintf("%d", alert.DestPort),
				"payload":  alert.Payload,
			},
			"http_info":      httpInfo,
		}

		return api, nil
	}, fmt.Sprintf("获取告警 %s 详情", id))
}

// ProcessAlert 处理告警
func (h *AlertHandler) ProcessAlert(c *gin.Context) {
	info := h.GetHandlerInfo(c, "alert", "process_alert")

	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	var req struct {
		Status    string `json:"status" binding:"required"`
		Comment   string `json:"comment"`
		HandledBy string `json:"handled_by"`
	}

	// 验证请求参数
	if !h.ValidateRequest(c, info, &req) {
		return
	}

	h.LogRequest(c, info,
		logger.String("alert_id", id),
		logger.String("new_status", req.Status),
		logger.String("handler", req.HandledBy))

	// 安全执行处理逻辑
	h.SafeExecute(c, info, func() (interface{}, error) {
		// 验证状态值
		validStatuses := []string{"processed", "resolved", "ignored"}
		isValid := false
		for _, status := range validStatuses {
			if req.Status == status {
				isValid = true
				break
			}
		}

		if !isValid {
			return nil, fmt.Errorf("无效的状态值: %s", req.Status)
		}

		// 模拟处理逻辑
		result := map[string]interface{}{
			"alert_id":     id,
			"old_status":   "pending",
			"new_status":   req.Status,
			"processed_at": time.Now(),
			"processed_by": req.HandledBy,
		}

		return result, nil
	}, fmt.Sprintf("处理告警 %s 成功", id))
}

// SearchAlerts 搜索告警
func (h *AlertHandler) SearchAlerts(c *gin.Context) {
	info := h.GetHandlerInfo(c, "alert", "search_alerts")

	defer h.RecoverPanic(c, info)

	var req struct {
		Keyword   string `json:"keyword"`
		Severity  string `json:"severity"`
		Category  string `json:"category"`
		SrcIP     string `json:"src_ip"`
		DestIP    string `json:"dest_ip"`
		StartTime string `json:"start_time"`
		EndTime   string `json:"end_time"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	h.LogRequest(c, info,
		logger.String("keyword", req.Keyword),
		logger.String("severity", req.Severity),
		logger.String("category", req.Category),
		logger.String("src_ip", req.SrcIP),
		logger.String("dest_ip", req.DestIP),
		logger.String("time_range", fmt.Sprintf("%s~%s", req.StartTime, req.EndTime)))

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 模拟搜索逻辑
		results := []map[string]interface{}{
			{
				"id":             "search_1",
				"relevance":      0.95,
				"matched_fields": []string{"message", "src_ip"},
			},
		}

		return map[string]interface{}{
			"total":   1,
			"results": results,
			"query":   req,
		}, nil
	}, "搜索告警成功")
}

// 其他未实现的方法保持原样
func (h *AlertHandler) UpdateAlert(c *gin.Context) {
	info := h.GetHandlerInfo(c, "alert", "update_alert")

	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	var req struct {
		Status     string                 `json:"status"`
		Severity   string                 `json:"severity"`
		Comment    string                 `json:"comment"`
		AssignedTo string                 `json:"assigned_to"`
		Tags       []string               `json:"tags"`
		Metadata   map[string]interface{} `json:"metadata"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	h.LogRequest(c, info,
		logger.String("alert_id", id),
		logger.String("new_status", req.Status),
		logger.String("assigned_to", req.AssignedTo))

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 验证参数
		if id == "" {
			return nil, fmt.Errorf("告警ID不能为空")
		}

		// 检查是否启用模拟模式
		if h.MockManager.IsMockEnabled("alert") {
			h.MockManager.LogMockUsage("alert", "update_alert", 1)
			h.MockManager.AddRandomDelay()
		} else {
			// 使用真实数据
			ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
			defer cancel()

			// 这里调用真实的服务层方法
			_ = ctx // 暂时避免unused variable错误，实际实现时删除这行
		}

		// 更新告警 - 使用存在的方法或模拟数据
		updateData := map[string]interface{}{
			"status":      req.Status,
			"severity":    req.Severity,
			"comment":     req.Comment,
			"assigned_to": req.AssignedTo,
			"tags":        req.Tags,
			"metadata":    req.Metadata,
			"updated_at":  time.Now(),
		}

		// 避免unused variable错误
		_ = updateData

		return map[string]interface{}{
			"alert_id":   id,
			"updated_at": time.Now(),
			"message":    "告警更新成功",
			"mock_mode":  h.MockManager.IsMockEnabled("alert"),
		}, nil
	}, fmt.Sprintf("更新告警 %s 成功", id))
}

func (h *AlertHandler) GetAlertStatistics(c *gin.Context) {
	info := h.GetHandlerInfo(c, "alert", "get_statistics")

	defer h.RecoverPanic(c, info)

	timeRange := c.DefaultQuery("time_range", "7d")
	groupBy := c.DefaultQuery("group_by", "severity")

	h.LogRequest(c, info,
		logger.String("time_range", timeRange),
		logger.String("group_by", groupBy))

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 使用真实数据
		ctx, cancel := h.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()

		// 调用真实的服务层方法
		stats, err := h.AlertService.GetStatistics(ctx, timeRange, groupBy)
		if err != nil {
			return nil, fmt.Errorf("获取统计数据失败: %w", err)
		}

		// 补充统计信息
		result := map[string]interface{}{
			"time_range":   timeRange,
			"group_by":     groupBy,
			"generated_at": time.Now(),
			"statistics":   stats,
		}

		return result, nil
	}, fmt.Sprintf("获取%s统计数据成功", timeRange))
}

func (h *AlertHandler) ExportAlerts(c *gin.Context) {
	info := h.GetHandlerInfo(c, "alert", "export_alerts")

	defer h.RecoverPanic(c, info)

	format := c.DefaultQuery("format", "csv") // csv, json, xlsx
	timeRange := c.DefaultQuery("time_range", "7d")
	severity := c.Query("severity")
	status := c.Query("status")

	h.LogRequest(c, info,
		logger.String("format", format),
		logger.String("time_range", timeRange),
		logger.String("severity", severity),
		logger.String("status", status))

	h.SafeExecuteWithTimeout(c, info, 60*time.Second, func() (interface{}, error) {
		var alerts []map[string]interface{}

		// 检查是否启用模拟模式
		if h.MockManager.IsMockEnabled("alert") {
			h.MockManager.LogMockUsage("alert", "export_alerts", h.MockManager.GetDataSize())
			h.MockManager.AddRandomDelay()
			alerts = h.MockManager.GenerateMockAlerts(h.MockManager.GetDataSize())
		} else {
			// 使用真实数据
			ctx, cancel := h.WithTimeout(c.Request.Context(), 45*time.Second)
			defer cancel()

			// 这里调用真实的服务层方法
			_ = ctx // 暂时避免unused variable错误，实际实现时删除这行
			alerts = []map[string]interface{}{
				{
					"id":        "real_1",
					"message":   "真实数据模式 - 需要实现service层方法",
					"mock_mode": false,
				},
			}
		}

		// 生成导出文件
		var content []byte
		var filename string
		var contentType string
		var err error

		switch format {
		case "json":
			content, err = json.Marshal(alerts)
			filename = fmt.Sprintf("alerts_export_%s.json", time.Now().Format("20060102_150405"))
			contentType = "application/json"
		default: // csv
			// 简单的CSV生成
			csvContent := "ID,Timestamp,SourceIP,DestinationIP,AlertType,Severity,Message\n"
			for _, alert := range alerts {
				csvContent += fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s\n",
					alert["id"], alert["timestamp"], alert["source_ip"],
					alert["destination_ip"], alert["alert_type"],
					alert["severity"], alert["message"])
			}
			content = []byte(csvContent)
			filename = fmt.Sprintf("alerts_export_%s.csv", time.Now().Format("20060102_150405"))
			contentType = "text/csv"
		}

		if err != nil {
			return nil, fmt.Errorf("生成导出文件失败: %w", err)
		}

		// 设置响应头
		c.Header("Content-Type", contentType)
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
		c.Header("Content-Length", strconv.Itoa(len(content)))
		c.Header("X-Mock-Mode", fmt.Sprintf("%t", h.MockManager.IsMockEnabled("alert")))

		// 写入响应
		c.Data(http.StatusOK, contentType, content)
		return map[string]interface{}{
			"message":   fmt.Sprintf("导出%d条告警数据成功", len(alerts)),
			"count":     len(alerts),
			"mock_mode": h.MockManager.IsMockEnabled("alert"),
		}, nil
	}, "导出告警数据成功")
}

func (h *AlertHandler) BatchHandleAlerts(c *gin.Context) {
	info := h.GetHandlerInfo(c, "alert", "batch_handle")

	defer h.RecoverPanic(c, info)

	var req struct {
		AlertIDs   []string `json:"alert_ids" binding:"required"`
		Action     string   `json:"action" binding:"required"` // resolve, ignore, assign
		Status     string   `json:"status"`
		AssignedTo string   `json:"assigned_to"`
		Comment    string   `json:"comment"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	h.LogRequest(c, info,
		logger.Strings("alert_ids", req.AlertIDs),
		logger.String("action", req.Action),
		logger.String("assigned_to", req.AssignedTo))

	h.SafeExecuteWithTimeout(c, info, 60*time.Second, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 45*time.Second)
		defer cancel()

		// 验证参数
		if len(req.AlertIDs) == 0 {
			return nil, fmt.Errorf("告警ID列表不能为空")
		}

		if len(req.AlertIDs) > 1000 {
			return nil, fmt.Errorf("批量处理最多支持1000条告警")
		}

		// 暂时返回模拟结果
		_ = ctx // 避免unused variable错误
		successCount := len(req.AlertIDs)
		failedCount := 0

		return map[string]interface{}{
			"message":       "批量处理完成",
			"total_count":   len(req.AlertIDs),
			"success_count": successCount,
			"failed_count":  failedCount,
			"errors":        []string{},
			"processed_at":  time.Now(),
		}, nil
	}, fmt.Sprintf("批量处理%d条告警成功", len(req.AlertIDs)))
}

func (h *AlertHandler) GetAlertTrend(c *gin.Context) {
	info := h.GetHandlerInfo(c, "alert", "get_trend")

	defer h.RecoverPanic(c, info)

	timeRange := c.DefaultQuery("time_range", "24h")
	interval := c.DefaultQuery("interval", "1h")

	h.LogRequest(c, info,
		logger.String("time_range", timeRange),
		logger.String("interval", interval))

	h.SafeExecute(c, info, func() (interface{}, error) {
		var trend map[string]interface{}

		// 检查是否启用模拟模式
		if h.MockManager.IsMockEnabled("alert") {
			h.MockManager.LogMockUsage("alert", "get_trend", 1)
			h.MockManager.AddRandomDelay()
			trend = h.MockManager.GenerateMockTrend(timeRange)
		} else {
			// 使用真实数据
			ctx, cancel := h.WithTimeout(c.Request.Context(), 15*time.Second)
			defer cancel()

			// 这里调用真实的服务层方法
			_ = ctx // 暂时避免unused variable错误，实际实现时删除这行
			trend = map[string]interface{}{
				"time_labels":   []string{"00:00", "01:00", "02:00"},
				"high_alerts":   []int{5, 8, 12},
				"medium_alerts": []int{15, 20, 25},
				"low_alerts":    []int{8, 12, 15},
				"message":       "真实数据模式 - 需要实现service层方法",
			}
		}

		return map[string]interface{}{
			"time_range":   timeRange,
			"interval":     interval,
			"generated_at": time.Now(),
			"trend_data":   trend,
			"mock_mode":    h.MockManager.IsMockEnabled("alert"),
		}, nil
	}, fmt.Sprintf("获取%s告警趋势数据成功", timeRange))
}

func (h *AlertHandler) GetAlertSourceIpStats(c *gin.Context) {
	info := h.GetHandlerInfo(c, "alert", "get_source_ip_stats")

	defer h.RecoverPanic(c, info)

	timeRange := c.DefaultQuery("time_range", "24h")
	limit := c.DefaultQuery("limit", "50")

	h.LogRequest(c, info,
		logger.String("time_range", timeRange),
		logger.String("limit", limit))

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 验证limit参数
		limitInt, err := strconv.Atoi(limit)
		if err != nil || limitInt <= 0 || limitInt > 1000 {
			limitInt = 50
		}

		var stats []map[string]interface{}

		// 检查是否启用模拟模式
		if h.MockManager.IsMockEnabled("alert") {
			h.MockManager.LogMockUsage("alert", "get_source_ip_stats", limitInt)
			h.MockManager.AddRandomDelay()
			stats = []map[string]interface{}{
				{"ip": "192.168.1.100", "count": 25, "severity": "高"},
				{"ip": "10.0.0.50", "count": 18, "severity": "中"},
				{"ip": "172.16.0.10", "count": 12, "severity": "低"},
			}
		} else {
			// 使用真实数据
			ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
			defer cancel()

			// 这里调用真实的服务层方法
			_ = ctx // 暂时避免unused variable错误，实际实现时删除这行
			stats = []map[string]interface{}{
				{"ip": "real_192.168.1.100", "count": 0, "message": "真实数据模式"},
			}
		}

		return map[string]interface{}{
			"time_range":   timeRange,
			"limit":        limitInt,
			"generated_at": time.Now(),
			"source_ips":   stats,
			"mock_mode":    h.MockManager.IsMockEnabled("alert"),
		}, nil
	}, fmt.Sprintf("获取源IP统计数据成功，返回%d条记录", 3))
}

func (h *AlertHandler) GetAlertDestIpStats(c *gin.Context) {
	info := h.GetHandlerInfo(c, "alert", "get_dest_ip_stats")

	defer h.RecoverPanic(c, info)

	timeRange := c.DefaultQuery("time_range", "24h")
	limit := c.DefaultQuery("limit", "50")

	h.LogRequest(c, info,
		logger.String("time_range", timeRange),
		logger.String("limit", limit))

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 验证limit参数
		limitInt, err := strconv.Atoi(limit)
		if err != nil || limitInt <= 0 || limitInt > 1000 {
			limitInt = 50
		}

		var stats []map[string]interface{}

		// 检查是否启用模拟模式
		if h.MockManager.IsMockEnabled("alert") {
			h.MockManager.LogMockUsage("alert", "get_dest_ip_stats", limitInt)
			h.MockManager.AddRandomDelay()
			stats = []map[string]interface{}{
				{"ip": "8.8.8.8", "count": 30, "type": "DNS"},
				{"ip": "10.0.0.1", "count": 22, "type": "Gateway"},
				{"ip": "203.0.113.1", "count": 15, "type": "External"},
			}
		} else {
			// 使用真实数据
			ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
			defer cancel()

			// 这里调用真实的服务层方法
			_ = ctx // 暂时避免unused variable错误，实际实现时删除这行
			stats = []map[string]interface{}{
				{"ip": "real_8.8.8.8", "count": 0, "message": "真实数据模式"},
			}
		}

		return map[string]interface{}{
			"time_range":   timeRange,
			"limit":        limitInt,
			"generated_at": time.Now(),
			"dest_ips":     stats,
			"mock_mode":    h.MockManager.IsMockEnabled("alert"),
		}, nil
	}, fmt.Sprintf("获取目标IP统计数据成功，返回%d条记录", 3))
}

func (h *AlertHandler) GetAlertCategoryStats(c *gin.Context) {
	info := h.GetHandlerInfo(c, "alert", "get_category_stats")

	defer h.RecoverPanic(c, info)

	timeRange := c.DefaultQuery("time_range", "24h")

	h.LogRequest(c, info,
		logger.String("time_range", timeRange))

	h.SafeExecute(c, info, func() (interface{}, error) {
		var stats []map[string]interface{}

		// 检查是否启用模拟模式
		if h.MockManager.IsMockEnabled("alert") {
			h.MockManager.LogMockUsage("alert", "get_category_stats", 1)
			h.MockManager.AddRandomDelay()
			stats = []map[string]interface{}{
				{"category": "恶意软件", "count": 42, "percentage": 32.8},
				{"category": "网络扫描", "count": 35, "percentage": 27.3},
				{"category": "异常流量", "count": 28, "percentage": 21.9},
				{"category": "可疑连接", "count": 23, "percentage": 18.0},
			}
		} else {
			// 使用真实数据
			ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
			defer cancel()

			// 这里调用真实的服务层方法
			_ = ctx // 暂时避免unused variable错误，实际实现时删除这行
			stats = []map[string]interface{}{
				{"category": "真实数据模式", "count": 0, "message": "需要实现service层方法"},
			}
		}

		return map[string]interface{}{
			"time_range":   timeRange,
			"generated_at": time.Now(),
			"categories":   stats,
			"mock_mode":    h.MockManager.IsMockEnabled("alert"),
		}, nil
	}, fmt.Sprintf("获取%s分类统计数据成功", timeRange))
}
