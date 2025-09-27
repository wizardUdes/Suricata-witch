package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net"
	"net/http"
	"os"
	"time"

	"suricata-api/internal/config"
	"suricata-api/internal/models"
	"suricata-api/internal/platform"

	"gopkg.in/yaml.v2"
)

// NodeService 节点服务
type NodeService struct {
	config        *config.Config
	systemService platform.SystemService
	httpClient    *http.Client
	nodeInfo      *models.NodeInfo
	running       bool
	stopCh        chan struct{}
}

// NewNodeService 创建节点服务
func NewNodeService(cfg *config.Config, systemService platform.SystemService) *NodeService {
	return &NodeService{
		config:        cfg,
		systemService: systemService,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		stopCh: make(chan struct{}),
	}
}

// Start 启动节点服务
func (s *NodeService) Start() error {
	if s.running {
		return fmt.Errorf("node service already running")
	}

	// 初始化节点信息
	if err := s.initNodeInfo(); err != nil {
		return fmt.Errorf("初始化节点信息失败: %w", err)
	}

	// 注册到服务器
	if s.config.NodeRegistration.Enable {
		if err := s.registerToServer(); err != nil {
			return fmt.Errorf("注册到服务器失败: %w", err)
		}

		// 启动心跳
		go s.startHeartbeat()
	}

	s.running = true
	return nil
}

// Stop 停止节点服务
func (s *NodeService) Stop() error {
	if !s.running {
		return nil
	}

	close(s.stopCh)
	s.running = false

	// 发送下线通知
	if s.config.NodeRegistration.Enable {
		s.unregisterFromServer()
	}

	return nil
}

// initNodeInfo 初始化节点信息
func (s *NodeService) initNodeInfo() error {
	// 获取主机名
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	// 获取本地IP
	localIP := s.getLocalIP()

	// 获取系统信息
	systemInfo := s.systemService.GetSystemInfo()

	// 创建节点信息
	s.nodeInfo = &models.NodeInfo{
		Name:           s.getNodeName(hostname),
		IP:             s.getNodeIP(localIP),
		Port:           s.config.Port,
		Status:         1, // 在线
		Version:        s.getSuricataVersion(),
		LastSeen:       time.Now(),
		ConfigPath:     s.config.ConfigPath,
		CreateTime:     time.Now(),
		UpdateTime:     time.Now(),
		SuricataStatus: s.checkSuricataStatus(),
		SystemInfo:     systemInfo,
	}

	return nil
}

// getNodeName 获取节点名称
func (s *NodeService) getNodeName(defaultName string) string {
	if s.config.NodeRegistration.NodeName != "" {
		return s.config.NodeRegistration.NodeName
	}
	return defaultName
}

// getNodeIP 获取节点IP
func (s *NodeService) getNodeIP(defaultIP string) string {
	if s.config.NodeRegistration.NodeIP != "" {
		return s.config.NodeRegistration.NodeIP
	}
	return defaultIP
}

// getLocalIP 获取本地IP地址
func (s *NodeService) getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}

	return "127.0.0.1"
}

// getSuricataVersion 获取Suricata版本
func (s *NodeService) getSuricataVersion() string {
	// 这里应该调用suricata命令获取版本
	// 为了简化，返回固定版本
	return "6.0.0"
}

// checkSuricataStatus 检查Suricata状态
func (s *NodeService) checkSuricataStatus() int {
	if s.systemService.CheckProcessRunning("suricata") {
		// 进程在运行，检查socket文件
		if _, err := os.Stat(s.config.SocketPath); err == nil {
			return 1 // 运行中
		}
		return 2 // 异常
	}
	return 0 // 停止
}

// registerToServer 注册到服务器
func (s *NodeService) registerToServer() error {
	if s.config.NodeRegistration.ServerURL == "" {
		return fmt.Errorf("server URL not configured")
	}

	var lastErr error
	for attempt := 1; attempt <= s.config.NodeRegistration.MaxRetries; attempt++ {
		err := s.attemptRegistration()
		if err == nil {
			return nil // 注册成功
		}

		lastErr = err
		if attempt < s.config.NodeRegistration.MaxRetries {
			appLogger.Warn("注册失败 (尝试 %d/%d): %v，%v后重试",
				attempt, s.config.NodeRegistration.MaxRetries, err, s.config.NodeRegistration.RetryInterval.ToDuration())
			time.Sleep(s.config.NodeRegistration.RetryInterval.ToDuration())
		}
	}

	return fmt.Errorf("注册失败，已重试%d次: %w", s.config.NodeRegistration.MaxRetries, lastErr)
}

