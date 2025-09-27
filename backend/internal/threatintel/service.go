package threatintel

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"netwatch/internal/config"
	"netwatch/internal/models"
	"netwatch/pkg/logger"

	"github.com/go-resty/resty/v2"
)

// ThreatIntelService 威胁情报服务
type ThreatIntelService struct {
	config   *config.ThreatIntelConfig
	sources  map[string]ThreatIntelSource
	cache    *ThreatIntelCache
	client   *resty.Client
	mutex    sync.RWMutex
	updating bool
}

// ThreatIntelSource 威胁情报源接口
type ThreatIntelSource interface {
	GetName() string
	GetType() string
	CheckIP(ctx context.Context, ip string) (*ThreatIntelResult, error)
	CheckDomain(ctx context.Context, domain string) (*ThreatIntelResult, error)
	CheckHash(ctx context.Context, hash string) (*ThreatIntelResult, error)
	CheckURL(ctx context.Context, url string) (*ThreatIntelResult, error)
	IsEnabled() bool
	SetEnabled(enabled bool)
	GetPriority() int
}

// ThreatIntelResult 威胁情报查询结果
type ThreatIntelResult struct {
	Source      string                 `json:"source"`
	IOC         string                 `json:"ioc"`         // 威胁指标
	IOCType     string                 `json:"ioc_type"`    // IP, domain, hash, url
	IsMalicious bool                   `json:"is_malicious"`
	ThreatType  string                 `json:"threat_type"` // malware, phishing, botnet, etc.
	Confidence  float64                `json:"confidence"`  // 0-1
	FirstSeen   *time.Time             `json:"first_seen"`
	LastSeen    *time.Time             `json:"last_seen"`
	Description string                 `json:"description"`
	Tags        []string               `json:"tags"`
	Score       int                    `json:"score"`      // 威胁分数
	Metadata    map[string]interface{} `json:"metadata"`   // 额外信息
	CachedAt    time.Time              `json:"cached_at"`
	TTL         time.Duration          `json:"ttl"`
}

// ThreatIntelCache 威胁情报缓存
type ThreatIntelCache struct {
	data    map[string]*ThreatIntelResult
	mutex   sync.RWMutex
	maxSize int
}

// AlertEnrichmentResult 告警增强结果
type AlertEnrichmentResult struct {
	Alert       *models.Alert        `json:"alert"`
	ThreatIntel []*ThreatIntelResult `json:"threat_intel"`
	RiskScore   int                  `json:"risk_score"`   // 综合风险分数 0-100
	Summary     string               `json:"summary"`      // 威胁摘要
	Actions     []string             `json:"actions"`      // 建议操作
	UpdatedAt   time.Time            `json:"updated_at"`
}

// BatchEnrichmentResult 批量增强结果
type BatchEnrichmentResult struct {
	Results     []*AlertEnrichmentResult `json:"results"`
	Summary     BatchSummary             `json:"summary"`
	ProcessTime time.Duration            `json:"process_time"`
}

// BatchSummary 批量处理摘要
type BatchSummary struct {
	TotalAlerts      int `json:"total_alerts"`
	MaliciousAlerts  int `json:"malicious_alerts"`
	SuspiciousAlerts int `json:"suspicious_alerts"`
	CleanAlerts      int `json:"clean_alerts"`
	FailedLookups    int `json:"failed_lookups"`
}

// NewThreatIntelService 创建威胁情报服务
func NewThreatIntelService(cfg *config.ThreatIntelConfig) *ThreatIntelService {
	service := &ThreatIntelService{
		config:  cfg,
		sources: make(map[string]ThreatIntelSource),
		cache:   NewThreatIntelCache(cfg.CacheSize),
		client:  resty.New().SetTimeout(cfg.Timeout),
	}

	// 初始化威胁情报源
	for _, sourceConfig := range cfg.Sources {
		if !sourceConfig.Enabled {
			continue
		}

		var source ThreatIntelSource
		switch sourceConfig.Type {
		case "virustotal":
			source = NewVirusTotalSource(sourceConfig, service.client)
		case "abuseipdb":
			source = NewAbuseIPDBSource(sourceConfig, service.client)
		case "otx":
			source = NewOTXSource(sourceConfig, service.client)
		case "urlvoid":
			source = NewURLVoidSource(sourceConfig, service.client)
		case "local":
			source = NewLocalThreatIntelSource(sourceConfig)
		default:
			logger.Warn("不支持的威胁情报源类型", logger.String("type", sourceConfig.Type))
			continue
		}

		service.sources[sourceConfig.Name] = source
		logger.Info("已初始化威胁情报源", 
			logger.String("name", sourceConfig.Name),
			logger.String("type", sourceConfig.Type))
	}

	return service
}

