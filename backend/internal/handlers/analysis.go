package handlers

import (
	"fmt"
	"time"

	"netwatch/internal/threatintel"
	"netwatch/pkg/logger"

	"github.com/gin-gonic/gin"
)

// AnalysisHandler 分析功能相关处理器
type AnalysisHandler struct {
	*BaseHandler
}

// NewAnalysisHandler 创建分析处理器
func NewAnalysisHandler(base *BaseHandler) *AnalysisHandler {
	return &AnalysisHandler{BaseHandler: base}
}

// AI分析功能

// AnalyzeAlert AI分析告警
func (h *AnalysisHandler) AnalyzeAlert(c *gin.Context) {
	info := h.GetHandlerInfo(c, "analysis", "analyze_alert")
	
	defer h.RecoverPanic(c, info)

	alertID := c.Param("id")
	if alertID == "" {
		var req struct {
			AlertID string `json:"alert_id" binding:"required"`
		}
		if !h.ValidateRequest(c, info, &req) {
			return
		}
		alertID = req.AlertID
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("alert_id", alertID),
		logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 模拟AI分析过程
		analysisResult := map[string]interface{}{
			"threat_level":    "medium",
			"confidence":      0.75,
			"classification":  "potential_attack",
			"recommendation": "建议进一步调查此告警",
			"risk_score":     65.0,
			"analysis_time":  time.Now(),
		}

		return map[string]interface{}{
			"alert_id":         alertID,
			"ai_analysis":      analysisResult,
			"analyzed_at":      time.Now(),
			"operator":         userID,
		}, nil
	}, "AI分析告警成功")
}

// AnalyzeBatch 批量分析
func (h *AnalysisHandler) AnalyzeBatch(c *gin.Context) {
	info := h.GetHandlerInfo(c, "analysis", "analyze_batch")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		AlertIDs []string `json:"alert_ids" binding:"required"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.Strings("alert_ids", req.AlertIDs),
		logger.Int("count", len(req.AlertIDs)),
		logger.String("operator", userID))

	h.SafeExecuteWithTimeout(c, info, 300*time.Second, func() (interface{}, error) {
		if len(req.AlertIDs) == 0 {
			return nil, fmt.Errorf("告警ID列表不能为空")
		}

		if len(req.AlertIDs) > 100 {
			return nil, fmt.Errorf("批量分析最多支持100个告警")
		}

		// 模拟批量分析
		results := make([]map[string]interface{}, len(req.AlertIDs))
		for i, alertID := range req.AlertIDs {
			results[i] = map[string]interface{}{
				"alert_id": alertID,
				"analysis": map[string]interface{}{
					"threat_level":   []string{"low", "medium", "high"}[i%3],
					"confidence":     0.6 + float64(i%4)*0.1,
					"classification": "analyzed",
				},
				"status": "success",
			}
		}

		return map[string]interface{}{
			"message":       "批量分析完成",
			"total_count":   len(req.AlertIDs),
			"success_count": len(req.AlertIDs),
			"failed_count":  0,
			"results":       results,
			"analyzed_at":   time.Now(),
			"operator":      userID,
		}, nil
	}, "批量分析完成")
}

// GenerateThreatSummary 生成威胁摘要
func (h *AnalysisHandler) GenerateThreatSummary(c *gin.Context) {
	info := h.GetHandlerInfo(c, "analysis", "generate_threat_summary")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		TimeRange string   `json:"time_range" binding:"required"` // 1h, 24h, 7d, 30d
		Sources   []string `json:"sources"`                       // src_ip, dest_ip, category
		Limit     int      `json:"limit"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	if req.Limit <= 0 {
		req.Limit = 100
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("time_range", req.TimeRange),
		logger.Strings("sources", req.Sources),
		logger.Int("limit", req.Limit),
		logger.String("operator", userID))

	h.SafeExecuteWithTimeout(c, info, 120*time.Second, func() (interface{}, error) {
		// 模拟威胁摘要生成
		summary := fmt.Sprintf("在过去%s时间内，系统检测到多种威胁活动。主要包括：端口扫描、恶意文件传输、异常网络连接等。建议管理员重点关注来源IP段192.168.1.x的活动。", req.TimeRange)
		
		statistics := map[string]interface{}{
			"total_alerts":    150,
			"high_priority":   12,
			"medium_priority": 45,
			"low_priority":    93,
			"top_categories": []string{"Port Scan", "Malware", "Suspicious Activity"},
			"top_source_ips": []string{"192.168.1.100", "10.0.0.50", "172.16.1.10"},
		}

		return map[string]interface{}{
			"time_range":   req.TimeRange,
			"alert_count":  150,
			"summary":      summary,
			"statistics":   statistics,
			"generated_at": time.Now(),
			"operator":     userID,
		}, nil
	}, "生成威胁摘要成功")
}

