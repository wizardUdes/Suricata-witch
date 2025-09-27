# NetWatch 前端用户管理系统

## 概述

NetWatch 前端用户管理系统是一个基于 Vue 3 + Element Plus 的现代化 Web 界面，提供完整的用户管理、角色管理和权限管理功能。系统采用响应式设计，支持多种设备和浏览器。

## 技术栈

- **前端框架**: Vue 3 (Composition API)
- **UI 组件库**: Element Plus 2.3.8
- **路由管理**: Vue Router 4
- **状态管理**: Pinia 2
- **HTTP 客户端**: Axios
- **构建工具**: Vite 4
- **样式预处理**: SCSS
- **图标库**: @element-plus/icons-vue

## 功能特性

### 🎯 用户管理
- **用户列表**: 支持分页、搜索、筛选
- **用户创建**: 完整的用户信息录入表单
- **用户编辑**: 修改用户基本信息和状态
- **用户删除**: 单个删除和批量删除
- **状态管理**: 激活、锁定、停用等状态切换
- **密码管理**: 修改密码、重置密码
- **角色分配**: 为用户分配和移除角色
- **批量操作**: 批量更新用户状态和角色

### 🔐 角色管理
- **角色列表**: 支持分页、搜索、筛选
- **角色创建**: 角色名称、显示名称、描述
- **角色编辑**: 修改角色信息和状态
- **角色删除**: 单个删除和批量删除
- **权限分配**: 为角色分配和移除权限
- **状态管理**: 启用、停用状态切换
- **批量操作**: 批量更新角色状态和权限

### 🛡️ 权限管理
- **权限列表**: 支持分页、搜索、筛选
- **权限创建**: 权限名称、资源、操作、类型
- **权限编辑**: 修改权限信息和状态
- **权限删除**: 单个删除和批量删除
- **角色关联**: 查看权限关联的角色
- **类型支持**: 菜单、API、按钮三种权限类型
- **状态管理**: 启用、停用状态切换
- **批量操作**: 批量更新权限状态

## 项目结构

```
frontend/src/
├── api/
│   └── admin.js                 # 系统管理 API 接口
├── views/
│   ├── admin/
│   │   ├── users/               # 用户管理
│   │   │   ├── index.vue        # 用户管理主页面
│   │   │   └── components/      # 用户管理组件
│   │   │       ├── UserFormDialog.vue      # 用户表单对话框
│   │   │       ├── RoleAssignDialog.vue    # 角色分配对话框
│   │   │       ├── PasswordDialog.vue      # 密码修改对话框
│   │   │       └── BatchUpdateDialog.vue   # 批量更新对话框
│   │   ├── roles/               # 角色管理
│   │   │   ├── index.vue        # 角色管理主页面
│   │   │   └── components/      # 角色管理组件
│   │   │       ├── RoleFormDialog.vue      # 角色表单对话框
│   │   │       ├── PermissionAssignDialog.vue # 权限分配对话框
│   │   │       └── BatchUpdateDialog.vue   # 批量更新对话框
│   │   └── permissions/         # 权限管理
│   │       ├── index.vue        # 权限管理主页面
│   │       └── components/      # 权限管理组件
│   │           ├── PermissionFormDialog.vue # 权限表单对话框
│   │           ├── RoleAssignDialog.vue     # 角色分配对话框
│   │           └── BatchUpdateDialog.vue    # 批量更新对话框
│   └── system/
│       └── index.vue            # 系统管理主页面
├── router/
│   └── index.js                 # 路由配置
└── utils/
    └── request.js               # HTTP 请求工具
```

## 安装和运行

### 环境要求
- Node.js >= 16.0.0
- npm >= 8.0.0 或 yarn >= 1.22.0

### 安装依赖
```bash
cd frontend
npm install
```

### 开发环境运行
```bash
npm run dev
```

### 生产环境构建
```bash
npm run build
```

### 代码检查
```bash
npm run lint
```

## 使用方法

### 1. 系统管理入口
访问 `/system` 路径进入系统管理主页面，可以看到三个主要功能模块：
- 用户管理
- 角色管理
- 权限管理

### 2. 用户管理
- **路径**: `/system/users`
- **功能**: 创建、编辑、删除用户，分配角色，修改密码等
- **操作**: 点击功能卡片或快速操作按钮进入

### 3. 角色管理
- **路径**: `/system/roles`
- **功能**: 创建、编辑、删除角色，分配权限等
- **操作**: 点击功能卡片或快速操作按钮进入

### 4. 权限管理
- **路径**: `/system/permissions`
- **功能**: 创建、编辑、删除权限，关联角色等
- **操作**: 点击功能卡片或快速操作按钮进入

## API 接口

### 用户管理接口
```javascript
// 获取用户列表
GET /api/v1/admin/users

// 创建用户
POST /api/v1/admin/users

// 更新用户
PUT /api/v1/admin/users/:id

// 删除用户
DELETE /api/v1/admin/users/:id

// 更新用户状态
PATCH /api/v1/admin/users/:id/status

// 修改密码
PUT /api/v1/admin/users/:id/password

// 分配角色
PUT /api/v1/admin/users/:id/roles

// 批量更新用户
POST /api/v1/admin/users/batch-update

// 批量删除用户
POST /api/v1/admin/users/batch-delete
```

