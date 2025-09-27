package rbac

import (
	"fmt"
	"sync"

	"netwatch/internal/config"
	"netwatch/internal/models"

	"github.com/casbin/casbin/v2"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"
)

// RBAC 权限控制服务
type RBAC struct {
	enforcer *casbin.Enforcer
	db       *gorm.DB
	mutex    sync.RWMutex
}

// NewRBAC 创建RBAC实例
func NewRBAC(cfg *config.Config, db *gorm.DB) (*RBAC, error) {
	// 初始化Casbin适配器
	adapter, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		return nil, fmt.Errorf("创建Casbin适配器失败: %w", err)
	}

	// 创建Casbin执行器
	enforcer, err := casbin.NewEnforcer(cfg.RBAC.ModelPath, adapter)
	if err != nil {
		return nil, fmt.Errorf("创建Casbin执行器失败: %w", err)
	}

	// 启用日志
	enforcer.EnableLog(true)

	// 加载策略
	err = enforcer.LoadPolicy()
	if err != nil {
		return nil, fmt.Errorf("加载策略失败: %w", err)
	}

	return &RBAC{
		enforcer: enforcer,
		db:       db,
	}, nil
}

// Enforce 权限检查
func (r *RBAC) Enforce(subject, object, action string) (bool, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	return r.enforcer.Enforce(subject, object, action)
}

// AddPolicy 添加策略
func (r *RBAC) AddPolicy(subject, object, action string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	_, err := r.enforcer.AddPolicy(subject, object, action)
	if err != nil {
		return fmt.Errorf("添加策略失败: %w", err)
	}

	return r.enforcer.SavePolicy()
}

// RemovePolicy 删除策略
func (r *RBAC) RemovePolicy(subject, object, action string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	_, err := r.enforcer.RemovePolicy(subject, object, action)
	if err != nil {
		return fmt.Errorf("删除策略失败: %w", err)
	}

	return r.enforcer.SavePolicy()
}

// AddRoleForUser 为用户添加角色
func (r *RBAC) AddRoleForUser(user, role string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	_, err := r.enforcer.AddRoleForUser(user, role)
	if err != nil {
		return fmt.Errorf("添加用户角色失败: %w", err)
	}

	return r.enforcer.SavePolicy()
}

// DeleteRoleForUser 删除用户角色
func (r *RBAC) DeleteRoleForUser(user, role string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	_, err := r.enforcer.DeleteRoleForUser(user, role)
	if err != nil {
		return fmt.Errorf("删除用户角色失败: %w", err)
	}

	return r.enforcer.SavePolicy()
}

// GetRolesForUser 获取用户角色
func (r *RBAC) GetRolesForUser(user string) ([]string, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	roles, err := r.enforcer.GetRolesForUser(user)
	return roles, err
}

// GetUsersForRole 获取角色用户
func (r *RBAC) GetUsersForRole(role string) ([]string, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	users, err := r.enforcer.GetUsersForRole(role)
	return users, err
}

// GetPermissionsForUser 获取用户权限
func (r *RBAC) GetPermissionsForUser(user string) ([][]string, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	permissions, err := r.enforcer.GetPermissionsForUser(user)
	return permissions, err
}

// HasRoleForUser 检查用户是否有角色
func (r *RBAC) HasRoleForUser(user, role string) (bool, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	hasRole, err := r.enforcer.HasRoleForUser(user, role)
	return hasRole, err
}

// LoadPolicy 重新加载策略
func (r *RBAC) LoadPolicy() error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	return r.enforcer.LoadPolicy()
}

// SavePolicy 保存策略
func (r *RBAC) SavePolicy() error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	return r.enforcer.SavePolicy()
}

// GetAllRoles 获取所有角色
func (r *RBAC) GetAllRoles() []string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	return r.enforcer.GetAllRoles()
}

// GetAllSubjects 获取所有主体
func (r *RBAC) GetAllSubjects() []string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	return r.enforcer.GetAllSubjects()
}

// GetAllObjects 获取所有对象
func (r *RBAC) GetAllObjects() []string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	return r.enforcer.GetAllObjects()
}

// GetAllActions 获取所有动作
func (r *RBAC) GetAllActions() []string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	return r.enforcer.GetAllActions()
}

// GetPolicy 获取策略
func (r *RBAC) GetPolicy() [][]string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	return r.enforcer.GetPolicy()
}

