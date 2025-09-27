package monitor

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"suricata-api/internal/logger"
)

// NormalMonitor 普通模式流量监控器
type NormalMonitor struct {
	config     *TrafficManagerConfig
	interfaces map[string]*NormalInterface
	lastStats  map[string]*InterfaceRawStats
	mu         sync.RWMutex
	running    bool
	stopCh     chan struct{}
	logger     *logger.Logger
}

// NormalInterface 普通网络接口
type NormalInterface struct {
	Name     string
	Index    int
	MAC      string
	IsActive bool
	Speed    uint64
	Duplex   string
}

// InterfaceRawStats 原始接口统计
type InterfaceRawStats struct {
	RxBytes   uint64
	TxBytes   uint64
	RxPackets uint64
	TxPackets uint64
	RxDropped uint64
	TxDropped uint64
	RxErrors  uint64
	TxErrors  uint64
	Timestamp time.Time
}

// NewNormalMonitor 创建普通模式监控器
func NewNormalMonitor(config *TrafficManagerConfig) *NormalMonitor {
	return &NormalMonitor{
		config:     config,
		interfaces: make(map[string]*NormalInterface),
		lastStats:  make(map[string]*InterfaceRawStats),
		stopCh:     make(chan struct{}),
		logger:     logger.GetGlobalLogger(),
	}
}

// Start 启动监控
func (nm *NormalMonitor) Start() error {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	if nm.running {
		return fmt.Errorf("normal monitor already running")
	}

	// 发现网络接口
	if err := nm.discoverInterfaces(); err != nil {
		nm.logger.Error("发现网络接口失败: %v", err)
		return fmt.Errorf("failed to discover interfaces: %w", err)
	}

	nm.running = true

	// 记录启动日志
	nm.logger.Info("普通模式监控器启动成功")

	// 启动统计收集
	go nm.collectStats()

	return nil
}

// Stop 停止监控
func (nm *NormalMonitor) Stop() error {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	if !nm.running {
		return nil
	}

	close(nm.stopCh)
	nm.running = false

	// 记录停止日志
	nm.logger.Info("普通模式监控器已停止")

	return nil
}

// discoverInterfaces 发现网络接口
func (nm *NormalMonitor) discoverInterfaces() error {
	interfaces, err := net.Interfaces()
	if err != nil {
		return err
	}

	for _, iface := range interfaces {
		if nm.isValidInterface(iface.Name) {
			normalIface := &NormalInterface{
				Name:     iface.Name,
				Index:    iface.Index,
				MAC:      iface.HardwareAddr.String(),
				IsActive: iface.Flags&net.FlagUp != 0,
			}

			// 获取接口速度和双工模式
			if speed, duplex := nm.getInterfaceSpeed(iface.Name); speed > 0 {
				normalIface.Speed = speed
				normalIface.Duplex = duplex
			}

			nm.interfaces[iface.Name] = normalIface
		}
	}

	return nil
}

// isValidInterface 检查是否为有效接口
func (nm *NormalMonitor) isValidInterface(name string) bool {
	// 排除虚拟接口
	for _, exclude := range nm.config.ExcludeDevices {
		if strings.Contains(name, exclude) {
			return false
		}
	}
	return true
}

// getInterfaceSpeed 获取接口速度
func (nm *NormalMonitor) getInterfaceSpeed(name string) (uint64, string) {
	// 尝试从 /sys/class/net 读取
	speedPath := fmt.Sprintf("/sys/class/net/%s/speed", name)
	duplexPath := fmt.Sprintf("/sys/class/net/%s/duplex", name)

	var speed uint64
	var duplex string = "unknown"

	// 读取速度
	if data, err := os.ReadFile(speedPath); err == nil {
		if s, err := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64); err == nil {
			speed = s
		}
	}

	// 读取双工模式
	if data, err := os.ReadFile(duplexPath); err == nil {
		duplex = strings.TrimSpace(string(data))
	}

	// 如果从 sysfs 无法获取，尝试使用 ethtool
	if speed == 0 {
		if s, d := nm.getSpeedWithEthtool(name); s > 0 {
			speed = s
			duplex = d
		}
	}

	return speed, duplex
}

// getSpeedWithEthtool 使用 ethtool 获取速度
func (nm *NormalMonitor) getSpeedWithEthtool(name string) (uint64, string) {
	cmd := exec.Command("ethtool", name)
	output, err := cmd.Output()
	if err != nil {
		return 0, "unknown"
	}

	var speed uint64
	var duplex string = "unknown"

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Speed:") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				speedStr := strings.TrimSuffix(parts[1], "Mb/s")
				if s, err := strconv.ParseUint(speedStr, 10, 64); err == nil {
					speed = s
				}
			}
		} else if strings.HasPrefix(line, "Duplex:") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				duplex = strings.ToLower(parts[1])
			}
		}
	}

	return speed, duplex
}

