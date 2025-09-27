package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"netwatch/internal/ai"
	"netwatch/internal/ml"
	"netwatch/internal/models"
	"netwatch/internal/threatintel"
	"netwatch/pkg/elasticsearch"
	"netwatch/pkg/logger"

	"gorm.io/gorm"
)

// AlertService 告警服务
type AlertService struct {
	db            *gorm.DB
	esClient      *elasticsearch.Client
	aiService     *ai.AIService
	mlService     *ml.MLService
	threatService *threatintel.ThreatIntelService
	alertsIndex   string
	responseTrigger *ResponseTrigger  // 响应触发器
}

// NewAlertService 创建告警服务
func NewAlertService(db *gorm.DB, esClient *elasticsearch.Client, aiService *ai.AIService, mlService *ml.MLService, threatService *threatintel.ThreatIntelService) *AlertService {
	return &AlertService{
		db:            db,
		esClient:      esClient,
		aiService:     aiService,
		mlService:     mlService,
		threatService: threatService,
		alertsIndex:   "suricata*", // 默认ES索引模式，兼容 suricata_alert-YYYY.MM.DD
		responseTrigger: nil, // 将在后续设置
	}
}

// SetResponseTrigger 设置响应触发器
func (s *AlertService) SetResponseTrigger(trigger *ResponseTrigger) {
	s.responseTrigger = trigger
}

// GetAlerts 获取告警列表
func (s *AlertService) GetAlerts(ctx context.Context, filter AlertFilter) (*AlertListResponse, error) {
	// 如果有ES客户端，优先使用ES查询
	if s.esClient != nil {
		return s.getAlertsFromES(ctx, filter)
	}

	// 否则使用数据库查询
	return s.getAlertsFromDB(ctx, filter)
}

// getAlertsFromES 从ES获取告警列表
func (s *AlertService) getAlertsFromES(ctx context.Context, filter AlertFilter) (*AlertListResponse, error) {
	// 构建ES查询
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{},
			},
		},
		"sort": []map[string]interface{}{
			{"@timestamp": map[string]string{"order": "desc"}},
		},
		"from": (filter.Page - 1) * filter.PageSize,
		"size": filter.PageSize,
	}

	// 添加过滤条件
	mustQueries := []map[string]interface{}{}

	// 源IP过滤
	if filter.SrcIP != "" {
		mustQueries = append(mustQueries, map[string]interface{}{
			"term": map[string]interface{}{
				"src_ip.keyword": filter.SrcIP,
			},
		})
	}

	// 目标IP过滤
	if filter.DestIP != "" {
		mustQueries = append(mustQueries, map[string]interface{}{
			"term": map[string]interface{}{
				"dest_ip.keyword": filter.DestIP,
			},
		})
	}

	// 类别过滤
	if filter.Category != "" {
		mustQueries = append(mustQueries, map[string]interface{}{
			"term": map[string]interface{}{
				"alert.category.keyword": filter.Category,
			},
		})
	}

	// 严重程度过滤
	if filter.Severity > 0 {
		mustQueries = append(mustQueries, map[string]interface{}{
			"term": map[string]interface{}{
				"alert.severity": filter.Severity,
			},
		})
	}

	// 时间范围过滤
	if filter.StartTime != nil && filter.EndTime != nil {
		mustQueries = append(mustQueries, map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": filter.StartTime.UnixMilli(),
					"lte": filter.EndTime.UnixMilli(),
				},
			},
		})
	} else if filter.StartTime != nil {
		mustQueries = append(mustQueries, map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"gte": filter.StartTime.UnixMilli(),
				},
			},
		})
	} else if filter.EndTime != nil {
		mustQueries = append(mustQueries, map[string]interface{}{
			"range": map[string]interface{}{
				"@timestamp": map[string]interface{}{
					"lte": filter.EndTime.UnixMilli(),
				},
			},
		})
	}

	query["query"].(map[string]interface{})["bool"].(map[string]interface{})["must"] = mustQueries

	// 序列化查询
	queryJSON, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("查询序列化失败: %w", err)
	}

	logger.Debug("ES告警查询", logger.String("query", string(queryJSON)))

	// 执行ES查询
	result, err := s.esClient.SearchDocuments(ctx, string(queryJSON))
	if err != nil {
		return nil, fmt.Errorf("ES查询失败: %w", err)
	}
	defer result.Body.Close()

	// 解析ES结果
	var searchResult map[string]interface{}
	if err := json.NewDecoder(result.Body).Decode(&searchResult); err != nil {
		return nil, fmt.Errorf("解析搜索结果失败: %w", err)
	}

	// 处理查询错误
	if errorInfo, exists := searchResult["error"]; exists {
		return nil, fmt.Errorf("ES查询错误: %v", errorInfo)
	}

	// 解析hits
	hits := searchResult["hits"].(map[string]interface{})
	total := int64(hits["total"].(map[string]interface{})["value"].(float64))
	hitsList := hits["hits"].([]interface{})

	// 转换为告警数据
	alerts := make([]models.Alert, 0, len(hitsList))
	for _, hit := range hitsList {
		hitMap := hit.(map[string]interface{})
		source := hitMap["_source"].(map[string]interface{})

		alert := s.convertESSourceToAlert(hitMap["_id"].(string), source)
		alerts = append(alerts, alert)
	}

	return &AlertListResponse{
		Alerts: alerts,
		Total:  total,
		Page:   filter.Page,
		Size:   filter.PageSize,
	}, nil
}

