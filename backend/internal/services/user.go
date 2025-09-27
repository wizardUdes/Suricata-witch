package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"netwatch/internal/models"
	"netwatch/internal/rbac"
	"netwatch/pkg/logger"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserService 用户服务
type UserService struct {
	db   *gorm.DB
	rbac *rbac.RBAC
}

// NewUserService 创建用户服务
func NewUserService(db *gorm.DB, rbac *rbac.RBAC) *UserService {
	return &UserService{
		db:   db,
		rbac: rbac,
	}
}

// Create 创建用户
func (s *UserService) Create(ctx context.Context, user *models.User) error {
	// 检查用户名是否已存在
	var count int64
	if err := s.db.WithContext(ctx).Model(&models.User{}).Where("username = ?", user.Username).Count(&count).Error; err != nil {
		return fmt.Errorf("检查用户名失败: %w", err)
	}
	if count > 0 {
		return errors.New("用户名已存在")
	}

	// 检查邮箱是否已存在
	if err := s.db.WithContext(ctx).Model(&models.User{}).Where("email = ?", user.Email).Count(&count).Error; err != nil {
		return fmt.Errorf("检查邮箱失败: %w", err)
	}
	if count > 0 {
		return errors.New("邮箱已存在")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}
	user.Password = string(hashedPassword)

	// 创建用户
	if err := s.db.WithContext(ctx).Create(user).Error; err != nil {
		return fmt.Errorf("创建用户失败: %w", err)
	}

	return nil
}

// GetByID 根据ID获取用户
func (s *UserService) GetByID(ctx context.Context, id string) (*models.User, error) {
	var user models.User
	if err := s.db.WithContext(ctx).Preload("Roles").First(&user, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, fmt.Errorf("获取用户失败: %w", err)
	}
	return &user, nil
}

// GetByUsername 根据用户名获取用户
func (s *UserService) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	if err := s.db.WithContext(ctx).Preload("Roles").First(&user, "username = ?", username).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, fmt.Errorf("获取用户失败: %w", err)
	}
	return &user, nil
}

// List 获取用户列表
func (s *UserService) List(ctx context.Context, page, pageSize int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	// 获取总数
	if err := s.db.WithContext(ctx).Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取用户总数失败: %w", err)
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	if err := s.db.WithContext(ctx).Preload("Roles").Offset(offset).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, fmt.Errorf("获取用户列表失败: %w", err)
	}

	return users, total, nil
}

// Update 更新用户
func (s *UserService) Update(ctx context.Context, id string, user *models.User) error {
	// 检查用户是否存在
	var existingUser models.User
	if err := s.db.WithContext(ctx).First(&existingUser, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("用户不存在")
		}
		return fmt.Errorf("获取用户失败: %w", err)
	}

	// 检查用户名是否被其他用户使用
	if user.Username != existingUser.Username {
		var count int64
		if err := s.db.WithContext(ctx).Model(&models.User{}).Where("username = ? AND id != ?", user.Username, id).Count(&count).Error; err != nil {
			return fmt.Errorf("检查用户名失败: %w", err)
		}
		if count > 0 {
			return errors.New("用户名已存在")
		}
	}

	// 检查邮箱是否被其他用户使用
	if user.Email != existingUser.Email {
		var count int64
		if err := s.db.WithContext(ctx).Model(&models.User{}).Where("email = ? AND id != ?", user.Email, id).Count(&count).Error; err != nil {
			return fmt.Errorf("检查邮箱失败: %w", err)
		}
		if count > 0 {
			return errors.New("邮箱已存在")
		}
	}

	// 更新用户
	if err := s.db.WithContext(ctx).Model(&existingUser).Updates(user).Error; err != nil {
		return fmt.Errorf("更新用户失败: %w", err)
	}

	return nil
}

// Delete 删除用户
func (s *UserService) Delete(ctx context.Context, id string) error {
	// 检查用户是否存在
	var user models.User
	if err := s.db.WithContext(ctx).First(&user, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("用户不存在")
		}
		return fmt.Errorf("获取用户失败: %w", err)
	}

	// 删除用户
	if err := s.db.WithContext(ctx).Delete(&user).Error; err != nil {
		return fmt.Errorf("删除用户失败: %w", err)
	}

	return nil
}

