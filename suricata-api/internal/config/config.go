package config

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"time"
)

// Duration 自定义Duration类型，支持JSON解析
type Duration time.Duration

// UnmarshalJSON 自定义JSON解析
func (d *Duration) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	parsed, err := time.ParseDuration(s)
	if err != nil {
		return fmt.Errorf("invalid duration format: %s", s)
	}

	*d = Duration(parsed)
	return nil
}

// MarshalJSON 自定义JSON序列化
func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Duration(d).String())
}

// String 字符串表示
func (d Duration) String() string {
	return time.Duration(d).String()
}

// ToDuration 转换为标准time.Duration
func (d Duration) ToDuration() time.Duration {
	return time.Duration(d)
}

// Config 应用配置
type Config struct {
	Port           int    `json:"port"`
	EvePath        string `json:"eve_path"`
	ConfigPath     string `json:"config_path"`
	RulePath       string `json:"rule_path"`
	SocketPath     string `json:"socket_path"`
	AuthToken      string `json:"auth_token"`
	LogPath        string `json:"log_path"`
	LogLevel       string `json:"log_level"`
	LogMaxSize     int64  `json:"log_max_size"`
	LogMaxFiles    int    `json:"log_max_files"`
	LogConsole     bool   `json:"log_console"`
	AlertCacheSize int    `json:"alert_cache_size"`
	StatInterval   int    `json:"stat_interval"`
	RestartCommand string `json:"restart_command"`

	// 流量监控配置
	TrafficMonitor *TrafficMonitorConfig `json:"traffic_monitor,omitempty"`

	// 节点注册配置
	NodeRegistration *NodeRegistrationConfig `json:"node_registration,omitempty"`
}

// TrafficMonitorConfig 流量监控配置
type TrafficMonitorConfig struct {
	Enable          bool     `json:"enable"`
	StatInterval    Duration `json:"stat_interval"`
	EnableDPDK      bool     `json:"enable_dpdk"`
	EnableNormal    bool     `json:"enable_normal"`
	DPDKSocketPaths []string `json:"dpdk_socket_paths"`
	ExcludeDevices  []string `json:"exclude_devices"`
	SuricataSocket  string   `json:"suricata_socket"`
}

// NodeRegistrationConfig 节点注册配置
type NodeRegistrationConfig struct {
	Enable            bool     `json:"enable"`
	ServerURL         string   `json:"server_url"`
	NodeName          string   `json:"node_name"`
	NodeIP            string   `json:"node_ip"`
	HeartbeatInterval Duration `json:"heartbeat_interval"`
	RegisterTimeout   Duration `json:"register_timeout"`
	MaxRetries        int      `json:"max_retries"`
	RetryInterval     Duration `json:"retry_interval"`
}

// Manager 配置管理器
type Manager struct {
	config     *Config
	configPath string
}

// NewManager 创建配置管理器
func NewManager(configPath string) *Manager {
	return &Manager{
		configPath: configPath,
	}
}

// Load 加载配置
func (m *Manager) Load() error {
	// 设置默认配置
	m.config = &Config{
		Port:           8080,
		EvePath:        "/var/log/suricata/eve.json",
		ConfigPath:     "/etc/suricata/suricata.yaml",
		RulePath:       "/etc/suricata/rules/",
		SocketPath:     "/var/run/suricata/suricata-command.socket",
		AuthToken:      "suricata-api-token",
		LogPath:        "./suricata-api.log",
		LogLevel:       "INFO",
		LogMaxSize:     100,
		LogMaxFiles:    5,
		LogConsole:     true,
		AlertCacheSize: 1000,
		StatInterval:   60,
		RestartCommand: "systemctl restart suricata",
	}

	// 如果配置文件不存在，创建默认配置文件
	if _, err := os.Stat(m.configPath); os.IsNotExist(err) {
		if err := m.createDefaultConfig(); err != nil {
			return fmt.Errorf("创建默认配置文件失败: %w", err)
		}
		return nil
	}

	// 读取配置文件
	data, err := ioutil.ReadFile(m.configPath)
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	// 解析JSON配置
	if err := json.Unmarshal(data, m.config); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}

	// 设置默认的流量监控配置
	if m.config.TrafficMonitor == nil {
		m.config.TrafficMonitor = &TrafficMonitorConfig{
			Enable:       true,
			StatInterval: Duration(30 * time.Second),
			EnableDPDK:   true,
			EnableNormal: true,
			DPDKSocketPaths: []string{
				"/var/run/dpdk/rte/dpdk_telemetry.v2",
				"/tmp/dpdk_telemetry.v2",
				"/run/dpdk/rte/dpdk_telemetry.v2",
			},
			ExcludeDevices: []string{"lo", "docker", "br-", "veth"},
		}
	}

	// 设置默认的节点注册配置
	if m.config.NodeRegistration == nil {
		m.config.NodeRegistration = &NodeRegistrationConfig{
			Enable:            true,
			ServerURL:         "http://192.168.47.143:8081", // backend端口8081
			HeartbeatInterval: Duration(30 * time.Second),
			RegisterTimeout:   Duration(60 * time.Second), // 增加到60秒
			MaxRetries:        3,
			RetryInterval:     Duration(10 * time.Second), // 增加重试间隔
		}
	}

	return nil
}