// getAlertsFromDB 从数据库获取告警列表
func (s *AlertService) getAlertsFromDB(ctx context.Context, filter AlertFilter) (*AlertListResponse, error) {
	var alerts []models.Alert
	var total int64

	query := s.db.WithContext(ctx).Model(&models.Alert{})

	// 应用过滤条件
	if filter.StartTime != nil {
		query = query.Where("timestamp >= ?", filter.StartTime)
	}
	if filter.EndTime != nil {
		query = query.Where("timestamp <= ?", filter.EndTime)
	}
	if filter.SrcIP != "" {
		query = query.Where("src_ip = ?", filter.SrcIP)
	}
	if filter.DestIP != "" {
		query = query.Where("dest_ip = ?", filter.DestIP)
	}
	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.Severity > 0 {
		query = query.Where("severity = ?", filter.Severity)
	}
	if filter.Status > 0 {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.MinThreatLevel > 0 {
		query = query.Where("threat_level >= ?", filter.MinThreatLevel)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("获取告警总数失败: %w", err)
	}

	// 应用分页和排序
	offset := (filter.Page - 1) * filter.PageSize
	if err := query.Order("timestamp DESC").Limit(filter.PageSize).Offset(offset).Find(&alerts).Error; err != nil {
		return nil, fmt.Errorf("获取告警列表失败: %w", err)
	}

	return &AlertListResponse{
		Alerts: alerts,
		Total:  total,
		Page:   filter.Page,
		Size:   filter.PageSize,
	}, nil
}

// GetAlert 获取单个告警
func (s *AlertService) GetAlert(ctx context.Context, id string) (*models.Alert, error) {
	// 优先从 Elasticsearch 查询
	if s.esClient != nil {
		originalIndex := s.esClient.GetIndex()
		s.esClient.SetIndex(s.alertsIndex)
		defer s.esClient.SetIndex(originalIndex)

		query := fmt.Sprintf(`{"query":{"ids":{"values":["%s"]}},"size":1}`, id)
		res, err := s.esClient.SearchDocuments(ctx, query)
		if err == nil && res != nil {
			defer res.Body.Close()
			var payload struct {
				Hits struct {
					Hits []struct {
						Source map[string]interface{} `json:"_source"`
					} `json:"hits"`
				} `json:"hits"`
			}
			if err := json.NewDecoder(res.Body).Decode(&payload); err == nil {
				if len(payload.Hits.Hits) > 0 {
					src := payload.Hits.Hits[0].Source
					var a models.Alert
					// 仅当存在HTTP数据时才返回
					hasHTTP := false
					// 时间
					if tsStr, ok := src["@timestamp"].(string); ok {
						if t, err := time.Parse(time.RFC3339Nano, tsStr); err == nil {
							a.Timestamp = t
						}
					}
					if v, ok := src["src_ip"].(string); ok {
						a.SrcIP = v
					}
					if v, ok := src["dest_ip"].(string); ok {
						a.DestIP = v
					}
					if v, ok := src["src_port"].(float64); ok {
						a.SrcPort = int(v)
					}
					if v, ok := src["dest_port"].(float64); ok {
						a.DestPort = int(v)
					}
					if v, ok := src["proto"].(string); ok {
						a.Protocol = v
					}
					if v, ok := src["app_proto"].(string); ok {
						a.AppProtocol = v
						if strings.EqualFold(v, "http") {
							hasHTTP = true
						}
					}
					if v, ok := src["payload"].(string); ok {
						a.Payload = v
					}
					// Suricata通常在顶级包含 http 对象
					if httpObj, ok := src["http"].(map[string]interface{}); ok {
						hasHTTP = true
						if b, err := json.Marshal(httpObj); err == nil {
							a.HTTPInfo = string(b)
						}
					}
					if alertObj, ok := src["alert"].(map[string]interface{}); ok {
						if v, ok := alertObj["signature"].(string); ok {
							a.Signature = v
						}
						if v, ok := alertObj["category"].(string); ok {
							a.Category = v
						}
						if v, ok := alertObj["severity"].(float64); ok {
							a.Severity = int(v)
						}
						if v, ok := alertObj["signature_id"].(float64); ok {
							a.Sid = int(v)
						}
						if v, ok := alertObj["gid"].(float64); ok {
							a.GID = int(v)
						}
						if v, ok := alertObj["action"].(string); ok {
							a.Action = v
						}
					}
					a.ID = id
					if hasHTTP {
						return &a, nil
					}
				}
			}
		}
	}

	// 回退数据库
	var alert models.Alert
	if err := s.db.WithContext(ctx).First(&alert, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("获取告警失败: %w", err)
	}
	return &alert, nil
}

// ProcessAlert 处理告警
func (s *AlertService) ProcessAlert(ctx context.Context, id string, req ProcessAlertRequest) error {
	alert, err := s.GetAlert(ctx, id)
	if err != nil {
		return err
	}

	// 更新告警状态
	updates := map[string]interface{}{
		"status":       req.Status,
		"processed_at": time.Now(),
		"processed_by": req.ProcessedBy,
		"notes":        req.Notes,
	}

	if err := s.db.WithContext(ctx).Model(alert).Updates(updates).Error; err != nil {
		return fmt.Errorf("更新告警状态失败: %w", err)
	}

	// 记录操作日志
	s.logOperation(ctx, req.ProcessedBy, "process_alert", fmt.Sprintf("处理告警 %s", id))

	return nil
}

// EnhanceAlert 增强告警（集成AI、ML、威胁情报）
func (s *AlertService) EnhanceAlert(ctx context.Context, alert *models.Alert) error {
	// AI分析
	if s.aiService != nil {
		aiResult, err := s.aiService.AnalyzeAlert(ctx, alert)
		if err != nil {
			logger.Error("AI分析失败", logger.String("alert_id", alert.ID), logger.Err(err))
		} else {
			alert.AIAnalysis = aiResult.Summary
			alert.ThreatLevel = aiResult.ThreatLevel

			// 将AI分析结果转为JSON存储
			if aiJSON, err := json.Marshal(aiResult); err == nil {
				alert.AIAnalysis = string(aiJSON)
			}
		}
	}

	// 机器学习预测
	if s.mlService != nil {
		mlResult, err := s.mlService.Predict(ctx, alert)
		if err != nil {
			logger.Error("ML预测失败", logger.String("alert_id", alert.ID), logger.Err(err))
		} else {
			alert.IsAnomaly = mlResult.IsAnomaly
			alert.MLScore = mlResult.Score
		}
	}

	// 威胁情报增强
	if s.threatService != nil {
		threatResult, err := s.threatService.EnrichAlert(ctx, alert)
		if err != nil {
			logger.Error("威胁情报增强失败", logger.String("alert_id", alert.ID), logger.Err(err))
		} else {
			if threatJSON, err := json.Marshal(threatResult.ThreatIntel); err == nil {
				alert.ThreatIntelInfo = string(threatJSON)
			}

			// 更新威胁等级（取最高值）
			if threatResult.RiskScore > alert.ThreatLevel*20 {
				alert.ThreatLevel = (threatResult.RiskScore + 19) / 20 // 转换为1-5等级
			}
		}
	}

	// 保存增强后的告警
	if err := s.db.WithContext(ctx).Save(alert).Error; err != nil {
		return err
	}

	// 触发自动响应（异步执行，不影响告警保存）
	if s.responseTrigger != nil {
		go func() {
			// 创建新的context，避免父context取消影响响应触发
			triggerCtx := context.Background()
			if err := s.responseTrigger.ProcessAlert(triggerCtx, alert); err != nil {
				logger.Error("自动响应触发失败",
					logger.String("alert_id", alert.ID),
					logger.Err(err))
			}
		}()
	}

	return nil
}

// GetRecentAlerts 获取最近的告警
func (s *AlertService) GetRecentAlerts(ctx context.Context, limit int) ([]models.Alert, error) {
	var alerts []models.Alert
	err := s.db.WithContext(ctx).
		Order("timestamp DESC").
		Limit(limit).
		Find(&alerts).Error

	if err != nil {
		return nil, fmt.Errorf("获取最近告警失败: %w", err)
	}

	return alerts, nil
}

// GetTrainingData 获取机器学习训练数据
func (s *AlertService) GetTrainingData(ctx context.Context, limit int) ([]models.Alert, error) {
	var alerts []models.Alert

	// 获取已标记的告警数据（包含正常和异常标签）
	err := s.db.WithContext(ctx).
		Where("status IN (?)", []models.AlertStatus{
			models.AlertStatusResolved,
			models.AlertStatusFalsePositive,
		}).
		Order("timestamp DESC").
		Limit(limit).
		Find(&alerts).Error

	if err != nil {
		return nil, fmt.Errorf("获取训练数据失败: %w", err)
	}

	return alerts, nil
}

// SearchAlerts 搜索告警
func (s *AlertService) SearchAlerts(ctx context.Context, req SearchAlertRequest) (*AlertListResponse, error) {
	// 如果有Elasticsearch，使用ES搜索
	if s.esClient != nil {
		return s.searchAlertsWithES(ctx, req)
	}

	// 否则使用数据库搜索
	return s.searchAlertsWithDB(ctx, req)
}

// searchAlertsWithES 使用Elasticsearch搜索
func (s *AlertService) searchAlertsWithES(ctx context.Context, req SearchAlertRequest) (*AlertListResponse, error) {
	// 构建ES查询
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{},
			},
		},
		"sort": []map[string]interface{}{
			{"timestamp": map[string]string{"order": "desc"}},
		},
		"from": (req.Page - 1) * req.PageSize,
		"size": req.PageSize,
	}

	// 添加搜索条件
	mustQueries := []map[string]interface{}{}

	if req.Query != "" {
		mustQueries = append(mustQueries, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  req.Query,
				"fields": []string{"signature", "category", "src_ip", "dest_ip"},
			},
		})
	}

	if req.StartTime != nil && req.EndTime != nil {
		mustQueries = append(mustQueries, map[string]interface{}{
			"range": map[string]interface{}{
				"timestamp": map[string]interface{}{
					"gte": req.StartTime.Format(time.RFC3339),
					"lte": req.EndTime.Format(time.RFC3339),
				},
			},
		})
	}

	query["query"].(map[string]interface{})["bool"].(map[string]interface{})["must"] = mustQueries

	// 执行搜索
	queryJSON, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("查询序列化失败: %w", err)
	}

	result, err := s.esClient.SearchDocuments(ctx, string(queryJSON))
	if err != nil {
		return nil, fmt.Errorf("ES搜索失败: %w", err)
	}

	// 解析结果
	defer result.Body.Close()

	var searchResult map[string]interface{}
	if err := json.NewDecoder(result.Body).Decode(&searchResult); err != nil {
		return nil, fmt.Errorf("解析搜索结果失败: %w", err)
	}

	alerts := make([]models.Alert, 0)
	hits := searchResult["hits"].(map[string]interface{})["hits"].([]interface{})

	for _, hit := range hits {
		source := hit.(map[string]interface{})["_source"]
		var alert models.Alert
		if sourceBytes, err := json.Marshal(source); err == nil {
			if err := json.Unmarshal(sourceBytes, &alert); err == nil {
				alerts = append(alerts, alert)
			}
		}
	}

	total := int64(searchResult["hits"].(map[string]interface{})["total"].(map[string]interface{})["value"].(float64))

	return &AlertListResponse{
		Alerts: alerts,
		Total:  total,
		Page:   req.Page,
		Size:   req.PageSize,
	}, nil
}