// ChangePassword 修改密码
func (s *UserService) ChangePassword(ctx context.Context, id string, oldPassword, newPassword string) error {
	// 获取用户
	var user models.User
	if err := s.db.WithContext(ctx).First(&user, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("用户不存在")
		}
		return fmt.Errorf("获取用户失败: %w", err)
	}

	// 验证原密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword)); err != nil {
		return errors.New("原密码错误")
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	// 更新密码
	if err := s.db.WithContext(ctx).Model(&user).Update("password", string(hashedPassword)).Error; err != nil {
		return fmt.Errorf("更新密码失败: %w", err)
	}

	return nil
}

// Login 用户登录
func (s *UserService) Login(ctx context.Context, username, password string) (*models.User, error) {
	// 获取用户
	user, err := s.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("密码错误")
	}

	// 检查用户状态
	if user.Status != models.UserStatusActive {
		return nil, errors.New("用户已被禁用")
	}

	// 更新最后登录时间和IP
	now := time.Now()
	user.LastLoginAt = &now
	// 注意：这里需要从上下文或其他地方获取IP
	// user.LastLoginIP = getClientIP(ctx)

	if err := s.db.WithContext(ctx).Model(user).Updates(map[string]interface{}{
		"last_login_at": now,
		"last_login_ip": user.LastLoginIP,
	}).Error; err != nil {
		logger.Error("更新用户登录信息失败", logger.Err(err))
	}

	return user, nil
}

// AssignRoles 分配角色
func (s *UserService) AssignRoles(ctx context.Context, userID string, roleIDs []string) error {
	// 检查用户是否存在
	var user models.User
	if err := s.db.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("用户不存在")
		}
		return fmt.Errorf("获取用户失败: %w", err)
	}

	// 获取角色
	var roles []models.Role
	if err := s.db.WithContext(ctx).Where("id IN ?", roleIDs).Find(&roles).Error; err != nil {
		return fmt.Errorf("获取角色失败: %w", err)
	}

	// 分配角色
	if err := s.db.WithContext(ctx).Model(&user).Association("Roles").Replace(roles); err != nil {
		return fmt.Errorf("分配角色失败: %w", err)
	}

	return nil
}

// GetUserRoles 获取用户角色
func (s *UserService) GetUserRoles(ctx context.Context, userID string) ([]models.Role, error) {
	var user models.User
	if err := s.db.WithContext(ctx).Preload("Roles").First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, fmt.Errorf("获取用户失败: %w", err)
	}

	return user.Roles, nil
}

// ValidatePassword 验证密码强度
func (s *UserService) ValidatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("密码长度至少8位")
	}

	// 可以添加更多密码强度检查
	// 如：包含大小写字母、数字、特殊字符等

	return nil
}

// ListRoles 获取角色列表
func (s *UserService) ListRoles(ctx context.Context, page, pageSize int, status string) ([]models.Role, int64, error) {
	var roles []models.Role
	var total int64

	query := s.db.WithContext(ctx).Model(&models.Role{})

	// 应用状态过滤
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取角色总数失败: %w", err)
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	if err := query.Preload("Permissions").Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&roles).Error; err != nil {
		return nil, 0, fmt.Errorf("获取角色列表失败: %w", err)
	}

	return roles, total, nil
}

