package monitor

import (
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"suricata-api/internal/logger"
)

// TrafficMode 流量监控模式
type TrafficMode int

const (
	TrafficModeNormal TrafficMode = iota // 普通模式
	TrafficModeDPDK                      // DPDK模式
	TrafficModeHybrid                    // 混合模式
)

func (m TrafficMode) String() string {
	switch m {
	case TrafficModeNormal:
		return "normal"
	case TrafficModeDPDK:
		return "dpdk"
	case TrafficModeHybrid:
		return "hybrid"
	default:
		return "unknown"
	}
}

// TrafficMonitor 流量监控接口
type TrafficMonitor interface {
	GetNetworkStats() (*NetworkStats, error)
	GetInterfaceList() ([]NetworkInterface, error)
	GetDetailedStats(interfaceName string) (*DetailedStats, error)
	IsHealthy() bool
	GetMode() TrafficMode
	Start() error
	Stop() error
}

// NetworkStats 网络统计信息
type NetworkStats struct {
	Mode           TrafficMode      `json:"mode"`
	TotalRxRate    float64          `json:"total_rx_rate"` // Mbps
	TotalTxRate    float64          `json:"total_tx_rate"` // Mbps
	TotalRxBytes   uint64           `json:"total_rx_bytes"`
	TotalTxBytes   uint64           `json:"total_tx_bytes"`
	TotalRxPackets uint64           `json:"total_rx_packets"`
	TotalTxPackets uint64           `json:"total_tx_packets"`
	TotalDropped   uint64           `json:"total_dropped"`
	Interfaces     []InterfaceStats `json:"interfaces"`
	Timestamp      time.Time        `json:"timestamp"`
}

// InterfaceStats 接口统计信息
type InterfaceStats struct {
	Name      string  `json:"name"`
	Mode      string  `json:"mode"` // "normal", "dpdk"
	RxRate    float64 `json:"rx_rate"`
	TxRate    float64 `json:"tx_rate"`
	RxBytes   uint64  `json:"rx_bytes"`
	TxBytes   uint64  `json:"tx_bytes"`
	RxPackets uint64  `json:"rx_packets"`
	TxPackets uint64  `json:"tx_packets"`
	Dropped   uint64  `json:"dropped"`
	Errors    uint64  `json:"errors"`
	IsActive  bool    `json:"is_active"`
	Speed     uint64  `json:"speed"` // Mbps
	Duplex    string  `json:"duplex"`
}

// NetworkInterface 网络接口信息
type NetworkInterface struct {
	Name     string `json:"name"`
	Type     string `json:"type"` // "normal", "dpdk"
	IsActive bool   `json:"is_active"`
	Speed    uint64 `json:"speed"`
	MAC      string `json:"mac"`
}

// DetailedStats 详细统计信息
type DetailedStats struct {
	InterfaceStats
	QueueStats []QueueStats `json:"queue_stats,omitempty"`
	LinkStats  LinkStats    `json:"link_stats"`
}

// QueueStats 队列统计（主要用于DPDK）
type QueueStats struct {
	QueueID   int    `json:"queue_id"`
	RxPackets uint64 `json:"rx_packets"`
	TxPackets uint64 `json:"tx_packets"`
	RxBytes   uint64 `json:"rx_bytes"`
	TxBytes   uint64 `json:"tx_bytes"`
	Dropped   uint64 `json:"dropped"`
}

// LinkStats 链路统计
type LinkStats struct {
	LinkUp      bool   `json:"link_up"`
	Speed       uint64 `json:"speed"`
	Duplex      string `json:"duplex"`
	AutoNeg     bool   `json:"auto_neg"`
	Carrier     bool   `json:"carrier"`
	Dormant     bool   `json:"dormant"`
	OperState   string `json:"oper_state"`
	DriverName  string `json:"driver_name"`
	DriverVer   string `json:"driver_version"`
	FirmwareVer string `json:"firmware_version"`
}

// TrafficManagerConfig 流量管理器配置
type TrafficManagerConfig struct {
	StatInterval    time.Duration `json:"stat_interval"`
	DPDKSocketPaths []string      `json:"dpdk_socket_paths"`
	ExcludeDevices  []string      `json:"exclude_devices"`
	SuricataSocket  string        `json:"suricata_socket"`
	EnableDPDK      bool          `json:"enable_dpdk"`
	EnableNormal    bool          `json:"enable_normal"`
}

