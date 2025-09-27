package logger

import (
	"strings"
)

// ParseLogLevel 解析日志级别字符串
func ParseLogLevel(levelStr string) LogLevel {
	switch strings.ToUpper(levelStr) {
	case "DEBUG":
		return DEBUG
	case "INFO":
		return INFO
	case "WARN", "WARNING":
		return WARN
	case "ERROR":
		return ERROR
	case "FATAL":
		return FATAL
	default:
		return INFO // 默认使用 INFO 级别
	}
}

// DefaultConfig 返回默认日志配置
func DefaultConfig() *Config {
	return &Config{
		Level:    INFO,
		FilePath: "./logs/app.log",
		MaxSize:  100, // 100MB
		MaxFiles: 5,
		Console:  true,
	}
}

// CreateLogger 创建日志记录器的便捷方法
func CreateLogger(filePath string, level LogLevel) (*Logger, error) {
	config := &Config{
		Level:    level,
		FilePath: filePath,
		MaxSize:  100,
		MaxFiles: 5,
		Console:  true,
	}
	return NewLogger(config)
}
