package monitor

import (
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	"suricata-api/internal/logger"
)

// DPDKMonitor DPDK模式流量监控器
type DPDKMonitor struct {
	config    *TrafficManagerConfig
	client    *DPDKTelemetryClient
	ports     map[int]*DPDKPortInfo
	lastStats map[string]*DPDKPortStats // 改为字符串键
	mu        sync.RWMutex
	running   bool
	stopCh    chan struct{}
}

// DPDKPortInfo DPDK端口信息
type DPDKPortInfo struct {
	PortID      int    `json:"port_id"`
	Name        string `json:"name"`
	MAC         string `json:"mac"`
	Driver      string `json:"driver"`
	State       string `json:"state"`
	LinkStatus  string `json:"link_status"`
	LinkSpeed   uint64 `json:"link_speed"`
	LinkDuplex  string `json:"link_duplex"`
	MTU         uint32 `json:"mtu"`
	NumQueues   int    `json:"num_queues"`
	NumRxQueues int    `json:"num_rx_queues"`
	NumTxQueues int    `json:"num_tx_queues"`
}

// DPDKPortStats DPDK端口统计
type DPDKPortStats struct {
	PortID     int              `json:"port_id"`
	RxPackets  uint64           `json:"rx_packets"`
	TxPackets  uint64           `json:"tx_packets"`
	RxBytes    uint64           `json:"rx_bytes"`
	TxBytes    uint64           `json:"tx_bytes"`
	RxDropped  uint64           `json:"rx_dropped"`
	TxDropped  uint64           `json:"tx_dropped"`
	RxErrors   uint64           `json:"rx_errors"`
	TxErrors   uint64           `json:"tx_errors"`
	RxMissed   uint64           `json:"rx_missed"`
	QueueStats []DPDKQueueStats `json:"queue_stats"`
	Timestamp  time.Time        `json:"timestamp"`
}

// DPDKQueueStats DPDK队列统计
type DPDKQueueStats struct {
	QueueID   int    `json:"queue_id"`
	QueueType string `json:"queue_type"` // "rx" or "tx"
	Packets   uint64 `json:"packets"`
	Bytes     uint64 `json:"bytes"`
	Dropped   uint64 `json:"dropped"`
	Errors    uint64 `json:"errors"`
}

// DPDKTelemetryClient DPDK Telemetry客户端
type DPDKTelemetryClient struct {
	socketPath string
	conn       net.Conn
	mu         sync.Mutex
	logger     *logger.Logger
}

// NewDPDKMonitor 创建DPDK监控器
func NewDPDKMonitor(config *TrafficManagerConfig) *DPDKMonitor {
	return &DPDKMonitor{
		config:    config,
		ports:     make(map[int]*DPDKPortInfo),
		lastStats: make(map[string]*DPDKPortStats), // 修改为字符串键
		stopCh:    make(chan struct{}),
	}
}

// NewDPDKTelemetryClient 创建DPDK Telemetry客户端
func NewDPDKTelemetryClient(socketPath string) *DPDKTelemetryClient {
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return nil
	}

	return &DPDKTelemetryClient{
		socketPath: socketPath,
		conn:       conn,
		logger:     logger.GetGlobalLogger(),
	}
}

// Close 关闭客户端连接
func (client *DPDKTelemetryClient) Close() error {
	if client.conn != nil {
		return client.conn.Close()
	}
	return nil
}

// sendCommand 发送命令到DPDK Telemetry
func (client *DPDKTelemetryClient) sendCommand(command string) (map[string]interface{}, error) {
	client.mu.Lock()
	defer client.mu.Unlock()

	if client.conn == nil {
		client.logger.Error("DPDK Telemetry 连接未建立")
		return nil, fmt.Errorf("connection not established")
	}

	// 发送命令
	_, err := client.conn.Write([]byte(command + "\n"))
	if err != nil {
		client.logger.Error("发送DPDK命令失败: %v", err)
		return nil, err
	}

	// 读取响应
	buffer := make([]byte, 8192)
	n, err := client.conn.Read(buffer)
	if err != nil {
		client.logger.Error("读取DPDK响应失败: %v", err)
		return nil, err
	}

	// 解析JSON响应
	var response map[string]interface{}
	if err := json.Unmarshal(buffer[:n], &response); err != nil {
		client.logger.Error("解析DPDK JSON响应失败: %v", err)
		return nil, err
	}

	return response, nil
}

