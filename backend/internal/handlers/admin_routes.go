package handlers

import (
	"netwatch/internal/middleware"
	"netwatch/internal/rbac"

	"github.com/gin-gonic/gin"
)

// RegisterAdminRoutes 注册系统管理路由
func RegisterAdminRoutes(router *gin.RouterGroup, handlers *Handlers, secret string, rbacService *rbac.RBAC) {
	// 系统管理路由组
	admin := router.Group("/admin")
	admin.Use(middleware.AuthMiddleware(secret))
	admin.Use(middleware.RBACMiddleware(rbacService))

	// 用户管理路由
	adminUsers := admin.Group("/users")
	{
		// 将核心CRUD映射到已有的 AuthHandler，避免重复实现
		adminUsers.POST("", handlers.Auth.CreateUser)                 // 创建用户
		adminUsers.GET("", handlers.Auth.ListUsers)                   // 获取用户列表
		adminUsers.GET("/:id", handlers.Auth.GetUser)                 // 获取用户详情
		adminUsers.PUT("/:id", handlers.Auth.UpdateUser)              // 更新用户
		adminUsers.DELETE("/:id", handlers.Auth.DeleteUser)           // 删除用户
		adminUsers.PUT("/:id/password", handlers.Auth.ChangePassword) // 修改密码
		adminUsers.PUT("/:id/roles", handlers.Auth.AssignRoles)       // 分配角色

		// 下面这些扩展能力暂由 AdminUserHandler 提供，后续可并入 AuthHandler
		adminUsers.PATCH("/:id/status", handlers.AdminUser.UpdateUserStatus)      // 更新用户状态
		adminUsers.PUT("/:id/reset-password", handlers.AdminUser.ResetPassword)   // 重置密码
		adminUsers.GET("/:id/roles", handlers.AdminUser.GetUserRoles)             // 获取用户角色
		adminUsers.GET("/:id/permissions", handlers.AdminUser.GetUserPermissions) // 获取用户权限
		adminUsers.POST("/batch-update", handlers.AdminUser.BatchUpdateUsers)     // 批量更新用户
		adminUsers.POST("/batch-delete", handlers.AdminUser.BatchDeleteUsers)     // 批量删除用户
	}

	// 角色管理路由
	adminRoles := admin.Group("/roles")
	{
		// 核心CRUD走 AuthHandler，统一实现
		adminRoles.POST("", handlers.Auth.CreateRole)                             // 创建角色
		adminRoles.GET("", handlers.Auth.ListRoles)                               // 获取角色列表
		adminRoles.GET("/:id", handlers.Auth.GetRole)                             // 获取角色详情
		adminRoles.PUT("/:id", handlers.Auth.UpdateRole)                          // 更新角色
		adminRoles.DELETE("/:id", handlers.Auth.DeleteRole)                       // 删除角色
		adminRoles.PATCH("/:id/status", handlers.AdminRole.UpdateRoleStatus)      // 更新角色状态
		adminRoles.GET("/:id/users", handlers.AdminRole.GetRoleUsers)             // 获取角色用户
		adminRoles.GET("/:id/permissions", handlers.AdminRole.GetRolePermissions) // 获取角色权限
		adminRoles.PUT("/:id/permissions", handlers.AdminRole.AssignPermissions)  // 分配权限
		adminRoles.POST("/batch-update", handlers.AdminRole.BatchUpdateRoles)     // 批量更新角色
		adminRoles.POST("/batch-delete", handlers.AdminRole.BatchDeleteRoles)     // 批量删除角色
	}

	// 权限管理路由
	adminPermissions := admin.Group("/permissions")
	{
		// 核心CRUD走 AuthHandler，统一实现
		adminPermissions.POST("", handlers.Auth.CreatePermission)                               // 创建权限
		adminPermissions.GET("", handlers.Auth.ListPermissions)                                 // 获取权限列表
		adminPermissions.GET("/:id", handlers.AdminPermission.GetPermission)                    // 获取权限详情（暂保留Admin版）
		adminPermissions.PUT("/:id", handlers.Auth.UpdatePermission)                            // 更新权限
		adminPermissions.DELETE("/:id", handlers.Auth.DeletePermission)                         // 删除权限
		adminPermissions.PATCH("/:id/status", handlers.AdminPermission.UpdatePermissionStatus)  // 更新权限状态
		adminPermissions.GET("/:id/roles", handlers.AdminPermission.GetPermissionRoles)         // 获取权限角色
		adminPermissions.POST("/batch-update", handlers.AdminPermission.BatchUpdatePermissions) // 批量更新权限
		adminPermissions.POST("/batch-delete", handlers.AdminPermission.BatchDeletePermissions) // 批量删除权限
	}
}

// AdminRoutes 系统管理路由结构
type AdminRoutes struct {
	AdminUser       *AdminUserHandler
	AdminRole       *AdminRoleHandler
	AdminPermission *AdminPermissionHandler
}

// NewAdminRoutes 创建系统管理路由
func NewAdminRoutes(base *BaseHandler) *AdminRoutes {
	return &AdminRoutes{
		AdminUser:       NewAdminUserHandler(base),
		AdminRole:       NewAdminRoleHandler(base),
		AdminPermission: NewAdminPermissionHandler(base),
	}
}