// DefaultTrafficManagerConfig 默认配置
func DefaultTrafficManagerConfig() *TrafficManagerConfig {
	return &TrafficManagerConfig{
		StatInterval: 30 * time.Second,
		DPDKSocketPaths: []string{
			"/var/run/dpdk/rte/dpdk_telemetry.v2",
			"/tmp/dpdk_telemetry.v2",
			"/run/dpdk/rte/dpdk_telemetry.v2",
		},
		ExcludeDevices: []string{"lo", "docker", "br-", "veth"},
		EnableDPDK:     true,
		EnableNormal:   true,
	}
}

// TrafficManager 流量管理器
type TrafficManager struct {
	config       *TrafficManagerConfig
	mode         TrafficMode
	monitors     map[TrafficMode]TrafficMonitor
	currentStats *NetworkStats
	mu           sync.RWMutex
	running      bool
	stopCh       chan struct{}
	logger       *logger.Logger
}

// NewTrafficManager 创建流量管理器
func NewTrafficManager(config *TrafficManagerConfig) *TrafficManager {
	if config == nil {
		config = DefaultTrafficManagerConfig()
	}

	tm := &TrafficManager{
		config:   config,
		monitors: make(map[TrafficMode]TrafficMonitor),
		stopCh:   make(chan struct{}),
		logger:   logger.GetGlobalLogger(),
	}

	// 检测模式并初始化监控器
	tm.detectAndInitMonitors()

	return tm
}

// detectAndInitMonitors 检测模式并初始化监控器
func (tm *TrafficManager) detectAndInitMonitors() {
	// 检测DPDK
	hasDPDK := tm.config.EnableDPDK && tm.detectDPDK()

	// 检测普通网卡
	hasNormal := tm.config.EnableNormal && tm.detectNormalInterfaces()

	// 确定模式
	if hasDPDK && hasNormal {
		tm.mode = TrafficModeHybrid
		if tm.config.EnableDPDK {
			tm.monitors[TrafficModeDPDK] = NewDPDKMonitor(tm.config)
		}
		if tm.config.EnableNormal {
			tm.monitors[TrafficModeNormal] = NewNormalMonitor(tm.config)
		}
	} else if hasDPDK {
		tm.mode = TrafficModeDPDK
		tm.monitors[TrafficModeDPDK] = NewDPDKMonitor(tm.config)
	} else {
		tm.mode = TrafficModeNormal
		tm.monitors[TrafficModeNormal] = NewNormalMonitor(tm.config)
	}
}

// detectDPDK 检测DPDK
func (tm *TrafficManager) detectDPDK() bool {
	for _, socketPath := range tm.config.DPDKSocketPaths {
		if _, err := os.Stat(socketPath); err == nil {
			// 尝试连接并获取端口信息
			if client := NewDPDKTelemetryClient(socketPath); client != nil {
				if ports, err := client.GetPortList(); err == nil && len(ports) > 0 {
					client.Close()
					return true
				}
				client.Close()
			}
		}
	}
	return false
}

// detectNormalInterfaces 检测普通网络接口
func (tm *TrafficManager) detectNormalInterfaces() bool {
	interfaces, err := net.Interfaces()
	if err != nil {
		return false
	}

	for _, iface := range interfaces {
		if tm.isValidInterface(iface.Name) {
			return true
		}
	}
	return false
}

// isValidInterface 检查是否为有效接口
func (tm *TrafficManager) isValidInterface(name string) bool {
	// 排除回环和虚拟接口
	for _, exclude := range tm.config.ExcludeDevices {
		if strings.Contains(name, exclude) {
			return false
		}
	}

	// 检查接口是否激活
	if iface, err := net.InterfaceByName(name); err == nil {
		return iface.Flags&net.FlagUp != 0 && iface.Flags&net.FlagLoopback == 0
	}

	return false
}

