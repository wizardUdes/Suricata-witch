# Internal 包日志记录最佳实践

## 概述

本文档描述了在 `internal` 包中使用日志记录的最佳实践和规范。

## 基本原则

### 1. 统一使用全局日志记录器

所有 `internal` 包中的代码都应该通过以下方式获取日志记录器：

```go
import "suricata-api/internal/logger"

// 获取全局日志记录器
appLogger := logger.GetGlobalLogger()

// 使用日志记录器
if appLogger != nil {
    appLogger.Info("操作成功")
    appLogger.Error("操作失败: %v", err)
}
```

### 2. 空值检查

始终在使用日志记录器前检查是否为空：

```go
if appLogger != nil {
    appLogger.Info("消息内容")
}
```

这样可以防止在日志系统未初始化时程序崩溃。

### 3. 日志级别选择

根据消息的重要性选择合适的日志级别：

- **DEBUG**: 详细的调试信息，开发时使用
- **INFO**: 一般信息，记录重要的操作和状态变化
- **WARN**: 警告信息，表示可能的问题
- **ERROR**: 错误信息，需要关注和修复
- **FATAL**: 致命错误，程序无法继续运行

## 各包日志记录规范

### 1. `internal/services/` 包

#### 规则服务 (rules.go)
```go
// 成功操作
if appLogger != nil {
    appLogger.Info("备份规则文件: %s", backupPath)
}

// 错误操作
if appLogger != nil {
    appLogger.Error("备份规则文件失败: %v", err)
}

// 致命错误
if appLogger != nil {
    appLogger.Fatal("创建规则目录失败: %v", err)
}
```

#### 节点服务 (node.go)
```go
// 调试信息
if appLogger != nil {
    appLogger.Debug("UpdateNodeConfig 收到的数据: %+v", requestData)
}

// 警告信息
if appLogger != nil {
    appLogger.Warn("类型断言失败，requestData[\"settings\"] 的类型: %T, 值: %+v", 
        requestData["settings"], requestData["settings"])
}

// 错误信息
if appLogger != nil {
    appLogger.Error("读取Suricata配置文件失败: %v", err)
}
```

### 2. `internal/monitor/` 包

#### 流量监控器 (traffic_monitor.go)
```go
// 启动成功
if appLogger != nil {
    appLogger.Info("流量监控启动成功，模式: %s", tm.mode.String())
}

// 启动失败
if appLogger != nil {
    appLogger.Error("启动监控器失败: %v", err)
}

// 停止操作
if appLogger != nil {
    appLogger.Info("流量监控已停止")
}

// 警告信息
if appLogger != nil {
    appLogger.Warn("网络统计信息不可用")
}
```

#### DPDK监控器 (dpdk_monitor.go)
```go
// 连接错误
if appLogger != nil {
    appLogger.Error("DPDK Telemetry 连接未建立")
}

// 命令执行错误
if appLogger != nil {
    appLogger.Error("发送DPDK命令失败: %v", err)
}

// 响应解析错误
if appLogger != nil {
    appLogger.Error("解析DPDK JSON响应失败: %v", err)
}
```

#### 普通监控器 (normal_monitor.go)
```go
// 启动成功
if appLogger != nil {
    appLogger.Info("普通模式监控器启动成功")
}

// 启动失败
if appLogger != nil {
    appLogger.Error("发现网络接口失败: %v", err)
}

// 停止操作
if appLogger != nil {
    appLogger.Info("普通模式监控器已停止")
}
```

### 3. `internal/platform/` 包

#### Linux系统服务 (linux.go)
```go
// 文件操作错误
if appLogger != nil {
    appLogger.Error("打开 /proc/stat 失败: %v", err)
}

// 数据格式警告
if appLogger != nil {
    appLogger.Warn("CPU统计信息格式无效")
}

// 命令执行错误
if appLogger != nil {
    appLogger.Error("执行 df 命令失败: %v", err)
}
```

## 日志消息格式规范

### 1. 消息内容

- 使用中文描述，便于理解
- 包含足够的上下文信息
- 使用统一的术语和表达方式