// attemptRegistration 尝试注册
func (s *NodeService) attemptRegistration() error {
	url := fmt.Sprintf("%s/api/v1/node-api/register", s.config.NodeRegistration.ServerURL)

	// 准备注册数据
	regData := map[string]interface{}{
		"name":            s.nodeInfo.Name,
		"ip":              s.nodeInfo.IP,
		"port":            s.nodeInfo.Port,
		"version":         s.nodeInfo.Version,
		"config_path":     s.nodeInfo.ConfigPath,
		"suricata_status": s.nodeInfo.SuricataStatus,
		"system_info":     s.nodeInfo.SystemInfo,
	}

	jsonData, err := json.Marshal(regData)
	if err != nil {
		return fmt.Errorf("序列化注册数据失败: %w", err)
	}

	// 发送注册请求
	ctx, cancel := context.WithTimeout(context.Background(), s.config.NodeRegistration.RegisterTimeout.ToDuration())
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("创建注册请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("发送注册请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("注册失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	appLogger.Info("节点注册成功: %s (%s:%d)", s.nodeInfo.Name, s.nodeInfo.IP, s.nodeInfo.Port)
	return nil
}

// startHeartbeat 启动心跳
func (s *NodeService) startHeartbeat() {
	ticker := time.NewTicker(s.config.NodeRegistration.HeartbeatInterval.ToDuration())
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := s.sendHeartbeat(); err != nil {
				// 心跳失败，记录日志但不中断服务
			}
		case <-s.stopCh:
			return
		}
	}
}

// sendHeartbeat 发送心跳
func (s *NodeService) sendHeartbeat() error {
	if s.config.NodeRegistration.ServerURL == "" {
		return fmt.Errorf("server URL not configured")
	}

	// 更新节点状态
	s.updateNodeStatus()

	url := fmt.Sprintf("%s/api/v1/node-api/%s/heartbeat", s.config.NodeRegistration.ServerURL, s.nodeInfo.Name)

	// 准备心跳数据
	heartbeatData := map[string]interface{}{
		"name":            s.nodeInfo.Name,
		"ip":              s.nodeInfo.IP,
		"status":          s.nodeInfo.Status,
		"suricata_status": s.nodeInfo.SuricataStatus,
		"last_seen":       time.Now(),
		"cpu_usage":       s.systemService.GetCPUUsage(),
		"memory_usage":    s.systemService.GetMemoryUsage(),
		"disk_usage":      s.systemService.GetDiskUsage(),
	}

	jsonData, err := json.Marshal(heartbeatData)
	if err != nil {
		return fmt.Errorf("序列化心跳数据失败: %w", err)
	}

	// 发送心跳请求
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("创建心跳请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("发送心跳请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("心跳失败，状态码: %d", resp.StatusCode)
	}

	return nil
}

// updateNodeStatus 更新节点状态
func (s *NodeService) updateNodeStatus() {
	s.nodeInfo.LastSeen = time.Now()
	s.nodeInfo.UpdateTime = time.Now()
	s.nodeInfo.SuricataStatus = s.checkSuricataStatus()
}

// unregisterFromServer 从服务器注销
func (s *NodeService) unregisterFromServer() error {
	if s.config.NodeRegistration.ServerURL == "" {
		return nil
	}

	url := fmt.Sprintf("%s/api/v1/node-api/%s/unregister", s.config.NodeRegistration.ServerURL, s.nodeInfo.Name)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("创建注销请求失败: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("发送注销请求失败: %w", err)
	}
	defer resp.Body.Close()

	return nil
}

// GetNodeInfo 获取节点信息
func (s *NodeService) GetNodeInfo() *models.NodeInfo {
	s.updateNodeStatus()
	return s.nodeInfo
}

// UpdateNodeInfo 更新节点信息
func (s *NodeService) UpdateNodeInfo(info *models.NodeInfo) {
	s.nodeInfo = info
}

