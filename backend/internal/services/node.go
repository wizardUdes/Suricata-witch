package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"netwatch/internal/models"
	"netwatch/pkg/logger"
	"netwatch/pkg/redis"

	"gorm.io/gorm"
)

// NodeService 节点服务
type NodeService struct {
	db              *gorm.DB
	redisClient     *redis.Client
	httpClient      *http.Client
	healthTicker    *time.Ticker
	stopHealthCheck chan struct{}
}

// NewNodeService 创建节点服务
func NewNodeService(db *gorm.DB, redisClient *redis.Client) *NodeService {
	service := &NodeService{
		db:          db,
		redisClient: redisClient,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		stopHealthCheck: make(chan struct{}),
	}

	// 启动定期健康检查
	service.startPeriodicHealthCheck()

	return service
}

// startPeriodicHealthCheck 启动基于心跳超时的健康检查
func (s *NodeService) startPeriodicHealthCheck() {
	// 每2分钟检查一次节点心跳超时状态
	s.healthTicker = time.NewTicker(2 * time.Minute)

	go func() {
		for {
			select {
			case <-s.healthTicker.C:
				// 执行基于心跳超时的健康检查
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
				if err := s.performHeartbeatTimeoutCheck(ctx); err != nil {
					logger.Error("心跳超时检查失败", logger.Err(err))
				}
				cancel()
			case <-s.stopHealthCheck:
				s.healthTicker.Stop()
				return
			}
		}
	}()

	logger.Info("基于心跳的节点健康检查已启动，间隔: 2分钟")
}

// performHeartbeatTimeoutCheck 执行基于心跳超时的健康检查
func (s *NodeService) performHeartbeatTimeoutCheck(ctx context.Context) error {
	// 获取所有节点
	var nodes []models.Node
	if err := s.db.WithContext(ctx).Find(&nodes).Error; err != nil {
		return fmt.Errorf("获取节点列表失败: %w", err)
	}

	if len(nodes) == 0 {
		return nil
	}

	logger.Debug("开始心跳超时检查", logger.Int("node_count", len(nodes)))

	// 心跳超时阈值：5分钟（suricata-api默认心跳间隔通常为1-3分钟）
	heartbeatTimeout := 5 * time.Minute
	now := time.Now()

	var onlineCount, offlineCount, timeoutCount int

	for _, node := range nodes {
		// 检查节点最后心跳时间
		if node.LastSeen == nil {
			// 没有心跳记录，标记为离线
			if node.Status != models.NodeStatusOffline {
				s.updateNodeStatusToOffline(ctx, node.ID)
				offlineCount++
				logger.Warn("节点无心跳记录，标记为离线",
					logger.String("node_id", node.ID),
					logger.String("node_name", node.Name))
			}
			continue
		}

		// 检查心跳是否超时
		timeSinceLastSeen := now.Sub(*node.LastSeen)
		if timeSinceLastSeen > heartbeatTimeout {
			// 心跳超时，标记为离线
			if node.Status != models.NodeStatusOffline {
				s.updateNodeStatusToOffline(ctx, node.ID)
				timeoutCount++
				logger.Warn("节点心跳超时，标记为离线",
					logger.String("node_id", node.ID),
					logger.String("node_name", node.Name),
					logger.Duration("timeout_duration", timeSinceLastSeen))
			}
		} else {
			// 心跳正常，确保状态为在线
			if node.Status != models.NodeStatusOnline {
				s.updateNodeStatusToOnline(ctx, node.ID)
				onlineCount++
				logger.Info("节点心跳正常，标记为在线",
					logger.String("node_id", node.ID),
					logger.String("node_name", node.Name))
			}
		}
	}

	logger.Info("心跳超时检查完成",
		logger.Int("total", len(nodes)),
		logger.Int("online_updated", onlineCount),
		logger.Int("offline_no_heartbeat", offlineCount),
		logger.Int("timeout_offline", timeoutCount))

	return nil
}

