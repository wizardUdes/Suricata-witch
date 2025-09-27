# NetWatch 系统管理用户管理系统

## 概述

NetWatch 系统管理用户管理系统是一个完整的 RBAC（基于角色的访问控制）权限管理系统，提供用户管理、角色管理和权限管理功能。

## 功能特性

### 用户管理
- ✅ 用户创建、查询、更新、删除
- ✅ 用户状态管理（激活、锁定、停用）
- ✅ 密码管理（修改密码、重置密码）
- ✅ 角色分配和管理
- ✅ 批量操作支持
- ✅ 用户信息过滤和搜索

### 角色管理
- ✅ 角色创建、查询、更新、删除
- ✅ 角色状态管理
- ✅ 权限分配和管理
- ✅ 角色用户查看
- ✅ 系统角色保护
- ✅ 批量操作支持

### 权限管理
- ✅ 权限创建、查询、更新、删除
- ✅ 权限类型支持（菜单、API、按钮）
- ✅ 权限状态管理
- ✅ 权限角色关联
- ✅ 系统权限保护
- ✅ 批量操作支持

## 系统架构

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端界面      │    │   API 网关      │    │   业务逻辑层     │
│                 │◄───┤                 │◄───┤                 │
│ - 用户管理      │    │ - 路由管理      │    │ - 用户服务      │
│ - 角色管理      │    │ - 中间件        │    │ - 角色服务      │
│ - 权限管理      │    │ - 认证授权      │    │ - 权限服务      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                        数据访问层                                │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐ │
│  │   用户模型   │  │   角色模型   │  │   权限模型   │  │   RBAC模型   │ │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                        数据存储层                                │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐ │
│  │   MySQL     │  │   Redis     │  │ Elasticsearch│  │   Casbin    │ │
│  │  (主数据)    │  │   (缓存)    │  │   (日志)     │  │  (权限策略)  │ │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

## API 接口

### 用户管理接口

#### 创建用户
```http
POST /api/v1/admin/users
Content-Type: application/json

{
  "username": "newuser",
  "email": "newuser@example.com",
  "password": "password123",
  "real_name": "新用户",
  "phone": "13800138000",
  "status": 1,
  "role_ids": ["role1", "role2"]
}
```

#### 获取用户列表
```http
GET /api/v1/admin/users?page=1&page_size=20&username=user&status=1
```

#### 更新用户
```http
PUT /api/v1/admin/users/{user_id}
Content-Type: application/json

{
  "real_name": "更新后的姓名",
  "phone": "13900139000",
  "status": 1,
  "role_ids": ["role1", "role3"]
}
```

#### 删除用户
```http
DELETE /api/v1/admin/users/{user_id}
```

#### 修改密码
```http
PUT /api/v1/admin/users/{user_id}/password
Content-Type: application/json

{
  "old_password": "oldpass",
  "new_password": "newpass"
}
```

#### 重置密码
```http
PUT /api/v1/admin/users/{user_id}/reset-password
Content-Type: application/json

{
  "new_password": "newpass"
}
```

### 角色管理接口

#### 创建角色
```http
POST /api/v1/admin/roles
Content-Type: application/json

{
  "name": "editor",
  "display_name": "编辑者",
  "description": "内容编辑角色",
  "status": 1,
  "permission_ids": ["perm1", "perm2"]
}
```

#### 获取角色列表
```http
GET /api/v1/admin/roles?page=1&page_size=20&name=edit&status=1
```

#### 更新角色
```http
PUT /api/v1/admin/roles/{role_id}
Content-Type: application/json

{
  "display_name": "高级编辑者",
  "description": "高级内容编辑角色",
  "permission_ids": ["perm1", "perm2", "perm3"]
}
```

#### 分配权限
```http
PUT /api/v1/admin/roles/{role_id}/permissions
Content-Type: application/json

["perm1", "perm2", "perm3"]
```

### 权限管理接口

#### 创建权限
```http
POST /api/v1/admin/permissions
Content-Type: application/json

{
  "name": "user_create",
  "display_name": "创建用户",
  "description": "允许创建新用户",
  "resource": "user",
  "action": "create",
  "type": 2,
  "status": 1
}
```

#### 获取权限列表
```http
GET /api/v1/admin/permissions?page=1&page_size=20&resource=user&type=2
```

#### 更新权限
```http
PUT /api/v1/admin/permissions/{permission_id}
Content-Type: application/json

{
  "display_name": "创建用户权限",
  "description": "允许创建新用户的权限",
  "status": 1
}
```

## 权限模型

### 权限类型
- `1` - 菜单权限：控制菜单项的显示
- `2` - API权限：控制API接口的访问
- `3` - 按钮权限：控制按钮的显示和操作

### 权限状态
- `0` - 未激活：权限不可用
- `1` - 激活：权限可用

### 用户状态
- `0` - 未激活：用户账号未激活
- `1` - 激活：用户账号正常
- `2` - 锁定：用户账号被锁定

### 角色状态
- `0` - 未激活：角色不可用
- `1` - 激活：角色可用

## 安全特性

### 认证机制
- JWT Token 认证
- Token 过期时间控制
- 安全的密码存储（bcrypt 加密）

