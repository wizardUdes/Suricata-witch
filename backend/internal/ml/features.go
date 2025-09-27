package ml

import (
	"fmt"
	"hash/fnv"
	"net"
	"strings"
	"time"

	"netwatch/internal/models"
)

// IPFrequencyExtractor IP频率特征提取器
type IPFrequencyExtractor struct {
	ipCounts map[string]int
}

func (e *IPFrequencyExtractor) Extract(alert *models.Alert) (float64, error) {
	if e.ipCounts == nil {
		e.ipCounts = make(map[string]int)
	}

	// 统计源IP出现频率
	e.ipCounts[alert.SrcIP]++
	
	// 返回对数频率作为特征
	frequency := float64(e.ipCounts[alert.SrcIP])
	if frequency <= 1 {
		return 0, nil
	}
	
	return frequency, nil
}

func (e *IPFrequencyExtractor) GetName() string {
	return "ip_frequency"
}

// PortScanExtractor 端口扫描特征提取器
type PortScanExtractor struct {
	portCounts map[string]map[int]bool // IP -> ports
}

func (e *PortScanExtractor) Extract(alert *models.Alert) (float64, error) {
	if e.portCounts == nil {
		e.portCounts = make(map[string]map[int]bool)
	}

	srcIP := alert.SrcIP
	destPort := alert.DestPort

	if e.portCounts[srcIP] == nil {
		e.portCounts[srcIP] = make(map[int]bool)
	}

	e.portCounts[srcIP][destPort] = true

	// 返回该IP扫描的不同端口数量
	return float64(len(e.portCounts[srcIP])), nil
}

func (e *PortScanExtractor) GetName() string {
	return "port_scan_count"
}

// PayloadSizeExtractor 载荷大小特征提取器
type PayloadSizeExtractor struct{}

func (e *PayloadSizeExtractor) Extract(alert *models.Alert) (float64, error) {
	if alert.Payload == "" {
		return 0, nil
	}

	// 返回载荷长度的对数值
	size := float64(len(alert.Payload))
	if size == 0 {
		return 0, nil
	}

	return size, nil
}

func (e *PayloadSizeExtractor) GetName() string {
	return "payload_size"
}

// TimePatternExtractor 时间模式特征提取器
type TimePatternExtractor struct{}

func (e *TimePatternExtractor) Extract(alert *models.Alert) (float64, error) {
	hour := alert.Timestamp.Hour()
	
	// 工作时间（9-17点）vs 非工作时间权重
	if hour >= 9 && hour <= 17 {
		return 0.3, nil // 工作时间，较低权重
	}
	
	// 深夜时间（22点-6点）权重更高
	if hour >= 22 || hour <= 6 {
		return 1.0, nil // 深夜，高权重
	}
	
	return 0.6, nil // 其他时间，中等权重
}

func (e *TimePatternExtractor) GetName() string {
	return "time_pattern"
}

// ProtocolExtractor 协议特征提取器
type ProtocolExtractor struct{}

func (e *ProtocolExtractor) Extract(alert *models.Alert) (float64, error) {
	protocol := strings.ToLower(alert.Protocol)
	
	// 为不同协议分配权重
	switch protocol {
	case "tcp":
		return 0.5, nil
	case "udp":
		return 0.6, nil
	case "icmp":
		return 0.8, nil
	case "http":
		return 0.4, nil
	case "https", "tls":
		return 0.3, nil
	case "dns":
		return 0.7, nil
	case "ssh":
		return 0.6, nil
	case "ftp":
		return 0.8, nil
	default:
		return 0.9, nil // 未知协议，高权重
	}
}

func (e *ProtocolExtractor) GetName() string {
	return "protocol_risk"
}

// CategoryExtractor 类别特征提取器
type CategoryExtractor struct{}

