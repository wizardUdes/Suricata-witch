# NetWatch API 文档

## 概述

NetWatch 是一个基于 Go 的 Suricata 网络安全监控管理系统，提供完整的告警管理、规则管理、多节点监控和智能分析功能。

### 主要特性

- **权限管理系统 (RBAC)**: 基于角色的访问控制
- **AI 告警分析**: 使用大语言模型进行智能告警分析
- **机器学习**: 异常检测和威胁预测
- **威胁情报**: 集成多个威胁情报源
- **实时监控**: WebSocket 实时数据推送
- **多节点管理**: 支持分布式 Suricata 节点

### 技术栈

- **后端**: Go 1.21+, Gin, GORM, Casbin
- **数据库**: MySQL, Redis, Elasticsearch
- **AI**: OpenAI API, 本地模型支持
- **部署**: Docker, Kubernetes

## API 端点

### 认证

所有需要认证的 API 都需要在请求头中包含 JWT token：

```
Authorization: Bearer <token>
```

### 基础响应格式

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

## 认证接口

### 登录

**POST** `/api/v1/auth/login`

请求体：
```json
{
  "username": "admin",
  "password": "password"
}
```

响应：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": "uuid",
      "username": "admin",
      "email": "admin@example.com",
      "roles": ["admin"]
    }
  }
}
```

### 注册

**POST** `/api/v1/auth/register`

请求体：
```json
{
  "username": "newuser",
  "email": "user@example.com",
  "password": "password",
  "real_name": "用户姓名"
}
```

## 用户管理

### 获取用户列表

**GET** `/api/v1/users`

查询参数：
- `page`: 页码 (默认: 1)
- `page_size`: 每页大小 (默认: 20)
- `keyword`: 搜索关键词

权限要求：`user.list`

### 创建用户

**POST** `/api/v1/users`

请求体：
```json
{
  "username": "newuser",
  "email": "user@example.com",
  "password": "password",
  "real_name": "用户姓名",
  "phone": "13800138000",
  "roles": ["operator"]
}
```

权限要求：`user.create`

### 更新用户

**PUT** `/api/v1/users/{id}`

权限要求：`user.update`

### 删除用户

**DELETE** `/api/v1/users/{id}`

权限要求：`user.delete`

## 告警管理

### 获取告警列表

**GET** `/api/v1/alerts`

查询参数：
- `page`: 页码
- `page_size`: 每页大小
- `start_time`: 开始时间 (RFC3339)
- `end_time`: 结束时间 (RFC3339)
- `src_ip`: 源IP
- `dest_ip`: 目标IP
- `category`: 告警类别
- `severity`: 严重程度 (1-4)
- `status`: 状态 (1-5)
- `min_threat_level`: 最小威胁等级

权限要求：`alert.list`

### 获取单个告警

**GET** `/api/v1/alerts/{id}`

权限要求：`alert.view`

### 处理告警

**POST** `/api/v1/alerts/{id}/process`

请求体：
```json
{
  "status": 3,
  "processed_by": "user_id",
  "notes": "处理说明"
}
```

权限要求：`alert.process`

### 搜索告警

**POST** `/api/v1/alerts/search`

请求体：
```json
{
  "query": "搜索关键词",
  "start_time": "2024-01-01T00:00:00Z",
  "end_time": "2024-01-02T00:00:00Z",
  "page": 1,
  "page_size": 20
}
```

### 获取告警统计

**GET** `/api/v1/alerts/statistics`

查询参数：
- `time_range`: 时间范围 (1h, 24h, 7d, 30d)

响应：
```json
{
  "code": 0,
  "data": {
    "total_alerts": 1000,
    "by_severity": {
      "1": 100,
      "2": 300,
      "3": 500,
      "4": 100
    },
    "by_category": {
      "web-application-attack": 200,
      "attempted-admin": 150
    },
    "by_status": {
      "1": 800,
      "2": 100,
      "3": 100
    }
  }
}
```

## 节点管理

### 获取节点列表

**GET** `/api/v1/nodes`

权限要求：`node.list`

### 创建节点

**POST** `/api/v1/nodes`

请求体：
```json
{
  "name": "node-1",
  "ip": "192.168.1.100",
  "port": 8080,
  "config_path": "/etc/suricata/suricata.yaml"
}
```

权限要求：`node.create`

### 获取节点状态

**GET** `/api/v1/nodes/{id}/status`

### 重启节点

**POST** `/api/v1/nodes/{id}/restart`

权限要求：`node.manage`

## 规则管理

### 获取规则列表

**GET** `/api/v1/rules`

查询参数：
- `page`: 页码
- `page_size`: 每页大小
- `category`: 规则类别
- `enabled`: 是否启用

权限要求：`rule.list`

### 更新规则状态

**PUT** `/api/v1/rules/{id}/status`

请求体：
```json
{
  "enabled": true
}
```

权限要求：`rule.update`

### 重载规则

**POST** `/api/v1/rules/reload`

权限要求：`rule.reload`

## AI 分析

### 分析单个告警

**POST** `/api/v1/analysis/alert`

请求体：
```json
{
  "alert": {
    "id": "alert_id"
  }
}
```

响应：
```json
{
  "code": 0,
  "data": {
    "threat_level": 4,
    "attack_type": "SQL注入",
    "severity": "high",
    "confidence": 0.85,
    "summary": "检测到SQL注入攻击尝试",
    "recommendation": "立即阻断源IP",
    "iocs": ["192.168.1.100"],
    "mitre_tactics": ["TA0001"],
    "mitre_techniques": ["T1190"]
  }
}
```

### 批量分析告警

**POST** `/api/v1/analysis/batch`

### 生成威胁摘要

**POST** `/api/v1/analysis/threat-summary`

请求体：
```json
{
  "time_range": "24h",
  "category": "web-application-attack",
  "min_threat_level": 3
}
```

## 机器学习

### 获取模型信息

**GET** `/api/v1/analysis/ml/model-info`

### 训练模型

**POST** `/api/v1/analysis/ml/train`

权限要求：管理员

### 预测异常

**POST** `/api/v1/analysis/ml/predict`

### 获取异常趋势

**GET** `/api/v1/analysis/ml/trends`

查询参数：
- `time_window`: 时间窗口 (1h, 6h, 24h)

## 威胁情报

### 检查威胁指标

**POST** `/api/v1/threat-intel/check`

请求体：
```json
{
  "type": "ip",
  "value": "192.168.1.100"
}
```

### 增强告警

**POST** `/api/v1/threat-intel/enrich`

### 批量增强告警

**POST** `/api/v1/threat-intel/batch-enrich`

### 获取缓存统计

**GET** `/api/v1/threat-intel/cache/stats`

### 清空缓存

**DELETE** `/api/v1/threat-intel/cache`

## 仪表板

### 获取概览

**GET** `/api/v1/dashboard/overview`

响应：
```json
{
  "code": 0,
  "data": {
    "total_alerts": 1000,
    "active_nodes": 5,
    "threat_level": 3,
    "recent_attacks": [
      {
        "time": "2024-01-01T12:00:00Z",
        "type": "SQL注入",
        "count": 10
      }
    ]
  }
}
```

### 获取统计数据

**GET** `/api/v1/dashboard/statistics`

### 获取趋势数据

**GET** `/api/v1/dashboard/trends`

### 获取威胁态势

**GET** `/api/v1/dashboard/threats`

## WebSocket

### 实时数据连接

**WS** `/api/v1/ws`

需要在连接时提供 JWT token 作为查询参数：
```
ws://localhost:8080/api/v1/ws?token=<jwt_token>
```

消息格式：
```json
{
  "type": "alert",
  "data": {
    "id": "alert_id",
    "timestamp": "2024-01-01T12:00:00Z",
    "severity": 1,
    "category": "web-application-attack"
  }
}
```

支持的消息类型：
- `alert`: 新告警
- `node_status`: 节点状态更新
- `system_status`: 系统状态更新

## 错误代码

| 代码 | 说明 |
|------|------|
| 0 | 成功 |
| 400 | 请求参数错误 |
| 401 | 未认证 |
| 403 | 权限不足 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

## 示例代码

### JavaScript/Node.js

```javascript
const axios = require('axios');