// Start 启动流量监控
func (tm *TrafficManager) Start() error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if tm.running {
		return fmt.Errorf("traffic manager already running")
	}

	// 启动所有监控器
	for _, monitor := range tm.monitors {
		if err := monitor.Start(); err != nil {
			tm.logger.Error("启动监控器失败: %v", err)
			return fmt.Errorf("failed to start monitor: %w", err)
		}
	}

	tm.running = true

	// 记录启动日志
	tm.logger.Info("流量监控启动成功，模式: %s", tm.mode.String())

	// 启动统计收集
	go tm.collectStats()

	return nil
}

// Stop 停止流量监控
func (tm *TrafficManager) Stop() error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if !tm.running {
		return nil
	}

	close(tm.stopCh)
	tm.running = false

	// 记录停止日志
	tm.logger.Info("流量监控已停止")

	// 停止所有监控器
	for _, monitor := range tm.monitors {
		monitor.Stop()
	}

	return nil
}

// collectStats 收集统计信息
func (tm *TrafficManager) collectStats() {
	ticker := time.NewTicker(tm.config.StatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			tm.updateStats()
		case <-tm.stopCh:
			return
		}
	}
}

// updateStats 更新统计信息
func (tm *TrafficManager) updateStats() {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	stats := &NetworkStats{
		Mode:       tm.mode,
		Interfaces: make([]InterfaceStats, 0),
		Timestamp:  time.Now(),
	}

	// 收集所有监控器的统计信息
	for _, monitor := range tm.monitors {
		if networkStats, err := monitor.GetNetworkStats(); err == nil {
			// 合并统计信息
			stats.TotalRxRate += networkStats.TotalRxRate
			stats.TotalTxRate += networkStats.TotalTxRate
			stats.TotalRxBytes += networkStats.TotalRxBytes
			stats.TotalTxBytes += networkStats.TotalTxBytes
			stats.TotalRxPackets += networkStats.TotalRxPackets
			stats.TotalTxPackets += networkStats.TotalTxPackets
			stats.TotalDropped += networkStats.TotalDropped
			stats.Interfaces = append(stats.Interfaces, networkStats.Interfaces...)
		}
	}

	tm.currentStats = stats
}

// GetNetworkStats 获取网络统计信息
func (tm *TrafficManager) GetNetworkStats() (*NetworkStats, error) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	if tm.currentStats == nil {
		tm.logger.Warn("网络统计信息不可用")
		return nil, fmt.Errorf("no stats available")
	}

	// 返回副本
	statsCopy := *tm.currentStats
	statsCopy.Interfaces = make([]InterfaceStats, len(tm.currentStats.Interfaces))
	copy(statsCopy.Interfaces, tm.currentStats.Interfaces)

	return &statsCopy, nil
}

// GetMode 获取当前模式
func (tm *TrafficManager) GetMode() TrafficMode {
	return tm.mode
}

// GetInterfaceList 获取接口列表
func (tm *TrafficManager) GetInterfaceList() ([]NetworkInterface, error) {
	var allInterfaces []NetworkInterface

	for _, monitor := range tm.monitors {
		if interfaces, err := monitor.GetInterfaceList(); err == nil {
			allInterfaces = append(allInterfaces, interfaces...)
		}
	}

	return allInterfaces, nil
}

// GetDetailedStats 获取指定接口的详细统计
func (tm *TrafficManager) GetDetailedStats(interfaceName string) (*DetailedStats, error) {
	for _, monitor := range tm.monitors {
		if stats, err := monitor.GetDetailedStats(interfaceName); err == nil {
			return stats, nil
		}
	}

	tm.logger.Warn("未找到接口 %s 的详细统计信息", interfaceName)
	return nil, fmt.Errorf("interface %s not found", interfaceName)
}

// IsHealthy 检查健康状态
func (tm *TrafficManager) IsHealthy() bool {
	if !tm.running {
		return false
	}

	for _, monitor := range tm.monitors {
		if !monitor.IsHealthy() {
			return false
		}
	}

	return true
}

// GetStatsSummary 获取统计摘要（兼容原有接口）
func (tm *TrafficManager) GetStatsSummary() (rxRate, txRate float64, err error) {
	stats, err := tm.GetNetworkStats()
	if err != nil {
		tm.logger.Error("获取网络统计摘要失败: %v", err)
		return 0, 0, err
	}
	return stats.TotalRxRate, stats.TotalTxRate, nil
}