// searchAlertsWithDB 使用数据库搜索
func (s *AlertService) searchAlertsWithDB(ctx context.Context, req SearchAlertRequest) (*AlertListResponse, error) {
	var alerts []models.Alert
	var total int64

	query := s.db.WithContext(ctx).Model(&models.Alert{})

	// 添加文本搜索条件
	if req.Query != "" {
		searchPattern := "%" + req.Query + "%"
		query = query.Where(
			"signature LIKE ? OR category LIKE ? OR src_ip LIKE ? OR dest_ip LIKE ?",
			searchPattern, searchPattern, searchPattern, searchPattern,
		)
	}

	// 添加时间范围
	if req.StartTime != nil {
		query = query.Where("timestamp >= ?", req.StartTime)
	}
	if req.EndTime != nil {
		query = query.Where("timestamp <= ?", req.EndTime)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("获取搜索结果总数失败: %w", err)
	}

	// 应用分页和排序
	offset := (req.Page - 1) * req.PageSize
	if err := query.Order("timestamp DESC").Limit(req.PageSize).Offset(offset).Find(&alerts).Error; err != nil {
		return nil, fmt.Errorf("搜索告警失败: %w", err)
	}

	return &AlertListResponse{
		Alerts: alerts,
		Total:  total,
		Page:   req.Page,
		Size:   req.PageSize,
	}, nil
}

