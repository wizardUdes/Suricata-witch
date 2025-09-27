package handlers

import (
	"fmt"
	"time"

	"netwatch/pkg/logger"

	"github.com/gin-gonic/gin"
)

// HandlerWrapper 通用处理器包装器，提供统一的异常日志监控
type HandlerWrapper struct {
	*BaseHandler
}

// WrapHandler 包装处理器函数，添加统一的异常日志监控
func (h *BaseHandler) WrapHandler(module, action string, handler func(*gin.Context, HandlerInfo)) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		info := h.GetHandlerInfo(c, module, action)
		
		// Panic 恢复
		defer func() {
			if r := recover(); r != nil {
				h.RecoverPanic(c, info)
			}
		}()

		// 记录请求开始
		h.LogWarning(info, "请求开始", 
			logger.String("request_id", getRequestID(c)),
			logger.Any("query_params", c.Request.URL.RawQuery),
		)

		// 执行实际的处理器逻辑
		handler(c, info)

		// 记录请求结束
		duration := time.Since(start)
		statusCode := c.Writer.Status()
		
		if statusCode >= 400 {
			h.LogError(info, fmt.Errorf("HTTP %d", statusCode), 
				fmt.Sprintf("请求失败，状态码: %d", statusCode))
		} else {
			h.LogSuccess(info, duration, 
				fmt.Sprintf("请求成功，状态码: %d", statusCode))
		}
	}
}

// WrapSimpleHandler 包装简单处理器（无需额外参数）
func (h *BaseHandler) WrapSimpleHandler(module, action string, handler func(*gin.Context)) gin.HandlerFunc {
	return h.WrapHandler(module, action, func(c *gin.Context, info HandlerInfo) {
		handler(c)
	})
}

// LogResponse 记录响应详情
func (h *BaseHandler) LogResponse(c *gin.Context, info HandlerInfo, statusCode int, duration time.Duration, details ...logger.Field) {
	allFields := []logger.Field{
		logger.String("module", info.Module),
		logger.String("action", info.Action),
		logger.String("request_id", getRequestID(c)),
		logger.Int("status_code", statusCode),
		logger.Int64("duration_ms", duration.Milliseconds()),
	}
	allFields = append(allFields, details...)

	if statusCode >= 400 {
		logger.Error(fmt.Sprintf("[%s] %s - 响应错误", info.Module, info.Action), allFields...)
	} else {
		logger.Info(fmt.Sprintf("[%s] %s - 响应成功", info.Module, info.Action), allFields...)
	}
}

// getRequestID 获取请求ID
func getRequestID(c *gin.Context) string {
	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		return requestID
	}
	if requestID := c.GetString("request_id"); requestID != "" {
		return requestID
	}
	return "unknown"
}

// MonitoringMiddleware 监控中间件，用于自动记录所有请求
func (h *BaseHandler) MonitoringMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		
		// 记录请求开始
		logger.Info("Request started",
			logger.String("method", c.Request.Method),
			logger.String("path", c.Request.URL.Path),
			logger.String("client_ip", c.ClientIP()),
			logger.String("user_agent", c.GetHeader("User-Agent")),
			logger.String("request_id", getRequestID(c)),
		)

		// 处理请求
		c.Next()

		// 记录请求结束
		duration := time.Since(start)
		statusCode := c.Writer.Status()
		
		logFields := []logger.Field{
			logger.String("method", c.Request.Method),
			logger.String("path", c.Request.URL.Path),
			logger.String("client_ip", c.ClientIP()),
			logger.Int("status_code", statusCode),
			logger.Int64("duration_ms", duration.Milliseconds()),
			logger.String("request_id", getRequestID(c)),
		}

		if statusCode >= 500 {
			logger.Error("Request completed with server error", logFields...)
		} else if statusCode >= 400 {
			logger.Warn("Request completed with client error", logFields...)
		} else {
			logger.Info("Request completed successfully", logFields...)
		}
	}
}