package handlers

import (
	"fmt"
	"net/http"
	"time"

	"netwatch/internal/models"
	"netwatch/pkg/logger"
	"netwatch/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthHandler 认证相关处理器
type AuthHandler struct {
	*BaseHandler
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(base *BaseHandler) *AuthHandler {
	return &AuthHandler{BaseHandler: base}
}

// 登录请求结构
type LoginRequest struct {
	Username string `json:"username" binding:"required" validate:"required,min=3,max=50"`
	Password string `json:"password" binding:"required" validate:"required,min=6"`
}

// 登录响应结构
type LoginResponse struct {
	Token     string       `json:"token"`
	User      *models.User `json:"user"`
	ExpiresAt int64        `json:"expires_at"`
}

type MeResponse struct {
	ID        string        `json:"id"`
	Username  string        `json:"username"`
	Email     string        `json:"email"`
	RealName  string        `json:"real_name"`
	Phone     string        `json:"phone"`
	Roles     []models.Role `json:"roles"`
	Avatar    string        `json:"avatar"`
	CreatedAt time.Time     `json:"created_at"`
}

// Login 用户登录
func (h *AuthHandler) Login(c *gin.Context) {
	start := time.Now()
	info := h.GetHandlerInfo(c, "auth", "login")

	defer h.RecoverPanic(c, info)

	var req LoginRequest
	if !h.ValidateRequest(c, info, &req) {
		return
	}

	// 参数验证日志
	h.LogWarning(info, "用户尝试登录", logger.String("username", req.Username))

	// 用户登录验证
	ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	user, err := h.UserService.Login(ctx, req.Username, req.Password)
	if err != nil {
		h.HandleError(c, info, err, "用户登录失败", http.StatusUnauthorized)
		return
	}

	// 生成JWT token
	expiresAt := time.Now().Add(24 * time.Hour).Unix()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"roles":    user.Roles,
		"exp":      expiresAt,
		"iat":      time.Now().Unix(),
	})

	tokenString, err := token.SignedString([]byte(h.Config.JWT.Secret))
	if err != nil {
		h.HandleError(c, info, err, "生成JWT token失败", http.StatusInternalServerError)
		return
	}

	// 隐藏密码
	user.Password = ""

	duration := time.Since(start)
	h.HandleSuccess(c, info, LoginResponse{
		Token:     tokenString,
		User:      user,
		ExpiresAt: expiresAt,
	}, fmt.Sprintf("用户 %s 登录成功", user.Username), duration)
}

// Me 获取当前登录用户信息
func (h *AuthHandler) Me(c *gin.Context) {
	start := time.Now()
	info := h.GetHandlerInfo(c, "auth", "me")

	defer h.RecoverPanic(c, info)

	userID := c.GetString("user_id")
	ctx, cancel := h.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	user, err := h.UserService.GetByID(ctx, userID)
	if err != nil {
		h.HandleError(c, info, err, "获取个人信息失败", 0)
		return
	}
	user.Password = ""

	resp := MeResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		RealName:  user.RealName,
		Phone:     user.Phone,
		Roles:     user.Roles,
		Avatar:    user.Avatar,
		CreatedAt: user.CreatedAt,
	}

	duration := time.Since(start)
	h.HandleSuccess(c, info, resp, "获取个人信息成功", duration)
}

// Logout 退出登录（前端删除token即可，这里仅返回成功，预留黑名单机制）
func (h *AuthHandler) Logout(c *gin.Context) {
	info := h.GetHandlerInfo(c, "auth", "logout")
	h.HandleSuccess(c, info, map[string]any{"message": "logout ok"}, "退出登录成功", 0)
}

// ChangeMyPassword 当前用户修改自己的密码
func (h *AuthHandler) ChangeMyPassword(c *gin.Context) {
	start := time.Now()
	info := h.GetHandlerInfo(c, "auth", "change_my_password")

	defer h.RecoverPanic(c, info)

	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	ctx, cancel := h.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.UserService.ChangePassword(ctx, userID, req.OldPassword, req.NewPassword); err != nil {
		h.HandleError(c, info, err, "修改密码失败", 0)
		return
	}

	duration := time.Since(start)
	h.HandleSuccess(c, info, nil, "密码修改成功", duration)
}