// StopHealthCheck 停止健康检查
func (s *NodeService) StopHealthCheck() {
	close(s.stopHealthCheck)
	if s.healthTicker != nil {
		s.healthTicker.Stop()
	}
	logger.Info("节点健康检查已停止")
}

// Create 创建节点
func (s *NodeService) Create(ctx context.Context, node *models.Node) error {
	// 检查节点名称是否已存在
	var count int64
	if err := s.db.WithContext(ctx).Model(&models.Node{}).Where("name = ?", node.Name).Count(&count).Error; err != nil {
		return fmt.Errorf("检查节点名称失败: %w", err)
	}
	if count > 0 {
		return errors.New("节点名称已存在")
	}

	// 检查IP是否已存在
	if err := s.db.WithContext(ctx).Model(&models.Node{}).Where("ip = ?", node.IP).Count(&count).Error; err != nil {
		return fmt.Errorf("检查节点IP失败: %w", err)
	}
	if count > 0 {
		return errors.New("节点IP已存在")
	}

	// 创建节点
	if err := s.db.WithContext(ctx).Create(node).Error; err != nil {
		return fmt.Errorf("创建节点失败: %w", err)
	}

	return nil
}

// GetByID 根据ID获取节点
func (s *NodeService) GetByID(ctx context.Context, id string) (*models.Node, error) {
	var node models.Node
	if err := s.db.WithContext(ctx).First(&node, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("节点不存在")
		}
		return nil, fmt.Errorf("获取节点失败: %w", err)
	}
	return &node, nil
}

// List 获取节点列表
func (s *NodeService) List(ctx context.Context, page, pageSize int) ([]models.Node, int64, error) {
	var nodes []models.Node
	var total int64

	// 获取总数
	if err := s.db.WithContext(ctx).Model(&models.Node{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取节点总数失败: %w", err)
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	if err := s.db.WithContext(ctx).Offset(offset).Limit(pageSize).Find(&nodes).Error; err != nil {
		return nil, 0, fmt.Errorf("获取节点列表失败: %w", err)
	}

	return nodes, total, nil
}

// Update 更新节点
func (s *NodeService) Update(ctx context.Context, id string, node *models.Node) error {
	// 检查节点是否存在
	var existingNode models.Node
	if err := s.db.WithContext(ctx).First(&existingNode, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("节点不存在")
		}
		return fmt.Errorf("获取节点失败: %w", err)
	}

	// 记录旧的节点名称，用于后续通知suricata-api
	oldName := existingNode.Name
	newName := node.Name

	// 检查名称是否被其他节点使用
	if node.Name != existingNode.Name {
		var count int64
		if err := s.db.WithContext(ctx).Model(&models.Node{}).Where("name = ? AND id != ?", node.Name, id).Count(&count).Error; err != nil {
			return fmt.Errorf("检查节点名称失败: %w", err)
		}
		if count > 0 {
			return errors.New("节点名称已存在")
		}
	}

	// 检查IP是否被其他节点使用
	if node.IP != existingNode.IP {
		var count int64
		if err := s.db.WithContext(ctx).Model(&models.Node{}).Where("ip = ? AND id != ?", node.IP, id).Count(&count).Error; err != nil {
			return fmt.Errorf("检查节点IP失败: %w", err)
		}
		if count > 0 {
			return errors.New("节点IP已存在")
		}
	}

	// 更新节点
	if err := s.db.WithContext(ctx).Model(&existingNode).Updates(node).Error; err != nil {
		return fmt.Errorf("更新节点失败: %w", err)
	}

	// 如果节点名称发生了变化，通知suricata-api更新
	if oldName != newName && existingNode.Status == models.NodeStatusOnline {
		go s.notifyNodeNameChange(ctx, &existingNode, newName)
	}

	return nil
}

// notifyNodeNameChange 通知suricata-api节点名称已更改
func (s *NodeService) notifyNodeNameChange(ctx context.Context, node *models.Node, newName string) {
	// 构建请求URL
	url := fmt.Sprintf("http://%s:%d/api/node/name", node.IP, node.Port)

	// 准备请求数据
	requestData := map[string]interface{}{
		"name": newName,
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		logger.Error("序列化节点名称更新数据失败",
			logger.String("node_id", node.ID),
			logger.Err(err))
		return
	}

	// 创建请求
	req, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewBuffer(jsonData))
	if err != nil {
		logger.Error("创建节点名称更新请求失败",
			logger.String("node_id", node.ID),
			logger.Err(err))
		return
	}

	// 设置认证头和内容类型
	req.Header.Set("X-Auth-Token", "suricata-api-token")
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := s.httpClient.Do(req)
	if err != nil {
		logger.Warn("通知suricata-api更新节点名称失败",
			logger.String("node_id", node.ID),
			logger.String("url", url),
			logger.Err(err))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		logger.Info("成功通知suricata-api更新节点名称",
			logger.String("node_id", node.ID),
			logger.String("old_name", node.Name),
			logger.String("new_name", newName))
	} else {
		body, _ := io.ReadAll(resp.Body)
		logger.Warn("suricata-api拒绝更新节点名称",
			logger.String("node_id", node.ID),
			logger.Int("status_code", resp.StatusCode),
			logger.String("response", string(body)))
	}
}

