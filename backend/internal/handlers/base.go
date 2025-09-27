package handlers

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"

	"netwatch/internal/ai"
	"netwatch/internal/config"
	"netwatch/internal/ml"
	"netwatch/internal/rbac"
	"netwatch/internal/services"
	"netwatch/internal/threatintel"
	"netwatch/pkg/logger"
	"netwatch/pkg/response"

	"github.com/gin-gonic/gin"
)

// BaseHandler 基础处理器，包含所有服务依赖
type BaseHandler struct {
	Config              *config.Config
	UserService         *services.UserService
	AlertService        *services.AlertService
	NodeService         *services.NodeService
	RuleService         *services.RuleService
	DashboardService    *services.DashboardService
	AnalysisService     *services.AnalysisService
	WhitelistService    *services.WhitelistService
	RuleCategoryService *services.RuleCategoryService
	DailyRuleService    *services.DailyRuleService
	SystemService       *services.SystemService
	ResponseService     *services.ResponseService
	AIService           *ai.AIService
	MLService           *ml.MLService
	ThreatService       *threatintel.ThreatIntelService
	RBACService         *rbac.RBAC
	MockManager         *MockManager
}

// NewBaseHandler 创建基础处理器
func NewBaseHandler(
	cfg *config.Config,
	userService *services.UserService,
	alertService *services.AlertService,
	nodeService *services.NodeService,
	ruleService *services.RuleService,
	dashboardService *services.DashboardService,
	analysisService *services.AnalysisService,
	whitelistService *services.WhitelistService,
	ruleCategoryService *services.RuleCategoryService,
	dailyRuleService *services.DailyRuleService,
	systemService *services.SystemService,
	responseService *services.ResponseService,
	aiService *ai.AIService,
	mlService *ml.MLService,
	threatService *threatintel.ThreatIntelService,
	rbacService *rbac.RBAC,
) *BaseHandler {
	return &BaseHandler{
		Config:              cfg,
		UserService:         userService,
		AlertService:        alertService,
		NodeService:         nodeService,
		RuleService:         ruleService,
		DashboardService:    dashboardService,
		AnalysisService:     analysisService,
		WhitelistService:    whitelistService,
		RuleCategoryService: ruleCategoryService,
		DailyRuleService:    dailyRuleService,
		SystemService:       systemService,
		ResponseService:     responseService,
		AIService:           aiService,
		MLService:           mlService,
		ThreatService:       threatService,
		RBACService:         rbacService,
		MockManager:         NewMockManager(&cfg.Mock),
	}
}

// HandlerInfo 处理器信息，用于日志记录
type HandlerInfo struct {
	Module   string
	Action   string
	UserID   string
	Username string
	IP       string
	Method   string
	Path     string
}

// LogEntry 日志条目结构
type LogEntry struct {
	HandlerInfo
	Duration   time.Duration
	StatusCode int
	Error      error
	RequestID  string
	Timestamp  time.Time
}

// GetHandlerInfo 从gin上下文中提取处理器信息
func (b *BaseHandler) GetHandlerInfo(c *gin.Context, module, action string) HandlerInfo {
	var userID, username string
	
	// 从JWT token中提取用户信息
	if claims, exists := c.Get("claims"); exists {
		if claimsMap, ok := claims.(map[string]interface{}); ok {
			if uid, ok := claimsMap["user_id"]; ok {
				userID = fmt.Sprintf("%v", uid)
			}
			if uname, ok := claimsMap["username"]; ok {
				username = fmt.Sprintf("%v", uname)
			}
		}
	}

	return HandlerInfo{
		Module:   module,
		Action:   action,
		UserID:   userID,
		Username: username,
		IP:       c.ClientIP(),
		Method:   c.Request.Method,
		Path:     c.Request.URL.Path,
	}
}

// LogSuccess 记录成功操作日志
func (b *BaseHandler) LogSuccess(info HandlerInfo, duration time.Duration, message string) {
	logger.Info(fmt.Sprintf("[%s] %s - %s", info.Module, info.Action, message),
		logger.String("module", info.Module),
		logger.String("action", info.Action),
		logger.String("user_id", info.UserID),
		logger.String("username", info.Username),
		logger.String("client_ip", info.IP),
		logger.String("method", info.Method),
		logger.String("path", info.Path),
		logger.Int64("duration_ms", duration.Milliseconds()),
	)
}

// LogError 记录错误日志
func (b *BaseHandler) LogError(info HandlerInfo, err error, message string) {
	// 获取调用栈信息
	pc, file, line, _ := runtime.Caller(2)
	funcName := runtime.FuncForPC(pc).Name()

	logger.Error(fmt.Sprintf("[%s] %s - %s", info.Module, info.Action, message),
		logger.String("module", info.Module),
		logger.String("action", info.Action),
		logger.String("user_id", info.UserID),
		logger.String("username", info.Username),
		logger.String("client_ip", info.IP),
		logger.String("method", info.Method),
		logger.String("path", info.Path),
		logger.Err(err),
		logger.String("func", funcName),
		logger.String("file", file),
		logger.Int("line", line),
	)
}

// LogWarning 记录警告日志
func (b *BaseHandler) LogWarning(info HandlerInfo, message string, fields ...logger.Field) {
	allFields := []logger.Field{
		logger.String("module", info.Module),
		logger.String("action", info.Action),
		logger.String("user_id", info.UserID),
		logger.String("username", info.Username),
		logger.String("client_ip", info.IP),
		logger.String("method", info.Method),
		logger.String("path", info.Path),
	}
	allFields = append(allFields, fields...)

	logger.Warn(fmt.Sprintf("[%s] %s - %s", info.Module, info.Action, message), allFields...)
}