// CreateRole 创建角色
func (s *UserService) CreateRole(ctx context.Context, name, description string, permissions []string, creatorID string) (*models.Role, error) {
	// 检查角色名是否已存在
	var count int64
	if err := s.db.WithContext(ctx).Model(&models.Role{}).Where("name = ?", name).Count(&count).Error; err != nil {
		return nil, fmt.Errorf("检查角色名失败: %w", err)
	}
	if count > 0 {
		return nil, errors.New("角色名已存在")
	}

	// 创建角色
	role := &models.Role{
		Name:        name,
		DisplayName: name, // 设置显示名称为角色名
		Description: description,
		Status:      models.RoleStatusActive,
	}

	if err := s.db.WithContext(ctx).Create(role).Error; err != nil {
		return nil, fmt.Errorf("创建角色失败: %w", err)
	}

	// 如果有权限，分配权限
	if len(permissions) > 0 {
		var perms []models.Permission
		if err := s.db.WithContext(ctx).Where("name IN ?", permissions).Find(&perms).Error; err != nil {
			return nil, fmt.Errorf("获取权限失败: %w", err)
		}

		if err := s.db.WithContext(ctx).Model(role).Association("Permissions").Replace(perms); err != nil {
			return nil, fmt.Errorf("分配权限失败: %w", err)
		}
	}

	return role, nil
}

// GetRoleByID 根据ID获取角色
func (s *UserService) GetRoleByID(ctx context.Context, id string) (*models.Role, error) {
	var role models.Role
	if err := s.db.WithContext(ctx).Preload("Permissions").First(&role, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("角色不存在")
		}
		return nil, fmt.Errorf("获取角色失败: %w", err)
	}
	return &role, nil
}

// UpdateRole 更新角色
func (s *UserService) UpdateRole(ctx context.Context, id, name, description string, permissions []string, updaterID string) error {
	// 检查角色是否存在
	var role models.Role
	if err := s.db.WithContext(ctx).First(&role, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("角色不存在")
		}
		return fmt.Errorf("获取角色失败: %w", err)
	}

	// 检查角色名是否被其他角色使用
	if name != "" && name != role.Name {
		var count int64
		if err := s.db.WithContext(ctx).Model(&models.Role{}).Where("name = ? AND id != ?", name, id).Count(&count).Error; err != nil {
			return fmt.Errorf("检查角色名失败: %w", err)
		}
		if count > 0 {
			return errors.New("角色名已存在")
		}
	}

	// 更新角色基本信息
	updateData := map[string]interface{}{
		"updated_at": time.Now(),
	}
	if name != "" {
		updateData["name"] = name
		updateData["display_name"] = name
	}
	if description != "" {
		updateData["description"] = description
	}

	if err := s.db.WithContext(ctx).Model(&role).Updates(updateData).Error; err != nil {
		return fmt.Errorf("更新角色失败: %w", err)
	}

	// 更新权限关联
	if len(permissions) > 0 {
		var perms []models.Permission
		if err := s.db.WithContext(ctx).Where("name IN ?", permissions).Find(&perms).Error; err != nil {
			return fmt.Errorf("获取权限失败: %w", err)
		}

		if err := s.db.WithContext(ctx).Model(&role).Association("Permissions").Replace(perms); err != nil {
			return fmt.Errorf("更新权限关联失败: %w", err)
		}
	}

	return nil
}

// DeleteRole 删除角色
func (s *UserService) DeleteRole(ctx context.Context, id string) error {
	// 检查角色是否存在
	var role models.Role
	if err := s.db.WithContext(ctx).First(&role, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("角色不存在")
		}
		return fmt.Errorf("获取角色失败: %w", err)
	}

	// 检查是否有用户正在使用这个角色
	usersCount, err := s.GetRoleUsersCount(ctx, id)
	if err != nil {
		return fmt.Errorf("检查角色使用情况失败: %w", err)
	}
	if usersCount > 0 {
		return fmt.Errorf("该角色正在被 %d 个用户使用，无法删除", usersCount)
	}

	// 删除角色
	if err := s.db.WithContext(ctx).Delete(&role).Error; err != nil {
		return fmt.Errorf("删除角色失败: %w", err)
	}

	return nil
}

// GetRoleUsersCount 获取使用指定角色的用户数量
func (s *UserService) GetRoleUsersCount(ctx context.Context, roleID string) (int64, error) {
	var count int64
	if err := s.db.WithContext(ctx).Table("user_roles").Where("role_id = ?", roleID).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("统计角色用户数量失败: %w", err)
	}
	return count, nil
}

