# Admin用户初始化指南

## 方法一：使用初始化脚本（推荐）

### 1. 运行初始化脚本
```bash
cd /root/netwatch/backend
./scripts/init-admin.sh
```

### 2. 默认admin用户信息
- **用户名**: `admin`
- **密码**: `admin123`
- **邮箱**: `admin@netwatch.com`
- **角色**: 管理员
- **状态**: 激活

## 方法二：通过应用启动自动创建

你的应用在启动时会自动创建默认admin用户：
- **用户名**: `admin`
- **密码**: `password`
- **邮箱**: `admin@netwatch.com`

### 启动应用
```bash
cd /root/netwatch/backend
go run cmd/server/main.go
```

## 方法三：手动运行初始化程序

```bash
cd /root/netwatch/backend
go run cmd/init-admin/main.go
```

## 登录系统

1. 启动后端服务：
```bash
cd /root/netwatch/backend
go run cmd/server/main.go
```

2. 使用以下凭据登录：
   - API端点: `POST /api/v1/auth/login`
   - 用户名: `admin`
   - 密码: `admin123` 或 `password`

## 安全建议

⚠️ **重要**: 首次登录后请立即修改默认密码！

1. 登录后通过API修改密码：
```bash
curl -X PUT http://localhost:8080/api/v1/users/{user_id}/password \
  -H "Authorization: Bearer {your_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "old_password": "admin123",
    "new_password": "your_secure_password"
  }'
```

2. 或通过前端界面修改密码

## 权限说明

默认admin用户拥有以下权限：
- 用户管理（增删改查）
- 角色和权限管理
- 告警管理
- 规则管理
- 节点管理
- 系统配置
- 所有API访问权限

## 故障排除

### 1. 数据库连接失败
- 检查 `configs/config.yaml` 中的数据库配置
- 确保数据库服务正在运行
- 验证数据库用户名和密码

### 2. admin用户已存在
脚本会自动检测现有用户，如果admin用户已存在则跳过创建。

### 3. 权限问题
确保数据库用户有创建表和插入数据的权限。

## 配置文件

admin用户的配置在以下文件中：
- `internal/rbac/rbac.go` - RBAC默认数据初始化
- `configs/rbac_policy.csv` - 角色权限策略
- `configs/config.yaml` - 系统配置