// RestartSuricata 重启Suricata服务
func (s *NodeService) RestartSuricata() error {
	appLogger.Info("开始重启Suricata服务...")

	// 检查服务当前状态
	isRunning := s.systemService.CheckProcessRunning("suricata")
	if isRunning {
		appLogger.Info("Suricata服务当前状态: 运行中")
	} else {
		appLogger.Info("Suricata服务当前状态: 已停止")
	}

	// 执行重启
	err := s.systemService.RestartService("suricata")
	if err != nil {
		appLogger.Error("重启Suricata服务失败: %v", err)
		return err
	}

	// 等待服务启动
	appLogger.Info("Suricata服务重启命令已发送，等待服务启动...")

	// 等待一段时间让服务启动
	time.Sleep(3 * time.Second)

	// 检查服务状态
	isRunningAfter := s.systemService.CheckProcessRunning("suricata")
	if isRunningAfter {
		appLogger.Info("Suricata服务重启后状态: 运行中")
	} else {
		appLogger.Warn("Suricata服务重启后状态: 已停止")
	}

	appLogger.Info("Suricata服务重启完成")
	return nil
}

func (s *NodeService) GetNodeConfig() (map[string]interface{}, error) {
	// 从配置文件路径读取Suricata配置文件
	configData := map[string]interface{}{
		"version":     s.nodeInfo.Version,
		"config_path": s.nodeInfo.ConfigPath,
		"settings":    make(map[string]interface{}),
	}

	// 读取配置文件
	data, err := ioutil.ReadFile(s.nodeInfo.ConfigPath)
	if err != nil {
		appLogger.Error("读取Suricata配置文件失败: %v", err)
		return nil, fmt.Errorf("读取配置文件失败：%v", err)
	}

	// 添加原始文件内容到返回数据中
	configData["file_content"] = string(data)

	// 解析YAML配置文件，使用保持顺序的解析器
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var yamlConfig map[string]interface{}
	err = decoder.Decode(&yamlConfig)
	if err != nil {
		// 使用日志记录器记录错误
		appLogger.Error("解析Suricata配置文件失败: %v", err)
		return nil, fmt.Errorf("解析Suricata配置文件失败: %v", err)
	}

	// 将解析后的配置添加到返回数据中，并确保转换为可JSON序列化的格式
	configData["settings"] = sanitizeConfig(convertToStringMap(yamlConfig))
	return configData, nil

}

// 更新配置
func (s *NodeService) UpdateNodeConfig(requestData map[string]interface{}) error {

	// 添加调试日志
	appLogger.Debug("UpdateNodeConfig 收到的数据: %+v", requestData)

	settings, ok := requestData["settings"].(map[string]interface{})
	if !ok {
		// 添加更详细的调试信息
		appLogger.Warn("类型断言失败，requestData[\"settings\"] 的类型: %T, 值: %+v", requestData["settings"], requestData["settings"])

		// 尝试处理可能的类型问题
		if settingsInterface, exists := requestData["settings"]; exists {
			// 尝试重新序列化和反序列化来标准化类型
			jsonBytes, err := json.Marshal(settingsInterface)
			if err == nil {
				var normalizedSettings map[string]interface{}
				if err := json.Unmarshal(jsonBytes, &normalizedSettings); err == nil {
					settings = normalizedSettings
					appLogger.Info("通过重新序列化修复了类型问题")
				} else {
					appLogger.Error("重新反序列化失败: %v", err)
					return fmt.Errorf("无效的配置数据格式")
				}
			} else {
				appLogger.Error("重新序列化失败: %v", err)
				return fmt.Errorf("无效的配置数据格式")
			}
		} else {
			return fmt.Errorf("无效的配置数据格式")
		}
	}

	// 检查是否包含 file_content 字段，如果有则直接写入文件
	if fileContent, exists := settings["file_content"].(string); exists {
		// 直接使用文件内容更新配置文件
		// 备份原配置文件
		data, err := ioutil.ReadFile(s.nodeInfo.ConfigPath)
		if err != nil {
			return fmt.Errorf("读取当前配置文件失败: %v", err)
		}

		backupPath := s.nodeInfo.ConfigPath + ".bak." + time.Now().Format("20060102150405")
		err = ioutil.WriteFile(backupPath, data, 0644)
		if err != nil {
			// 备份失败，记录但不中断流程
			appLogger.Error("备份配置文件失败: %v", err)
		}

		// 写入新配置内容
		err = ioutil.WriteFile(s.nodeInfo.ConfigPath, []byte(fileContent), 0644)
		if err != nil {
			return fmt.Errorf("写入配置文件失败: %v", err)
		}

		return nil
	}

	// 原有的合并配置逻辑（用于结构化配置更新）
	// 读取当前配置文件
	data, err := ioutil.ReadFile(s.nodeInfo.ConfigPath)
	if err != nil {
		// 使用日志记录器记录错误
		appLogger.Error("读取Suricata配置文件失败: %v", err)
		return err
	}

	// 解析YAML配置文件
	var yamlConfig map[interface{}]interface{}
	err = yaml.Unmarshal(data, &yamlConfig)
	if err != nil {
		return err
	}

	// 将YAML配置转换为map[string]interface{}
	stringYamlConfig := convertToStringMap(yamlConfig)

	// 递归合并配置
	mergeConfig(stringYamlConfig, settings)

	// 将更新后的配置写回文件
	updatedData, err := yaml.Marshal(stringYamlConfig)
	if err != nil {
		return err
	}
	// yamlHeader := []byte("%YAML 1.1\n---\n")
	// finalData := append(yamlHeader, updatedData...)
	// 备份原配置文件
	backupPath := s.nodeInfo.ConfigPath + ".bak." + time.Now().Format("20060102150405")
	err = ioutil.WriteFile(backupPath, data, 0644)
	if err != nil {
		// 使用日志记录器记录错误
		appLogger.Error("备份配置文件失败: %v", err)
		// 继续执行，不中断流程
	}

	// 写入新配置
	err = ioutil.WriteFile(s.nodeInfo.ConfigPath, updatedData, 0644)
	if err != nil {
		return err
	}

	// 返回成功响应
	return nil
}

