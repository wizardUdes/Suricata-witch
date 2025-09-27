package main

import (
	"fmt"
	"os"
	"time"

	"suricata-api/internal/logger"
)

func main() {
	fmt.Println("测试日志系统...")

	// 测试配置
	config := &logger.Config{
		Level:    logger.DEBUG,
		FilePath: "./test.log",
		MaxSize:  10, // 10MB
		MaxFiles: 3,
		Console:  true,
	}

	// 创建日志记录器
	appLogger, err := logger.NewLogger(config)
	if err != nil {
		fmt.Printf("创建日志记录器失败: %v\n", err)
		os.Exit(1)
	}
	defer appLogger.Close()

	fmt.Println("日志记录器创建成功")

	// 测试不同级别的日志
	appLogger.Debug("这是一条调试日志")
	appLogger.Info("这是一条信息日志")
	appLogger.Warn("这是一条警告日志")
	appLogger.Error("这是一条错误日志")

	// 测试带参数的日志
	appLogger.Info("服务启动成功，端口: %d, 时间: %s", 8080, time.Now().Format("2006-01-02 15:04:05"))

	// 测试错误日志
	appLogger.Error("连接数据库失败: %v", fmt.Errorf("connection refused"))

	// 测试结构化日志
	fields := map[string]interface{}{
		"user_id": "12345",
		"action":  "login",
		"ip":      "192.168.1.100",
	}
	structuredLogger := appLogger.WithFields(fields)
	structuredLogger.Info("用户登录成功")

	// 测试日志级别设置
	fmt.Printf("当前日志级别: %s\n", appLogger.GetLevel().String())

	// 更改日志级别
	appLogger.SetLevel(logger.WARN)
	fmt.Printf("更改后日志级别: %s\n", appLogger.GetLevel().String())

	// 这些日志应该不会输出（因为级别是WARN）
	appLogger.Debug("这条调试日志不会显示")
	appLogger.Info("这条信息日志不会显示")

	// 这些日志会显示
	appLogger.Warn("这条警告日志会显示")
	appLogger.Error("这条错误日志会显示")

	fmt.Println("日志测试完成，请检查 test.log 文件")
}