// GetGroupingPolicy 获取分组策略
func (r *RBAC) GetGroupingPolicy() [][]string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	return r.enforcer.GetGroupingPolicy()
}

// InitDefaultData 初始化默认数据
func (r *RBAC) InitDefaultData() error {
	// 创建默认角色
	defaultRoles := []models.Role{
		{
			Name:        "admin",
			DisplayName: "管理员",
			Description: "系统管理员，拥有所有权限",
			Status:      models.RoleStatusActive,
		},
		{
			Name:        "operator",
			DisplayName: "操作员",
			Description: "系统操作员，可以处理告警和管理规则",
			Status:      models.RoleStatusActive,
		},
		{
			Name:        "viewer",
			DisplayName: "查看者",
			Description: "只读用户，只能查看数据",
			Status:      models.RoleStatusActive,
		},
	}

	for _, role := range defaultRoles {
		var existingRole models.Role
		err := r.db.Where("name = ?", role.Name).First(&existingRole).Error
		if err == gorm.ErrRecordNotFound {
			if err := r.db.Create(&role).Error; err != nil {
				return fmt.Errorf("创建默认角色失败: %w", err)
			}
		}
	}

	// 创建默认权限
	defaultPermissions := []models.Permission{
		// 管理员权限
		{Name: "admin.all", DisplayName: "管理员所有权限", Resource: "/api/v1/*", Action: "GET|POST|PUT|DELETE", Type: models.PermissionTypeAPI},
		
		// 用户管理权限
		{Name: "user.list", DisplayName: "用户列表", Resource: "/api/v1/users", Action: "GET", Type: models.PermissionTypeAPI},
		{Name: "user.create", DisplayName: "创建用户", Resource: "/api/v1/users", Action: "POST", Type: models.PermissionTypeAPI},
		{Name: "user.update", DisplayName: "更新用户", Resource: "/api/v1/users/*", Action: "PUT", Type: models.PermissionTypeAPI},
		{Name: "user.delete", DisplayName: "删除用户", Resource: "/api/v1/users/*", Action: "DELETE", Type: models.PermissionTypeAPI},
		
		// 告警管理权限
		{Name: "alert.list", DisplayName: "告警列表", Resource: "/api/v1/alerts", Action: "GET", Type: models.PermissionTypeAPI},
		{Name: "alert.view", DisplayName: "查看告警", Resource: "/api/v1/alerts/*", Action: "GET", Type: models.PermissionTypeAPI},
		{Name: "alert.process", DisplayName: "处理告警", Resource: "/api/v1/alerts/*/process", Action: "POST", Type: models.PermissionTypeAPI},
		
		// 规则管理权限
		{Name: "rule.list", DisplayName: "规则列表", Resource: "/api/v1/rules", Action: "GET", Type: models.PermissionTypeAPI},
		{Name: "rule.update", DisplayName: "更新规则", Resource: "/api/v1/rules/*", Action: "PUT", Type: models.PermissionTypeAPI},
		{Name: "rule.reload", DisplayName: "重载规则", Resource: "/api/v1/rules/reload", Action: "POST", Type: models.PermissionTypeAPI},
		
		// 节点管理权限
		{Name: "node.list", DisplayName: "节点列表", Resource: "/api/v1/nodes", Action: "GET", Type: models.PermissionTypeAPI},
		{Name: "node.view", DisplayName: "查看节点", Resource: "/api/v1/nodes/*", Action: "GET", Type: models.PermissionTypeAPI},
		{Name: "node.manage", DisplayName: "管理节点", Resource: "/api/v1/nodes/*", Action: "PUT|DELETE", Type: models.PermissionTypeAPI},
		
		// 分析功能权限
		{Name: "analysis.view", DisplayName: "查看分析", Resource: "/api/v1/analysis/*", Action: "GET", Type: models.PermissionTypeAPI},
		{Name: "analysis.run", DisplayName: "运行分析", Resource: "/api/v1/analysis/*", Action: "POST", Type: models.PermissionTypeAPI},
	}

	for _, permission := range defaultPermissions {
		var existingPermission models.Permission
		err := r.db.Where("name = ?", permission.Name).First(&existingPermission).Error
		if err == gorm.ErrRecordNotFound {
			if err := r.db.Create(&permission).Error; err != nil {
				return fmt.Errorf("创建默认权限失败: %w", err)
			}
		}
	}

	// 创建默认管理员用户
	var adminUser models.User
	err := r.db.Where("username = ?", "admin").First(&adminUser).Error
	if err == gorm.ErrRecordNotFound {
		adminUser = models.User{
			Username: "admin",
			Email:    "admin@netwatch.com",
			Password: "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi", // password
			RealName: "系统管理员",
			Status:   models.UserStatusActive,
		}
		if err := r.db.Create(&adminUser).Error; err != nil {
			return fmt.Errorf("创建默认管理员失败: %w", err)
		}

		// 为管理员分配角色
		var adminRole models.Role
		if err := r.db.Where("name = ?", "admin").First(&adminRole).Error; err == nil {
			if err := r.db.Model(&adminUser).Association("Roles").Append(&adminRole); err != nil {
				return fmt.Errorf("分配管理员角色失败: %w", err)
			}
		}
	}

	// 初始化RBAC策略规则
	if err := r.initRBACPolicies(); err != nil {
		return fmt.Errorf("初始化RBAC策略失败: %w", err)
	}

	return nil
}

