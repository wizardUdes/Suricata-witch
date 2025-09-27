# Suricata后台管理系统 - 前端

## 技术栈

- Vue.js 3 + Vite
- Element Plus UI组件库
- ECharts 图表可视化
- Axios HTTP客户端
- Vue Router 路由管理
- Pinia 状态管理
- WebSocket 实时数据通信

## 目录结构

```
frontend/
├── public/              # 静态资源
├── src/                 # 源代码
│   ├── api/             # API接口定义
│   ├── assets/          # 资源文件(图片、字体等)
│   ├── components/      # 公共组件
│   ├── layouts/         # 布局组件
│   ├── router/          # 路由配置
│   ├── store/           # 状态管理
│   ├── utils/           # 工具函数
│   ├── views/           # 页面视图组件
│   │   ├── dashboard/   # 仪表盘页面
│   │   ├── alerts/      # 告警管理页面
│   │   ├── rules/       # 规则管理页面
│   │   ├── nodes/       # 节点监控页面
│   │   ├── whitelist/   # 白名单管理页面
│   │   ├── system/      # 系统管理页面
│   │   └── analysis/    # 高级分析页面
│   ├── App.vue          # 根组件
│   └── main.js          # 入口文件
├── .eslintrc.js         # ESLint配置
├── .prettierrc          # Prettier配置
├── index.html           # HTML模板
├── package.json         # 项目依赖
└── vite.config.js       # Vite配置
```

## 主要功能模块

### 1. 仪表盘(Dashboard)
- 系统概览统计
- 告警趋势图表
- 节点状态监控
- 快速导航卡片

### 2. 告警管理(Alerts)
- 告警列表与筛选
- 告警详情查看
- 告警统计分析
- 告警处理流程

### 3. 规则管理(Rules)
- 规则库浏览
- 规则编辑器
- 规则分类管理
- 规则下发与重载

### 4. 节点监控(Nodes)
- 节点状态展示
- 节点性能监控
- 节点配置管理
- 节点日志查看

### 5. 白名单管理(Whitelist)
- IP白名单管理
- SID白名单管理
- 白名单规则配置
- 白名单下发

### 6. 系统管理(System)
- 用户与权限管理
- 操作日志审计
- 系统配置
- 备份与恢复

### 7. 高级分析(Analysis)
- 机器学习分析
- 大模型告警增强
- 威胁情报关联
- 自定义报表

## 组件设计

### 通用组件
- 高级搜索组件
- 数据表格组件
- 状态标签组件
- 图表展示组件
- 时间选择器组件

### 业务组件
- 告警详情卡片
- 规则编辑器
- 节点状态卡片
- 白名单配置表单
- 权限分配组件

## 状态管理

使用Pinia进行状态管理，主要包括：
- 用户状态(user)
- 告警状态(alerts)
- 规则状态(rules)
- 节点状态(nodes)
- 系统配置(config)

## API交互

所有与后端的交互通过API模块统一管理，包括：
- RESTful API请求
- WebSocket实时数据
- 文件上传下载

## 权限控制

基于RBAC的前端权限控制：
- 路由级权限控制
- 组件级权限控制
- 操作级权限控制