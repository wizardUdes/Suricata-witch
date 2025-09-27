package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	Server        ServerConfig        `mapstructure:"server"`
	Database      DatabaseConfig      `mapstructure:"database"`
	Redis         RedisConfig         `mapstructure:"redis"`
	Elasticsearch ElasticsearchConfig `mapstructure:"elasticsearch"`
	JWT           JWTConfig           `mapstructure:"jwt"`
	Log           LogConfig           `mapstructure:"log"`
	RBAC          RBACConfig          `mapstructure:"rbac"`
	AI            AIConfig            `mapstructure:"ai"`
	ThreatIntel   ThreatIntelConfig   `mapstructure:"threat_intel"`
	ML            MLConfig            `mapstructure:"ml"`
	WebSocket     WebSocketConfig     `mapstructure:"websocket"`
	Monitoring    MonitoringConfig    `mapstructure:"monitoring"`
	Mock          MockConfig          `mapstructure:"mock"`
	Nodes         NodesConfig         `mapstructure:"nodes"`
	Response      ResponseConfig      `mapstructure:"response"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port         int        `mapstructure:"port"`
	Mode         string     `mapstructure:"mode"`
	ReadTimeout  int        `mapstructure:"read_timeout"`
	WriteTimeout int        `mapstructure:"write_timeout"`
	CORS         CORSConfig `mapstructure:"cors"`
}

// CORSConfig CORS配置
type CORSConfig struct {
	AllowOrigins     []string `mapstructure:"allow_origins"`
	AllowMethods     []string `mapstructure:"allow_methods"`
	AllowHeaders     []string `mapstructure:"allow_headers"`
	ExposeHeaders    []string `mapstructure:"expose_headers"`
	AllowCredentials bool     `mapstructure:"allow_credentials"`
	MaxAge           int      `mapstructure:"max_age"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver          string `mapstructure:"driver"`
	DSN             string `mapstructure:"dsn"`
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	Database        string `mapstructure:"database"`
	Username        string `mapstructure:"username"`
	Password        string `mapstructure:"password"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

// ElasticsearchConfig Elasticsearch配置
type ElasticsearchConfig struct {
	Addresses []string `mapstructure:"addresses"`
	Username  string   `mapstructure:"username"`
	Password  string   `mapstructure:"password"`
	Index     string   `mapstructure:"index"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret     string        `mapstructure:"secret"`
	Issuer     string        `mapstructure:"issuer"`
	ExpireTime time.Duration `mapstructure:"expire_time"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	Output string `mapstructure:"output"`
}

// RBACConfig RBAC配置
type RBACConfig struct {
	ModelPath  string `mapstructure:"model_path"`
	PolicyPath string `mapstructure:"policy_path"`
}

// AIConfig AI配置
type AIConfig struct {
	Provider      string            `mapstructure:"provider"`
	APIKey        string            `mapstructure:"api_key"`
	Endpoint      string            `mapstructure:"endpoint"`
	Model         string            `mapstructure:"model"`
	MaxTokens     int               `mapstructure:"max_tokens"`
	Temperature   float64           `mapstructure:"temperature"`
	Timeout       time.Duration     `mapstructure:"timeout"`
	BatchSize     int               `mapstructure:"batch_size"`
	RetryAttempts int               `mapstructure:"retry_attempts"`
	CustomPrompts map[string]string `mapstructure:"custom_prompts"`
}

// ThreatIntelConfig 威胁情报配置
type ThreatIntelConfig struct {
	Sources        []ThreatIntelSource `mapstructure:"sources"`
	UpdateInterval time.Duration       `mapstructure:"update_interval"`
	CacheSize      int                 `mapstructure:"cache_size"`
	Timeout        time.Duration       `mapstructure:"timeout"`
}

// ThreatIntelSource 威胁情报源
type ThreatIntelSource struct {
	Name     string            `mapstructure:"name"`
	Type     string            `mapstructure:"type"`
	URL      string            `mapstructure:"url"`
	APIKey   string            `mapstructure:"api_key"`
	Enabled  bool              `mapstructure:"enabled"`
	Headers  map[string]string `mapstructure:"headers"`
	Priority int               `mapstructure:"priority"`
}

// MLConfig 机器学习配置
type MLConfig struct {
	ModelPath      string        `mapstructure:"model_path"`
	TrainingData   string        `mapstructure:"training_data"`
	Algorithm      string        `mapstructure:"algorithm"`
	UpdateInterval time.Duration `mapstructure:"update_interval"`
	Threshold      float64       `mapstructure:"threshold"`
	Features       []string      `mapstructure:"features"`
	WindowSize     int           `mapstructure:"window_size"`
}

// WebSocketConfig WebSocket配置
type WebSocketConfig struct {
	ReadBufferSize  int           `mapstructure:"read_buffer_size"`
	WriteBufferSize int           `mapstructure:"write_buffer_size"`
	PingPeriod      time.Duration `mapstructure:"ping_period"`
	PongWait        time.Duration `mapstructure:"pong_wait"`
	WriteWait       time.Duration `mapstructure:"write_wait"`
}

// MonitoringConfig 监控配置
type MonitoringConfig struct {
	MetricsEnabled bool          `mapstructure:"metrics_enabled"`
	TracingEnabled bool          `mapstructure:"tracing_enabled"`
	HealthCheck    time.Duration `mapstructure:"health_check"`
	AlertThreshold int           `mapstructure:"alert_threshold"`
}

// MockConfig 模拟数据配置
type MockConfig struct {
	Enabled     bool     `mapstructure:"enabled"`
	Handlers    []string `mapstructure:"handlers"`     // 启用模拟的handler列表，如["alert", "rule", "node"]
	DataSize    int      `mapstructure:"data_size"`    // 模拟数据条数
	RandomDelay bool     `mapstructure:"random_delay"` // 是否添加随机延迟模拟真实环境
	LogMock     bool     `mapstructure:"log_mock"`     // 是否记录模拟数据使用日志
}

// NodesConfig 节点通信配置
type NodesConfig struct {
	DefaultAuthToken string        `mapstructure:"default_auth_token"` // 默认认证令牌
	RequestTimeout   time.Duration `mapstructure:"request_timeout"`    // 请求超时时间
	MaxRetries       int           `mapstructure:"max_retries"`        // 最大重试次数
	RetryInterval    time.Duration `mapstructure:"retry_interval"`     // 重试间隔
}

// Load 加载配置
func Load() (*Config, error) {
	// viper.SetConfigName("config")
	// viper.SetConfigType("yaml")
	// viper.AddConfigPath("..")
	// viper.AddConfigPath("./configs")
	// viper.AddConfigPath("./config")
	// viper.SetConfigFile("../configs/config.yaml")
	viper.SetConfigFile("/root/netwatch/backend/configs/config.yaml")
	// 输出配置文件路径
	fmt.Println("配置文件路径:", viper.ConfigFileUsed())
	// 设置环境变量前缀
	viper.SetEnvPrefix("NETWATCH")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()
	// 设置默认值
	setDefaults()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// 配置文件未找到，使用默认值
			fmt.Println("配置文件未找到，使用默认值")
		} else {
			return nil, fmt.Errorf("读取配置文件失败: %w", err)
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}

	return &cfg, nil
}

// setDefaults 设置默认配置值
func setDefaults() {
	// 服务器默认配置
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.mode", "debug")
	viper.SetDefault("server.read_timeout", 60)
	viper.SetDefault("server.write_timeout", 60)
	viper.SetDefault("server.cors.allow_origins", []string{"*"})
	viper.SetDefault("server.cors.allow_methods", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
	viper.SetDefault("server.cors.allow_headers", []string{"*"})
	viper.SetDefault("server.cors.allow_credentials", true)
	viper.SetDefault("server.cors.max_age", 86400)

	// 数据库默认配置
	viper.SetDefault("database.driver", "mysql")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 3306)
	viper.SetDefault("database.database", "netwatch")
	viper.SetDefault("database.username", "root")
	viper.SetDefault("database.password", "")
	viper.SetDefault("database.max_open_conns", 100)
	viper.SetDefault("database.max_idle_conns", 10)
	viper.SetDefault("database.conn_max_lifetime", 3600)

	// Redis默认配置
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("redis.pool_size", 10)

	// Elasticsearch默认配置
	viper.SetDefault("elasticsearch.addresses", []string{"http://192.168.47.139:9200"})
	viper.SetDefault("elasticsearch.index", "suricata-alerts")

	// JWT默认配置
	viper.SetDefault("jwt.secret", "netwatch-secret")
	viper.SetDefault("jwt.issuer", "netwatch")
	viper.SetDefault("jwt.expire_time", "24h")

	// 日志默认配置
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "json")
	viper.SetDefault("log.output", "stdout")

	// RBAC默认配置
	viper.SetDefault("rbac.model_path", "./configs/rbac_model.conf")
	viper.SetDefault("rbac.policy_path", "./configs/rbac_policy.csv")

	// AI默认配置
	viper.SetDefault("ai.provider", "openai")
	viper.SetDefault("ai.model", "gpt-3.5-turbo")
	viper.SetDefault("ai.max_tokens", 1000)
	viper.SetDefault("ai.temperature", 0.7)
	viper.SetDefault("ai.timeout", "30s")
	viper.SetDefault("ai.batch_size", 10)
	viper.SetDefault("ai.retry_attempts", 3)

	// 威胁情报默认配置
	viper.SetDefault("threat_intel.update_interval", "24h")
	viper.SetDefault("threat_intel.cache_size", 10000)
	viper.SetDefault("threat_intel.timeout", "30s")

	// 机器学习默认配置
	viper.SetDefault("ml.algorithm", "isolation_forest")
	viper.SetDefault("ml.update_interval", "1h")
	viper.SetDefault("ml.threshold", 0.8)
	viper.SetDefault("ml.window_size", 100)

	// WebSocket默认配置
	viper.SetDefault("websocket.read_buffer_size", 1024)
	viper.SetDefault("websocket.write_buffer_size", 1024)
	viper.SetDefault("websocket.ping_period", "54s")
	viper.SetDefault("websocket.pong_wait", "60s")
	viper.SetDefault("websocket.write_wait", "10s")

	// 监控默认配置
	viper.SetDefault("monitoring.metrics_enabled", true)
	viper.SetDefault("monitoring.tracing_enabled", false)
	viper.SetDefault("monitoring.health_check", "30s")
	viper.SetDefault("monitoring.alert_threshold", 100)

	// Mock默认配置
	viper.SetDefault("mock.enabled", false)
	viper.SetDefault("mock.handlers", []string{})
	viper.SetDefault("mock.data_size", 50)
	viper.SetDefault("mock.random_delay", true)
	viper.SetDefault("mock.log_mock", true)

	// 节点通信默认配置
	viper.SetDefault("nodes.default_auth_token", "default-token")
	viper.SetDefault("nodes.request_timeout", "30s")
	viper.SetDefault("nodes.max_retries", 3)
	viper.SetDefault("nodes.retry_interval", "5s")
}