// Delete 删除节点
func (s *NodeService) Delete(ctx context.Context, id string) error {
	// 检查节点是否存在
	var node models.Node
	if err := s.db.WithContext(ctx).First(&node, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("节点不存在")
		}
		return fmt.Errorf("获取节点失败: %w", err)
	}

	// 删除节点
	if err := s.db.WithContext(ctx).Delete(&node).Error; err != nil {
		return fmt.Errorf("删除节点失败: %w", err)
	}

	return nil
}

// GetStatus 获取节点状态
func (s *NodeService) GetStatus(ctx context.Context, id string) (*models.Node, error) {
	node, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 从Redis获取实时状态信息
	key := fmt.Sprintf("node:status:%s", id)
	if s.redisClient != nil {
		statusData, err := s.redisClient.HGetAll(ctx, key)
		if err == nil && len(statusData) > 0 {
			// 解析状态数据并更新节点信息
			// 这里简化处理，实际项目中可能需要更复杂的解析逻辑
		}
	}

	return node, nil
}

// UpdateStatus 更新节点状态
func (s *NodeService) UpdateStatus(ctx context.Context, id string, status map[string]interface{}) error {
	// 更新数据库中的状态
	if err := s.db.WithContext(ctx).Model(&models.Node{}).Where("id = ?", id).Updates(status).Error; err != nil {
		return fmt.Errorf("更新节点状态失败: %w", err)
	}
	// 将结构体序列化为 JSON
	statusJSON, err := json.Marshal(status)
	if err != nil {
		return fmt.Errorf("序列化状态失败: %w", err)
	}
	// 同时更新Redis中的状态信息
	if s.redisClient != nil {
		key := fmt.Sprintf("node:status:%s", id)
		// 设置过期时间为5分钟
		if err := s.redisClient.Set(ctx, key, statusJSON, 5*time.Minute); err != nil {
			return fmt.Errorf("更新Redis状态失败: %w", err)
		}
	}

	return nil
}

// CheckAllNodesHealth 检查所有节点健康状态（基于心跳）
func (s *NodeService) CheckAllNodesHealth(ctx context.Context) error {
	// 直接调用心跳超时检查
	return s.performHeartbeatTimeoutCheck(ctx)
}