// ListPermissions 获取权限列表
func (s *UserService) ListPermissions(ctx context.Context, module string) ([]models.Permission, error) {
	var permissions []models.Permission
	query := s.db.WithContext(ctx).Model(&models.Permission{})

	// 应用模块过滤（Permission 没有 module 字段，使用 resource 代表模块）
	if module != "" {
		query = query.Where("resource = ?", module)
	}

	// 使用存在的列排序
	if err := query.Order("resource, action").Find(&permissions).Error; err != nil {
		return nil, fmt.Errorf("获取权限列表失败: %w", err)
	}

	return permissions, nil
}

// CreatePermission 创建权限（action=操作, resource=资源）
func (s *UserService) CreatePermission(ctx context.Context, name, action, resource, description, creatorID string) (*models.Permission, error) {
	// 检查权限名是否已存在
	var count int64
	if err := s.db.WithContext(ctx).Model(&models.Permission{}).Where("name = ?", name).Count(&count).Error; err != nil {
		return nil, fmt.Errorf("检查权限名失败: %w", err)
	}
	if count > 0 {
		return nil, errors.New("权限名已存在")
	}

	// 创建权限
	permission := &models.Permission{
		Name:        name,
		DisplayName: name,
		Description: description,
		Resource:    resource,
		Action:      action,
		Type:        models.PermissionTypeAPI,
		Status:      models.PermissionStatusActive,
	}

	if err := s.db.WithContext(ctx).Create(permission).Error; err != nil {
		return nil, fmt.Errorf("创建权限失败: %w", err)
	}

	return permission, nil
}

// UpdatePermission 更新权限
func (s *UserService) UpdatePermission(ctx context.Context, id, name, description, updaterID string) error {
	// 检查权限是否存在
	var permission models.Permission
	if err := s.db.WithContext(ctx).First(&permission, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("权限不存在")
		}
		return fmt.Errorf("获取权限失败: %w", err)
	}

	// 更新权限
	updateData := map[string]interface{}{
		"updated_at": time.Now(),
	}
	if name != "" {
		updateData["name"] = name
		updateData["display_name"] = name
	}
	if description != "" {
		updateData["description"] = description
	}

	if err := s.db.WithContext(ctx).Model(&permission).Updates(updateData).Error; err != nil {
		return fmt.Errorf("更新权限失败: %w", err)
	}

	return nil
}

// DeletePermission 删除权限
func (s *UserService) DeletePermission(ctx context.Context, id string) error {
	// 检查权限是否存在
	var permission models.Permission
	if err := s.db.WithContext(ctx).First(&permission, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("权限不存在")
		}
		return fmt.Errorf("获取权限失败: %w", err)
	}

	// 删除权限
	if err := s.db.WithContext(ctx).Delete(&permission).Error; err != nil {
		return fmt.Errorf("删除权限失败: %w", err)
	}

	return nil
}

// GetPermissionRolesCount 获取使用指定权限的角色数量
func (s *UserService) GetPermissionRolesCount(ctx context.Context, permissionID string) (int64, error) {
	var count int64
	if err := s.db.WithContext(ctx).Table("role_permissions").Where("permission_id = ?", permissionID).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("统计权限角色数量失败: %w", err)
	}
	return count, nil
}

// GetUserStatistics 获取用户统计信息
func (s *UserService) GetUserStatistics(ctx context.Context) (map[string]interface{}, error) {
	var totalUsers int64
	var activeUsers int64

	// 获取总用户数
	if err := s.db.WithContext(ctx).Model(&models.User{}).Count(&totalUsers).Error; err != nil {
		return nil, fmt.Errorf("获取用户总数失败: %w", err)
	}

	// 获取活跃用户数（最近30天登录过的用户）
	thirtyDaysAgo := time.Now().Add(-30 * 24 * time.Hour)
	if err := s.db.WithContext(ctx).Model(&models.User{}).
		Where("last_login_at > ?", thirtyDaysAgo).
		Count(&activeUsers).Error; err != nil {
		return nil, fmt.Errorf("获取活跃用户数失败: %w", err)
	}

	return map[string]interface{}{
		"total":  totalUsers,
		"active": activeUsers,
	}, nil
}