// collectStats 收集统计信息
func (nm *NormalMonitor) collectStats() {
	ticker := time.NewTicker(nm.config.StatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			nm.updateStats()
		case <-nm.stopCh:
			return
		}
	}
}

// updateStats 更新统计信息
func (nm *NormalMonitor) updateStats() {
	stats, err := nm.readProcNetDev()
	if err != nil {
		return
	}

	nm.mu.Lock()
	defer nm.mu.Unlock()

	now := time.Now()
	for name, rawStats := range stats {
		if _, exists := nm.interfaces[name]; exists {
			rawStats.Timestamp = now
			nm.lastStats[name] = rawStats
		}
	}
}

// readProcNetDev 读取 /proc/net/dev
func (nm *NormalMonitor) readProcNetDev() (map[string]*InterfaceRawStats, error) {
	file, err := os.Open("/proc/net/dev")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	stats := make(map[string]*InterfaceRawStats)
	scanner := bufio.NewScanner(file)

	// 跳过前两行标题
	scanner.Scan()
	scanner.Scan()

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 17 {
			continue
		}

		// 提取接口名称
		name := strings.TrimSuffix(fields[0], ":")

		// 解析统计数据
		rawStats := &InterfaceRawStats{}
		if val, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
			rawStats.RxBytes = val
		}
		if val, err := strconv.ParseUint(fields[2], 10, 64); err == nil {
			rawStats.RxPackets = val
		}
		if val, err := strconv.ParseUint(fields[3], 10, 64); err == nil {
			rawStats.RxErrors = val
		}
		if val, err := strconv.ParseUint(fields[4], 10, 64); err == nil {
			rawStats.RxDropped = val
		}
		if val, err := strconv.ParseUint(fields[9], 10, 64); err == nil {
			rawStats.TxBytes = val
		}
		if val, err := strconv.ParseUint(fields[10], 10, 64); err == nil {
			rawStats.TxPackets = val
		}
		if val, err := strconv.ParseUint(fields[11], 10, 64); err == nil {
			rawStats.TxErrors = val
		}
		if val, err := strconv.ParseUint(fields[13], 10, 64); err == nil {
			rawStats.TxDropped = val
		}

		stats[name] = rawStats
	}

	return stats, scanner.Err()
}

// GetNetworkStats 获取网络统计信息
func (nm *NormalMonitor) GetNetworkStats() (*NetworkStats, error) {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	stats := &NetworkStats{
		Mode:       TrafficModeNormal,
		Interfaces: make([]InterfaceStats, 0, len(nm.interfaces)),
		Timestamp:  time.Now(),
	}

	for name, iface := range nm.interfaces {
		if lastStat, exists := nm.lastStats[name]; exists {
			ifaceStats := InterfaceStats{
				Name:      name,
				Mode:      "normal",
				RxBytes:   lastStat.RxBytes,
				TxBytes:   lastStat.TxBytes,
				RxPackets: lastStat.RxPackets,
				TxPackets: lastStat.TxPackets,
				Dropped:   lastStat.RxDropped + lastStat.TxDropped,
				Errors:    lastStat.RxErrors + lastStat.TxErrors,
				IsActive:  iface.IsActive,
				Speed:     iface.Speed,
				Duplex:    iface.Duplex,
			}

			// 计算速率（如果有之前的统计数据）
			if prevName := name + "_prev"; nm.lastStats[prevName] != nil {
				prevStat := nm.lastStats[prevName]
				timeDiff := lastStat.Timestamp.Sub(prevStat.Timestamp).Seconds()
				if timeDiff > 0 {
					rxByteDiff := float64(lastStat.RxBytes - prevStat.RxBytes)
					txByteDiff := float64(lastStat.TxBytes - prevStat.TxBytes)

					// 转换为 Mbps
					ifaceStats.RxRate = (rxByteDiff * 8) / (timeDiff * 1024 * 1024)
					ifaceStats.TxRate = (txByteDiff * 8) / (timeDiff * 1024 * 1024)
				}
			}

			stats.Interfaces = append(stats.Interfaces, ifaceStats)
			stats.TotalRxBytes += ifaceStats.RxBytes
			stats.TotalTxBytes += ifaceStats.TxBytes
			stats.TotalRxPackets += ifaceStats.RxPackets
			stats.TotalTxPackets += ifaceStats.TxPackets
			stats.TotalDropped += ifaceStats.Dropped
			stats.TotalRxRate += ifaceStats.RxRate
			stats.TotalTxRate += ifaceStats.TxRate

			// 保存当前统计为之前的统计
			prevStat := *lastStat
			nm.lastStats[name+"_prev"] = &prevStat
		}
	}

	return stats, nil
}