// RestartNode 重启节点
func (s *NodeService) RestartNode(ctx context.Context, id string) error {
	// 获取节点信息
	node, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 构建请求URL
	url := fmt.Sprintf("http://%s:%d/api/restart", node.IP, node.Port)

	// 创建请求
	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return fmt.Errorf("创建重启请求失败: %w", err)
	}

	// 设置认证头
	req.Header.Set("X-Auth-Token", "suricata-api-token")

	// 发送请求
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("连接节点失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("重启节点失败: %s", string(body))
	}

	// 更新节点状态
	if err := s.UpdateStatus(ctx, id, map[string]interface{}{
		"status": models.NodeStatusOnline,
	}); err != nil {
		return fmt.Errorf("更新节点状态失败: %w", err)
	}

	return nil
}

// GetOnlineNodes 获取在线节点列表
func (s *NodeService) GetOnlineNodes(ctx context.Context) ([]models.Node, error) {
	var nodes []models.Node
	if err := s.db.WithContext(ctx).Where("status = ?", models.NodeStatusOnline).Find(&nodes).Error; err != nil {
		return nil, fmt.Errorf("获取在线节点失败: %w", err)
	}
	return nodes, nil
}

// RegisterNode 节点注册
func (s *NodeService) RegisterNode(ctx context.Context, regData map[string]interface{}) (*models.Node, error) {
	// 解析注册数据
	name, ok := regData["name"].(string)
	if !ok || name == "" {
		return nil, errors.New("节点名称不能为空")
	}

	ip, ok := regData["ip"].(string)
	if !ok || ip == "" {
		return nil, errors.New("节点IP不能为空")
	}

	port, ok := regData["port"].(float64)
	if !ok {
		port = 8080 // 默认端口
	}

	// 检查节点是否已存在
	var existingNode models.Node
	err := s.db.WithContext(ctx).Where("name = ? OR ip = ?", name, ip).First(&existingNode).Error

	if err == nil {
		// 节点已存在，更新信息
		now := time.Now()
		updateData := map[string]interface{}{
			"status":     models.NodeStatusOnline,
			"last_seen":  &now,
			"updated_at": now,
		}

		// 更新其他可选字段
		if version, ok := regData["version"].(string); ok {
			updateData["version"] = version
		}
		if configPath, ok := regData["config_path"].(string); ok {
			updateData["config_path"] = configPath
		}
		if suricataStatus, ok := regData["suricata_status"].(float64); ok {
			updateData["suricata_status"] = int(suricataStatus)
		}

		if err := s.db.WithContext(ctx).Model(&existingNode).Updates(updateData).Error; err != nil {
			return nil, fmt.Errorf("更新节点信息失败: %w", err)
		}

		return &existingNode, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("查询节点失败: %w", err)
	}

	// 创建新节点
	now := time.Now()
	node := &models.Node{
		Name:     name,
		IP:       ip,
		Port:     int(port),
		Status:   models.NodeStatusOnline,
		LastSeen: &now,
	}

	// 设置可选字段
	if version, ok := regData["version"].(string); ok {
		node.Version = version
	}
	if configPath, ok := regData["config_path"].(string); ok {
		node.ConfigPath = configPath
	}
	if suricataStatus, ok := regData["suricata_status"].(float64); ok {
		node.SuricataStatus = int(suricataStatus)
	}

	if err := s.db.WithContext(ctx).Create(node).Error; err != nil {
		return nil, fmt.Errorf("创建节点失败: %w", err)
	}

	return node, nil
}