// HandleError 统一的错误处理函数
func (b *BaseHandler) HandleError(c *gin.Context, info HandlerInfo, err error, message string, httpCode int) {
	b.LogError(info, err, message)
	
	// 根据错误类型返回不同的HTTP状态码
	if httpCode == 0 {
		httpCode = b.getHttpCodeFromError(err)
	}
	
	response.Error(c, httpCode, httpCode, message, nil)
}

// HandleSuccess 统一的成功处理函数
func (b *BaseHandler) HandleSuccess(c *gin.Context, info HandlerInfo, data interface{}, message string, duration time.Duration) {
	b.LogSuccess(info, duration, message)
	response.Success(c, data)
}

// getHttpCodeFromError 根据错误类型获取HTTP状态码
func (b *BaseHandler) getHttpCodeFromError(err error) int {
	if err == nil {
		return http.StatusOK
	}
	
	errMsg := err.Error()
	switch {
	case contains(errMsg, "not found", "不存在"):
		return http.StatusNotFound
	case contains(errMsg, "unauthorized", "未授权"):
		return http.StatusUnauthorized
	case contains(errMsg, "forbidden", "禁止"):
		return http.StatusForbidden
	case contains(errMsg, "bad request", "请求参数", "参数错误"):
		return http.StatusBadRequest
	case contains(errMsg, "conflict", "冲突"):
		return http.StatusConflict
	case contains(errMsg, "timeout", "超时"):
		return http.StatusRequestTimeout
	default:
		return http.StatusInternalServerError
	}
}

// contains 检查字符串是否包含任一关键词
func contains(s string, keywords ...string) bool {
	sLower := strings.ToLower(s)
	for _, keyword := range keywords {
		if strings.Contains(sLower, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
}

// WithTimeout 为处理器添加超时控制
func (b *BaseHandler) WithTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout <= 0 {
		timeout = 30 * time.Second // 默认30秒超时
	}
	return context.WithTimeout(ctx, timeout)
}

// RecoverPanic 统一的panic恢复处理
func (b *BaseHandler) RecoverPanic(c *gin.Context, info HandlerInfo) {
	if r := recover(); r != nil {
		// 获取堆栈信息
		stack := make([]byte, 4096)
		length := runtime.Stack(stack, false)
		
		err := fmt.Errorf("panic recovered: %v", r)
		
		logger.Error(fmt.Sprintf("[%s] %s - Panic recovered", info.Module, info.Action),
			logger.String("module", info.Module),
			logger.String("action", info.Action),
			logger.String("user_id", info.UserID),
			logger.String("username", info.Username),
			logger.String("client_ip", info.IP),
			logger.String("method", info.Method),
			logger.String("path", info.Path),
			logger.Err(err),
			logger.String("stack", string(stack[:length])),
		)
		
		response.InternalServerError(c, "系统内部错误")
	}
}

// ValidateRequest 通用请求参数验证
func (b *BaseHandler) ValidateRequest(c *gin.Context, info HandlerInfo, req interface{}) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		b.LogError(info, err, "请求参数绑定失败")
		response.BadRequest(c, "请求参数错误", err.Error())
		return false
	}
	return true
}

// GetPaginationParams 获取分页参数
func (b *BaseHandler) GetPaginationParams(c *gin.Context) (page, pageSize int) {
	page = 1
	pageSize = 10
	
	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	
	if ps := c.Query("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 && parsed <= 100 {
			pageSize = parsed
		}
	}
	
	return page, pageSize
}

// SafeExecute 安全执行函数，自动处理错误和成功响应
func (b *BaseHandler) SafeExecute(c *gin.Context, info HandlerInfo, fn func() (interface{}, error), successMsg string) {
	start := time.Now()
	result, err := fn()
	duration := time.Since(start)
	
	if err != nil {
		b.HandleError(c, info, err, err.Error(), 0)
		return
	}
	
	b.HandleSuccess(c, info, result, successMsg, duration)
}

// SafeExecuteWithTimeout 带超时的安全执行函数
func (b *BaseHandler) SafeExecuteWithTimeout(c *gin.Context, info HandlerInfo, timeout time.Duration, fn func() (interface{}, error), successMsg string) {
	start := time.Now()
	
	// 创建带超时的context
	ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
	defer cancel()
	
	// 在goroutine中执行函数
	resultChan := make(chan interface{}, 1)
	errorChan := make(chan error, 1)
	
	go func() {
		result, err := fn()
		if err != nil {
			errorChan <- err
		} else {
			resultChan <- result
		}
	}()
	
	select {
	case result := <-resultChan:
		duration := time.Since(start)
		b.HandleSuccess(c, info, result, successMsg, duration)
	case err := <-errorChan:
		b.HandleError(c, info, err, err.Error(), 0)
	case <-ctx.Done():
		err := fmt.Errorf("操作超时")
		b.HandleError(c, info, err, "操作超时", http.StatusRequestTimeout)
	}
}

// LogRequest 记录请求日志
func (b *BaseHandler) LogRequest(c *gin.Context, info HandlerInfo, fields ...logger.Field) {
	allFields := []logger.Field{
		logger.String("module", info.Module),
		logger.String("action", info.Action),
		logger.String("user_id", info.UserID),
		logger.String("username", info.Username),
		logger.String("client_ip", info.IP),
		logger.String("method", info.Method),
		logger.String("path", info.Path),
	}
	allFields = append(allFields, fields...)
	
	logger.Info(fmt.Sprintf("[%s] %s - Request started", info.Module, info.Action), allFields...)
}