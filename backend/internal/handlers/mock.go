package handlers

import (
	"fmt"
	"math/rand"
	"time"

	"netwatch/internal/config"
	"netwatch/pkg/logger"
)

// MockManager 模拟数据管理器
type MockManager struct {
	config *config.MockConfig
}

// NewMockManager 创建模拟数据管理器
func NewMockManager(cfg *config.MockConfig) *MockManager {
	return &MockManager{
		config: cfg,
	}
}

// IsMockEnabled 检查指定handler是否启用模拟模式
func (m *MockManager) IsMockEnabled(handlerName string) bool {
	if !m.config.Enabled {
		return false
	}

	// 如果handlers列表为空，表示所有handler都启用模拟
	if len(m.config.Handlers) == 0 {
		return true
	}

	// 检查指定handler是否在启用列表中
	for _, h := range m.config.Handlers {
		if h == handlerName {
			return true
		}
	}

	return false
}

// LogMockUsage 记录模拟数据使用日志
func (m *MockManager) LogMockUsage(handlerName, action string, dataCount int) {
	if m.config.LogMock {
		logger.Info("使用模拟数据",
			logger.String("handler", handlerName),
			logger.String("action", action),
			logger.Int("data_count", dataCount),
			logger.Bool("mock_enabled", true))
	}
}

// AddRandomDelay 添加随机延迟模拟真实环境
func (m *MockManager) AddRandomDelay() {
	if m.config.RandomDelay {
		// 随机延迟50-200毫秒
		delay := time.Duration(rand.Intn(150)+50) * time.Millisecond
		time.Sleep(delay)
	}
}

// GetDataSize 获取模拟数据大小
func (m *MockManager) GetDataSize() int {
	return m.config.DataSize
}

// GenerateMockAlerts 生成模拟告警数据
func (m *MockManager) GenerateMockAlerts(count int) []map[string]interface{} {
	alerts := make([]map[string]interface{}, count)
	
	sourceIPs := []string{"192.168.1.100", "172.16.0.50", "10.0.0.200", "203.0.113.10", "198.51.100.5"}
	destIPs := []string{"8.8.8.8", "10.0.0.1", "172.16.0.1", "192.168.1.1", "1.1.1.1"}
	alertTypes := []string{"恶意软件", "网络扫描", "异常流量", "可疑连接", "DDoS攻击", "暴力破解"}
	severities := []string{"高", "中", "低"}
	messages := []string{
		"检测到恶意软件通信",
		"发现网络扫描行为", 
		"检测到异常DNS查询",
		"发现可疑连接尝试",
		"检测到DDoS攻击流量",
		"发现暴力破解尝试",
	}

	for i := 0; i < count; i++ {
		// 生成随机时间戳（最近24小时内）
		timestamp := time.Now().Add(-time.Duration(rand.Intn(1440)) * time.Minute)
		
		alerts[i] = map[string]interface{}{
			"id":             fmt.Sprintf("mock_%d", i+1),
			"timestamp":      timestamp.Format("2006-01-02 15:04:05"),
			"source_ip":      sourceIPs[rand.Intn(len(sourceIPs))],
			"destination_ip": destIPs[rand.Intn(len(destIPs))],
			"alert_type":     alertTypes[rand.Intn(len(alertTypes))],
			"severity":       severities[rand.Intn(len(severities))],
			"message":        messages[rand.Intn(len(messages))],
			"status":         "pending",
			"confidence":     rand.Float64(),
		}
	}

	return alerts
}

// GenerateMockRules 生成模拟规则数据
func (m *MockManager) GenerateMockRules(count int) []map[string]interface{} {
	rules := make([]map[string]interface{}, count)
	
	categories := []string{"恶意软件检测", "网络扫描", "DDoS防护", "入侵检测", "异常行为"}
	statuses := []string{"active", "inactive", "testing"}
	
	for i := 0; i < count; i++ {
		rules[i] = map[string]interface{}{
			"id":          fmt.Sprintf("rule_%d", i+1),
			"sid":         1000000 + i,
			"name":        fmt.Sprintf("规则_%d", i+1),
			"category":    categories[rand.Intn(len(categories))],
			"status":      statuses[rand.Intn(len(statuses))],
			"priority":    rand.Intn(3) + 1,
			"created_at":  time.Now().Add(-time.Duration(rand.Intn(720)) * time.Hour).Format("2006-01-02 15:04:05"),
			"updated_at":  time.Now().Add(-time.Duration(rand.Intn(24)) * time.Hour).Format("2006-01-02 15:04:05"),
			"description": fmt.Sprintf("这是第%d条检测规则", i+1),
		}
	}

	return rules
}