// 机器学习功能

// GetMLModelInfo 获取机器学习模型信息
func (h *AnalysisHandler) GetMLModelInfo(c *gin.Context) {
	info := h.GetHandlerInfo(c, "analysis", "get_ml_model_info")
	
	defer h.RecoverPanic(c, info)

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 模拟模型信息
		modelInfo := map[string]interface{}{
			"model_name":     "Anomaly Detection v1.0",
			"model_type":     "Isolation Forest",
			"version":        "1.0.0",
			"accuracy":       0.85,
			"last_trained":   "2024-01-15T10:30:00Z",
			"training_samples": 10000,
			"features_count": 15,
			"status":         "active",
		}

		return map[string]interface{}{
			"model_info": modelInfo,
		}, nil
	}, "获取ML模型信息成功")
}

// TrainMLModel 训练机器学习模型
func (h *AnalysisHandler) TrainMLModel(c *gin.Context) {
	info := h.GetHandlerInfo(c, "analysis", "train_ml_model")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		SampleSize int    `json:"sample_size"`
		ModelType  string `json:"model_type"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	if req.SampleSize <= 0 {
		req.SampleSize = 1000
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.Int("sample_size", req.SampleSize),
		logger.String("model_type", req.ModelType),
		logger.String("operator", userID))

	h.SafeExecuteWithTimeout(c, info, 300*time.Second, func() (interface{}, error) {
		// 模拟训练过程
		time.Sleep(2 * time.Second) // 模拟训练时间

		trainingResult := map[string]interface{}{
			"accuracy":       0.87,
			"precision":      0.84,
			"recall":         0.89,
			"f1_score":       0.86,
			"training_time":  "2.5 seconds",
			"model_size":     "2.3 MB",
		}

		return map[string]interface{}{
			"message":         "模型训练完成",
			"model_type":      req.ModelType,
			"sample_size":     req.SampleSize,
			"training_result": trainingResult,
			"trained_at":      time.Now(),
			"operator":        userID,
		}, nil
	}, "ML模型训练成功")
}

// PredictAnomaly 异常检测预测
func (h *AnalysisHandler) PredictAnomaly(c *gin.Context) {
	info := h.GetHandlerInfo(c, "analysis", "predict_anomaly")
	
	defer h.RecoverPanic(c, info)

	alertID := c.Param("id")
	if alertID == "" {
		h.HandleError(c, info, fmt.Errorf("alert_id is required"), "告警ID不能为空", 400)
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("alert_id", alertID),
		logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 模拟异常检测
		prediction := map[string]interface{}{
			"is_anomaly":    true,
			"anomaly_score": 0.78,
			"confidence":    0.85,
			"reason":        "网络流量模式异常",
			"features": map[string]float64{
				"packet_size":     1.2,
				"connection_rate": 2.1,
				"protocol_ratio":  0.8,
			},
		}

		return map[string]interface{}{
			"alert_id":     alertID,
			"prediction":   prediction,
			"predicted_at": time.Now(),
			"operator":     userID,
		}, nil
	}, "异常检测预测成功")
}

// GetAnomalyTrends 获取异常趋势
func (h *AnalysisHandler) GetAnomalyTrends(c *gin.Context) {
	info := h.GetHandlerInfo(c, "analysis", "get_anomaly_trends")
	
	defer h.RecoverPanic(c, info)

	timeRange := c.Query("time_range")
	if timeRange == "" {
		timeRange = "24h"
	}

	h.LogRequest(c, info, logger.String("time_range", timeRange))

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 模拟异常趋势数据
		trends := []map[string]interface{}{
			{"timestamp": time.Now().Add(-23*time.Hour), "anomaly_count": 5, "severity": "low"},
			{"timestamp": time.Now().Add(-22*time.Hour), "anomaly_count": 8, "severity": "medium"},
			{"timestamp": time.Now().Add(-21*time.Hour), "anomaly_count": 12, "severity": "high"},
			{"timestamp": time.Now().Add(-20*time.Hour), "anomaly_count": 3, "severity": "low"},
		}

		return map[string]interface{}{
			"time_range": timeRange,
			"trends":     trends,
		}, nil
	}, "获取异常趋势成功")
}

// 威胁情报功能

// CheckIOC 检查IOC（威胁指标）
func (h *AnalysisHandler) CheckIOC(c *gin.Context) {
	info := h.GetHandlerInfo(c, "analysis", "check_ioc")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		IOC     string `json:"ioc" binding:"required"`
		IOCType string `json:"ioc_type" binding:"required"` // ip, domain, hash, url
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("ioc", req.IOC),
		logger.String("ioc_type", req.IOCType),
		logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()

		// 调用真实的威胁情报服务
		ioc := threatintel.IOC{
			Type:  req.IOCType,
			Value: req.IOC,
		}

		results, err := h.ThreatService.CheckIOC(ctx, ioc)
		if err != nil {
			return nil, fmt.Errorf("威胁情报查询失败: %w", err)
		}

		if len(results) == 0 {
			return map[string]interface{}{
				"ioc":        req.IOC,
				"ioc_type":   req.IOCType,
				"result": map[string]interface{}{
					"is_malicious": false,
					"confidence":   0.0,
					"sources":      []string{},
					"categories":   []string{},
					"message":      "未找到威胁情报信息",
				},
				"checked_at": time.Now(),
				"operator":   userID,
			}, nil
		}

		// 合并多个情报源的结果
		var isMalicious bool
		var maxConfidence float64
		var allSources []string
		var allCategories []string
		var firstSeen, lastSeen *time.Time
		var metadata map[string]interface{}

		for _, result := range results {
			if result.IsMalicious {
				isMalicious = true
			}
			if result.Confidence > maxConfidence {
				maxConfidence = result.Confidence
			}
			allSources = append(allSources, result.Source)
			allCategories = append(allCategories, result.Tags...)
			
			if firstSeen == nil || (result.FirstSeen != nil && result.FirstSeen.Before(*firstSeen)) {
				firstSeen = result.FirstSeen
			}
			if lastSeen == nil || (result.LastSeen != nil && result.LastSeen.After(*lastSeen)) {
				lastSeen = result.LastSeen
			}
			
			// 合并元数据
			if metadata == nil {
				metadata = make(map[string]interface{})
			}
			for k, v := range result.Metadata {
				metadata[k] = v
			}
		}

		// 去重
		allSources = h.removeDuplicates(allSources)
		allCategories = h.removeDuplicates(allCategories)

		result := map[string]interface{}{
			"is_malicious": isMalicious,
			"confidence":   maxConfidence,
			"sources":      allSources,
			"categories":   allCategories,
			"metadata":     metadata,
		}

		if firstSeen != nil {
			result["first_seen"] = firstSeen.Format(time.RFC3339)
		}
		if lastSeen != nil {
			result["last_seen"] = lastSeen.Format(time.RFC3339)
		}

		return map[string]interface{}{
			"ioc":        req.IOC,
			"ioc_type":   req.IOCType,
			"result":     result,
			"checked_at": time.Now(),
			"operator":   userID,
		}, nil
	}, "IOC查询成功")
}

// EnrichAlert 丰富告警信息
func (h *AnalysisHandler) EnrichAlert(c *gin.Context) {
	info := h.GetHandlerInfo(c, "analysis", "enrich_alert")
	
	defer h.RecoverPanic(c, info)

	alertID := c.Param("id")
	if alertID == "" {
		h.HandleError(c, info, fmt.Errorf("alert_id is required"), "告警ID不能为空", 400)
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.String("alert_id", alertID),
		logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 模拟威胁情报增强
		enrichedInfo := map[string]interface{}{
			"geolocation": map[string]string{
				"country": "China",
				"city":    "Beijing",
				"isp":     "China Telecom",
			},
			"reputation": map[string]interface{}{
				"score":      -5,
				"categories": []string{"malware", "botnet"},
				"sources":    []string{"Reputation Database"},
			},
			"related_campaigns": []string{"APT-2024-001", "Malware-Campaign-X"},
		}

		return map[string]interface{}{
			"alert_id":      alertID,
			"enriched_info": enrichedInfo,
			"enriched_at":   time.Now(),
			"operator":      userID,
		}, nil
	}, "告警威胁情报增强成功")
}

// BatchEnrichAlerts 批量丰富告警信息
func (h *AnalysisHandler) BatchEnrichAlerts(c *gin.Context) {
	info := h.GetHandlerInfo(c, "analysis", "batch_enrich_alerts")
	
	defer h.RecoverPanic(c, info)

	var req struct {
		AlertIDs []string `json:"alert_ids" binding:"required"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info, 
		logger.Strings("alert_ids", req.AlertIDs),
		logger.Int("count", len(req.AlertIDs)),
		logger.String("operator", userID))

	h.SafeExecuteWithTimeout(c, info, 300*time.Second, func() (interface{}, error) {
		if len(req.AlertIDs) == 0 {
			return nil, fmt.Errorf("告警ID列表不能为空")
		}

		if len(req.AlertIDs) > 50 {
			return nil, fmt.Errorf("批量增强最多支持50个告警")
		}

		// 模拟批量威胁情报增强
		results := make([]map[string]interface{}, len(req.AlertIDs))
		for i, alertID := range req.AlertIDs {
			results[i] = map[string]interface{}{
				"alert_id": alertID,
				"enriched_info": map[string]interface{}{
					"threat_level": []string{"low", "medium", "high"}[i%3],
					"confidence":   0.7 + float64(i%3)*0.1,
				},
				"status": "success",
			}
		}

		return map[string]interface{}{
			"message":      "批量威胁情报增强完成",
			"total_count":  len(req.AlertIDs),
			"results":      results,
			"enriched_at":  time.Now(),
			"operator":     userID,
		}, nil
	}, "批量威胁情报增强完成")
}