### 授权控制
- RBAC 权限模型
- 细粒度权限控制
- 权限继承和组合

### 数据保护
- 敏感信息脱敏
- 操作日志记录
- 权限变更审计

## 使用示例

### 1. 创建管理员用户

```bash
# 1. 创建超级管理员角色
curl -X POST "http://localhost:8080/api/v1/admin/roles" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "super_admin",
    "display_name": "超级管理员",
    "description": "系统超级管理员角色",
    "status": 1
  }'

# 2. 创建管理员用户
curl -X POST "http://localhost:8080/api/v1/admin/users" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "email": "admin@example.com",
    "password": "admin123",
    "real_name": "系统管理员",
    "status": 1,
    "role_ids": ["super_admin_role_id"]
  }'
```

### 2. 分配用户权限

```bash
# 为用户分配角色
curl -X PUT "http://localhost:8080/api/v1/admin/users/{user_id}/roles" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '["role1", "role2", "role3"]'

# 为角色分配权限
curl -X PUT "http://localhost:8080/api/v1/admin/roles/{role_id}/permissions" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '["perm1", "perm2", "perm3"]'
```

### 3. 批量操作

```bash
# 批量更新用户状态
curl -X POST "http://localhost:8080/api/v1/admin/users/batch-update" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "user_ids": ["user1", "user2", "user3"],
    "updates": {
      "status": 1
    }
  }'

# 批量删除角色
curl -X POST "http://localhost:8080/api/v1/admin/roles/batch-delete" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "role_ids": ["role1", "role2"]
  }'
```

## 配置说明

### 环境变量

```bash
# JWT 配置
export NETWATCH_JWT_SECRET=your_jwt_secret_key
export NETWATCH_JWT_EXPIRE_HOURS=24

# 数据库配置
export NETWATCH_DB_HOST=localhost
export NETWATCH_DB_PORT=3306
export NETWATCH_DB_NAME=netwatch
export NETWATCH_DB_USER=netwatch
export NETWATCH_DB_PASSWORD=your_password

# Redis 配置
export NETWATCH_REDIS_HOST=localhost
export NETWATCH_REDIS_PORT=6379
export NETWATCH_REDIS_PASSWORD=your_redis_password
```

### 配置文件

```yaml
# configs/config.yaml
server:
  port: 8080
  mode: release

jwt:
  secret: your_jwt_secret_key
  expire_hours: 24

database:
  host: localhost
  port: 3306
  database: netwatch
  username: netwatch
  password: your_password

redis:
  host: localhost
  port: 6379
  password: your_redis_password

rbac:
  model_path: configs/rbac_model.conf
  policy_path: configs/rbac_policy.csv
```

## 部署说明

### 1. 数据库初始化

```sql
-- 创建数据库
CREATE DATABASE netwatch CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 创建用户
CREATE USER 'netwatch'@'localhost' IDENTIFIED BY 'your_password';
GRANT ALL PRIVILEGES ON netwatch.* TO 'netwatch'@'localhost';
FLUSH PRIVILEGES;
```

### 2. 启动服务

```bash
# 编译项目
go build -o bin/netwatch cmd/server/main.go

# 启动服务
./bin/netwatch

# 或者使用 Docker
docker-compose up -d
```

### 3. 初始化管理员

```bash
# 运行初始化脚本
go run cmd/init-admin/main.go
```

## 监控和日志

### 操作日志

系统会记录所有用户管理操作：

```json
{
  "timestamp": "2024-01-01T10:00:00Z",
  "user_id": "user123",
  "username": "admin",
  "action": "create_user",
  "resource": "user",
  "details": {
    "target_user": "newuser",
    "roles_assigned": ["role1", "role2"]
  },
  "ip": "192.168.1.100",
  "user_agent": "Mozilla/5.0..."
}
```

### 性能监控

- API 响应时间
- 数据库查询性能
- 缓存命中率
- 并发用户数

## 故障排除

### 常见问题

1. **权限验证失败**
   - 检查 JWT Token 是否有效
   - 确认用户角色和权限配置
   - 查看 RBAC 策略文件

2. **数据库连接失败**
   - 检查数据库服务状态
   - 验证连接参数
   - 确认网络连通性

3. **缓存异常**
   - 检查 Redis 服务状态
   - 验证缓存配置
   - 清理过期缓存

### 日志分析

```bash
# 查看应用日志
tail -f logs/netwatch.log

# 查看错误日志
grep "ERROR" logs/netwatch.log

# 查看权限相关日志
grep "permission" logs/netwatch.log
```

## 扩展开发

### 添加新的权限类型

1. 在 `models.go` 中定义新的权限类型
2. 更新权限验证逻辑
3. 添加相应的 API 接口
4. 更新前端界面

### 自定义权限策略

1. 修改 `configs/rbac_model.conf`
2. 实现自定义权限检查逻辑
3. 添加策略管理接口

## 联系支持

如果您在使用过程中遇到问题，请联系：

- 📧 邮箱: support@netwatch.com
- 💬 QQ群: 123456789
- 🐛 Bug报告: [GitHub Issues](https://github.com/your-org/netwatch/issues)

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](../LICENSE) 文件了解详情。 