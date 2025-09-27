package ml

import (
	"context"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"netwatch/internal/config"
	"netwatch/internal/models"
	"netwatch/pkg/logger"
)

// MLService 机器学习服务
type MLService struct {
	config    *config.MLConfig
	model     AnomalyDetector
	features  []FeatureExtractor
	mutex     sync.RWMutex
	isTraining bool
	lastUpdate time.Time
}

// AnomalyDetector 异常检测接口
type AnomalyDetector interface {
	Train(data [][]float64) error
	Predict(data []float64) (float64, error)
	IsAnomaly(score float64) bool
	GetThreshold() float64
	SetThreshold(threshold float64)
}

// FeatureExtractor 特征提取接口
type FeatureExtractor interface {
	Extract(alert *models.Alert) (float64, error)
	GetName() string
}

// TrainingData 训练数据
type TrainingData struct {
	Features [][]float64 `json:"features"`
	Labels   []int       `json:"labels"` // 0: 正常, 1: 异常
}

// PredictionResult 预测结果
type PredictionResult struct {
	Score       float64   `json:"score"`
	IsAnomaly   bool      `json:"is_anomaly"`
	Confidence  float64   `json:"confidence"`
	Features    []float64 `json:"features"`
	FeatureNames []string `json:"feature_names"`
	Timestamp   time.Time `json:"timestamp"`
}

// BatchPredictionResult 批量预测结果
type BatchPredictionResult struct {
	Results     []PredictionResult `json:"results"`
	Summary     PredictionSummary  `json:"summary"`
	ProcessTime time.Duration      `json:"process_time"`
}

// PredictionSummary 预测摘要
type PredictionSummary struct {
	TotalAlerts    int     `json:"total_alerts"`
	AnomalyCount   int     `json:"anomaly_count"`
	AnomalyRate    float64 `json:"anomaly_rate"`
	AvgScore       float64 `json:"avg_score"`
	MaxScore       float64 `json:"max_score"`
	MinScore       float64 `json:"min_score"`
}

// ModelMetrics 模型指标
type ModelMetrics struct {
	Accuracy    float64   `json:"accuracy"`
	Precision   float64   `json:"precision"`
	Recall      float64   `json:"recall"`
	F1Score     float64   `json:"f1_score"`
	Threshold   float64   `json:"threshold"`
	TrainedAt   time.Time `json:"trained_at"`
	DataPoints  int       `json:"data_points"`
	FeatureCount int      `json:"feature_count"`
}

// NewMLService 创建机器学习服务
func NewMLService(cfg *config.MLConfig) (*MLService, error) {
	service := &MLService{
		config: cfg,
		features: []FeatureExtractor{
			&IPFrequencyExtractor{},
			&PortScanExtractor{},
			&PayloadSizeExtractor{},
			&TimePatternExtractor{},
			&ProtocolExtractor{},
			&CategoryExtractor{},
			&SeverityExtractor{},
		},
	}

	// 根据配置选择算法
	var err error
	switch cfg.Algorithm {
	case "isolation_forest":
		service.model = NewIsolationForest(cfg.Threshold)
	case "one_class_svm":
		service.model = NewOneClassSVM(cfg.Threshold)
	case "local_outlier_factor":
		service.model = NewLocalOutlierFactor(cfg.Threshold)
	default:
		service.model = NewIsolationForest(cfg.Threshold)
	}

	return service, err
}

// Train 训练模型
func (s *MLService) Train(ctx context.Context, alerts []models.Alert) (*ModelMetrics, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.isTraining {
		return nil, fmt.Errorf("模型正在训练中")
	}

	s.isTraining = true
	defer func() { s.isTraining = false }()

	logger.Info("开始训练机器学习模型", logger.Int("alert_count", len(alerts)))

	// 提取特征
	features, err := s.extractFeatures(alerts)
	if err != nil {
		return nil, fmt.Errorf("特征提取失败: %w", err)
	}

	if len(features) == 0 {
		return nil, fmt.Errorf("没有可用的训练数据")
	}

	// 训练模型
	err = s.model.Train(features)
	if err != nil {
		return nil, fmt.Errorf("模型训练失败: %w", err)
	}

	s.lastUpdate = time.Now()

	// 计算模型指标
	metrics := &ModelMetrics{
		Threshold:    s.model.GetThreshold(),
		TrainedAt:    s.lastUpdate,
		DataPoints:   len(features),
		FeatureCount: len(s.features),
	}

	// 计算训练集性能
	if len(alerts) > 0 {
		metrics.Accuracy, metrics.Precision, metrics.Recall, metrics.F1Score = s.evaluateModel(alerts, features)
	}

	logger.Info("模型训练完成", 
		logger.Float64("threshold", metrics.Threshold),
		logger.Int("data_points", metrics.DataPoints),
		logger.Float64("accuracy", metrics.Accuracy))

	return metrics, nil
}