func (e *CategoryExtractor) Extract(alert *models.Alert) (float64, error) {
	category := strings.ToLower(alert.Category)
	
	// 基于告警类别的风险评分
	if strings.Contains(category, "trojan") {
		return 1.0, nil
	}
	if strings.Contains(category, "malware") {
		return 1.0, nil
	}
	if strings.Contains(category, "attempted-admin") {
		return 0.9, nil
	}
	if strings.Contains(category, "attempted-user") {
		return 0.8, nil
	}
	if strings.Contains(category, "web-application-attack") {
		return 0.8, nil
	}
	if strings.Contains(category, "attempted-dos") {
		return 0.7, nil
	}
	if strings.Contains(category, "attempted-recon") {
		return 0.6, nil
	}
	if strings.Contains(category, "policy-violation") {
		return 0.5, nil
	}
	if strings.Contains(category, "misc-activity") {
		return 0.3, nil
	}
	
	return 0.5, nil // 默认中等风险
}

func (e *CategoryExtractor) GetName() string {
	return "category_risk"
}

// SeverityExtractor 严重程度特征提取器
type SeverityExtractor struct{}

func (e *SeverityExtractor) Extract(alert *models.Alert) (float64, error) {
	// 直接使用严重程度值，归一化到0-1
	
	// Suricata严重程度：1=高，2=中，3=低，4=信息
	switch alert.Severity {
	case 1:
		return 1.0, nil // 高严重程度
	case 2:
		return 0.7, nil // 中严重程度
	case 3:
		return 0.4, nil // 低严重程度
	case 4:
		return 0.1, nil // 信息级别
	default:
		return 0.5, nil // 默认中等
	}
}

func (e *SeverityExtractor) GetName() string {
	return "severity"
}

// FlowDurationExtractor 流持续时间特征提取器
type FlowDurationExtractor struct {
	flowStarts map[int64]time.Time
}

func (e *FlowDurationExtractor) Extract(alert *models.Alert) (float64, error) {
	if e.flowStarts == nil {
		e.flowStarts = make(map[int64]time.Time)
	}

	flowID := alert.FlowID
	currentTime := alert.Timestamp

	if startTime, exists := e.flowStarts[flowID]; exists {
		// 计算流持续时间（秒）
		duration := currentTime.Sub(startTime).Seconds()
		return duration, nil
	} else {
		// 记录流开始时间
		e.flowStarts[flowID] = currentTime
		return 0, nil
	}
}

func (e *FlowDurationExtractor) GetName() string {
	return "flow_duration"
}

// GeolocationExtractor 地理位置特征提取器
type GeolocationExtractor struct{}

func (e *GeolocationExtractor) Extract(alert *models.Alert) (float64, error) {
	// 简化的地理位置风险评估
	// 基于IP地址判断是否为私有网络
	srcIP := net.ParseIP(alert.SrcIP)
	destIP := net.ParseIP(alert.DestIP)
	
	var risk float64
	
	// 检查源IP是否为私有地址
	if srcIP != nil && !e.isPrivateIP(srcIP) {
		risk += 0.5 // 外部IP有一定风险
	}
	
	// 检查目标IP是否为私有地址
	if destIP != nil && !e.isPrivateIP(destIP) {
		risk += 0.3 // 外部目标有风险
	}
	
	// 检查是否为已知恶意IP段（简化实现）
	if e.isSuspiciousIP(alert.SrcIP) {
		risk += 0.8
	}
	
	return risk, nil
}

func (e *GeolocationExtractor) GetName() string {
	return "geolocation_risk"
}

func (e *GeolocationExtractor) isPrivateIP(ip net.IP) bool {
	// RFC 1918 私有地址范围
	return ip.IsPrivate() || ip.IsLoopback()
}

func (e *GeolocationExtractor) isSuspiciousIP(ipStr string) bool {
	// 简化的可疑IP检测
	// 实际实现应该使用威胁情报数据库
	suspiciousRanges := []string{
		"192.0.2.0/24",    // RFC 5737 测试网络
		"198.51.100.0/24", // RFC 5737 测试网络
		"203.0.113.0/24",  // RFC 5737 测试网络
	}
	
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}
	
	for _, rangeStr := range suspiciousRanges {
		_, network, err := net.ParseCIDR(rangeStr)
		if err != nil {
			continue
		}
		if network.Contains(ip) {
			return true
		}
	}
	
	return false
}