// EnrichAlert 增强单个告警
func (s *ThreatIntelService) EnrichAlert(ctx context.Context, alert *models.Alert) (*AlertEnrichmentResult, error) {
	result := &AlertEnrichmentResult{
		Alert:     alert,
		UpdatedAt: time.Now(),
	}

	// 提取需要查询的指标
	iocs := s.extractIOCs(alert)
	if len(iocs) == 0 {
		return result, nil
	}

	// 查询威胁情报
	var threatIntel []*ThreatIntelResult
	for _, ioc := range iocs {
		intelResults, err := s.queryThreatIntel(ctx, ioc)
		if err != nil {
			logger.Error("威胁情报查询失败", 
				logger.String("ioc", ioc.Value),
				logger.String("type", ioc.Type),
				logger.Err(err))
			continue
		}
		threatIntel = append(threatIntel, intelResults...)
	}

	result.ThreatIntel = threatIntel
	result.RiskScore = s.calculateRiskScore(threatIntel)
	result.Summary = s.generateThreatSummary(threatIntel)
	result.Actions = s.generateRecommendedActions(result.RiskScore, threatIntel)

	return result, nil
}

// EnrichBatch 批量增强告警
func (s *ThreatIntelService) EnrichBatch(ctx context.Context, alerts []*models.Alert) (*BatchEnrichmentResult, error) {
	startTime := time.Now()
	results := make([]*AlertEnrichmentResult, 0, len(alerts))

	// 使用goroutine并发处理
	semaphore := make(chan struct{}, 10) // 限制并发数
	var wg sync.WaitGroup
	var mutex sync.Mutex

	for _, alert := range alerts {
		wg.Add(1)
		go func(a *models.Alert) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			result, err := s.EnrichAlert(ctx, a)
			if err != nil {
				logger.Error("告警增强失败", 
					logger.String("alert_id", a.ID),
					logger.Err(err))
				return
			}

			mutex.Lock()
			results = append(results, result)
			mutex.Unlock()
		}(alert)
	}

	wg.Wait()

	summary := s.calculateBatchSummary(results)
	processTime := time.Since(startTime)

	return &BatchEnrichmentResult{
		Results:     results,
		Summary:     summary,
		ProcessTime: processTime,
	}, nil
}

// CheckIOC 检查单个威胁指标
func (s *ThreatIntelService) CheckIOC(ctx context.Context, ioc IOC) ([]*ThreatIntelResult, error) {
	return s.queryThreatIntel(ctx, ioc)
}

// UpdateThreatIntel 更新威胁情报
func (s *ThreatIntelService) UpdateThreatIntel(ctx context.Context) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.updating {
		return fmt.Errorf("威胁情报正在更新中")
	}

	s.updating = true
	defer func() { s.updating = false }()

	logger.Info("开始更新威胁情报")

	// 清理过期缓存
	s.cache.CleanExpired()

	// 更新各个威胁情报源的数据
	for name, source := range s.sources {
		if !source.IsEnabled() {
			continue
		}

		logger.Info("更新威胁情报源", logger.String("source", name))
		// 这里可以预加载一些重要的威胁指标
		// 实际实现中可能需要从配置或数据库中获取重要IOC列表
	}

	logger.Info("威胁情报更新完成")
	return nil
}

// GetCacheStats 获取缓存统计
func (s *ThreatIntelService) GetCacheStats() map[string]interface{} {
	return s.cache.GetStats()
}

// ClearCache 清空缓存
func (s *ThreatIntelService) ClearCache() {
	s.cache.Clear()
}

// IOC 威胁指标
type IOC struct {
	Type  string `json:"type"`  // ip, domain, hash, url
	Value string `json:"value"`
}