### 2. 参数格式

- 使用 `%v` 格式化错误
- 使用 `%s` 格式化字符串
- 使用 `%d` 格式化数字
- 使用 `%+v` 格式化复杂结构体

### 3. 示例

```go
// 好的格式
appLogger.Info("用户 %s 登录成功，IP: %s", username, ip)
appLogger.Error("连接数据库失败: %v", err)
appLogger.Warn("配置项 %s 使用默认值: %v", key, defaultValue)

// 避免的格式
appLogger.Info("登录成功")  // 缺少上下文
appLogger.Error("失败")     // 信息不明确
```

## 错误处理最佳实践

### 1. 记录错误但不中断流程

```go
// 备份失败，记录但不中断流程
if err := backupFile(); err != nil {
    if appLogger != nil {
        appLogger.Error("备份文件失败: %v", err)
    }
    // 继续执行，不中断流程
}
```

### 2. 记录错误并返回

```go
if err := readConfig(); err != nil {
    if appLogger != nil {
        appLogger.Error("读取配置失败: %v", err)
    }
    return fmt.Errorf("读取配置失败: %w", err)
}
```

### 3. 致命错误处理

```go
if err := createDirectory(); err != nil {
    if appLogger != nil {
        appLogger.Fatal("创建目录失败: %v", err)
    }
    return fmt.Errorf("创建目录失败: %w", err)
}
```

## 性能考虑

### 1. 避免在循环中记录大量日志

```go
// 不好的做法
for i := 0; i < 10000; i++ {
    if appLogger != nil {
        appLogger.Debug("处理第 %d 项", i)  // 会产生大量日志
    }
}

// 好的做法
if appLogger != nil {
    appLogger.Debug("开始处理 %d 项", total)
}
// 处理逻辑...
if appLogger != nil {
    appLogger.Debug("处理完成，共处理 %d 项", total)
}
```

### 2. 使用适当的日志级别

```go
// 开发环境
if appLogger != nil {
    appLogger.Debug("详细的调试信息")
}

// 生产环境
if appLogger != nil {
    appLogger.Info("重要的操作信息")
}
```

## 测试和验证

### 1. 单元测试

在单元测试中验证日志记录：

```go
func TestService_Logging(t *testing.T) {
    // 设置测试日志记录器
    testLogger := &MockLogger{}
    logger.SetGlobalLogger(testLogger)
    
    // 执行测试
    service := NewService()
    service.DoSomething()
    
    // 验证日志记录
    assert.Contains(t, testLogger.Logs, "操作成功")
}
```

### 2. 集成测试

在集成测试中验证日志文件：

```go
func TestIntegration_Logging(t *testing.T) {
    // 启动服务
    service := StartService()
    defer service.Stop()
    
    // 执行操作
    service.PerformOperation()
    
    // 检查日志文件
    logContent, err := os.ReadFile("test.log")
    assert.NoError(t, err)
    assert.Contains(t, string(logContent), "操作成功")
}
```

## 常见问题和解决方案

### 1. 日志记录器为空

**问题**: `appLogger` 为 `nil`
**原因**: 日志系统未初始化
**解决**: 使用空值检查

```go
if appLogger != nil {
    appLogger.Info("消息")
} else {
    fmt.Printf("日志系统未初始化，消息: %s\n", "消息")
}
```

### 2. 日志级别不生效

**问题**: DEBUG 级别的日志不显示
**原因**: 配置的日志级别高于 DEBUG
**解决**: 检查配置文件中的 `log_level` 设置

### 3. 日志文件权限问题

**问题**: 无法写入日志文件
**原因**: 文件权限不足
**解决**: 检查目录权限和文件权限

## 总结

遵循这些最佳实践可以确保：

1. **一致性**: 所有包使用统一的日志接口
2. **可靠性**: 通过空值检查防止程序崩溃
3. **可维护性**: 清晰的日志格式和内容
4. **性能**: 合理的日志级别和频率
5. **可观测性**: 完整的操作记录和错误追踪

通过规范的日志记录，可以大大提高系统的可维护性和可观测性。 