// 注册请求结构
type RegisterRequest struct {
	Username string `json:"username" binding:"required" validate:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required" validate:"required,email"`
	Password string `json:"password" binding:"required" validate:"required,min=6"`
	RealName string `json:"real_name" validate:"max=100"`
	Phone    string `json:"phone" validate:"max=20"`
}

// Register 用户注册
func (h *AuthHandler) Register(c *gin.Context) {
	start := time.Now()
	info := h.GetHandlerInfo(c, "auth", "register")

	defer h.RecoverPanic(c, info)

	var req RegisterRequest
	if !h.ValidateRequest(c, info, &req) {
		return
	}

	// 创建用户
	user := &models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
		RealName: req.RealName,
		Phone:    req.Phone,
		Status:   models.UserStatusActive,
	}

	ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if err := h.UserService.Create(ctx, user); err != nil {
		h.HandleError(c, info, err, "用户注册失败", 0)
		return
	}

	// 隐藏密码
	user.Password = ""

	duration := time.Since(start)
	h.HandleSuccess(c, info, user, fmt.Sprintf("用户 %s 注册成功", user.Username), duration)
}

// ListUsers 获取用户列表
func (h *AuthHandler) ListUsers(c *gin.Context) {
	start := time.Now()
	info := h.GetHandlerInfo(c, "auth", "list_users")

	defer h.RecoverPanic(c, info)

	page, pageSize := h.GetPaginationParams(c)

	ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	users, total, err := h.UserService.List(ctx, page, pageSize)
	if err != nil {
		h.HandleError(c, info, err, "获取用户列表失败", 0)
		return
	}

	// 隐藏密码
	for i := range users {
		users[i].Password = ""
	}

	duration := time.Since(start)
	result := map[string]interface{}{
		"users":     users,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}

	h.HandleSuccess(c, info, result, fmt.Sprintf("获取用户列表成功，共 %d 条记录", total), duration)
}

// CreateUser 创建用户
func (h *AuthHandler) CreateUser(c *gin.Context) {
	start := time.Now()
	info := h.GetHandlerInfo(c, "auth", "create_user")

	defer h.RecoverPanic(c, info)

	var req RegisterRequest
	if !h.ValidateRequest(c, info, &req) {
		return
	}

	user := &models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
		RealName: req.RealName,
		Phone:    req.Phone,
		Status:   models.UserStatusActive,
	}

	ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if err := h.UserService.Create(ctx, user); err != nil {
		h.HandleError(c, info, err, "创建用户失败", 0)
		return
	}

	user.Password = ""
	duration := time.Since(start)
	h.HandleSuccess(c, info, user, fmt.Sprintf("创建用户 %s 成功", user.Username), duration)
}

// GetUser 获取用户详情
func (h *AuthHandler) GetUser(c *gin.Context) {
	start := time.Now()
	id := c.Param("id")
	info := h.GetHandlerInfo(c, "auth", "get_user")

	defer h.RecoverPanic(c, info)

	ctx, cancel := h.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	user, err := h.UserService.GetByID(ctx, id)
	if err != nil {
		h.HandleError(c, info, err, "获取用户详情失败", 0)
		return
	}

	user.Password = ""
	duration := time.Since(start)
	h.HandleSuccess(c, info, user, fmt.Sprintf("获取用户 %s 详情成功", user.Username), duration)
}