// GetAlertStatistics 获取告警统计
func (s *AlertService) GetAlertStatistics(ctx context.Context, timeRange string) (*AlertStatistics, error) {
	// 如果有ES客户端，使用ES查询
	if s.esClient != nil {
		return s.getAlertStatisticsFromES(ctx, timeRange)
	}

	// 否则使用数据库查询
	return s.getAlertStatisticsFromDB(ctx, timeRange)
}

// getAlertStatisticsFromES 从ES获取告警统计
func (s *AlertService) getAlertStatisticsFromES(ctx context.Context, timeRange string) (*AlertStatistics, error) {
	var stats AlertStatistics

	// 解析时间范围
	startTime := s.parseTimeRange(timeRange)
	endTime := time.Now()

	// 构建ES查询
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": startTime.UnixMilli(),
								"lte": endTime.UnixMilli(),
							},
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"severity_breakdown": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "alert.severity.keyword",
					"size":  10,
				},
			},
			"category_breakdown": map[string]interface{}{
				"terms": map[string]interface{}{
					"field": "alert.category.keyword",
					"size":  10,
				},
			},
		},
		"size": 0,
	}

	queryJSON, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("查询序列化失败: %w", err)
	}

	// 执行ES查询
	result, err := s.esClient.SearchDocuments(ctx, string(queryJSON))
	if err != nil {
		return nil, fmt.Errorf("ES查询失败: %w", err)
	}
	defer result.Body.Close()

	var searchResult map[string]interface{}
	if err := json.NewDecoder(result.Body).Decode(&searchResult); err != nil {
		return nil, fmt.Errorf("解析搜索结果失败: %w", err)
	}

	// 解析总数
	hits := searchResult["hits"].(map[string]interface{})
	stats.TotalAlerts = int64(hits["total"].(map[string]interface{})["value"].(float64))

	// 解析聚合结果
	aggs := searchResult["aggregations"].(map[string]interface{})

	// 解析严重程度统计
	stats.BySeverity = make(map[int]int64)
	if severityAgg, ok := aggs["severity_breakdown"].(map[string]interface{}); ok {
		if buckets, ok := severityAgg["buckets"].([]interface{}); ok {
			for _, bucket := range buckets {
				b := bucket.(map[string]interface{})
				severityStr := b["key"].(string)
				count := int64(b["doc_count"].(float64))

				// 映射严重程度名称到数字
				severity := s.mapSeverityToInt(severityStr)
				stats.BySeverity[severity] = count
			}
		}
	}

	// 解析类别统计
	stats.ByCategory = make(map[string]int64)
	if categoryAgg, ok := aggs["category_breakdown"].(map[string]interface{}); ok {
		if buckets, ok := categoryAgg["buckets"].([]interface{}); ok {
			for _, bucket := range buckets {
				b := bucket.(map[string]interface{})
				category := b["key"].(string)
				count := int64(b["doc_count"].(float64))
				stats.ByCategory[category] = count
			}
		}
	}

	// 状态统计暂时使用数据库（ES中没有处理状态）
	stats.ByStatus = make(map[models.AlertStatus]int64)
	stats.ByStatus[models.AlertStatusNew] = stats.TotalAlerts // 假设都是新告警

	return &stats, nil
}

// getAlertStatisticsFromDB 从数据库获取告警统计
func (s *AlertService) getAlertStatisticsFromDB(ctx context.Context, timeRange string) (*AlertStatistics, error) {
	var stats AlertStatistics

	// 解析时间范围
	startTime := s.parseTimeRange(timeRange)

	query := s.db.WithContext(ctx).Model(&models.Alert{}).Where("timestamp >= ?", startTime)

	// 总告警数
	if err := query.Count(&stats.TotalAlerts).Error; err != nil {
		return nil, fmt.Errorf("获取总告警数失败: %w", err)
	}

	// 按严重程度分组
	var severityStats []struct {
		Severity int   `json:"severity"`
		Count    int64 `json:"count"`
	}
	if err := query.Select("severity, count(*) as count").Group("severity").Scan(&severityStats).Error; err != nil {
		return nil, fmt.Errorf("获取严重程度统计失败: %w", err)
	}

	stats.BySeverity = make(map[int]int64)
	for _, stat := range severityStats {
		stats.BySeverity[stat.Severity] = stat.Count
	}

	// 按类别分组
	var categoryStats []struct {
		Category string `json:"category"`
		Count    int64  `json:"count"`
	}
	if err := query.Select("category, count(*) as count").Group("category").Limit(10).Scan(&categoryStats).Error; err != nil {
		return nil, fmt.Errorf("获取类别统计失败: %w", err)
	}

	stats.ByCategory = make(map[string]int64)
	for _, stat := range categoryStats {
		stats.ByCategory[stat.Category] = stat.Count
	}

	// 按状态分组
	var statusStats []struct {
		Status models.AlertStatus `json:"status"`
		Count  int64              `json:"count"`
	}
	if err := query.Select("status, count(*) as count").Group("status").Scan(&statusStats).Error; err != nil {
		return nil, fmt.Errorf("获取状态统计失败: %w", err)
	}

	stats.ByStatus = make(map[models.AlertStatus]int64)
	for _, stat := range statusStats {
		stats.ByStatus[stat.Status] = stat.Count
	}

	return &stats, nil
}