// GenerateMockNodes 生成模拟节点数据
func (m *MockManager) GenerateMockNodes(count int) []map[string]interface{} {
	nodes := make([]map[string]interface{}, count)
	
	nodeTypes := []string{"sensor", "analyzer", "collector"}
	statuses := []string{"online", "offline", "warning"}
	
	for i := 0; i < count; i++ {
		nodes[i] = map[string]interface{}{
			"id":         fmt.Sprintf("node_%d", i+1),
			"name":       fmt.Sprintf("节点_%d", i+1),
			"ip":         fmt.Sprintf("192.168.1.%d", 10+i),
			"type":       nodeTypes[rand.Intn(len(nodeTypes))],
			"status":     statuses[rand.Intn(len(statuses))],
			"cpu_usage":  rand.Float64() * 100,
			"memory_usage": rand.Float64() * 100,
			"disk_usage": rand.Float64() * 100,
			"last_seen":  time.Now().Add(-time.Duration(rand.Intn(60)) * time.Minute).Format("2006-01-02 15:04:05"),
		}
	}

	return nodes
}

// GenerateMockWhitelists 生成模拟白名单数据
func (m *MockManager) GenerateMockWhitelists(count int) []map[string]interface{} {
	whitelists := make([]map[string]interface{}, count)
	
	types := []string{"ip", "domain", "sid"}
	statuses := []string{"active", "inactive"}
	
	for i := 0; i < count; i++ {
		wlType := types[rand.Intn(len(types))]
		var value string
		
		switch wlType {
		case "ip":
			value = fmt.Sprintf("192.168.%d.%d", rand.Intn(255), rand.Intn(255))
		case "domain":
			domains := []string{"example.com", "test.org", "safe-site.net", "trusted.com"}
			value = domains[rand.Intn(len(domains))]
		case "sid":
			value = fmt.Sprintf("%d", 1000000+rand.Intn(100000))
		}
		
		whitelists[i] = map[string]interface{}{
			"id":          fmt.Sprintf("wl_%d", i+1),
			"type":        wlType,
			"value":       value,
			"status":      statuses[rand.Intn(len(statuses))],
			"description": fmt.Sprintf("白名单条目_%d", i+1),
			"created_at":  time.Now().Add(-time.Duration(rand.Intn(168)) * time.Hour).Format("2006-01-02 15:04:05"),
		}
	}

	return whitelists
}

// GenerateMockStats 生成模拟统计数据
func (m *MockManager) GenerateMockStats() map[string]interface{} {
	return map[string]interface{}{
		"total_alerts":    rand.Intn(1000) + 100,
		"high_alerts":     rand.Intn(50) + 10,
		"medium_alerts":   rand.Intn(200) + 50,
		"low_alerts":      rand.Intn(300) + 100,
		"active_nodes":    rand.Intn(20) + 5,
		"total_rules":     rand.Intn(500) + 100,
		"whitelist_count": rand.Intn(100) + 20,
		"by_severity": map[string]int{
			"high":   rand.Intn(50) + 10,
			"medium": rand.Intn(200) + 50,
			"low":    rand.Intn(300) + 100,
		},
		"by_category": []map[string]interface{}{
			{"category": "恶意软件", "count": rand.Intn(100) + 20, "percentage": rand.Float64() * 30 + 10},
			{"category": "网络扫描", "count": rand.Intn(80) + 15, "percentage": rand.Float64() * 25 + 8},
			{"category": "异常流量", "count": rand.Intn(60) + 10, "percentage": rand.Float64() * 20 + 5},
			{"category": "可疑连接", "count": rand.Intn(40) + 8, "percentage": rand.Float64() * 15 + 3},
		},
	}
}

// GenerateMockTrend 生成模拟趋势数据
func (m *MockManager) GenerateMockTrend(timeRange string) map[string]interface{} {
	var timeLabels []string
	var dataPoints int
	
	switch timeRange {
	case "24h":
		dataPoints = 24
		for i := 23; i >= 0; i-- {
			timeLabels = append(timeLabels, time.Now().Add(-time.Duration(i)*time.Hour).Format("15:04"))
		}
	case "7d":
		dataPoints = 7
		for i := 6; i >= 0; i-- {
			timeLabels = append(timeLabels, time.Now().Add(-time.Duration(i)*24*time.Hour).Format("01-02"))
		}
	case "30d":
		dataPoints = 30
		for i := 29; i >= 0; i-- {
			timeLabels = append(timeLabels, time.Now().Add(-time.Duration(i)*24*time.Hour).Format("01-02"))
		}
	default:
		dataPoints = 12
		for i := 11; i >= 0; i-- {
			timeLabels = append(timeLabels, time.Now().Add(-time.Duration(i)*time.Hour).Format("15:04"))
		}
	}
	
	highAlerts := make([]int, dataPoints)
	mediumAlerts := make([]int, dataPoints)
	lowAlerts := make([]int, dataPoints)
	
	for i := 0; i < dataPoints; i++ {
		highAlerts[i] = rand.Intn(30) + 5
		mediumAlerts[i] = rand.Intn(50) + 15
		lowAlerts[i] = rand.Intn(40) + 10
	}
	
	return map[string]interface{}{
		"time_labels":   timeLabels,
		"high_alerts":   highAlerts,
		"medium_alerts": mediumAlerts,
		"low_alerts":    lowAlerts,
	}
}