// SignatureHashExtractor 签名哈希特征提取器
type SignatureHashExtractor struct{}

func (e *SignatureHashExtractor) Extract(alert *models.Alert) (float64, error) {
	// 为签名生成哈希值作为特征
	h := fnv.New32a()
	h.Write([]byte(alert.Signature))
	hash := h.Sum32()
	
	// 归一化哈希值到0-1范围
	return float64(hash) / float64(^uint32(0)), nil
}

func (e *SignatureHashExtractor) GetName() string {
	return "signature_hash"
}

// PortRiskExtractor 端口风险特征提取器
type PortRiskExtractor struct{}

func (e *PortRiskExtractor) Extract(alert *models.Alert) (float64, error) {
	destPort := alert.DestPort
	
	// 基于端口的风险评估
	switch {
	case destPort == 22: // SSH
		return 0.7, nil
	case destPort == 23: // Telnet
		return 0.9, nil
	case destPort == 21: // FTP
		return 0.8, nil
	case destPort == 80 || destPort == 8080: // HTTP
		return 0.4, nil
	case destPort == 443: // HTTPS
		return 0.3, nil
	case destPort == 53: // DNS
		return 0.5, nil
	case destPort == 25 || destPort == 587: // SMTP
		return 0.6, nil
	case destPort == 110 || destPort == 995: // POP3
		return 0.6, nil
	case destPort == 143 || destPort == 993: // IMAP
		return 0.6, nil
	case destPort >= 1024 && destPort <= 5000: // 常见动态端口
		return 0.3, nil
	case destPort > 5000: // 高端口
		return 0.8, nil
	default:
		return 0.5, nil
	}
}

func (e *PortRiskExtractor) GetName() string {
	return "port_risk"
}

// PacketSizeExtractor 数据包大小特征提取器
type PacketSizeExtractor struct{}

func (e *PacketSizeExtractor) Extract(alert *models.Alert) (float64, error) {
	// 从PacketInfo中提取包大小（如果可用）
	// 这里使用简化的估算方法
	baseSize := 40.0 // 基础包头大小
	
	if alert.Payload != "" {
		baseSize += float64(len(alert.Payload))
	}
	
	// 异常大小的包可能有问题
	if baseSize > 1500 { // 标准MTU
		return 1.0, nil
	}
	if baseSize < 64 { // 最小包大小
		return 0.8, nil
	}
	
	// 归一化包大小
	return baseSize / 1500.0, nil
}

func (e *PacketSizeExtractor) GetName() string {
	return "packet_size"
}

// ConnectionRateExtractor 连接速率特征提取器
type ConnectionRateExtractor struct {
	connections map[string][]time.Time
}

func (e *ConnectionRateExtractor) Extract(alert *models.Alert) (float64, error) {
	if e.connections == nil {
		e.connections = make(map[string][]time.Time)
	}

	key := fmt.Sprintf("%s:%s", alert.SrcIP, alert.DestIP)
	now := alert.Timestamp

	// 清理1小时前的连接记录
	var recentConnections []time.Time
	cutoff := now.Add(-1 * time.Hour)
	
	if connections, exists := e.connections[key]; exists {
		for _, connTime := range connections {
			if connTime.After(cutoff) {
				recentConnections = append(recentConnections, connTime)
			}
		}
	}

	// 添加当前连接
	recentConnections = append(recentConnections, now)
	e.connections[key] = recentConnections

	// 计算每小时连接数
	connectionRate := float64(len(recentConnections))
	
	// 归一化（假设正常情况下每小时不超过100个连接）
	if connectionRate > 100 {
		return 1.0, nil
	}
	
	return connectionRate / 100.0, nil
}

func (e *ConnectionRateExtractor) GetName() string {
	return "connection_rate"
}