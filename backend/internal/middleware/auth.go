package middleware

import (
	"net/http"
	"strings"
	"time"

	"netwatch/internal/rbac"
	"netwatch/pkg/logger"
	"netwatch/pkg/response"
	"netwatch/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware JWT认证中间件
func AuthMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, http.StatusUnauthorized, 401, "缺少认证头", nil)
			c.Abort()
			return
		}

		// 检查Bearer token格式
		if !strings.HasPrefix(authHeader, "Bearer ") {
			response.Error(c, http.StatusUnauthorized, 401, "无效的认证头格式", nil)
			c.Abort()
			return
		}

		// 提取token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		
		// 解析JWT token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(secret), nil
		})

		if err != nil {
			logger.Error("JWT解析失败", logger.Err(err))
			response.Error(c, http.StatusUnauthorized, 401, "无效的token", nil)
			c.Abort()
			return
		}

		// 验证token有效性
		if !token.Valid {
			response.Error(c, http.StatusUnauthorized, 401, "token已失效", nil)
			c.Abort()
			return
		}

		// 获取claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			response.Error(c, http.StatusUnauthorized, 401, "无效的token claims", nil)
			c.Abort()
			return
		}

		// 检查token是否过期
		if exp, ok := claims["exp"].(float64); ok {
			if time.Now().Unix() > int64(exp) {
				response.Error(c, http.StatusUnauthorized, 401, "token已过期", nil)
				c.Abort()
				return
			}
		}

		// 设置用户信息到上下文
		c.Set("user_id", claims["user_id"])
		c.Set("username", claims["username"])
		c.Set("roles", claims["roles"])

		c.Next()
	}
}

// RBACMiddleware RBAC权限控制中间件
func RBACMiddleware(rbacService *rbac.RBAC) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取用户信息
		userID, exists := c.Get("user_id")
		if !exists {
			response.Error(c, http.StatusUnauthorized, 401, "用户未认证", nil)
			c.Abort()
			return
		}

		username, exists := c.Get("username")
		if !exists {
			response.Error(c, http.StatusUnauthorized, 401, "用户信息不完整", nil)
			c.Abort()
			return
		}

		// 获取请求信息
		method := c.Request.Method
		path := c.Request.URL.Path

		// 检查权限
		allowed, err := rbacService.Enforce(username.(string), path, method)
		if err != nil {
			logger.Error("权限检查失败", 
				logger.String("username", username.(string)),
				logger.String("path", path),
				logger.String("method", method),
				logger.Err(err))
			response.Error(c, http.StatusInternalServerError, 500, "权限检查失败", nil)
			c.Abort()
			return
		}

		if !allowed {
			logger.Warn("权限不足", 
				logger.String("username", username.(string)),
				logger.String("path", path),
				logger.String("method", method))
			response.Error(c, http.StatusForbidden, 403, "权限不足", nil)
			c.Abort()
			return
		}

		// 设置用户ID到上下文，便于后续使用
		c.Set("current_user_id", userID)
		c.Set("current_username", username)

		c.Next()
	}
}

// AdminOnlyMiddleware 仅管理员访问中间件
func AdminOnlyMiddleware(rbacService *rbac.RBAC) gin.HandlerFunc {
	return func(c *gin.Context) {
		username, exists := c.Get("username")
		if !exists {
			response.Error(c, http.StatusUnauthorized, 401, "用户未认证", nil)
			c.Abort()
			return
		}

		// 检查是否为管理员
		hasAdminRole, err := rbacService.HasRoleForUser(username.(string), "admin")
		if err != nil {
			logger.Error("检查管理员角色失败", logger.Err(err))
			response.Error(c, http.StatusInternalServerError, 500, "权限检查失败", nil)
			c.Abort()
			return
		}

		if !hasAdminRole {
			response.Error(c, http.StatusForbidden, 403, "需要管理员权限", nil)
			c.Abort()
			return
		}

		c.Next()
	}
}

// OperatorOrAdminMiddleware 操作员或管理员访问中间件
func OperatorOrAdminMiddleware(rbacService *rbac.RBAC) gin.HandlerFunc {
	return func(c *gin.Context) {
		username, exists := c.Get("username")
		if !exists {
			response.Error(c, http.StatusUnauthorized, 401, "用户未认证", nil)
			c.Abort()
			return
		}

		// 检查是否为管理员或操作员
		hasAdminRole, _ := rbacService.HasRoleForUser(username.(string), "admin")
		hasOperatorRole, _ := rbacService.HasRoleForUser(username.(string), "operator")

		if !hasAdminRole && !hasOperatorRole {
			response.Error(c, http.StatusForbidden, 403, "需要操作员或管理员权限", nil)
			c.Abort()
			return
		}

		c.Next()
	}
}

// CORSMiddleware CORS中间件
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		c.Header("Access-Control-Expose-Headers", "Content-Length")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// RequestIDMiddleware 请求ID中间件
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := utils.GenerateUUID()
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

// LoggerMiddleware 日志中间件
func LoggerMiddleware() gin.HandlerFunc {
	return gin.LoggerWithConfig(gin.LoggerConfig{
		Formatter: func(param gin.LogFormatterParams) string {
			return ""
		},
		Output: gin.DefaultWriter,
	})
}

// RecoveryMiddleware 恢复中间件
func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		logger.Error("服务器内部错误", 
			logger.String("path", c.Request.URL.Path),
			logger.String("method", c.Request.Method),
			logger.Any("error", recovered))
		
		response.Error(c, http.StatusInternalServerError, 500, "服务器内部错误", nil)
	})
}

// RateLimitMiddleware 限流中间件
func RateLimitMiddleware() gin.HandlerFunc {
	// 简单的内存限流实现
	// 生产环境建议使用Redis等外部存储
	return func(c *gin.Context) {
		// TODO: 实现限流逻辑
		c.Next()
	}
}