// Update 更新告警
func (s *AlertService) Update(ctx context.Context, id string, updateData map[string]interface{}) error {
	if err := s.db.WithContext(ctx).Model(&models.Alert{}).Where("id = ?", id).Updates(updateData).Error; err != nil {
		return fmt.Errorf("更新告警失败: %w", err)
	}
	return nil
}

// GetStatistics 获取统计数据
func (s *AlertService) GetStatistics(ctx context.Context, timeRange, groupBy string) (map[string]interface{}, error) {
	stats, err := s.GetAlertStatistics(ctx, timeRange)
	if err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"total_alerts": stats.TotalAlerts,
		"by_severity":  stats.BySeverity,
		"by_category":  stats.ByCategory,
		"by_status":    stats.ByStatus,
	}

	return result, nil
}

// ExportAlerts 导出告警
func (s *AlertService) ExportAlerts(ctx context.Context, filters map[string]interface{}) ([]map[string]interface{}, error) {
	var alerts []models.Alert
	query := s.db.WithContext(ctx).Model(&models.Alert{})

	// 应用过滤条件
	if timeRange, ok := filters["time_range"].(string); ok && timeRange != "" {
		var startTime time.Time
		switch timeRange {
		case "1h":
			startTime = time.Now().Add(-1 * time.Hour)
		case "24h":
			startTime = time.Now().Add(-24 * time.Hour)
		case "7d":
			startTime = time.Now().Add(-7 * 24 * time.Hour)
		case "30d":
			startTime = time.Now().Add(-30 * 24 * time.Hour)
		default:
			startTime = time.Now().Add(-24 * time.Hour)
		}
		query = query.Where("timestamp >= ?", startTime)
	}

	if severity, ok := filters["severity"].(string); ok && severity != "" {
		query = query.Where("severity = ?", severity)
	}

	if status, ok := filters["status"].(string); ok && status != "" {
		query = query.Where("status = ?", status)
	}

	// 限制导出数量
	query = query.Limit(10000).Order("timestamp DESC")

	if err := query.Find(&alerts).Error; err != nil {
		return nil, fmt.Errorf("导出告警数据失败: %w", err)
	}

	// 转换为map格式
	result := make([]map[string]interface{}, len(alerts))
	for i, alert := range alerts {
		result[i] = map[string]interface{}{
			"id":             alert.ID,
			"timestamp":      alert.Timestamp.Format("2006-01-02 15:04:05"),
			"source_ip":      alert.SrcIP,
			"destination_ip": alert.DestIP,
			"alert_type":     alert.Category,
			"severity":       alert.Severity,
			"message":        alert.Signature,
			"status":         alert.Status,
		}
	}

	return result, nil
}

// BatchHandle 批量处理告警
func (s *AlertService) BatchHandle(ctx context.Context, alertIDs []string, action string, updateData map[string]interface{}) (*BatchHandleResult, error) {
	result := &BatchHandleResult{
		SuccessCount: 0,
		FailedCount:  0,
		Errors:       []string{},
	}

	for _, id := range alertIDs {
		if err := s.Update(ctx, id, updateData); err != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, fmt.Sprintf("更新告警 %s 失败: %v", id, err))
		} else {
			result.SuccessCount++
		}
	}

	return result, nil
}

// GetAlertTrend 获取告警趋势
func (s *AlertService) GetAlertTrend(ctx context.Context, timeRange, interval string) (map[string]interface{}, error) {
	// 如果有ES客户端，使用ES查询
	if s.esClient != nil {
		return s.getAlertTrendFromES(ctx, timeRange, interval)
	}

	// 否则使用数据库查询
	return s.getAlertTrendFromDB(ctx, timeRange, interval)
}