// UpdateHeartbeat 更新节点心跳
func (s *NodeService) UpdateHeartbeat(ctx context.Context, nodeName string, heartbeatData map[string]interface{}) error {
	// 首先尝试通过名称查找节点
	var node models.Node
	err := s.db.WithContext(ctx).Where("name = ?", nodeName).First(&node).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 如果通过名称找不到，尝试通过IP地址查找
		if nodeIP, ok := heartbeatData["ip"].(string); ok && nodeIP != "" {
			err = s.db.WithContext(ctx).Where("ip = ?", nodeIP).First(&node).Error
			if err == nil {
				logger.Info("通过IP地址找到节点，名称不匹配",
					logger.String("heartbeat_name", nodeName),
					logger.String("db_name", node.Name),
					logger.String("ip", nodeIP))
			}
		}
	}

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("节点不存在")
		}
		return fmt.Errorf("查询节点失败: %w", err)
	}

	// 准备更新数据
	now := time.Now()
	updateData := map[string]interface{}{
		"last_seen":  &now,
		"updated_at": now,
		"status":     models.NodeStatusOnline, // 收到心跳自动标记为在线
	}

	// 更新状态相关字段
	if status, ok := heartbeatData["status"].(float64); ok {
		updateData["status"] = int(status)
	}
	if suricataStatus, ok := heartbeatData["suricata_status"].(float64); ok {
		updateData["suricata_status"] = int(suricataStatus)
	}

	// 更新系统监控数据（如果有）
	if cpuUsage, ok := heartbeatData["cpu_usage"].(float64); ok {
		updateData["cpu_usage"] = cpuUsage
	}
	if memoryUsage, ok := heartbeatData["memory_usage"].(float64); ok {
		updateData["memory_usage"] = memoryUsage
	}
	if diskUsage, ok := heartbeatData["disk_usage"].(float64); ok {
		updateData["disk_usage"] = diskUsage
	}

	// 更新节点信息
	if err := s.db.WithContext(ctx).Model(&node).Updates(updateData).Error; err != nil {
		return fmt.Errorf("更新节点心跳失败: %w", err)
	}

	// 记录心跳接收日志（DEBUG级别，避免过多日志）
	logger.Debug("节点心跳更新成功",
		logger.String("heartbeat_name", nodeName),
		logger.String("db_name", node.Name),
		logger.String("node_id", node.ID),
		logger.Time("last_seen", now))

	return nil
}

// UnregisterNode 节点注销
func (s *NodeService) UnregisterNode(ctx context.Context, nodeName string) error {
	// 首先尝试通过名称查找节点
	var node models.Node
	err := s.db.WithContext(ctx).Where("name = ?", nodeName).First(&node).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 如果通过名称找不到，尝试通过IP地址查找（从请求中获取IP信息）
		// 由于注销时可能没有IP信息，我们记录日志但不报错
		logger.Warn("注销时找不到节点", logger.String("node_name", nodeName))
		return nil // 节点不存在，视为已注销
	} else if err != nil {
		return fmt.Errorf("查询节点失败: %w", err)
	}

	// 更新节点状态为离线
	updateData := map[string]interface{}{
		"status":     models.NodeStatusOffline,
		"updated_at": time.Now(),
	}

	if err := s.db.WithContext(ctx).Model(&node).Updates(updateData).Error; err != nil {
		return fmt.Errorf("更新节点状态失败: %w", err)
	}

	logger.Info("节点注销成功",
		logger.String("node_name", nodeName),
		logger.String("db_name", node.Name))

	return nil
}

// GetNodeStatistics 获取节点统计信息
func (s *NodeService) GetNodeStatistics(ctx context.Context) (map[string]interface{}, error) {
	var totalNodes int64
	var onlineNodes int64
	var offlineNodes int64
	var errorNodes int64

	// 获取总节点数
	if err := s.db.WithContext(ctx).Model(&models.Node{}).Count(&totalNodes).Error; err != nil {
		return nil, fmt.Errorf("获取节点总数失败: %w", err)
	}

	// 获取在线节点数
	if err := s.db.WithContext(ctx).Model(&models.Node{}).Where("status = ?", models.NodeStatusOnline).Count(&onlineNodes).Error; err != nil {
		return nil, fmt.Errorf("获取在线节点数失败: %w", err)
	}

	// 获取离线节点数
	if err := s.db.WithContext(ctx).Model(&models.Node{}).Where("status = ?", models.NodeStatusOffline).Count(&offlineNodes).Error; err != nil {
		return nil, fmt.Errorf("获取离线节点数失败: %w", err)
	}

	// 获取错误节点数
	if err := s.db.WithContext(ctx).Model(&models.Node{}).Where("status = ?", models.NodeStatusError).Count(&errorNodes).Error; err != nil {
		return nil, fmt.Errorf("获取错误节点数失败: %w", err)
	}

	return map[string]interface{}{
		"total":   totalNodes,
		"online":  onlineNodes,
		"offline": offlineNodes,
		"error":   errorNodes,
	}, nil
}