// 登录获取token
const login = async () => {
  const response = await axios.post('/api/v1/auth/login', {
    username: 'admin',
    password: 'password'
  });
  return response.data.data.token;
};

// 获取告警列表
const getAlerts = async (token) => {
  const response = await axios.get('/api/v1/alerts', {
    headers: {
      'Authorization': `Bearer ${token}`
    },
    params: {
      page: 1,
      page_size: 20
    }
  });
  return response.data.data;
};
```

### Python

```python
import requests

# 登录
def login():
    response = requests.post('/api/v1/auth/login', json={
        'username': 'admin',
        'password': 'password'
    })
    return response.json()['data']['token']

# 获取告警
def get_alerts(token):
    headers = {'Authorization': f'Bearer {token}'}
    response = requests.get('/api/v1/alerts', 
                          headers=headers,
                          params={'page': 1, 'page_size': 20})
    return response.json()['data']
```

### Go

```go
package main

import (
    "bytes"
    "encoding/json"
    "net/http"
)

func login() (string, error) {
    loginData := map[string]string{
        "username": "admin",
        "password": "password",
    }
    
    jsonData, _ := json.Marshal(loginData)
    resp, err := http.Post("/api/v1/auth/login", 
                          "application/json", 
                          bytes.NewBuffer(jsonData))
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()
    
    var result struct {
        Data struct {
            Token string `json:"token"`
        } `json:"data"`
    }
    
    json.NewDecoder(resp.Body).Decode(&result)
    return result.Data.Token, nil
}
```

## 部署说明

### Docker 部署

```bash
# 构建镜像
docker build -t netwatch .

