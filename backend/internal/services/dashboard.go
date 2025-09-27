package services

import (
	"context"
	"encoding/json"
	"fmt"

	"netwatch/internal/ai"
	"netwatch/internal/ml"
	"netwatch/internal/models"
	"netwatch/internal/threatintel"
	"netwatch/pkg/elasticsearch"

	"gorm.io/gorm"
)

// DashboardService 仪表板服务
type DashboardService struct {
	db       *gorm.DB
	esClient *elasticsearch.Client
}

// NewDashboardService 创建仪表板服务
func NewDashboardService(db *gorm.DB, esClient *elasticsearch.Client) *DashboardService {
	return &DashboardService{
		db:       db,
		esClient: esClient,
	}
}

// GetOverview 获取概览信息
func (s *DashboardService) GetOverview(ctx context.Context) (map[string]interface{}, error) {
	overview := make(map[string]interface{})

	// 获取告警统计
	var totalAlerts int64
	var newAlerts int64
	var processingAlerts int64
	var resolvedAlerts int64

	if err := s.db.WithContext(ctx).Model(&models.Alert{}).Count(&totalAlerts).Error; err != nil {
		return nil, fmt.Errorf("获取告警总数失败: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&models.Alert{}).Where("status = ?", models.AlertStatusNew).Count(&newAlerts).Error; err != nil {
		return nil, fmt.Errorf("获取新告警数失败: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&models.Alert{}).Where("status = ?", models.AlertStatusProcessing).Count(&processingAlerts).Error; err != nil {
		return nil, fmt.Errorf("获取处理中告警数失败: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&models.Alert{}).Where("status = ?", models.AlertStatusResolved).Count(&resolvedAlerts).Error; err != nil {
		return nil, fmt.Errorf("获取已解决告警数失败: %w", err)
	}

	// 获取节点统计
	var totalNodes int64
	var onlineNodes int64
	var offlineNodes int64

	if err := s.db.WithContext(ctx).Model(&models.Node{}).Count(&totalNodes).Error; err != nil {
		return nil, fmt.Errorf("获取节点总数失败: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&models.Node{}).Where("status = ?", models.NodeStatusOnline).Count(&onlineNodes).Error; err != nil {
		return nil, fmt.Errorf("获取在线节点数失败: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&models.Node{}).Where("status = ?", models.NodeStatusOffline).Count(&offlineNodes).Error; err != nil {
		return nil, fmt.Errorf("获取离线节点数失败: %w", err)
	}

	// 获取规则统计
	var totalRules int64
	var activeRules int64

	if err := s.db.WithContext(ctx).Model(&models.Rule{}).Count(&totalRules).Error; err != nil {
		return nil, fmt.Errorf("获取规则总数失败: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&models.Rule{}).Where("status = ? AND enabled = ?", models.RuleStatusActive, true).Count(&activeRules).Error; err != nil {
		return nil, fmt.Errorf("获取活跃规则数失败: %w", err)
	}

	// 获取用户统计
	var totalUsers int64
	var activeUsers int64

	if err := s.db.WithContext(ctx).Model(&models.User{}).Count(&totalUsers).Error; err != nil {
		return nil, fmt.Errorf("获取用户总数失败: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&models.User{}).Where("status = ?", models.UserStatusActive).Count(&activeUsers).Error; err != nil {
		return nil, fmt.Errorf("获取活跃用户数失败: %w", err)
	}

	overview["alerts"] = map[string]interface{}{
		"total":      totalAlerts,
		"new":        newAlerts,
		"processing": processingAlerts,
		"resolved":   resolvedAlerts,
	}

	overview["nodes"] = map[string]interface{}{
		"total":   totalNodes,
		"online":  onlineNodes,
		"offline": offlineNodes,
	}

	overview["rules"] = map[string]interface{}{
		"total":  totalRules,
		"active": activeRules,
	}

	overview["users"] = map[string]interface{}{
		"total":  totalUsers,
		"active": activeUsers,
	}

	return overview, nil
}

// GetStatistics 获取详细统计信息
func (s *DashboardService) GetStatistics(ctx context.Context, timeRange string) (map[string]interface{}, error) {
	statistics := make(map[string]interface{})

	// 根据时间范围获取告警趋势
	alertTrends, err := s.getAlertTrends(ctx, timeRange)
	if err != nil {
		return nil, fmt.Errorf("获取告警趋势失败: %w", err)
	}
	statistics["alert_trends"] = alertTrends

	// 获取告警严重性分布
	severityDistribution, err := s.getAlertSeverityDistribution(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取告警严重性分布失败: %w", err)
	}
	statistics["severity_distribution"] = severityDistribution

	// 获取告警分类分布
	categoryDistribution, err := s.getAlertCategoryDistribution(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取告警分类分布失败: %w", err)
	}
	statistics["category_distribution"] = categoryDistribution

	// 获取top攻击源IP
	topAttackIPs, err := s.getTopAttackIPs(ctx, 10)
	if err != nil {
		return nil, fmt.Errorf("获取top攻击源IP失败: %w", err)
	}
	statistics["top_attack_ips"] = topAttackIPs

	// 获取top攻击目标IP
	topTargetIPs, err := s.getTopTargetIPs(ctx, 10)
	if err != nil {
		return nil, fmt.Errorf("获取top攻击目标IP失败: %w", err)
	}
	statistics["top_target_ips"] = topTargetIPs

	return statistics, nil
}

// GetTrends 获取趋势数据
func (s *DashboardService) GetTrends(ctx context.Context, timeRange string) (map[string]interface{}, error) {
	trends := make(map[string]interface{})

	// 获取告警趋势
	alertTrends, err := s.getAlertTrends(ctx, timeRange)
	if err != nil {
		return nil, fmt.Errorf("获取告警趋势失败: %w", err)
	}
	trends["alerts"] = alertTrends

	// 获取节点状态趋势
	nodeTrends, err := s.getNodeTrends(ctx, timeRange)
	if err != nil {
		return nil, fmt.Errorf("获取节点趋势失败: %w", err)
	}
	trends["nodes"] = nodeTrends

	return trends, nil
}

// GetThreatLandscape 获取威胁态势
func (s *DashboardService) GetThreatLandscape(ctx context.Context) (map[string]interface{}, error) {
	landscape := make(map[string]interface{})

	// 获取威胁等级分布
	threatLevelDistribution, err := s.getThreatLevelDistribution(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取威胁等级分布失败: %w", err)
	}
	landscape["threat_level_distribution"] = threatLevelDistribution

	// 获取异常检测结果
	anomalyStats, err := s.getAnomalyStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取异常统计失败: %w", err)
	}
	landscape["anomaly_stats"] = anomalyStats

	// 获取威胁情报匹配统计
	threatIntelStats, err := s.getThreatIntelStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取威胁情报统计失败: %w", err)
	}
	landscape["threat_intel_stats"] = threatIntelStats

	return landscape, nil
}

// 私有方法：获取告警趋势
func (s *DashboardService) getAlertTrends(ctx context.Context, timeRange string) ([]map[string]interface{}, error) {
	// 根据时间范围构建查询
	var trends []struct {
		Date  string `json:"date"`
		Count int64  `json:"count"`
	}

	// 这里简化实现，实际项目中应该根据timeRange动态构建查询
	query := `
		SELECT DATE(timestamp) as date, COUNT(*) as count 
		FROM alerts 
		WHERE timestamp >= DATE_SUB(NOW(), INTERVAL 7 DAY) 
		GROUP BY DATE(timestamp) 
		ORDER BY date
	`

	if err := s.db.WithContext(ctx).Raw(query).Find(&trends).Error; err != nil {
		return nil, fmt.Errorf("查询告警趋势失败: %w", err)
	}

	// 转换为map格式
	result := make([]map[string]interface{}, len(trends))
	for i, trend := range trends {
		result[i] = map[string]interface{}{
			"date":  trend.Date,
			"count": trend.Count,
		}
	}

	return result, nil
}

// 私有方法：获取告警严重性分布
func (s *DashboardService) getAlertSeverityDistribution(ctx context.Context) ([]map[string]interface{}, error) {
	var distribution []struct {
		Severity int   `json:"severity"`
		Count    int64 `json:"count"`
	}

	if err := s.db.WithContext(ctx).Model(&models.Alert{}).
		Select("severity, COUNT(*) as count").
		Group("severity").
		Find(&distribution).Error; err != nil {
		return nil, fmt.Errorf("查询告警严重性分布失败: %w", err)
	}

	result := make([]map[string]interface{}, len(distribution))
	for i, dist := range distribution {
		result[i] = map[string]interface{}{
			"severity": dist.Severity,
			"count":    dist.Count,
		}
	}

	return result, nil
}

// 私有方法：获取告警分类分布
func (s *DashboardService) getAlertCategoryDistribution(ctx context.Context) ([]map[string]interface{}, error) {
	var distribution []struct {
		Category string `json:"category"`
		Count    int64  `json:"count"`
	}

	if err := s.db.WithContext(ctx).Model(&models.Alert{}).
		Select("category, COUNT(*) as count").
		Group("category").
		Find(&distribution).Error; err != nil {
		return nil, fmt.Errorf("查询告警分类分布失败: %w", err)
	}

	result := make([]map[string]interface{}, len(distribution))
	for i, dist := range distribution {
		result[i] = map[string]interface{}{
			"category": dist.Category,
			"count":    dist.Count,
		}
	}

	return result, nil
}

// 私有方法：获取top攻击源IP
func (s *DashboardService) getTopAttackIPs(ctx context.Context, limit int) ([]map[string]interface{}, error) {
	var topIPs []struct {
		SrcIP string `json:"src_ip"`
		Count int64  `json:"count"`
	}

	if err := s.db.WithContext(ctx).Model(&models.Alert{}).
		Select("src_ip, COUNT(*) as count").
		Group("src_ip").
		Order("count DESC").
		Limit(limit).
		Find(&topIPs).Error; err != nil {
		return nil, fmt.Errorf("查询top攻击源IP失败: %w", err)
	}

	result := make([]map[string]interface{}, len(topIPs))
	for i, ip := range topIPs {
		result[i] = map[string]interface{}{
			"src_ip": ip.SrcIP,
			"count":  ip.Count,
		}
	}

	return result, nil
}

// 私有方法：获取top攻击目标IP
func (s *DashboardService) getTopTargetIPs(ctx context.Context, limit int) ([]map[string]interface{}, error) {
	var topIPs []struct {
		DestIP string `json:"dest_ip"`
		Count  int64  `json:"count"`
	}

	if err := s.db.WithContext(ctx).Model(&models.Alert{}).
		Select("dest_ip, COUNT(*) as count").
		Group("dest_ip").
		Order("count DESC").
		Limit(limit).
		Find(&topIPs).Error; err != nil {
		return nil, fmt.Errorf("查询top攻击目标IP失败: %w", err)
	}

	result := make([]map[string]interface{}, len(topIPs))
	for i, ip := range topIPs {
		result[i] = map[string]interface{}{
			"dest_ip": ip.DestIP,
			"count":   ip.Count,
		}
	}

	return result, nil
}

// 私有方法：获取节点趋势
func (s *DashboardService) getNodeTrends(ctx context.Context, timeRange string) ([]map[string]interface{}, error) {
	// 简化实现，实际项目中应该从时间序列数据中获取
	return []map[string]interface{}{
		{"date": "2024-01-01", "online": 10, "offline": 2},
		{"date": "2024-01-02", "online": 11, "offline": 1},
		{"date": "2024-01-03", "online": 12, "offline": 0},
	}, nil
}

// 私有方法：获取威胁等级分布
func (s *DashboardService) getThreatLevelDistribution(ctx context.Context) ([]map[string]interface{}, error) {
	var distribution []struct {
		ThreatLevel int   `json:"threat_level"`
		Count       int64 `json:"count"`
	}

	if err := s.db.WithContext(ctx).Model(&models.Alert{}).
		Select("threat_level, COUNT(*) as count").
		Group("threat_level").
		Find(&distribution).Error; err != nil {
		return nil, fmt.Errorf("查询威胁等级分布失败: %w", err)
	}

	result := make([]map[string]interface{}, len(distribution))
	for i, dist := range distribution {
		result[i] = map[string]interface{}{
			"threat_level": dist.ThreatLevel,
			"count":        dist.Count,
		}
	}

	return result, nil
}

// 私有方法：获取异常统计
func (s *DashboardService) getAnomalyStats(ctx context.Context) (map[string]interface{}, error) {
	var totalAlerts int64
	var anomalyAlerts int64

	if err := s.db.WithContext(ctx).Model(&models.Alert{}).Count(&totalAlerts).Error; err != nil {
		return nil, fmt.Errorf("获取告警总数失败: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&models.Alert{}).Where("is_anomaly = ?", true).Count(&anomalyAlerts).Error; err != nil {
		return nil, fmt.Errorf("获取异常告警数失败: %w", err)
	}

	return map[string]interface{}{
		"total":              totalAlerts,
		"anomaly":            anomalyAlerts,
		"anomaly_percentage": float64(anomalyAlerts) / float64(totalAlerts) * 100,
	}, nil
}

// 私有方法：获取威胁情报统计
func (s *DashboardService) getThreatIntelStats(ctx context.Context) (map[string]interface{}, error) {
	var totalAlerts int64
	var enrichedAlerts int64

	if err := s.db.WithContext(ctx).Model(&models.Alert{}).Count(&totalAlerts).Error; err != nil {
		return nil, fmt.Errorf("获取告警总数失败: %w", err)
	}

	if err := s.db.WithContext(ctx).Model(&models.Alert{}).Where("threat_intel_info IS NOT NULL AND threat_intel_info != ''").Count(&enrichedAlerts).Error; err != nil {
		return nil, fmt.Errorf("获取威胁情报增强告警数失败: %w", err)
	}

	return map[string]interface{}{
		"total":                totalAlerts,
		"enriched":             enrichedAlerts,
		"enriched_percentage":  float64(enrichedAlerts) / float64(totalAlerts) * 100,
	}, nil
}

// AnalysisService 分析服务
type AnalysisService struct {
	db            *gorm.DB
	aiService     *ai.AIService
	mlService     *ml.MLService
	threatService *threatintel.ThreatIntelService
}

// NewAnalysisService 创建分析服务
func NewAnalysisService(db *gorm.DB, aiService *ai.AIService, mlService *ml.MLService, threatService *threatintel.ThreatIntelService) *AnalysisService {
	return &AnalysisService{
		db:            db,
		aiService:     aiService,
		mlService:     mlService,
		threatService: threatService,
	}
}

// AnalyzeAlert 分析单个告警
func (s *AnalysisService) AnalyzeAlert(ctx context.Context, alertID string) (*models.Alert, error) {
	// 获取告警
	var alert models.Alert
	if err := s.db.WithContext(ctx).First(&alert, "id = ?", alertID).Error; err != nil {
		return nil, fmt.Errorf("获取告警失败: %w", err)
	}

	// AI分析
	if s.aiService != nil {
		if analysis, err := s.aiService.AnalyzeAlert(ctx, &alert); err == nil {
			analysisJSON, _ := json.Marshal(analysis)
			alert.AIAnalysis = string(analysisJSON)
		}
	}

	// ML预测
	if s.mlService != nil {
		if prediction, err := s.mlService.Predict(ctx, &alert); err == nil {
			alert.IsAnomaly = prediction.IsAnomaly
			alert.MLScore = prediction.Score
		}
	}

	// 威胁情报增强
	if s.threatService != nil {
		if enriched, err := s.threatService.EnrichAlert(ctx, &alert); err == nil {
			alert = *enriched.Alert
		}
	}

	// 更新告警
	if err := s.db.WithContext(ctx).Save(&alert).Error; err != nil {
		return nil, fmt.Errorf("更新告警失败: %w", err)
	}

	return &alert, nil
}

// AnalyzeBatch 批量分析告警
func (s *AnalysisService) AnalyzeBatch(ctx context.Context, alertIDs []string) ([]models.Alert, error) {
	var alerts []models.Alert
	
	for _, alertID := range alertIDs {
		if alert, err := s.AnalyzeAlert(ctx, alertID); err == nil {
			alerts = append(alerts, *alert)
		}
	}

	return alerts, nil
}

// GenerateThreatSummary 生成威胁总结
func (s *AnalysisService) GenerateThreatSummary(ctx context.Context, timeRange string) (string, error) {
	// 获取指定时间范围内的告警
	var alerts []models.Alert
	// 这里简化实现，实际项目中应该根据timeRange动态查询
	if err := s.db.WithContext(ctx).Limit(100).Find(&alerts).Error; err != nil {
		return "", fmt.Errorf("获取告警失败: %w", err)
	}

	// 使用AI服务生成威胁总结
	if s.aiService != nil {
		req := &ai.ThreatSummaryRequest{
			TimeRange: timeRange,
			MinThreatLevel: 1,
		}
		summary, err := s.aiService.GenerateThreatSummary(ctx, req)
		if err != nil {
			return "", fmt.Errorf("生成威胁总结失败: %w", err)
		}
		return summary.Summary, nil
	}

	return "AI服务不可用", nil
}