// Predict 预测单个告警
func (s *MLService) Predict(ctx context.Context, alert *models.Alert) (*PredictionResult, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if s.model == nil {
		return nil, fmt.Errorf("模型未训练")
	}

	// 提取特征
	features := make([]float64, len(s.features))
	featureNames := make([]string, len(s.features))

	for i, extractor := range s.features {
		value, err := extractor.Extract(alert)
		if err != nil {
			logger.Warn("特征提取失败", 
				logger.String("feature", extractor.GetName()),
				logger.Err(err))
			value = 0.0 // 使用默认值
		}
		features[i] = value
		featureNames[i] = extractor.GetName()
	}

	// 预测
	score, err := s.model.Predict(features)
	if err != nil {
		return nil, fmt.Errorf("预测失败: %w", err)
	}

	isAnomaly := s.model.IsAnomaly(score)
	confidence := s.calculateConfidence(score)

	return &PredictionResult{
		Score:        score,
		IsAnomaly:    isAnomaly,
		Confidence:   confidence,
		Features:     features,
		FeatureNames: featureNames,
		Timestamp:    time.Now(),
	}, nil
}

// PredictBatch 批量预测
func (s *MLService) PredictBatch(ctx context.Context, alerts []models.Alert) (*BatchPredictionResult, error) {
	startTime := time.Now()
	results := make([]PredictionResult, 0, len(alerts))

	for _, alert := range alerts {
		result, err := s.Predict(ctx, &alert)
		if err != nil {
			logger.Error("批量预测失败", 
				logger.String("alert_id", alert.ID),
				logger.Err(err))
			continue
		}
		results = append(results, *result)
	}

	summary := s.calculateSummary(results)
	processTime := time.Since(startTime)

	return &BatchPredictionResult{
		Results:     results,
		Summary:     summary,
		ProcessTime: processTime,
	}, nil
}

// UpdateModel 更新模型
func (s *MLService) UpdateModel(ctx context.Context, alerts []models.Alert) error {
	// 增量学习（如果算法支持）
	_, err := s.Train(ctx, alerts)
	return err
}

// GetModelInfo 获取模型信息
func (s *MLService) GetModelInfo() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	info := map[string]interface{}{
		"algorithm":     s.config.Algorithm,
		"threshold":     s.model.GetThreshold(),
		"last_update":   s.lastUpdate,
		"is_training":   s.isTraining,
		"feature_count": len(s.features),
		"features":      s.getFeatureNames(),
	}

	return info
}

// SetThreshold 设置阈值
func (s *MLService) SetThreshold(threshold float64) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if threshold < 0 || threshold > 1 {
		return fmt.Errorf("阈值必须在0-1之间")
	}

	s.model.SetThreshold(threshold)
	return nil
}

// extractFeatures 提取特征
func (s *MLService) extractFeatures(alerts []models.Alert) ([][]float64, error) {
	if len(alerts) == 0 {
		return nil, fmt.Errorf("告警数据为空")
	}

	features := make([][]float64, 0, len(alerts))

	for _, alert := range alerts {
		alertFeatures := make([]float64, len(s.features))
		
		for i, extractor := range s.features {
			value, err := extractor.Extract(&alert)
			if err != nil {
				logger.Warn("特征提取失败", 
					logger.String("feature", extractor.GetName()),
					logger.String("alert_id", alert.ID),
					logger.Err(err))
				value = 0.0
			}
			alertFeatures[i] = value
		}

		features = append(features, alertFeatures)
	}

	return features, nil
}

// calculateConfidence 计算置信度
func (s *MLService) calculateConfidence(score float64) float64 {
	threshold := s.model.GetThreshold()
	
	if score > threshold {
		// 异常情况，分数越高置信度越高
		return math.Min(1.0, (score-threshold)/(1.0-threshold))
	} else {
		// 正常情况，分数越低置信度越高
		return math.Min(1.0, (threshold-score)/threshold)
	}
}

// calculateSummary 计算摘要统计
func (s *MLService) calculateSummary(results []PredictionResult) PredictionSummary {
	if len(results) == 0 {
		return PredictionSummary{}
	}

	var totalScore float64
	var anomalyCount int
	var maxScore, minScore float64 = results[0].Score, results[0].Score

	for _, result := range results {
		totalScore += result.Score
		if result.IsAnomaly {
			anomalyCount++
		}
		if result.Score > maxScore {
			maxScore = result.Score
		}
		if result.Score < minScore {
			minScore = result.Score
		}
	}

	return PredictionSummary{
		TotalAlerts:  len(results),
		AnomalyCount: anomalyCount,
		AnomalyRate:  float64(anomalyCount) / float64(len(results)),
		AvgScore:     totalScore / float64(len(results)),
		MaxScore:     maxScore,
		MinScore:     minScore,
	}
}