// GetInterfaceList 获取接口列表
func (nm *NormalMonitor) GetInterfaceList() ([]NetworkInterface, error) {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	interfaces := make([]NetworkInterface, 0, len(nm.interfaces))
	for _, iface := range nm.interfaces {
		interfaces = append(interfaces, NetworkInterface{
			Name:     iface.Name,
			Type:     "normal",
			IsActive: iface.IsActive,
			Speed:    iface.Speed,
			MAC:      iface.MAC,
		})
	}

	return interfaces, nil
}

// GetDetailedStats 获取详细统计信息
func (nm *NormalMonitor) GetDetailedStats(interfaceName string) (*DetailedStats, error) {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	iface, exists := nm.interfaces[interfaceName]
	if !exists {
		return nil, fmt.Errorf("interface %s not found", interfaceName)
	}

	lastStat, exists := nm.lastStats[interfaceName]
	if !exists {
		return nil, fmt.Errorf("no stats available for interface %s", interfaceName)
	}

	detailed := &DetailedStats{
		InterfaceStats: InterfaceStats{
			Name:      interfaceName,
			Mode:      "normal",
			RxBytes:   lastStat.RxBytes,
			TxBytes:   lastStat.TxBytes,
			RxPackets: lastStat.RxPackets,
			TxPackets: lastStat.TxPackets,
			Dropped:   lastStat.RxDropped + lastStat.TxDropped,
			Errors:    lastStat.RxErrors + lastStat.TxErrors,
			IsActive:  iface.IsActive,
			Speed:     iface.Speed,
			Duplex:    iface.Duplex,
		},
		LinkStats: nm.getLinkStats(interfaceName),
	}

	return detailed, nil
}

// getLinkStats 获取链路统计
func (nm *NormalMonitor) getLinkStats(interfaceName string) LinkStats {
	linkStats := LinkStats{
		Speed:     nm.interfaces[interfaceName].Speed,
		Duplex:    nm.interfaces[interfaceName].Duplex,
		OperState: nm.getOperState(interfaceName),
	}

	// 读取载波状态
	carrierPath := fmt.Sprintf("/sys/class/net/%s/carrier", interfaceName)
	if data, err := os.ReadFile(carrierPath); err == nil {
		linkStats.Carrier = strings.TrimSpace(string(data)) == "1"
		linkStats.LinkUp = linkStats.Carrier
	}

	// 读取休眠状态
	dormantPath := fmt.Sprintf("/sys/class/net/%s/dormant", interfaceName)
	if data, err := os.ReadFile(dormantPath); err == nil {
		linkStats.Dormant = strings.TrimSpace(string(data)) == "1"
	}

	// 获取驱动信息
	linkStats.DriverName, linkStats.DriverVer, linkStats.FirmwareVer = nm.getDriverInfo(interfaceName)

	return linkStats
}

// getOperState 获取操作状态
func (nm *NormalMonitor) getOperState(interfaceName string) string {
	operStatePath := fmt.Sprintf("/sys/class/net/%s/operstate", interfaceName)
	if data, err := os.ReadFile(operStatePath); err == nil {
		return strings.TrimSpace(string(data))
	}
	return "unknown"
}

// getDriverInfo 获取驱动信息
func (nm *NormalMonitor) getDriverInfo(interfaceName string) (string, string, string) {
	cmd := exec.Command("ethtool", "-i", interfaceName)
	output, err := cmd.Output()
	if err != nil {
		return "unknown", "unknown", "unknown"
	}

	var driver, version, firmware string
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "driver:") {
			driver = strings.TrimSpace(strings.TrimPrefix(line, "driver:"))
		} else if strings.HasPrefix(line, "version:") {
			version = strings.TrimSpace(strings.TrimPrefix(line, "version:"))
		} else if strings.HasPrefix(line, "firmware-version:") {
			firmware = strings.TrimSpace(strings.TrimPrefix(line, "firmware-version:"))
		}
	}

	return driver, version, firmware
}

// IsHealthy 检查健康状态
func (nm *NormalMonitor) IsHealthy() bool {
	return nm.running && len(nm.interfaces) > 0
}

// GetMode 获取模式
func (nm *NormalMonitor) GetMode() TrafficMode {
	return TrafficModeNormal
}
