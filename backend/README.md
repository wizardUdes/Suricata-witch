# NetWatch

[![Go Report Card](https://goreportcard.com/badge/github.com/your-org/netwatch)](https://goreportcard.com/report/github.com/your-org/netwatch)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Docker Pulls](https://img.shields.io/docker/pulls/your-org/netwatch)](https://hub.docker.com/r/your-org/netwatch)
[![GitHub release](https://img.shields.io/github/release/your-org/netwatch.svg)](https://github.com/your-org/netwatch/releases)

NetWatch 是一个现代化的 Suricata 网络安全监控管理系统，基于 Go 语言开发，集成了 AI 智能分析、机器学习异常检测和威胁情报功能。

## 🚀 特性

### 核心功能
- **实时告警监控**: 接收和处理 Suricata 告警事件
- **多节点管理**: 支持分布式 Suricata 节点监控
- **规则管理**: 统一管理和下发 Suricata 规则
- **白名单管理**: IP 和 SID 白名单配置

### 智能分析
- **AI 告警分析**: 使用大语言模型进行智能告警分析
- **机器学习**: 异常检测和威胁预测
- **威胁情报**: 集成 VirusTotal、AbuseIPDB 等威胁情报源
- **MITRE ATT&CK**: 攻击技术映射和分析

### 企业级功能
- **RBAC 权限管理**: 基于角色的访问控制
- **操作审计**: 完整的操作日志记录
- **高可用部署**: 支持集群化部署
- **实时通信**: WebSocket 实时数据推送

## 📋 系统要求

- **操作系统**: Linux (Ubuntu 20.04+, CentOS 8+)
- **Go**: 1.21+
- **数据库**: MySQL 8.0+
- **缓存**: Redis 7+
- **搜索**: Elasticsearch 7.17+
- **硬件**: 4核CPU, 8GB内存, 100GB存储

## 🛠️ 快速开始

### 使用 Docker Compose

```bash
# 克隆项目
git clone https://github.com/your-org/netwatch.git
cd netwatch

# 启动服务
docker-compose up -d

# 检查服务状态
docker-compose ps

# 访问系统
open http://localhost:8080
```

默认登录信息：
- 用户名: `admin`
- 密码: `password`

### 手动安装

```bash
# 1. 克隆项目
git clone https://github.com/your-org/netwatch.git
cd netwatch

# 2. 编译应用
go build -o bin/netwatch cmd/server/main.go

# 3. 配置数据库
mysql -u root -p -e "CREATE DATABASE netwatch;"

# 4. 修改配置文件
cp configs/config.yaml.example configs/config.yaml
vim configs/config.yaml

# 5. 启动服务
./bin/netwatch
```

## 📖 文档

- [API 文档](docs/API.md)
- [部署指南](docs/DEPLOYMENT.md)
- [开发指南](docs/DEVELOPMENT.md)
- [配置说明](docs/CONFIGURATION.md)

## 🏗️ 架构设计

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端 (Vue.js)  │    │   反向代理       │    │   负载均衡       │
│                 │◄───┤   (Nginx)       │◄───┤   (HAProxy)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                        Go 后端服务                                │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐ │
│  │   告警服务   │  │   用户服务   │  │   节点服务   │  │   规则服务   │ │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘ │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐ │
│  │  AI 分析    │  │  机器学习    │  │  威胁情报    │  │  权限管理    │ │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│     MySQL       │    │     Redis       │    │ Elasticsearch   │
│   (主数据库)     │    │    (缓存)       │    │   (日志搜索)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Suricata 节点集群                            │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐ │
│  │   节点 1     │  │   节点 2     │  │   节点 3     │  │   节点 N     │ │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

## 🧪 功能演示

### 告警分析
![告警分析](docs/images/alert-analysis.png)

### AI 智能分析
![AI分析](docs/images/ai-analysis.png)

### 威胁情报
![威胁情报](docs/images/threat-intel.png)

### 机器学习
![机器学习](docs/images/ml-detection.png)

## 🔧 配置示例

### 基础配置

```yaml
server:
  port: 8080
  mode: release

database:
  host: localhost
  port: 3306
  database: netwatch
  username: netwatch
  password: your_password

ai:
  provider: openai
  api_key: your_openai_api_key
  model: gpt-3.5-turbo
  
threat_intel:
  sources:
    - name: "VirusTotal"
      type: "virustotal"
      api_key: "your_vt_api_key"
      enabled: true
```

### 环境变量

```bash
export NETWATCH_SERVER_PORT=8080
export NETWATCH_DATABASE_HOST=localhost
export NETWATCH_AI_API_KEY=your_openai_api_key
export NETWATCH_THREAT_INTEL_VIRUSTOTAL_API_KEY=your_vt_api_key
```

## 📊 监控指标

NetWatch 提供丰富的监控指标：

- **系统指标**: CPU、内存、磁盘使用率
- **业务指标**: 告警数量、处理时间、准确率
- **性能指标**: API 响应时间、数据库查询时间
- **安全指标**: 威胁检测率、误报率

支持 Prometheus + Grafana 监控栈。

## 🛡️ 安全特性

- **身份认证**: JWT Token 认证
- **访问控制**: RBAC 权限管理
- **数据加密**: HTTPS/TLS 传输加密
- **审计日志**: 完整操作日志记录
- **安全扫描**: 定期安全漏洞扫描

## 🔄 CI/CD

项目使用 GitHub Actions 进行持续集成：

```yaml
name: CI/CD Pipeline

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main ]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v3
    - uses: actions/setup-go@v3
      with:
        go-version: 1.21
    - name: Run tests
      run: go test -v ./...
    - name: Build
      run: go build -v ./...
```

## 🤝 贡献指南

我们欢迎所有形式的贡献！

### 开发环境设置

```bash
# 1. Fork 项目
git clone https://github.com/your-username/netwatch.git

# 2. 创建功能分支
git checkout -b feature/new-feature

# 3. 安装依赖
go mod download

# 4. 运行测试
go test ./...

# 5. 提交更改
git commit -m "Add new feature"

# 6. 推送分支
git push origin feature/new-feature

# 7. 创建 Pull Request
```

### 代码规范

- 使用 `gofmt` 格式化代码
- 遵循 Go 语言最佳实践
- 编写单元测试
- 更新相关文档

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 🆘 支持

如果您遇到任何问题或需要帮助：

- 📧 邮箱: support@netwatch.com
- 💬 QQ群: 123456789
- 🐛 Bug报告: [GitHub Issues](https://github.com/your-org/netwatch/issues)
- 📖 文档: [官方文档](https://docs.netwatch.com)

## 🌟 致谢

感谢以下项目和组织：

- [Suricata](https://suricata.io/) - 高性能网络入侵检测系统
- [Gin](https://github.com/gin-gonic/gin) - Go Web 框架
- [GORM](https://gorm.io/) - Go ORM 库
- [Casbin](https://casbin.org/) - 访问控制库
- [Elasticsearch](https://www.elastic.co/) - 搜索引擎
- [OpenAI](https://openai.com/) - AI 服务提供商

## 📈 项目状态

- ✅ 基础告警管理
- ✅ 用户权限管理
- ✅ AI 智能分析
- ✅ 机器学习检测
- ✅ 威胁情报集成
- 🚧 分布式部署
- 🚧 移动端支持
- 📋 企业级功能

## 🔮 路线图

### v2.1 (2024年Q2)
- [ ] 移动端应用
- [ ] 更多 AI 模型支持
- [ ] 高级可视化功能
- [ ] 性能优化

### v2.2 (2024年Q3)
- [ ] 多租户支持
- [ ] 云原生部署
- [ ] 更多威胁情报源
- [ ] 自动化响应

### v3.0 (2024年Q4)
- [ ] 微服务架构
- [ ] 插件系统
- [ ] 机器学习平台
- [ ] 全球化支持

---

⭐ 如果这个项目对您有帮助，请给我们一个 Star！