// evaluateModel 评估模型性能
func (s *MLService) evaluateModel(alerts []models.Alert, features [][]float64) (accuracy, precision, recall, f1 float64) {
	if len(alerts) != len(features) {
		return 0, 0, 0, 0
	}

	var tp, tn, fp, fn int

	for i, alert := range alerts {
		score, err := s.model.Predict(features[i])
		if err != nil {
			continue
		}

		predicted := s.model.IsAnomaly(score)
		actual := alert.IsAnomaly

		if predicted && actual {
			tp++
		} else if !predicted && !actual {
			tn++
		} else if predicted && !actual {
			fp++
		} else {
			fn++
		}
	}

	total := tp + tn + fp + fn
	if total == 0 {
		return 0, 0, 0, 0
	}

	accuracy = float64(tp+tn) / float64(total)
	
	if tp+fp > 0 {
		precision = float64(tp) / float64(tp+fp)
	}
	
	if tp+fn > 0 {
		recall = float64(tp) / float64(tp+fn)
	}
	
	if precision+recall > 0 {
		f1 = 2 * (precision * recall) / (precision + recall)
	}

	return accuracy, precision, recall, f1
}

// getFeatureNames 获取特征名称列表
func (s *MLService) getFeatureNames() []string {
	names := make([]string, len(s.features))
	for i, extractor := range s.features {
		names[i] = extractor.GetName()
	}
	return names
}

// AnalyzeFeatureImportance 分析特征重要性
func (s *MLService) AnalyzeFeatureImportance(alerts []models.Alert) (map[string]float64, error) {
	if len(alerts) == 0 {
		return nil, fmt.Errorf("需要告警数据进行分析")
	}

	importance := make(map[string]float64)
	
	// 计算每个特征的方差
	features, err := s.extractFeatures(alerts)
	if err != nil {
		return nil, err
	}

	for i, extractor := range s.features {
		values := make([]float64, len(features))
		for j := range features {
			values[j] = features[j][i]
		}
		
		variance := s.calculateVariance(values)
		importance[extractor.GetName()] = variance
	}

	return importance, nil
}

// calculateVariance 计算方差
func (s *MLService) calculateVariance(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	// 计算均值
	var sum float64
	for _, v := range values {
		sum += v
	}
	mean := sum / float64(len(values))

	// 计算方差
	var sumSquares float64
	for _, v := range values {
		diff := v - mean
		sumSquares += diff * diff
	}

	return sumSquares / float64(len(values))
}

// GetAnomalyTrends 获取异常趋势
func (s *MLService) GetAnomalyTrends(alerts []models.Alert, timeWindow time.Duration) ([]TimeSeriesPoint, error) {
	if len(alerts) == 0 {
		return nil, fmt.Errorf("没有告警数据")
	}

	// 按时间排序
	sort.Slice(alerts, func(i, j int) bool {
		return alerts[i].Timestamp.Before(alerts[j].Timestamp)
	})

	// 分组统计
	trends := make([]TimeSeriesPoint, 0)
	currentTime := alerts[0].Timestamp.Truncate(timeWindow)
	endTime := alerts[len(alerts)-1].Timestamp

	for currentTime.Before(endTime) || currentTime.Equal(endTime) {
		nextTime := currentTime.Add(timeWindow)
		
		var windowAlerts []models.Alert
		for _, alert := range alerts {
			if alert.Timestamp.After(currentTime) && alert.Timestamp.Before(nextTime) {
				windowAlerts = append(windowAlerts, alert)
			}
		}

		if len(windowAlerts) > 0 {
			result, err := s.PredictBatch(context.Background(), windowAlerts)
			if err == nil {
				trends = append(trends, TimeSeriesPoint{
					Timestamp:    currentTime,
					TotalAlerts:  result.Summary.TotalAlerts,
					AnomalyCount: result.Summary.AnomalyCount,
					AnomalyRate:  result.Summary.AnomalyRate,
					AvgScore:     result.Summary.AvgScore,
				})
			}
		}

		currentTime = nextTime
	}

	return trends, nil
}

// TimeSeriesPoint 时间序列点
type TimeSeriesPoint struct {
	Timestamp    time.Time `json:"timestamp"`
	TotalAlerts  int       `json:"total_alerts"`
	AnomalyCount int       `json:"anomaly_count"`
	AnomalyRate  float64   `json:"anomaly_rate"`
	AvgScore     float64   `json:"avg_score"`
}