// UpdateUser 更新用户
func (h *AuthHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误", err.Error())
		return
	}

	if err := h.UserService.Update(c.Request.Context(), id, &user); err != nil {
		logger.Error("更新用户失败", logger.String("id", id), logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "更新用户失败", err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteUser 删除用户
func (h *AuthHandler) DeleteUser(c *gin.Context) {
	start := time.Now()
	id := c.Param("id")
	info := h.GetHandlerInfo(c, "auth", "delete_user")

	defer h.RecoverPanic(c, info)

	ctx, cancel := h.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.UserService.Delete(ctx, id); err != nil {
		h.HandleError(c, info, err, "删除用户失败", 0)
		return
	}

	duration := time.Since(start)
	h.HandleSuccess(c, info, nil, fmt.Sprintf("删除用户 %s 成功", id), duration)
}

// ChangePassword 修改密码
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	start := time.Now()
	id := c.Param("id")
	info := h.GetHandlerInfo(c, "auth", "change_password")

	defer h.RecoverPanic(c, info)

	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	ctx, cancel := h.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.UserService.ChangePassword(ctx, id, req.OldPassword, req.NewPassword); err != nil {
		h.HandleError(c, info, err, "修改密码失败", 0)
		return
	}

	duration := time.Since(start)
	h.HandleSuccess(c, info, nil, fmt.Sprintf("用户 %s 修改密码成功", id), duration)
}

// AssignRoles 分配角色
func (h *AuthHandler) AssignRoles(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		RoleIDs []string `json:"role_ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误", err.Error())
		return
	}

	if err := h.UserService.AssignRoles(c.Request.Context(), id, req.RoleIDs); err != nil {
		logger.Error("分配角色失败", logger.String("id", id), logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "分配角色失败", err.Error())
		return
	}

	response.Success(c, nil)
}

// ListRoles 获取角色列表
func (h *AuthHandler) ListRoles(c *gin.Context) {
	info := h.GetHandlerInfo(c, "auth", "list_roles")

	defer h.RecoverPanic(c, info)

	page, pageSize := h.GetPaginationParams(c)
	status := c.Query("status")

	h.LogRequest(c, info,
		logger.String("status", status),
		logger.Int("page", page),
		logger.Int("page_size", pageSize))

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 检查是否启用模拟模式
		if h.MockManager.IsMockEnabled("auth") {
			h.MockManager.LogMockUsage("auth", "list_roles", h.MockManager.GetDataSize())
			h.MockManager.AddRandomDelay()

			// 模拟角色数据
			roles := []map[string]interface{}{
				{"id": "1", "name": "管理员", "description": "系统管理员", "status": "active"},
				{"id": "2", "name": "分析师", "description": "安全分析师", "status": "active"},
				{"id": "3", "name": "观察员", "description": "只读权限", "status": "active"},
			}
			total := len(roles)

			return map[string]interface{}{
				"roles":     roles,
				"total":     total,
				"page":      page,
				"page_size": pageSize,
				"mock_mode": true,
			}, nil
		} else {
			// 使用真实数据
			ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
			defer cancel()
			roles, total, err := h.UserService.ListRoles(ctx, page, pageSize, status)
			if err != nil {
				return nil, err
			}
			return map[string]interface{}{
				"roles":     roles,
				"total":     total,
				"page":      page,
				"page_size": pageSize,
				"mock_mode": false,
			}, nil
		}
	}, "获取角色列表成功")
}

// CreateRole 创建角色
func (h *AuthHandler) CreateRole(c *gin.Context) {
	info := h.GetHandlerInfo(c, "auth", "create_role")

	defer h.RecoverPanic(c, info)

	var req struct {
		Name        string   `json:"name" binding:"required"`
		Description string   `json:"description"`
		Permissions []string `json:"permissions"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info,
		logger.String("role_name", req.Name),
		logger.String("description", req.Description),
		logger.Any("permissions", req.Permissions),
		logger.String("creator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		// 检查是否启用模拟模式
		if h.MockManager.IsMockEnabled("auth") {
			h.MockManager.LogMockUsage("auth", "create_role", 1)
			h.MockManager.AddRandomDelay()

			// 模拟创建角色
			role := map[string]interface{}{
				"id":          "mock_role_" + fmt.Sprintf("%d", time.Now().Unix()),
				"name":        req.Name,
				"description": req.Description,
				"permissions": req.Permissions,
				"status":      "active",
				"created_by":  userID,
				"created_at":  time.Now(),
				"mock_mode":   true,
			}

			return role, nil
		}

		// 使用真实数据
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()
		role, err := h.UserService.CreateRole(ctx, req.Name, req.Description, req.Permissions, userID)
		if err != nil {
			return nil, err
		}
		return role, nil
	}, fmt.Sprintf("创建角色 %s 成功", req.Name))
}