// GetThreatIntelCacheStats 获取威胁情报缓存统计
func (h *AnalysisHandler) GetThreatIntelCacheStats(c *gin.Context) {
	info := h.GetHandlerInfo(c, "analysis", "get_threat_intel_cache_stats")
	
	defer h.RecoverPanic(c, info)

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 模拟缓存统计
		stats := map[string]interface{}{
			"cache_size":     1024,
			"hit_rate":       0.85,
			"miss_rate":      0.15,
			"total_queries":  50000,
			"cache_hits":     42500,
			"cache_misses":   7500,
			"last_updated":   time.Now().Add(-2 * time.Hour),
		}

		return map[string]interface{}{
			"cache_stats": stats,
		}, nil
	}, "获取威胁情报缓存统计成功")
}

// ClearThreatIntelCache 清理威胁情报缓存
func (h *AnalysisHandler) ClearThreatIntelCache(c *gin.Context) {
	info := h.GetHandlerInfo(c, "analysis", "clear_threat_intel_cache")
	
	defer h.RecoverPanic(c, info)

	userID := c.GetString("user_id")
	h.LogRequest(c, info, logger.String("operator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 模拟缓存清理
		time.Sleep(500 * time.Millisecond) // 模拟清理时间

		return map[string]interface{}{
			"message":    "威胁情报缓存清理完成",
			"cleared_at": time.Now(),
			"operator":   userID,
		}, nil
	}, "威胁情报缓存清理成功")
}

// removeDuplicates 去除字符串切片中的重复项
func (h *AnalysisHandler) removeDuplicates(slice []string) []string {
	seen := make(map[string]bool)
	result := []string{}
	
	for _, item := range slice {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	
	return result
}