// CheckNodesHealth 检查指定节点的健康状态（基于心跳）
func (s *NodeService) CheckNodesHealth(ctx context.Context, nodeIDs []string, timeout time.Duration) ([]NodeHealthResult, error) {
	var nodes []models.Node

	if len(nodeIDs) == 0 {
		// 如果没有指定节点ID，检查所有节点
		if err := s.db.WithContext(ctx).Find(&nodes).Error; err != nil {
			return nil, fmt.Errorf("获取节点列表失败: %w", err)
		}
	} else {
		// 获取指定节点
		if err := s.db.WithContext(ctx).Where("id IN ?", nodeIDs).Find(&nodes).Error; err != nil {
			return nil, fmt.Errorf("获取指定节点失败: %w", err)
		}
	}

	results := make([]NodeHealthResult, 0, len(nodes))

	// 心跳超时阈值：5分钟
	heartbeatTimeout := 5 * time.Minute
	now := time.Now()

	for _, node := range nodes {
		result := NodeHealthResult{
			NodeID:    node.ID,
			NodeName:  node.Name,
			NodeIP:    node.IP,
			IsHealthy: false,
			CheckedAt: now,
		}

		// 检查节点最后心跳时间
		if node.LastSeen == nil {
			result.Error = "节点无心跳记录"
		} else {
			timeSinceLastSeen := now.Sub(*node.LastSeen)
			if timeSinceLastSeen > heartbeatTimeout {
				result.Error = fmt.Sprintf("心跳超时 %v", timeSinceLastSeen.Round(time.Second))
			} else {
				result.IsHealthy = true
				result.ResponseTime = fmt.Sprintf("最后心跳: %v前", timeSinceLastSeen.Round(time.Second))
			}
		}

		results = append(results, result)
	}

	return results, nil
}

// performHealthCheck 执行单个节点的健康检查（已弃用，现在使用心跳机制）
func (s *NodeService) performHealthCheck(ctx context.Context, node *models.Node, timeout time.Duration) NodeHealthResult {
	// 这个方法现在基于心跳数据，不再使用TCP/HTTP测试
	result := NodeHealthResult{
		NodeID:    node.ID,
		NodeName:  node.Name,
		NodeIP:    node.IP,
		IsHealthy: false,
		CheckedAt: time.Now(),
	}

	// 检查心跳状态
	if node.LastSeen == nil {
		result.Error = "节点无心跳记录"
		return result
	}

	// 心跳超时阈值：5分钟
	heartbeatTimeout := 5 * time.Minute
	timeSinceLastSeen := time.Now().Sub(*node.LastSeen)

	if timeSinceLastSeen > heartbeatTimeout {
		result.Error = fmt.Sprintf("心跳超时 %v", timeSinceLastSeen.Round(time.Second))
		return result
	}

	// 心跳正常
	result.IsHealthy = true
	result.ResponseTime = fmt.Sprintf("最后心跳: %v前", timeSinceLastSeen.Round(time.Second))

	return result
}

// checkTCPConnection 检查TCP连接
func (s *NodeService) checkTCPConnection(ctx context.Context, ip string, port int, timeout time.Duration) bool {
	address := fmt.Sprintf("%s:%d", ip, port)

	dialer := &net.Dialer{
		Timeout: timeout,
	}

	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		logger.Debug("TCP连接失败",
			logger.String("address", address),
			logger.Err(err))
		return false
	}
	defer conn.Close()

	return true
}