// getAlertTrendFromES 从ES获取告警趋势
func (s *AlertService) getAlertTrendFromES(ctx context.Context, timeRange, interval string) (map[string]interface{}, error) {
	startTime := s.parseTimeRange(timeRange)
	endTime := time.Now()

	// 根据时间范围确定聚合间隔
	var esInterval string
	switch timeRange {
	case "24h":
		esInterval = "1h"
	case "7d":
		esInterval = "1d"
	case "30d":
		esInterval = "1d"
	default:
		esInterval = "1h"
	}

	// 构建ES查询
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{
					{
						"range": map[string]interface{}{
							"@timestamp": map[string]interface{}{
								"gte": startTime.UnixMilli(),
								"lte": endTime.UnixMilli(),
							},
						},
					},
				},
			},
		},
		"aggs": map[string]interface{}{
			"alert_trend": map[string]interface{}{
				"date_histogram": map[string]interface{}{
					"field":             "@timestamp",
					"calendar_interval": esInterval,
					"format":            "yyyy-MM-dd HH:mm:ss",
				},
				"aggs": map[string]interface{}{
					"severity_breakdown": map[string]interface{}{
						"terms": map[string]interface{}{
							"field": "alert.severity.keyword",
							"size":  10,
						},
					},
				},
			},
		},
		"size": 0,
	}

	queryJSON, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("查询序列化失败: %w", err)
	}

	// 执行ES查询
	result, err := s.esClient.SearchDocuments(ctx, string(queryJSON))
	if err != nil {
		return nil, fmt.Errorf("ES查询失败: %w", err)
	}
	defer result.Body.Close()

	var searchResult map[string]interface{}
	if err := json.NewDecoder(result.Body).Decode(&searchResult); err != nil {
		return nil, fmt.Errorf("解析搜索结果失败: %w", err)
	}

	// 解析聚合结果
	aggs := searchResult["aggregations"].(map[string]interface{})
	trendAgg := aggs["alert_trend"].(map[string]interface{})
	buckets := trendAgg["buckets"].([]interface{})

	var timeLabels []string
	var highAlerts []int
	var mediumAlerts []int
	var lowAlerts []int

	for _, bucket := range buckets {
		b := bucket.(map[string]interface{})
		timeLabel := b["key_as_string"].(string)
		timeLabels = append(timeLabels, s.formatTimeLabel(timeLabel, timeRange))

		// 初始化计数
		high, medium, low := 0, 0, 0

		// 解析严重程度分组
		if severityAgg, ok := b["severity_breakdown"].(map[string]interface{}); ok {
			if severityBuckets, ok := severityAgg["buckets"].([]interface{}); ok {
				for _, severityBucket := range severityBuckets {
					sb := severityBucket.(map[string]interface{})
					severityStr := sb["key"].(string)
					count := int(sb["doc_count"].(float64))

					switch strings.ToLower(severityStr) {
					case "high", "高", "1":
						high = count
					case "medium", "中", "2":
						medium = count
					case "low", "低", "3":
						low = count
					}
				}
			}
		}

		highAlerts = append(highAlerts, high)
		mediumAlerts = append(mediumAlerts, medium)
		lowAlerts = append(lowAlerts, low)
	}

	return map[string]interface{}{
		"timeLabels":   timeLabels,
		"highAlerts":   highAlerts,
		"mediumAlerts": mediumAlerts,
		"lowAlerts":    lowAlerts,
	}, nil
}

// getAlertTrendFromDB 从数据库获取告警趋势
func (s *AlertService) getAlertTrendFromDB(ctx context.Context, timeRange, interval string) (map[string]interface{}, error) {
	// 解析时间范围
	var startTime time.Time
	var timeLabels []string
	var dataPoints int

	switch timeRange {
	case "24h":
		startTime = time.Now().Add(-24 * time.Hour)
		dataPoints = 24
		for i := 23; i >= 0; i-- {
			timeLabels = append(timeLabels, time.Now().Add(-time.Duration(i)*time.Hour).Format("15:04"))
		}
	case "7d":
		startTime = time.Now().Add(-7 * 24 * time.Hour)
		dataPoints = 7
		for i := 6; i >= 0; i-- {
			timeLabels = append(timeLabels, time.Now().Add(-time.Duration(i)*24*time.Hour).Format("01-02"))
		}
	case "30d":
		startTime = time.Now().Add(-30 * 24 * time.Hour)
		dataPoints = 30
		for i := 29; i >= 0; i-- {
			timeLabels = append(timeLabels, time.Now().Add(-time.Duration(i)*24*time.Hour).Format("01-02"))
		}
	default:
		startTime = time.Now().Add(-24 * time.Hour)
		dataPoints = 24
		for i := 23; i >= 0; i-- {
			timeLabels = append(timeLabels, time.Now().Add(-time.Duration(i)*time.Hour).Format("15:04"))
		}
	}

	// 查询趋势数据
	var trendData []struct {
		TimePoint string `json:"time_point"`
		Severity  int    `json:"severity"`
		Count     int64  `json:"count"`
	}

	var timeFormat string
	switch timeRange {
	case "24h":
		timeFormat = "DATE_FORMAT(timestamp, '%H:00')"
	case "7d":
		timeFormat = "DATE_FORMAT(timestamp, '%m-%d')"
	case "30d":
		timeFormat = "DATE_FORMAT(timestamp, '%m-%d')"
	default:
		timeFormat = "DATE_FORMAT(timestamp, '%H:00')"
	}

	query := fmt.Sprintf(`
		SELECT %s as time_point, severity, COUNT(*) as count 
		FROM alerts 
		WHERE timestamp >= ? 
		GROUP BY time_point, severity 
		ORDER BY time_point, severity
	`, timeFormat)

	if err := s.db.WithContext(ctx).Raw(query, startTime).Scan(&trendData).Error; err != nil {
		return nil, fmt.Errorf("获取趋势数据失败: %w", err)
	}

	// 组织数据
	highAlerts := make([]int, dataPoints)
	mediumAlerts := make([]int, dataPoints)
	lowAlerts := make([]int, dataPoints)

	for _, data := range trendData {
		// 找到对应的时间点索引
		for i, label := range timeLabels {
			if data.TimePoint == label {
				switch data.Severity {
				case 1: // 高危
					highAlerts[i] = int(data.Count)
				case 2: // 中危
					mediumAlerts[i] = int(data.Count)
				case 3: // 低危
					lowAlerts[i] = int(data.Count)
				}
				break
			}
		}
	}

	return map[string]interface{}{
		"timeLabels":   timeLabels,
		"highAlerts":   highAlerts,
		"mediumAlerts": mediumAlerts,
		"lowAlerts":    lowAlerts,
	}, nil
}