// 递归合并配置
func mergeConfig(dst, src map[string]interface{}) {
	for key, srcVal := range src {
		if dstVal, ok := dst[key]; ok {
			// 如果目标也是map，递归合并
			if dstMap, ok := dstVal.(map[string]interface{}); ok {
				if srcMap, ok := srcVal.(map[string]interface{}); ok {
					mergeConfig(dstMap, srcMap)
					continue
				}
			}
		}
		// 直接替换或添加
		dst[key] = srcVal
	}
}

// 清理配置数据，确保所有值都是可JSON序列化的
func sanitizeConfig(config map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	for key, value := range config {
		switch v := value.(type) {
		case map[string]interface{}:
			result[key] = sanitizeConfig(v)
		case map[interface{}]interface{}:
			result[key] = sanitizeConfig(convertToStringMap(v))
		case []interface{}:
			result[key] = sanitizeArray(v)
		case string, bool, int, int64, float64, nil:
			result[key] = v
		default:
			// 将其他类型转换为字符串
			result[key] = fmt.Sprintf("%v", v)
		}
	}

	return result
}

// 将 map[interface{}]interface{} 转换为 map[string]interface{}，并保持顺序
func convertToStringMap(input interface{}) map[string]interface{} {
	switch x := input.(type) {
	case map[interface{}]interface{}:
		// 使用 OrderedMap 来保持顺序
		result := make(map[string]interface{})

		// 首先收集所有的键并排序
		keys := make([]string, 0, len(x))
		for k := range x {
			switch k := k.(type) {
			case string:
				keys = append(keys, k)
			default:
				keys = append(keys, fmt.Sprint(k))
			}
		}

		// 按照原始顺序处理键值对
		for _, k := range keys {
			var originalKey interface{}
			for ok := range x {
				if k == fmt.Sprint(ok) {
					originalKey = ok
					break
				}
			}
			result[k] = convertToStringMap(x[originalKey])
		}
		return result

	case map[string]interface{}:
		result := make(map[string]interface{})
		// 首先收集所有的键并保持原始顺序
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}

		// 按照原始顺序处理键值对
		for _, k := range keys {
			result[k] = convertToStringMap(x[k])
		}
		return result

	case []interface{}:
		result := make([]interface{}, len(x))
		for i, v := range x {
			result[i] = convertToStringMap(v)
		}
		return map[string]interface{}{"array": result}

	default:
		// 对于基本类型，直接返回
		if x == nil || isPrimitive(x) {
			return map[string]interface{}{"value": x}
		}
		// 对于其他类型，转换为字符串
		return map[string]interface{}{"value": fmt.Sprint(x)}
	}
}

// 检查是否为基本类型
func isPrimitive(v interface{}) bool {
	switch v.(type) {
	case string, bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return true
	default:
		return false
	}
}

// 清理数组数据
func sanitizeArray(array []interface{}) []interface{} {
	result := make([]interface{}, len(array))

	for i, value := range array {
		switch v := value.(type) {
		case map[string]interface{}:
			result[i] = sanitizeConfig(v)
		case map[interface{}]interface{}:
			result[i] = sanitizeConfig(convertToStringMap(v))
		case []interface{}:
			result[i] = sanitizeArray(v)
		case string, bool, int, int64, float64, nil:
			result[i] = v
		default:
			result[i] = fmt.Sprintf("%v", v)
		}
	}

	return result
}
