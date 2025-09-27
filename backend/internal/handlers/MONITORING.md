# Handler异常日志监控使用指南

## 概述

本文档描述了NetWatch项目中handlers模块的异常日志监控功能。我们为所有handlers添加了统一的异常日志监控，包括错误追踪、性能监控、请求日志记录等功能。

## 架构设计

### 核心组件

1. **BaseHandler** - 基础处理器，提供所有公共功能
2. **HandlerWrapper** - 处理器包装器，提供统一的异常监控
3. **各模块Handler** - 具体业务处理器

### 日志监控特性

- ✅ **统一错误处理** - 自动捕获和记录所有异常
- ✅ **Panic恢复** - 自动恢复panic并记录堆栈信息
- ✅ **性能监控** - 记录每个请求的处理时间
- ✅ **请求追踪** - 记录用户、IP、路径等详细信息
- ✅ **参数验证** - 统一的请求参数验证和错误记录
- ✅ **超时控制** - 为所有操作添加超时机制
- ✅ **调用栈追踪** - 记录错误发生时的调用栈

## 使用方法

### 1. 基础Handler模式

```go
func (h *AuthHandler) Login(c *gin.Context) {
    start := time.Now()
    info := h.GetHandlerInfo(c, "auth", "login")
    
    defer h.RecoverPanic(c, info)

    var req LoginRequest
    if !h.ValidateRequest(c, info, &req) {
        return
    }

    // 业务逻辑...
    
    duration := time.Since(start)
    h.HandleSuccess(c, info, result, "登录成功", duration)
}
```

### 2. 安全执行模式

```go
func (h *AlertHandler) ListAlerts(c *gin.Context) {
    info := h.GetHandlerInfo(c, "alert", "list_alerts")
    defer h.RecoverPanic(c, info)

    h.SafeExecute(c, info, func() (interface{}, error) {
        // 业务逻辑
        alerts, err := h.AlertService.List(...)
        return alerts, err
    }, "获取告警列表成功")
}
```

### 3. 带超时的安全执行

```go
func (h *AlertHandler) GetAlert(c *gin.Context) {
    info := h.GetHandlerInfo(c, "alert", "get_alert")
    defer h.RecoverPanic(c, info)

    h.SafeExecuteWithTimeout(c, info, 5*time.Second, func() (interface{}, error) {
        // 可能耗时的操作
        return h.AlertService.GetByID(...)
    }, "获取告警详情成功")
}
```

## 日志格式示例

### 成功请求日志
```json
{
  "level": "info",
  "time": "2024-07-12T18:30:15+08:00",
  "message": "[auth] login - 用户 admin 登录成功",
  "module": "auth",
  "action": "login",
  "user_id": "1",
  "username": "admin",
  "client_ip": "192.168.1.100",
  "method": "POST",
  "path": "/api/v1/auth/login",
  "duration_ms": 150
}
```

### 错误请求日志
```json
{
  "level": "error",
  "time": "2024-07-12T18:30:15+08:00",
  "message": "[auth] login - 用户登录失败",
  "module": "auth",
  "action": "login",
  "user_id": "",
  "username": "",
  "client_ip": "192.168.1.100",
  "method": "POST",
  "path": "/api/v1/auth/login",
  "error": "用户名或密码错误",
  "func": "github.com/netwatch/handlers.(*AuthHandler).Login",
  "file": "/root/netwatch/backend/internal/handlers/auth.go",
  "line": 58
}
```

### Panic恢复日志
```json
{
  "level": "error",
  "time": "2024-07-12T18:30:15+08:00",
  "message": "[alert] list_alerts - Panic recovered",
  "module": "alert",
  "action": "list_alerts",
  "error": "panic recovered: runtime error: invalid memory address",
  "stack": "goroutine 1 [running]:\n..."
}
```

## 监控指标

### 自动记录的指标

1. **请求指标**
   - 请求数量
   - 响应时间分布
   - 错误率统计
   - 状态码分布

2. **用户行为指标**
   - 用户操作频率
   - IP访问统计
   - 功能使用频率

3. **系统性能指标**
   - 接口响应时间
   - 错误发生频率
   - Panic发生次数

4. **业务指标**
   - 各模块操作统计
   - 功能使用情况
   - 异常操作检测

## 错误处理策略

### 错误分类与处理

1. **业务错误** (400-499)
   - 参数验证错误 → BadRequest (400)
   - 认证失败 → Unauthorized (401)  
   - 权限不足 → Forbidden (403)
   - 资源不存在 → NotFound (404)

2. **系统错误** (500-599)
   - 数据库连接失败 → InternalServerError (500)
   - 第三方服务异常 → BadGateway (502)
   - 服务超时 → GatewayTimeout (504)

3. **致命错误**
   - Panic恢复 → InternalServerError (500)
   - 堆栈信息记录

## 性能优化建议

### 日志记录优化

1. **异步日志** - 使用缓冲区避免阻塞请求
2. **日志级别** - 生产环境建议使用INFO级别
3. **日志轮转** - 定期清理旧日志文件
4. **结构化日志** - 使用JSON格式便于分析

### 监控告警配置

1. **错误率告警** - 错误率超过5%时告警
2. **响应时间告警** - 99%分位数超过1秒告警
3. **Panic告警** - 任何Panic立即告警
4. **资源使用告警** - CPU/内存使用率告警

## 最佳实践

### Handler开发规范

1. **统一使用监控** - 所有Handler都应使用统一的监控模式
2. **错误处理** - 使用HandleError而不是直接response.Error
3. **超时控制** - 长时间操作必须设置超时
4. **参数验证** - 使用ValidateRequest统一验证

### 日志记录规范

1. **关键信息记录** - 用户ID、IP、操作类型必须记录
2. **敏感信息保护** - 密码、Token等敏感信息不得记录
3. **错误详情** - 记录足够的错误信息用于调试
4. **性能数据** - 记录处理时间用于性能分析

## 常用工具函数

### BaseHandler提供的工具函数

- `GetHandlerInfo()` - 获取处理器信息
- `LogSuccess()` - 记录成功日志  
- `LogError()` - 记录错误日志
- `LogWarning()` - 记录警告日志
- `HandleError()` - 统一错误处理
- `HandleSuccess()` - 统一成功处理
- `RecoverPanic()` - Panic恢复
- `ValidateRequest()` - 请求参数验证
- `GetPaginationParams()` - 获取分页参数
- `WithTimeout()` - 添加超时控制

### 包装器函数

- `WrapHandler()` - 包装处理器添加监控
- `SafeExecute()` - 安全执行业务逻辑
- `SafeExecuteWithTimeout()` - 带超时的安全执行
- `MonitoringMiddleware()` - 全局监控中间件

## 总结

通过统一的异常日志监控，我们可以：

- 🔍 **快速定位问题** - 详细的错误日志和调用栈
- 📊 **监控系统健康** - 实时的性能和错误指标  
- 🛡️ **提升系统稳定性** - 自动的错误恢复和处理
- 📈 **优化用户体验** - 基于监控数据的性能优化
- 🔐 **增强安全性** - 完整的操作审计日志

所有handlers都已按照这个规范进行了升级，提供了完善的异常日志监控功能。