// initRBACPolicies 初始化RBAC策略规则
func (r *RBAC) initRBACPolicies() error {
	// 检查是否已经有策略规则
	policies := r.enforcer.GetPolicy()
	if len(policies) > 0 {
		// 已经有策略规则，不需要重复初始化
		return nil
	}

	// 添加用户角色映射（g策略）
	roleMapping := [][]string{
		{"admin", "admin"},
		{"operator", "operator"},
		{"viewer", "viewer"},
	}

	for _, mapping := range roleMapping {
		_, err := r.enforcer.AddRoleForUser(mapping[0], mapping[1])
		if err != nil {
			return fmt.Errorf("添加角色映射失败 %s->%s: %w", mapping[0], mapping[1], err)
		}
	}

	// 添加权限策略（p策略）
	permissions := [][]string{
		// admin用户直接权限
		{"admin", "/api/v1/*", "*"},
		{"admin", "/api/v1/alerts", "*"},
		{"admin", "/api/v1/alerts/*", "*"},
		{"admin", "/api/v1/dashboard/*", "*"},
		{"admin", "/api/v1/nodes/*", "*"},
		{"admin", "/api/v1/rules/*", "*"},
		{"admin", "/api/v1/users/*", "*"},
		{"admin", "/api/v1/whitelist/*", "*"},
		{"admin", "/api/v1/analysis/*", "*"},
		{"admin", "/api/v1/threat-intel/*", "*"},

		// admin角色权限
		{"admin", "/api/v1/*", "*"},

		// operator角色权限
		{"operator", "/api/v1/alerts/*", "GET"},
		{"operator", "/api/v1/alerts/*", "POST"},
		{"operator", "/api/v1/alerts/*", "PUT"},
		{"operator", "/api/v1/rules/*", "GET"},
		{"operator", "/api/v1/rules/*", "POST"},
		{"operator", "/api/v1/rules/*", "PUT"},
		{"operator", "/api/v1/nodes/*", "GET"},
		{"operator", "/api/v1/nodes/*", "POST"},
		{"operator", "/api/v1/nodes/*", "PUT"},
		{"operator", "/api/v1/whitelist/*", "GET"},
		{"operator", "/api/v1/whitelist/*", "POST"},
		{"operator", "/api/v1/whitelist/*", "PUT"},
		{"operator", "/api/v1/dashboard/*", "GET"},
		{"operator", "/api/v1/analysis/*", "GET"},
		{"operator", "/api/v1/analysis/*", "POST"},
		{"operator", "/api/v1/threat-intel/*", "GET"},

		// viewer角色权限
		{"viewer", "/api/v1/alerts/*", "GET"},
		{"viewer", "/api/v1/rules/*", "GET"},
		{"viewer", "/api/v1/nodes/*", "GET"},
		{"viewer", "/api/v1/dashboard/*", "GET"},
		{"viewer", "/api/v1/analysis/*", "GET"},
		{"viewer", "/api/v1/threat-intel/*", "GET"},
	}

	for _, policy := range permissions {
		_, err := r.enforcer.AddPolicy(policy[0], policy[1], policy[2])
		if err != nil {
			return fmt.Errorf("添加权限策略失败 %v: %w", policy, err)
		}
	}

	// 保存策略到数据库
	if err := r.enforcer.SavePolicy(); err != nil {
		return fmt.Errorf("保存策略到数据库失败: %w", err)
	}

	return nil
}