// GetSourceIPStats 获取源IP统计
func (s *AlertService) GetSourceIPStats(ctx context.Context, timeRange string, limit int) ([]map[string]interface{}, error) {
	var startTime time.Time
	switch timeRange {
	case "1h":
		startTime = time.Now().Add(-1 * time.Hour)
	case "24h":
		startTime = time.Now().Add(-24 * time.Hour)
	case "7d":
		startTime = time.Now().Add(-7 * 24 * time.Hour)
	default:
		startTime = time.Now().Add(-24 * time.Hour)
	}

	var stats []struct {
		SrcIP    string `json:"src_ip"`
		Count    int64  `json:"count"`
		Severity int    `json:"avg_severity"`
	}

	query := `
		SELECT src_ip, COUNT(*) as count, AVG(severity) as avg_severity 
		FROM alerts 
		WHERE timestamp >= ? 
		GROUP BY src_ip 
		ORDER BY count DESC 
		LIMIT ?
	`

	if err := s.db.WithContext(ctx).Raw(query, startTime, limit).Scan(&stats).Error; err != nil {
		return nil, fmt.Errorf("获取源IP统计失败: %w", err)
	}

	result := make([]map[string]interface{}, len(stats))
	for i, stat := range stats {
		result[i] = map[string]interface{}{
			"ip":       stat.SrcIP,
			"count":    stat.Count,
			"severity": stat.Severity,
		}
	}

	return result, nil
}

// GetDestIPStats 获取目标IP统计
func (s *AlertService) GetDestIPStats(ctx context.Context, timeRange string, limit int) ([]map[string]interface{}, error) {
	var startTime time.Time
	switch timeRange {
	case "1h":
		startTime = time.Now().Add(-1 * time.Hour)
	case "24h":
		startTime = time.Now().Add(-24 * time.Hour)
	case "7d":
		startTime = time.Now().Add(-7 * 24 * time.Hour)
	default:
		startTime = time.Now().Add(-24 * time.Hour)
	}

	var stats []struct {
		DestIP string `json:"dest_ip"`
		Count  int64  `json:"count"`
		Type   string `json:"type"`
	}

	query := `
		SELECT dest_ip, COUNT(*) as count, 
		       CASE 
		           WHEN dest_ip LIKE '8.8.%' OR dest_ip LIKE '1.1.%' THEN 'DNS'
		           WHEN dest_ip LIKE '10.%' OR dest_ip LIKE '192.168.%' OR dest_ip LIKE '172.16.%' THEN 'Internal'
		           ELSE 'External'
		       END as type
		FROM alerts 
		WHERE timestamp >= ? 
		GROUP BY dest_ip 
		ORDER BY count DESC 
		LIMIT ?
	`

	if err := s.db.WithContext(ctx).Raw(query, startTime, limit).Scan(&stats).Error; err != nil {
		return nil, fmt.Errorf("获取目标IP统计失败: %w", err)
	}

	result := make([]map[string]interface{}, len(stats))
	for i, stat := range stats {
		result[i] = map[string]interface{}{
			"ip":    stat.DestIP,
			"count": stat.Count,
			"type":  stat.Type,
		}
	}

	return result, nil
}

// GetCategoryStats 获取分类统计
func (s *AlertService) GetCategoryStats(ctx context.Context, timeRange string) ([]map[string]interface{}, error) {
	var startTime time.Time
	switch timeRange {
	case "1h":
		startTime = time.Now().Add(-1 * time.Hour)
	case "24h":
		startTime = time.Now().Add(-24 * time.Hour)
	case "7d":
		startTime = time.Now().Add(-7 * 24 * time.Hour)
	default:
		startTime = time.Now().Add(-24 * time.Hour)
	}

	var stats []struct {
		Category string `json:"category"`
		Count    int64  `json:"count"`
	}

	query := `
		SELECT category, COUNT(*) as count 
		FROM alerts 
		WHERE timestamp >= ? 
		GROUP BY category 
		ORDER BY count DESC 
		LIMIT 10
	`

	if err := s.db.WithContext(ctx).Raw(query, startTime).Scan(&stats).Error; err != nil {
		return nil, fmt.Errorf("获取分类统计失败: %w", err)
	}

	// 计算总数以计算百分比
	var total int64
	for _, stat := range stats {
		total += stat.Count
	}

	result := make([]map[string]interface{}, len(stats))
	for i, stat := range stats {
		percentage := float64(stat.Count) / float64(total) * 100
		result[i] = map[string]interface{}{
			"category":   stat.Category,
			"count":      stat.Count,
			"percentage": percentage,
		}
	}

	return result, nil
}

// BatchHandleResult 批量处理结果
type BatchHandleResult struct {
	SuccessCount int      `json:"success_count"`
	FailedCount  int      `json:"failed_count"`
	Errors       []string `json:"errors"`
}

// convertESSourceToAlert 转换ES源数据到Alert模型
func (s *AlertService) convertESSourceToAlert(id string, source map[string]interface{}) models.Alert {
	alert := models.Alert{}
	alert.ID = id // 使用BaseModel中的ID字段

	// 解析时间戳
	if timestamp, ok := source["@timestamp"]; ok {
		alert.Timestamp = s.parseESTimestamp(timestamp)
	}

	// 基本字段
	if srcIP, ok := source["src_ip"].(string); ok {
		alert.SrcIP = srcIP
	}
	if destIP, ok := source["dest_ip"].(string); ok {
		alert.DestIP = destIP
	}
	if srcPort, ok := source["src_port"].(float64); ok {
		alert.SrcPort = int(srcPort)
	}
	if destPort, ok := source["dest_port"].(float64); ok {
		alert.DestPort = int(destPort)
	}
	if protocol, ok := source["proto"].(string); ok {
		alert.Protocol = protocol
	}

	// 解析alert字段
	if alertData, ok := source["alert"].(map[string]interface{}); ok {
		if signature, ok := alertData["signature"].(string); ok {
			alert.Signature = signature
		}
		if category, ok := alertData["category"].(string); ok {
			alert.Category = category
		}
		if severity, ok := alertData["severity"]; ok {
			alert.Severity = s.convertSeverityToInt(severity)
		}
		if sid, ok := alertData["signature_id"].(float64); ok {
			alert.Sid = int(sid)
		}
		if gid, ok := alertData["gid"].(float64); ok {
			alert.GID = int(gid)
		}
		if action, ok := alertData["action"].(string); ok {
			alert.Action = action
		}
	}

	// 设置默认状态
	alert.Status = models.AlertStatusNew

	return alert
}