### 角色管理接口
```javascript
// 获取角色列表
GET /api/v1/admin/roles

// 创建角色
POST /api/v1/admin/roles

// 更新角色
PUT /api/v1/admin/roles/:id

// 删除角色
DELETE /api/v1/admin/roles/:id

// 更新角色状态
PATCH /api/v1/admin/roles/:id/status

// 分配权限
PUT /api/v1/admin/roles/:id/permissions

// 批量更新角色
POST /api/v1/admin/roles/batch-update

// 批量删除角色
POST /api/v1/admin/roles/batch-delete
```

### 权限管理接口
```javascript
// 获取权限列表
GET /api/v1/admin/permissions

// 创建权限
POST /api/v1/admin/permissions

// 更新权限
PUT /api/v1/admin/permissions/:id

// 删除权限
DELETE /api/v1/admin/permissions/:id

// 更新权限状态
PATCH /api/v1/admin/permissions/:id/status

// 批量更新权限
POST /api/v1/admin/permissions/batch-update

// 批量删除权限
POST /api/v1/admin/permissions/batch-delete
```

## 组件说明

### 1. UserFormDialog 用户表单对话框
- **功能**: 创建和编辑用户信息
- **特性**: 表单验证、密码确认、角色选择
- **使用**: 通过 `v-model` 控制显示/隐藏

### 2. RoleAssignDialog 角色分配对话框
- **功能**: 为用户分配角色
- **特性**: 角色多选、状态过滤
- **使用**: 传入用户信息和角色列表

### 3. PasswordDialog 密码修改对话框
- **功能**: 修改用户密码
- **特性**: 密码强度验证、确认密码
- **使用**: 传入用户信息

### 4. BatchUpdateDialog 批量更新对话框
- **功能**: 批量更新用户信息
- **特性**: 状态更新、角色操作
- **使用**: 传入选中的用户列表

## 样式和主题

### 设计原则
- **现代化**: 采用 Material Design 设计语言
- **响应式**: 支持多种屏幕尺寸
- **一致性**: 统一的视觉风格和交互模式
- **可访问性**: 支持键盘导航和屏幕阅读器

### 颜色系统
- **主色调**: #409EFF (蓝色)
- **成功色**: #67C23A (绿色)
- **警告色**: #E6A23C (橙色)
- **危险色**: #F56C6C (红色)
- **信息色**: #909399 (灰色)

### 组件样式
- **圆角**: 8px 统一圆角
- **阴影**: 0 2px 12px rgba(0, 0, 0, 0.1)
- **间距**: 20px 标准间距
- **字体**: 系统默认字体栈

## 开发指南

### 1. 添加新的管理功能
1. 在 `views/admin/` 下创建新的功能目录
2. 创建主页面和组件文件
3. 在 `api/admin.js` 中添加相关接口
4. 在路由配置中添加新路由
5. 在系统管理主页面添加功能卡片

### 2. 自定义组件
1. 继承现有的对话框组件结构
2. 使用 Element Plus 组件库
3. 遵循项目的样式规范
4. 添加适当的表单验证

### 3. 状态管理
1. 使用 Vue 3 的 Composition API
2. 合理使用 `ref` 和 `reactive`
3. 实现响应式数据更新
4. 处理异步操作和错误状态

## 测试和调试

### 开发工具
- **Vue DevTools**: Vue 组件调试
- **浏览器 DevTools**: 网络请求和错误调试
- **Element Plus**: 组件文档和示例

### 调试技巧
1. 使用 `console.log` 输出关键数据
2. 检查网络请求的响应数据
3. 验证表单验证规则
4. 测试不同屏幕尺寸的响应式效果

## 部署说明

### 构建配置
```bash
# 开发环境
npm run dev

# 生产环境
npm run build

# 预览构建结果
npm run preview
```

### 环境变量
```bash
# .env.development
VITE_API_BASE_URL=/api

# .env.production
VITE_API_BASE_URL=https://api.example.com
```

### 部署注意事项
1. 确保后端 API 服务正常运行
2. 配置正确的 API 基础 URL
3. 设置适当的 CORS 策略
4. 配置 HTTPS 证书（生产环境）

## 常见问题

### 1. 组件不显示
- 检查路由配置是否正确
- 验证组件导入路径
- 确认组件名称拼写

### 2. API 请求失败
- 检查网络连接
- 验证 API 地址配置
- 确认后端服务状态
- 检查请求头和认证信息

### 3. 表单验证问题
- 检查验证规则配置
- 确认表单字段名称
- 验证数据类型匹配

### 4. 样式显示异常
- 检查 CSS 类名
- 验证样式文件导入
- 确认 Element Plus 版本兼容性

## 更新日志

### v1.0.0 (2024-01-XX)
- 初始版本发布
- 实现用户管理功能
- 实现角色管理功能
- 实现权限管理功能
- 完整的 RBAC 权限模型支持

## 贡献指南

1. Fork 项目仓库
2. 创建功能分支
3. 提交代码更改
4. 创建 Pull Request
5. 等待代码审查

## 许可证

本项目采用 MIT 许可证，详见 LICENSE 文件。

## 联系方式

- 项目主页: [GitHub Repository]
- 问题反馈: [Issues]
- 功能建议: [Discussions]

---

**注意**: 本文档适用于 NetWatch 前端用户管理系统 v1.0.0 版本。如有疑问，请参考项目文档或联系开发团队。 