// GetRole 获取角色详情
func (h *AuthHandler) GetRole(c *gin.Context) {
	info := h.GetHandlerInfo(c, "auth", "get_role")

	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	h.LogRequest(c, info, logger.String("role_id", id))

	h.SafeExecute(c, info, func() (interface{}, error) {
		if id == "" {
			return nil, fmt.Errorf("角色ID不能为空")
		}

		// 检查是否启用模拟模式
		if h.MockManager.IsMockEnabled("auth") {
			h.MockManager.LogMockUsage("auth", "get_role", 1)
			h.MockManager.AddRandomDelay()

			// 模拟角色数据
			role := map[string]interface{}{
				"id":          id,
				"name":        "管理员",
				"description": "系统管理员角色",
				"permissions": []string{"read", "write", "delete", "admin"},
				"status":      "active",
				"created_at":  "2024-07-12 10:00:00",
				"mock_mode":   true,
			}

			return role, nil
		} else {
			// 使用真实数据
			ctx, cancel := h.WithTimeout(c.Request.Context(), 5*time.Second)
			defer cancel()
			_ = ctx // 避免unused variable错误

			return map[string]interface{}{
				"message":   "真实数据模式 - 需要实现UserService.GetRoleByID方法",
				"mock_mode": false,
				"role_id":   id,
			}, nil
		}
	}, fmt.Sprintf("获取角色 %s 详情成功", id))
}