// parseESTimestamp 解析ES时间戳
func (s *AlertService) parseESTimestamp(timestamp interface{}) time.Time {
	switch t := timestamp.(type) {
	case string:
		// 尝试解析ISO格式时间
		if parsedTime, err := time.Parse(time.RFC3339, t); err == nil {
			return parsedTime
		}
		// 尝试解析ES标准格式
		if parsedTime, err := time.Parse("2006-01-02T15:04:05.000Z", t); err == nil {
			return parsedTime
		}
		// 如果解析失败，返回当前时间
		logger.Warn("时间戳解析失败", logger.String("timestamp", t))
		return time.Now()
	case float64:
		// Unix毫秒时间戳
		return time.UnixMilli(int64(t))
	default:
		return time.Now()
	}
}

// convertSeverityToInt 转换严重程度到整数
func (s *AlertService) convertSeverityToInt(severity interface{}) int {
	switch s := severity.(type) {
	case float64:
		return int(s)
	case string:
		switch strings.ToLower(s) {
		case "high", "高", "1":
			return 1
		case "medium", "中", "2":
			return 2
		case "low", "低", "3":
			return 3
		default:
			return 2 // 默认中等
		}
	default:
		return 2 // 默认中等
	}
}

// logOperation 记录操作日志
func (s *AlertService) logOperation(ctx context.Context, userID, operation, description string) {
	log := models.OperationLog{
		UserID:      userID,
		Method:      "POST",
		Path:        "/api/v1/alerts/process",
		IP:          "", // 从context获取
		UserAgent:   "", // 从context获取
		RequestBody: description,
		StatusCode:  200,
		Duration:    0,
	}

	if err := s.db.WithContext(ctx).Create(&log).Error; err != nil {
		logger.Error("记录操作日志失败", logger.Err(err))
	}
}

// 请求和响应结构体定义
type AlertFilter struct {
	StartTime      *time.Time         `json:"start_time"`
	EndTime        *time.Time         `json:"end_time"`
	SrcIP          string             `json:"src_ip"`
	DestIP         string             `json:"dest_ip"`
	Category       string             `json:"category"`
	Severity       int                `json:"severity"`
	Status         models.AlertStatus `json:"status"`
	MinThreatLevel int                `json:"min_threat_level"`
	Page           int                `json:"page"`
	PageSize       int                `json:"page_size"`
}

type AlertListResponse struct {
	Alerts []models.Alert `json:"alerts"`
	Total  int64          `json:"total"`
	Page   int            `json:"page"`
	Size   int            `json:"size"`
}

type ProcessAlertRequest struct {
	Status      models.AlertStatus `json:"status" validate:"required"`
	ProcessedBy string             `json:"processed_by" validate:"required"`
	Notes       string             `json:"notes"`
}

type SearchAlertRequest struct {
	Query     string     `json:"query"`
	StartTime *time.Time `json:"start_time"`
	EndTime   *time.Time `json:"end_time"`
	Page      int        `json:"page"`
	PageSize  int        `json:"page_size"`
}

type AlertStatistics struct {
	TotalAlerts int64                        `json:"total_alerts"`
	BySeverity  map[int]int64                `json:"by_severity"`
	ByCategory  map[string]int64             `json:"by_category"`
	ByStatus    map[models.AlertStatus]int64 `json:"by_status"`
}

// 辅助方法

// parseTimeRange 解析时间范围
func (s *AlertService) parseTimeRange(timeRange string) time.Time {
	switch timeRange {
	case "1h":
		return time.Now().Add(-1 * time.Hour)
	case "24h":
		return time.Now().Add(-24 * time.Hour)
	case "7d":
		return time.Now().Add(-7 * 24 * time.Hour)
	case "30d":
		return time.Now().Add(-30 * 24 * time.Hour)
	default:
		return time.Now().Add(-24 * time.Hour)
	}
}

// mapSeverityToInt 映射严重程度字符串到数字
func (s *AlertService) mapSeverityToInt(severityStr string) int {
	switch strings.ToLower(severityStr) {
	case "high", "高", "1":
		return 1
	case "medium", "中", "2":
		return 2
	case "low", "低", "3":
		return 3
	default:
		return 2 // 默认中危
	}
}

// formatTimeLabel 格式化时间标签
func (s *AlertService) formatTimeLabel(timeLabel string, timeRange string) string {
	// 解析ES返回的时间字符串
	t, err := time.Parse("2006-01-02 15:04:05", timeLabel)
	if err != nil {
		return timeLabel
	}

	switch timeRange {
	case "24h":
		return t.Format("15:04")
	case "7d", "30d":
		return t.Format("01-02")
	default:
		return t.Format("15:04")
	}
}

// checkIndexExists 检查ES索引是否存在
func (s *AlertService) checkIndexExists(ctx context.Context) bool {
	if s.esClient == nil {
		return false
	}

	// 简单检查：尝试执行一个基本查询
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"match_all": map[string]interface{}{},
		},
		"size": 0,
	}

	queryJSON, err := json.Marshal(query)
	if err != nil {
		return false
	}

	result, err := s.esClient.SearchDocuments(ctx, string(queryJSON))
	if err != nil {
		logger.Warn("ES索引检查失败", logger.Err(err))
		return false
	}
	defer result.Body.Close()

	return result.StatusCode == 200
}