// createDefaultConfig 创建默认配置文件
func (m *Manager) createDefaultConfig() error {
	// 设置默认配置
	m.config.TrafficMonitor = &TrafficMonitorConfig{
		Enable:       true,
		StatInterval: Duration(30 * time.Second),
		EnableDPDK:   true,
		EnableNormal: true,
		DPDKSocketPaths: []string{
			"/var/run/dpdk/rte/dpdk_telemetry.v2",
			"/tmp/dpdk_telemetry.v2",
			"/run/dpdk/rte/dpdk_telemetry.v2",
		},
		ExcludeDevices: []string{"lo", "docker", "br-", "veth"},
	}

	m.config.NodeRegistration = &NodeRegistrationConfig{
		Enable:            true,
		ServerURL:         "http://192.168.47.143:8081",
		HeartbeatInterval: Duration(30 * time.Second),
		RegisterTimeout:   Duration(60 * time.Second), // 增加到60秒
		MaxRetries:        3,
		RetryInterval:     Duration(10 * time.Second), // 增加重试间隔
	}

	// 创建配置目录
	configDir := filepath.Dir(m.configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}

	// 序列化配置
	data, err := json.MarshalIndent(m.config, "", "  ")
	if err != nil {
		return err
	}

	// 写入文件
	return ioutil.WriteFile(m.configPath, data, 0644)
}

// Save 保存配置
func (m *Manager) Save() error {
	data, err := json.MarshalIndent(m.config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	return ioutil.WriteFile(m.configPath, data, 0644)
}

// GetConfig 获取配置
func (m *Manager) GetConfig() *Config {
	return m.config
}

// UpdateConfig 更新配置
func (m *Manager) UpdateConfig(newConfig *Config) error {
	m.config = newConfig
	return m.Save()
}

// GetRuleDirectory 获取规则目录
func (m *Manager) GetRuleDirectory() string {
	if m.config.RulePath != "" {
		return m.config.RulePath
	}
	return "/etc/suricata/rules/"
}

// GetSuricataConfigPath 获取Suricata配置路径
func (m *Manager) GetSuricataConfigPath() string {
	if m.config.ConfigPath != "" {
		return m.config.ConfigPath
	}
	return "/etc/suricata/suricata.yaml"
}

// GetSuricataSocketPath 获取Suricata Socket路径
func (m *Manager) GetSuricataSocketPath() string {
	if m.config.SocketPath != "" {
		return m.config.SocketPath
	}
	return "/var/run/suricata/suricata-command.socket"
}

// GetLogPath 获取日志路径
func (m *Manager) GetLogPath() string {
	if m.config.LogPath != "" {
		return m.config.LogPath
	}
	return "./suricata-api.log"
}

// GetLogConfig 获取日志配置
func (m *Manager) GetLogConfig() map[string]interface{} {
	return map[string]interface{}{
		"level":     m.config.LogLevel,
		"file_path": m.config.LogPath,
		"max_size":  m.config.LogMaxSize,
		"max_files": m.config.LogMaxFiles,
		"console":   m.config.LogConsole,
	}
}

// GetStatInterval 获取统计间隔
func (m *Manager) GetStatInterval() time.Duration {
	return time.Duration(m.config.StatInterval) * time.Second
}

// IsTrafficMonitorEnabled 检查流量监控是否启用
func (m *Manager) IsTrafficMonitorEnabled() bool {
	return m.config.TrafficMonitor != nil && m.config.TrafficMonitor.Enable
}

// IsNodeRegistrationEnabled 检查节点注册是否启用
func (m *Manager) IsNodeRegistrationEnabled() bool {
	return m.config.NodeRegistration != nil && m.config.NodeRegistration.Enable
}