// UpdateRole 更新角色
func (h *AuthHandler) UpdateRole(c *gin.Context) {
	info := h.GetHandlerInfo(c, "auth", "update_role")

	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	var req struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Permissions []string `json:"permissions"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info,
		logger.String("role_id", id),
		logger.String("role_name", req.Name),
		logger.String("updater", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		if id == "" {
			return nil, fmt.Errorf("角色ID不能为空")
		}

		// 检查是否启用模拟模式
		if h.MockManager.IsMockEnabled("auth") {
			h.MockManager.LogMockUsage("auth", "update_role", 1)
			h.MockManager.AddRandomDelay()

			return map[string]interface{}{
				"message":    "角色更新成功",
				"updated_at": time.Now(),
				"mock_mode":  true,
				"role_id":    id,
			}, nil
		} else {
			// 使用真实数据
			ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
			defer cancel()
			if err := h.UserService.UpdateRole(ctx, id, req.Name, req.Description, req.Permissions, userID); err != nil {
				return nil, err
			}
			return map[string]interface{}{
				"message":    "角色更新成功",
				"mock_mode":  false,
				"role_id":    id,
				"updated_at": time.Now(),
			}, nil
		}
	}, fmt.Sprintf("更新角色 %s 成功", id))
}

// DeleteRole 删除角色
func (h *AuthHandler) DeleteRole(c *gin.Context) {
	info := h.GetHandlerInfo(c, "auth", "delete_role")

	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	userID := c.GetString("user_id")
	h.LogRequest(c, info,
		logger.String("role_id", id),
		logger.String("deleter", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		if id == "" {
			return nil, fmt.Errorf("角色ID不能为空")
		}

		// 检查是否启用模拟模式
		if h.MockManager.IsMockEnabled("auth") {
			h.MockManager.LogMockUsage("auth", "delete_role", 1)
			h.MockManager.AddRandomDelay()

			// 模拟检查角色使用情况
			usersCount := 0
			if id == "1" { // 模拟一个正在使用的角色
				usersCount = 5
			}

			if usersCount > 0 {
				return nil, fmt.Errorf("该角色正在被 %d 个用户使用，无法删除", usersCount)
			}

			return map[string]interface{}{
				"message":    "角色删除成功",
				"deleted_at": time.Now(),
				"mock_mode":  true,
				"role_id":    id,
			}, nil
		} else {
			// 使用真实数据
			ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
			defer cancel()
			// 先检查是否有用户使用该角色
			count, err := h.UserService.GetRoleUsersCount(ctx, id)
			if err != nil {
				return nil, err
			}
			if count > 0 {
				return nil, fmt.Errorf("该角色正在被 %d 个用户使用，无法删除", count)
			}
			if err := h.UserService.DeleteRole(ctx, id); err != nil {
				return nil, err
			}
			return map[string]interface{}{
				"message":    "角色删除成功",
				"mock_mode":  false,
				"role_id":    id,
				"deleted_at": time.Now(),
			}, nil
		}
	}, fmt.Sprintf("删除角色 %s 成功", id))
}

// ListPermissions 获取权限列表
func (h *AuthHandler) ListPermissions(c *gin.Context) {
	info := h.GetHandlerInfo(c, "auth", "list_permissions")

	defer h.RecoverPanic(c, info)

	module := c.Query("module")
	h.LogRequest(c, info, logger.String("module", module))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		// 获取权限列表
		permissions, err := h.UserService.ListPermissions(ctx, module)
		if err != nil {
			return nil, fmt.Errorf("获取权限列表失败: %w", err)
		}

		return map[string]interface{}{
			"permissions": permissions,
			"module":      module,
			"total":       len(permissions),
		}, nil
	}, "获取权限列表成功")
}

// CreatePermission 创建权限
func (h *AuthHandler) CreatePermission(c *gin.Context) {
	info := h.GetHandlerInfo(c, "auth", "create_permission")

	defer h.RecoverPanic(c, info)

	var req struct {
		Name        string `json:"name" binding:"required"`
		Resource    string `json:"resource" binding:"required"`
		Action      string `json:"action" binding:"required"`
		Description string `json:"description"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info,
		logger.String("permission_name", req.Name),
		logger.String("resource", req.Resource),
		logger.String("action", req.Action),
		logger.String("creator", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		// 创建权限（action->操作，resource->资源）
		permission, err := h.UserService.CreatePermission(ctx, req.Name, req.Action, req.Resource, req.Description, userID)
		if err != nil {
			return nil, fmt.Errorf("创建权限失败: %w", err)
		}

		return permission, nil
	}, fmt.Sprintf("创建权限 %s 成功", req.Name))
}

// UpdatePermission 更新权限
func (h *AuthHandler) UpdatePermission(c *gin.Context) {
	info := h.GetHandlerInfo(c, "auth", "update_permission")

	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info,
		logger.String("permission_id", id),
		logger.String("permission_name", req.Name),
		logger.String("updater", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("权限ID不能为空")
		}

		// 更新权限
		if err := h.UserService.UpdatePermission(ctx, id, req.Name, req.Description, userID); err != nil {
			return nil, fmt.Errorf("更新权限失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "权限更新成功",
			"updated_at": time.Now(),
		}, nil
	}, fmt.Sprintf("更新权限 %s 成功", id))
}

// DeletePermission 删除权限
func (h *AuthHandler) DeletePermission(c *gin.Context) {
	info := h.GetHandlerInfo(c, "auth", "delete_permission")

	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	userID := c.GetString("user_id")
	h.LogRequest(c, info,
		logger.String("permission_id", id),
		logger.String("deleter", userID))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("权限ID不能为空")
		}

		// 检查权限是否正在被使用
		rolesCount, err := h.UserService.GetPermissionRolesCount(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("检查权限使用情况失败: %w", err)
		}

		if rolesCount > 0 {
			return nil, fmt.Errorf("该权限正在被 %d 个角色使用，无法删除", rolesCount)
		}

		// 删除权限
		if err := h.UserService.DeletePermission(ctx, id); err != nil {
			return nil, fmt.Errorf("删除权限失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "权限删除成功",
			"deleted_at": time.Now(),
		}, nil
	}, fmt.Sprintf("删除权限 %s 成功", id))
}