// GetPortList 获取端口列表
func (client *DPDKTelemetryClient) GetPortList() ([]int, error) {
	response, err := client.sendCommand("/ethdev/list")
	if err != nil {
		return nil, err
	}

	// 解析端口列表
	var ports []int
	if portList, ok := response["data"].([]interface{}); ok {
		for _, port := range portList {
			if portID, ok := port.(float64); ok {
				ports = append(ports, int(portID))
			}
		}
	}

	return ports, nil
}

// GetPortInfo 获取端口信息
func (client *DPDKTelemetryClient) GetPortInfo(portID int) (*DPDKPortInfo, error) {
	command := fmt.Sprintf("/ethdev/info,%d", portID)
	response, err := client.sendCommand(command)
	if err != nil {
		return nil, err
	}

	// 解析端口信息
	portInfo := &DPDKPortInfo{PortID: portID}
	if data, ok := response["data"].(map[string]interface{}); ok {
		if name, ok := data["name"].(string); ok {
			portInfo.Name = name
		}
		if mac, ok := data["mac_addr"].(string); ok {
			portInfo.MAC = mac
		}
		if driver, ok := data["driver_name"].(string); ok {
			portInfo.Driver = driver
		}
		if state, ok := data["dev_flags"].(string); ok {
			portInfo.State = state
		}
		if mtu, ok := data["mtu"].(float64); ok {
			portInfo.MTU = uint32(mtu)
		}
		if numRxQueues, ok := data["nb_rx_queues"].(float64); ok {
			portInfo.NumRxQueues = int(numRxQueues)
		}
		if numTxQueues, ok := data["nb_tx_queues"].(float64); ok {
			portInfo.NumTxQueues = int(numTxQueues)
		}
		portInfo.NumQueues = portInfo.NumRxQueues + portInfo.NumTxQueues
	}

	return portInfo, nil
}

// GetPortStats 获取端口统计
func (client *DPDKTelemetryClient) GetPortStats(portID int) (*DPDKPortStats, error) {
	command := fmt.Sprintf("/ethdev/stats,%d", portID)
	response, err := client.sendCommand(command)
	if err != nil {
		return nil, err
	}

	// 解析端口统计
	stats := &DPDKPortStats{
		PortID:    portID,
		Timestamp: time.Now(),
	}

	if data, ok := response["data"].(map[string]interface{}); ok {
		if rxPackets, ok := data["ipackets"].(float64); ok {
			stats.RxPackets = uint64(rxPackets)
		}
		if txPackets, ok := data["opackets"].(float64); ok {
			stats.TxPackets = uint64(txPackets)
		}
		if rxBytes, ok := data["ibytes"].(float64); ok {
			stats.RxBytes = uint64(rxBytes)
		}
		if txBytes, ok := data["obytes"].(float64); ok {
			stats.TxBytes = uint64(txBytes)
		}
		if rxDropped, ok := data["imissed"].(float64); ok {
			stats.RxDropped = uint64(rxDropped)
		}
		if rxErrors, ok := data["ierrors"].(float64); ok {
			stats.RxErrors = uint64(rxErrors)
		}
		if txErrors, ok := data["oerrors"].(float64); ok {
			stats.TxErrors = uint64(txErrors)
		}
		if rxMissed, ok := data["imissed"].(float64); ok {
			stats.RxMissed = uint64(rxMissed)
		}
	}

	return stats, nil
}