// checkHTTPAPI 检查HTTP API健康状态
func (s *NodeService) checkHTTPAPI(ctx context.Context, ip string, port int, timeout time.Duration) (bool, float64, error) {
	start := time.Now()

	// 构建健康检查URL
	url := fmt.Sprintf("http://%s:%d/api/health", ip, port)

	// 创建HTTP客户端
	client := &http.Client{
		Timeout: timeout,
	}

	// 创建请求
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return false, 0, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置认证头（如果需要）
	req.Header.Set("X-Auth-Token", "suricata-api-token")
	req.Header.Set("User-Agent", "NetWatch-HealthChecker/1.0")

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		return false, 0, fmt.Errorf("HTTP请求失败: %w", err)
	}
	defer resp.Body.Close()

	responseTime := time.Since(start).Seconds() * 1000 // 转换为毫秒

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return false, responseTime, fmt.Errorf("API返回错误状态码 %d: %s", resp.StatusCode, string(body))
	}

	// 尝试解析响应体
	var healthResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&healthResp); err != nil {
		// 如果无法解析JSON，但状态码是200，认为基本健康
		logger.Debug("无法解析健康检查响应",
			logger.String("url", url),
			logger.Err(err))
		return true, responseTime, nil
	}

	// 检查响应中的状态字段
	if status, ok := healthResp["status"].(string); ok {
		return status == "ok" || status == "healthy", responseTime, nil
	}

	// 如果没有明确的状态字段，但能正常响应，认为健康
	return true, responseTime, nil
}

// updateNodeStatusToOnline 更新节点状态为在线
func (s *NodeService) updateNodeStatusToOnline(ctx context.Context, nodeID string) {
	now := time.Now()
	updateData := map[string]interface{}{
		"status":     models.NodeStatusOnline,
		"last_seen":  &now,
		"updated_at": now,
	}

	if err := s.UpdateStatus(ctx, nodeID, updateData); err != nil {
		logger.Error("更新节点在线状态失败",
			logger.String("node_id", nodeID),
			logger.Err(err))
	}
}

// updateNodeStatusToOffline 更新节点状态为离线
func (s *NodeService) updateNodeStatusToOffline(ctx context.Context, nodeID string) {
	now := time.Now()
	updateData := map[string]interface{}{
		"status":     models.NodeStatusOffline,
		"updated_at": now,
	}

	if err := s.UpdateStatus(ctx, nodeID, updateData); err != nil {
		logger.Error("更新节点离线状态失败",
			logger.String("node_id", nodeID),
			logger.Err(err))
	}
}

// updateNodeStatusToError 更新节点状态为错误
func (s *NodeService) updateNodeStatusToError(ctx context.Context, nodeID string) {
	now := time.Now()
	updateData := map[string]interface{}{
		"status":     models.NodeStatusError,
		"updated_at": now,
	}

	if err := s.UpdateStatus(ctx, nodeID, updateData); err != nil {
		logger.Error("更新节点错误状态失败",
			logger.String("node_id", nodeID),
			logger.Err(err))
	}
}

// GetNodeStats 获取节点统计数据
func (s *NodeService) GetNodeStats(ctx context.Context, nodeID string, timeRange string, metrics []string) (map[string]interface{}, error) {
	// 检查节点是否存在
	node, err := s.GetByID(ctx, nodeID)
	if err != nil {
		return nil, err
	}

	// 从 Redis 或数据库获取统计数据
	stats := map[string]interface{}{
		"node_id":   nodeID,
		"node_name": node.Name,
		"node_ip":   node.IP,
	}

	// 根据请求的指标返回数据
	if len(metrics) == 0 || contains(metrics, "cpu") {
		stats["cpu_usage"] = node.CPUUsage
	}
	if len(metrics) == 0 || contains(metrics, "memory") {
		stats["memory_usage"] = node.MemoryUsage
	}
	if len(metrics) == 0 || contains(metrics, "disk") {
		stats["disk_usage"] = node.DiskUsage
	}
	if len(metrics) == 0 || contains(metrics, "network") {
		stats["network_in_rate"] = node.NetworkInRate
		stats["network_out_rate"] = node.NetworkOutRate
	}

	// 如果有 Redis，可以获取历史数据
	if s.redisClient != nil {
		key := fmt.Sprintf("node:stats:%s", nodeID)
		historicalData, _ := s.redisClient.LRange(ctx, key, 0, -1)
		if len(historicalData) > 0 {
			stats["historical_data"] = historicalData
		}
	}

	return stats, nil
}

