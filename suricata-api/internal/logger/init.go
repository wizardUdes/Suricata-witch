package logger

import (
	"fmt"
	"sync"
)

var (
	globalLogger *Logger
	initOnce     sync.Once
)

// InitGlobalLogger 初始化全局日志记录器
func InitGlobalLogger(config *Config) error {
	var err error
	initOnce.Do(func() {
		if config == nil {
			config = DefaultConfig()
		}
		globalLogger, err = NewLogger(config)
	})
	return err
}

// GetGlobalLogger 获取全局日志记录器
func GetGlobalLogger() *Logger {
	if globalLogger == nil {
		// 如果没有初始化，使用默认配置
		config := DefaultConfig()
		if err := InitGlobalLogger(config); err != nil {
			// 如果初始化失败，返回nil
			fmt.Printf("初始化全局日志记录器失败: %v\n", err)
			return nil
		}
	}
	return globalLogger
}

// SetGlobalLogger 设置全局日志记录器
func SetGlobalLogger(logger *Logger) {
	globalLogger = logger
}

// CloseGlobalLogger 关闭全局日志记录器
func CloseGlobalLogger() error {
	if globalLogger != nil {
		return globalLogger.Close()
	}
	return nil
}