// GetQueueStats 获取队列统计
func (client *DPDKTelemetryClient) GetQueueStats(portID int, queueID int, queueType string) (*DPDKQueueStats, error) {
	var command string
	if queueType == "rx" {
		command = fmt.Sprintf("/ethdev/rxq_stats,%d,%d", portID, queueID)
	} else {
		command = fmt.Sprintf("/ethdev/txq_stats,%d,%d", portID, queueID)
	}

	response, err := client.sendCommand(command)
	if err != nil {
		return nil, err
	}

	// 解析队列统计
	queueStats := &DPDKQueueStats{
		QueueID:   queueID,
		QueueType: queueType,
	}

	if data, ok := response["data"].(map[string]interface{}); ok {
		if packets, ok := data["packets"].(float64); ok {
			queueStats.Packets = uint64(packets)
		}
		if bytes, ok := data["bytes"].(float64); ok {
			queueStats.Bytes = uint64(bytes)
		}
		if dropped, ok := data["dropped"].(float64); ok {
			queueStats.Dropped = uint64(dropped)
		}
		if errors, ok := data["errors"].(float64); ok {
			queueStats.Errors = uint64(errors)
		}
	}

	return queueStats, nil
}

// Start 启动DPDK监控
func (dm *DPDKMonitor) Start() error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	if dm.running {
		return fmt.Errorf("DPDK monitor already running")
	}

	// 找到可用的DPDK socket
	var socketPath string
	for _, path := range dm.config.DPDKSocketPaths {
		if client := NewDPDKTelemetryClient(path); client != nil {
			socketPath = path
			client.Close()
			break
		}
	}

	if socketPath == "" {
		return fmt.Errorf("no available DPDK telemetry socket found")
	}

	// 创建客户端
	dm.client = NewDPDKTelemetryClient(socketPath)
	if dm.client == nil {
		return fmt.Errorf("failed to create DPDK telemetry client")
	}

	// 发现端口
	if err := dm.discoverPorts(); err != nil {
		dm.client.Close()
		return fmt.Errorf("failed to discover DPDK ports: %w", err)
	}

	dm.running = true

	// 启动统计收集
	go dm.collectStats()

	return nil
}

// Stop 停止DPDK监控
func (dm *DPDKMonitor) Stop() error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	if !dm.running {
		return nil
	}

	close(dm.stopCh)
	dm.running = false

	if dm.client != nil {
		dm.client.Close()
	}

	return nil
}

// discoverPorts 发现DPDK端口
func (dm *DPDKMonitor) discoverPorts() error {
	portList, err := dm.client.GetPortList()
	if err != nil {
		return err
	}

	for _, portID := range portList {
		portInfo, err := dm.client.GetPortInfo(portID)
		if err != nil {
			continue // 跳过获取失败的端口
		}
		dm.ports[portID] = portInfo
	}

	return nil
}

// collectStats 收集统计信息
func (dm *DPDKMonitor) collectStats() {
	ticker := time.NewTicker(dm.config.StatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			dm.updateStats()
		case <-dm.stopCh:
			return
		}
	}
}

// updateStats 更新统计信息
func (dm *DPDKMonitor) updateStats() {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	for portID := range dm.ports {
		if stats, err := dm.client.GetPortStats(portID); err == nil {
			// 获取队列统计
			portInfo := dm.ports[portID]
			for i := 0; i < portInfo.NumRxQueues; i++ {
				if queueStats, err := dm.client.GetQueueStats(portID, i, "rx"); err == nil {
					stats.QueueStats = append(stats.QueueStats, *queueStats)
				}
			}
			for i := 0; i < portInfo.NumTxQueues; i++ {
				if queueStats, err := dm.client.GetQueueStats(portID, i, "tx"); err == nil {
					stats.QueueStats = append(stats.QueueStats, *queueStats)
				}
			}

			portKey := fmt.Sprintf("%d", portID) // 转换为字符串键
			dm.lastStats[portKey] = stats
		}
	}
}