// extractIOCs 从告警中提取威胁指标
func (s *ThreatIntelService) extractIOCs(alert *models.Alert) []IOC {
	var iocs []IOC

	// 提取IP地址
	if s.isValidIP(alert.SrcIP) && !s.isPrivateIP(alert.SrcIP) {
		iocs = append(iocs, IOC{Type: "ip", Value: alert.SrcIP})
	}
	if s.isValidIP(alert.DestIP) && !s.isPrivateIP(alert.DestIP) {
		iocs = append(iocs, IOC{Type: "ip", Value: alert.DestIP})
	}

	// 从HTTP信息中提取域名和URL
	if alert.HTTPInfo != "" {
		var httpInfo map[string]interface{}
		if err := json.Unmarshal([]byte(alert.HTTPInfo), &httpInfo); err == nil {
			if hostname, ok := httpInfo["hostname"].(string); ok && hostname != "" {
				iocs = append(iocs, IOC{Type: "domain", Value: hostname})
			}
			if url, ok := httpInfo["url"].(string); ok && url != "" {
				iocs = append(iocs, IOC{Type: "url", Value: url})
			}
		}
	}

	// 从载荷中提取哈希值
	if alert.Payload != "" {
		hashes := s.extractHashes(alert.Payload)
		for _, hash := range hashes {
			iocs = append(iocs, IOC{Type: "hash", Value: hash})
		}
	}

	return iocs
}

// queryThreatIntel 查询威胁情报
func (s *ThreatIntelService) queryThreatIntel(ctx context.Context, ioc IOC) ([]*ThreatIntelResult, error) {
	// 首先检查缓存
	if cached := s.cache.Get(ioc.Value); cached != nil && !s.isExpired(cached) {
		return []*ThreatIntelResult{cached}, nil
	}

	var results []*ThreatIntelResult
	
	// 按优先级查询各个威胁情报源
	for _, source := range s.getSortedSources() {
		if !source.IsEnabled() {
			continue
		}

		var result *ThreatIntelResult
		var err error

		switch ioc.Type {
		case "ip":
			result, err = source.CheckIP(ctx, ioc.Value)
		case "domain":
			result, err = source.CheckDomain(ctx, ioc.Value)
		case "hash":
			result, err = source.CheckHash(ctx, ioc.Value)
		case "url":
			result, err = source.CheckURL(ctx, ioc.Value)
		default:
			continue
		}

		if err != nil {
			logger.Error("威胁情报源查询失败", 
				logger.String("source", source.GetName()),
				logger.String("ioc", ioc.Value),
				logger.Err(err))
			continue
		}

		if result != nil {
			result.CachedAt = time.Now()
			result.TTL = 1 * time.Hour // 默认TTL
			
			// 缓存结果
			s.cache.Set(ioc.Value, result)
			results = append(results, result)
		}
	}

	return results, nil
}

// calculateRiskScore 计算风险分数
func (s *ThreatIntelService) calculateRiskScore(threatIntel []*ThreatIntelResult) int {
	if len(threatIntel) == 0 {
		return 0
	}

	var maxScore int
	var maliciousCount int
	var totalConfidence float64

	for _, intel := range threatIntel {
		if intel.IsMalicious {
			maliciousCount++
			if intel.Score > maxScore {
				maxScore = intel.Score
			}
		}
		totalConfidence += intel.Confidence
	}

	// 基础分数
	baseScore := maxScore

	// 恶意指标数量加权
	if maliciousCount > 1 {
		baseScore += (maliciousCount - 1) * 10
	}

	// 平均置信度加权
	avgConfidence := totalConfidence / float64(len(threatIntel))
	finalScore := int(float64(baseScore) * avgConfidence)

	if finalScore > 100 {
		finalScore = 100
	}

	return finalScore
}

// generateThreatSummary 生成威胁摘要
func (s *ThreatIntelService) generateThreatSummary(threatIntel []*ThreatIntelResult) string {
	if len(threatIntel) == 0 {
		return "未发现威胁情报信息"
	}

	maliciousCount := 0
	threatTypes := make(map[string]int)
	
	for _, intel := range threatIntel {
		if intel.IsMalicious {
			maliciousCount++
			threatTypes[intel.ThreatType]++
		}
	}

	if maliciousCount == 0 {
		return "未发现恶意威胁指标"
	}

	summary := fmt.Sprintf("发现%d个恶意威胁指标", maliciousCount)
	
	if len(threatTypes) > 0 {
		var types []string
		for threatType := range threatTypes {
			types = append(types, threatType)
		}
		summary += fmt.Sprintf("，类型包括：%s", strings.Join(types, "、"))
	}

	return summary
}