# 运行容器
docker run -d \
  --name netwatch \
  -p 8080:8080 \
  -e NETWATCH_DATABASE_HOST=mysql \
  -e NETWATCH_REDIS_HOST=redis \
  netwatch
```

### Kubernetes 部署

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: netwatch
spec:
  replicas: 3
  selector:
    matchLabels:
      app: netwatch
  template:
    metadata:
      labels:
        app: netwatch
    spec:
      containers:
      - name: netwatch
        image: netwatch:latest
        ports:
        - containerPort: 8080
        env:
        - name: NETWATCH_DATABASE_HOST
          value: "mysql"
        - name: NETWATCH_REDIS_HOST
          value: "redis"
```

## 配置说明

详细配置请参考 `configs/config.yaml` 文件。

### 环境变量

所有配置项都可以通过环境变量覆盖，格式为 `NETWATCH_<CONFIG_PATH>`，例如：

- `NETWATCH_SERVER_PORT=8080`
- `NETWATCH_DATABASE_HOST=localhost`
- `NETWATCH_AI_API_KEY=your_api_key`

## 开发说明

### 项目结构

```
netwatch/
├── cmd/server/          # 主程序入口
├── internal/            # 内部包
│   ├── app/            # 应用初始化
│   ├── config/         # 配置管理
│   ├── handlers/       # HTTP处理器
│   ├── middleware/     # 中间件
│   ├── models/         # 数据模型
│   ├── services/       # 业务服务
│   ├── ai/            # AI分析模块
│   ├── ml/            # 机器学习模块
│   ├── threatintel/   # 威胁情报模块
│   └── rbac/          # 权限控制
├── pkg/                # 公共包
├── configs/            # 配置文件
├── docs/              # 文档
└── scripts/           # 脚本
```

### 添加新功能

1. 在 `internal/models/` 中定义数据模型
2. 在 `internal/services/` 中实现业务逻辑
3. 在 `internal/handlers/` 中添加HTTP处理器
4. 在 `internal/app/app.go` 中注册路由
5. 更新API文档

### 测试

```bash
# 运行单元测试
go test ./...

# 运行集成测试
go test -tags=integration ./...

# 生成测试覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 常见问题

### Q: 如何重置管理员密码？

A: 可以通过以下方式重置：

1. 直接修改数据库中的用户记录
2. 使用命令行工具（如果提供）
3. 重新初始化系统

### Q: 如何配置威胁情报源？

A: 在 `config.yaml` 中配置威胁情报源：

```yaml
threat_intel:
  sources:
    - name: "VirusTotal"
      type: "virustotal"
      api_key: "your_api_key"
      enabled: true
```

### Q: 如何优化性能？

A: 性能优化建议：

1. 使用Redis缓存频繁查询的数据
2. 配置Elasticsearch索引优化
3. 调整数据库连接池大小
4. 使用CDN加速静态资源

## 更新日志

### v2.0.0 (2024-01-01)

- 完全重构为Go后端
- 新增AI告警分析功能
- 新增机器学习异常检测
- 新增威胁情报集成
- 改进权限管理系统
- 优化API性能

### v1.x.x

- Java版本功能（已废弃）

## 技术支持

如有问题，请通过以下方式联系：

- GitHub Issues: https://github.com/your-org/netwatch/issues
- 邮箱: support@netwatch.com
- 文档: https://docs.netwatch.com