// GetNetworkStats 获取网络统计信息
func (dm *DPDKMonitor) GetNetworkStats() (*NetworkStats, error) {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	stats := &NetworkStats{
		Mode:       TrafficModeDPDK,
		Interfaces: make([]InterfaceStats, 0, len(dm.ports)),
		Timestamp:  time.Now(),
	}

	for portID, portInfo := range dm.ports {
		portKey := fmt.Sprintf("%d", portID) // 转换为字符串键
		if lastStat, exists := dm.lastStats[portKey]; exists {
			ifaceStats := InterfaceStats{
				Name:      portInfo.Name,
				Mode:      "dpdk",
				RxBytes:   lastStat.RxBytes,
				TxBytes:   lastStat.TxBytes,
				RxPackets: lastStat.RxPackets,
				TxPackets: lastStat.TxPackets,
				Dropped:   lastStat.RxDropped + lastStat.TxDropped,
				Errors:    lastStat.RxErrors + lastStat.TxErrors,
				IsActive:  portInfo.State == "running",
				Speed:     portInfo.LinkSpeed,
				Duplex:    portInfo.LinkDuplex,
			}

			// 计算速率
			prevKey := fmt.Sprintf("%d_prev", portID)
			if dm.lastStats[prevKey] != nil {
				prevStat := dm.lastStats[prevKey]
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
			dm.lastStats[fmt.Sprintf("%d_prev", portID)] = &prevStat
		}
	}

	return stats, nil
}

// GetInterfaceList 获取接口列表
func (dm *DPDKMonitor) GetInterfaceList() ([]NetworkInterface, error) {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	interfaces := make([]NetworkInterface, 0, len(dm.ports))
	for _, portInfo := range dm.ports {
		interfaces = append(interfaces, NetworkInterface{
			Name:     portInfo.Name,
			Type:     "dpdk",
			IsActive: portInfo.State == "running",
			Speed:    portInfo.LinkSpeed,
			MAC:      portInfo.MAC,
		})
	}

	return interfaces, nil
}

// GetDetailedStats 获取详细统计信息
func (dm *DPDKMonitor) GetDetailedStats(interfaceName string) (*DetailedStats, error) {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	// 查找匹配的端口
	var portID int = -1
	var portInfo *DPDKPortInfo
	for id, info := range dm.ports {
		if info.Name == interfaceName {
			portID = id
			portInfo = info
			break
		}
	}

	if portID == -1 {
		return nil, fmt.Errorf("DPDK interface %s not found", interfaceName)
	}

	portKey := fmt.Sprintf("%d", portID) // 转换为字符串键
	lastStat, exists := dm.lastStats[portKey]
	if !exists {
		return nil, fmt.Errorf("no stats available for DPDK interface %s", interfaceName)
	}

	// 转换队列统计
	queueStats := make([]QueueStats, len(lastStat.QueueStats))
	for i, dpdkQueue := range lastStat.QueueStats {
		queueStats[i] = QueueStats{
			QueueID:   dpdkQueue.QueueID,
			RxPackets: dpdkQueue.Packets,
			RxBytes:   dpdkQueue.Bytes,
			Dropped:   dpdkQueue.Dropped,
		}
	}

	detailed := &DetailedStats{
		InterfaceStats: InterfaceStats{
			Name:      portInfo.Name,
			Mode:      "dpdk",
			RxBytes:   lastStat.RxBytes,
			TxBytes:   lastStat.TxBytes,
			RxPackets: lastStat.RxPackets,
			TxPackets: lastStat.TxPackets,
			Dropped:   lastStat.RxDropped + lastStat.TxDropped,
			Errors:    lastStat.RxErrors + lastStat.TxErrors,
			IsActive:  portInfo.State == "running",
			Speed:     portInfo.LinkSpeed,
			Duplex:    portInfo.LinkDuplex,
		},
		QueueStats: queueStats,
		LinkStats: LinkStats{
			LinkUp:     portInfo.LinkStatus == "up",
			Speed:      portInfo.LinkSpeed,
			Duplex:     portInfo.LinkDuplex,
			OperState:  portInfo.State,
			DriverName: portInfo.Driver,
		},
	}

	return detailed, nil
}

// IsHealthy 检查健康状态
func (dm *DPDKMonitor) IsHealthy() bool {
	return dm.running && dm.client != nil && len(dm.ports) > 0
}

// GetMode 获取模式
func (dm *DPDKMonitor) GetMode() TrafficMode {
	return TrafficModeDPDK
}