// generateRecommendedActions 生成建议操作
func (s *ThreatIntelService) generateRecommendedActions(riskScore int, threatIntel []*ThreatIntelResult) []string {
	var actions []string

	if riskScore >= 80 {
		actions = append(actions, "立即阻断相关IP地址")
		actions = append(actions, "启动事件响应流程")
		actions = append(actions, "隔离受影响系统")
	} else if riskScore >= 50 {
		actions = append(actions, "加强监控相关IP和域名")
		actions = append(actions, "进行深度包检测")
		actions = append(actions, "通知安全团队")
	} else if riskScore >= 20 {
		actions = append(actions, "记录事件进行追踪")
		actions = append(actions, "定期检查相关指标")
	}

	// 基于威胁类型的特定建议
	for _, intel := range threatIntel {
		if !intel.IsMalicious {
			continue
		}

		switch intel.ThreatType {
		case "malware":
			actions = append(actions, "执行恶意软件扫描")
		case "phishing":
			actions = append(actions, "检查邮件和Web流量")
		case "botnet":
			actions = append(actions, "检查网络通信模式")
		case "c2":
			actions = append(actions, "监控命令控制通信")
		}
	}

	// 去重
	uniqueActions := make([]string, 0)
	seen := make(map[string]bool)
	for _, action := range actions {
		if !seen[action] {
			uniqueActions = append(uniqueActions, action)
			seen[action] = true
		}
	}

	return uniqueActions
}

// calculateBatchSummary 计算批量处理摘要
func (s *ThreatIntelService) calculateBatchSummary(results []*AlertEnrichmentResult) BatchSummary {
	summary := BatchSummary{
		TotalAlerts: len(results),
	}

	for _, result := range results {
		switch {
		case result.RiskScore >= 70:
			summary.MaliciousAlerts++
		case result.RiskScore >= 30:
			summary.SuspiciousAlerts++
		default:
			summary.CleanAlerts++
		}

		if len(result.ThreatIntel) == 0 {
			summary.FailedLookups++
		}
	}

	return summary
}

// getSortedSources 获取按优先级排序的威胁情报源
func (s *ThreatIntelService) getSortedSources() []ThreatIntelSource {
	// 简化实现，实际应按优先级排序
	sources := make([]ThreatIntelSource, 0, len(s.sources))
	for _, source := range s.sources {
		sources = append(sources, source)
	}
	return sources
}

// isValidIP 检查是否为有效IP
func (s *ThreatIntelService) isValidIP(ip string) bool {
	return net.ParseIP(ip) != nil
}

// isPrivateIP 检查是否为私有IP
func (s *ThreatIntelService) isPrivateIP(ip string) bool {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return false
	}
	return parsedIP.IsPrivate() || parsedIP.IsLoopback()
}

// extractHashes 从载荷中提取哈希值
func (s *ThreatIntelService) extractHashes(payload string) []string {
	var hashes []string
	
	// 简化的哈希提取，实际应使用正则表达式
	// 这里只是示例，提取MD5长度的十六进制字符串
	if len(payload) == 32 {
		// 可能是MD5
		hashes = append(hashes, payload)
	}
	
	return hashes
}

// isExpired 检查缓存是否过期
func (s *ThreatIntelService) isExpired(result *ThreatIntelResult) bool {
	return time.Since(result.CachedAt) > result.TTL
}

// NewThreatIntelCache 创建威胁情报缓存
func NewThreatIntelCache(maxSize int) *ThreatIntelCache {
	return &ThreatIntelCache{
		data:    make(map[string]*ThreatIntelResult),
		maxSize: maxSize,
	}
}

// Get 从缓存获取
func (c *ThreatIntelCache) Get(key string) *ThreatIntelResult {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return c.data[key]
}

// Set 设置缓存
func (c *ThreatIntelCache) Set(key string, result *ThreatIntelResult) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// 检查缓存大小
	if len(c.data) >= c.maxSize {
		// 简单的LRU清理，删除最旧的条目
		var oldestKey string
		var oldestTime time.Time
		isFirst := true

		for k, v := range c.data {
			if isFirst || v.CachedAt.Before(oldestTime) {
				oldestKey = k
				oldestTime = v.CachedAt
				isFirst = false
			}
		}

		if oldestKey != "" {
			delete(c.data, oldestKey)
		}
	}

	c.data[key] = result
}

// CleanExpired 清理过期缓存
func (c *ThreatIntelCache) CleanExpired() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	now := time.Now()
	for key, result := range c.data {
		if now.Sub(result.CachedAt) > result.TTL {
			delete(c.data, key)
		}
	}
}

// Clear 清空缓存
func (c *ThreatIntelCache) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.data = make(map[string]*ThreatIntelResult)
}

// GetStats 获取缓存统计
func (c *ThreatIntelCache) GetStats() map[string]interface{} {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	stats := map[string]interface{}{
		"size":     len(c.data),
		"max_size": c.maxSize,
		"usage":    float64(len(c.data)) / float64(c.maxSize) * 100,
	}

	return stats
}