// UpdateNodeConfig 更新节点配置
func (s *NodeService) UpdateNodeConfig(ctx context.Context, nodeID string, config map[string]interface{}, restart bool, userID string) (map[string]interface{}, error) {
	// 检查节点是否存在
	node, err := s.GetByID(ctx, nodeID)
	if err != nil {
		return nil, err
	}

	// 构建请求URL
	url := fmt.Sprintf("http://%s:%d/api/node/suricata/config", node.IP, node.Port)

	// 准备请求数据
	requestData := map[string]interface{}{
		"settings": config,
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return nil, fmt.Errorf("序列化配置数据失败: %w", err)
	}

	// 创建请求
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置认证头和内容类型
	req.Header.Set("X-Auth-Token", "suricata-api-token")
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接节点失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("更新配置失败: %s", string(body))
	}

	// 解析响应
	var response map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	// 如果需要重启
	if restart {
		err := s.RestartNode(ctx, nodeID)
		if err != nil {
			logger.Error("重启节点失败", logger.String("node_id", nodeID), logger.Err(err))
			return map[string]interface{}{
				"config_updated": true,
				"restart_failed": err.Error(),
			}, nil
		}
		return map[string]interface{}{
			"config_updated": true,
			"restart_result": "重启节点成功",
		}, nil
	}

	return map[string]interface{}{
		"config_updated": true,
		"node_id":        nodeID,
		"updated_by":     userID,
		"updated_at":     time.Now(),
	}, nil
}

// GetNodeConfig 获取节点配置
func (s *NodeService) GetNodeConfig(ctx context.Context, nodeID string, configType string) (map[string]interface{}, error) {
	// 检查节点是否存在
	node, err := s.GetByID(ctx, nodeID)
	if err != nil {
		return nil, err
	}

	// 构建请求URL
	url := fmt.Sprintf("http://%s:%d/api/node/suricata/config", node.IP, node.Port)
	if configType != "" {
		url = fmt.Sprintf("http://%s:%d/api/node/suricata/config?type=%s", node.IP, node.Port, configType)
	}

	// 创建请求
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置认证头
	req.Header.Set("X-Auth-Token", "suricata-api-token") // 实际项目中应从配置获取

	// 发送请求
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接节点失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("获取配置失败: %s", string(body))
	}

	// 解析响应
	var response map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	// 提取配置数据
	if data, ok := response["data"]; ok {
		return data.(map[string]interface{}), nil
	}

	return response, nil
}

// GetNodesByIDs 根据ID列表获取节点
func (s *NodeService) GetNodesByIDs(ctx context.Context, nodeIDs []string) ([]*models.Node, error) {
	var nodes []*models.Node
	if err := s.db.WithContext(ctx).Where("id IN ?", nodeIDs).Find(&nodes).Error; err != nil {
		return nil, fmt.Errorf("根据ID获取节点失败: %w", err)
	}
	return nodes, nil
}

// NodeHealthResult 节点健康检查结果
type NodeHealthResult struct {
	NodeID       string    `json:"node_id"`
	NodeName     string    `json:"node_name"`
	NodeIP       string    `json:"node_ip"`
	IsHealthy    bool      `json:"is_healthy"`
	ResponseTime string    `json:"response_time,omitempty"`
	Error        string    `json:"error,omitempty"`
	CheckedAt    time.Time `json:"checked_at"`
}

// contains 检查切片是否包含指定元素
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
