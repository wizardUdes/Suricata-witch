## 部署说明（NetWatch）

本指南覆盖后端、前端、Elasticsearch 与配置文件的准备与部署步骤。

### 1. 环境要求
- 操作系统：Linux x86_64（建议 CentOS/RHEL 8+/Ubuntu 20.04+）
- 依赖：
  - Go 1.21+
  - Node.js 18+ 与 npm/yarn（前端构建）
  - Elasticsearch 7.x/8.x（与实际版本匹配）
  - Redis（如果使用会话/缓存，可选）
  - Git、make（可选）

### 2. 克隆代码
```bash
git clone https://your.git.server/netwatch.git
cd netwatch
```

### 3. 配置 Elasticsearch
1) 安装并启动 ES：
- 单机示例（参考官方文档）；
- 确保可从后端访问 `http://<ES_HOST>:9200`。

2) 创建索引或通配：
- 本项目默认在 `backend/internal/services/alert.go` 中使用索引模式 `suricata*`（可通过配置覆盖）。

### 4. 配置文件
后端默认读取 `backend/configs/config.yaml`。关键项：
- elasticsearch.addresses: ES 地址（数组）
- elasticsearch.username/password: 认证信息（如启用）
- elasticsearch.index: 默认索引模式（如 `suricata*`）
- jwt: 鉴权配置
- threat_intel: 威胁情报源配置（包含 OTX、VirusTotal、AbuseIPDB 等）

示例（节选）：
```yaml
elasticsearch:
  addresses:
    - "http://127.0.0.1:9200"
  username: "elastic"
  password: "changeme"
  index: "suricata*"

threat_intel:
  update_interval: "24h"
  cache_size: 10000
  timeout: "30s"
  sources:
    - name: "AlienVault OTX"
      type: "otx"
      url: "https://otx.alienvault.com/api/v1/"
      api_key: "<YOUR_OTX_API_KEY>"
      enabled: true
      priority: 3
```

### 5. 数据库准备
后端使用 GORM（默认 MySQL/PostgreSQL 任选其一，依据你的构建/配置）。
- 建议执行 `migration/00_init_schema.sql` 初始化核心表（见下文）。
- 在 `config.yaml` 中配置数据库连接（若已存在该配置项）。

### 6. 构建与运行（后端）
```bash
cd backend
# 方式一：本地构建
go build -o ./cmd/server/netwatch ./cmd/server
./cmd/server/netwatch

# 方式二：后台运行（示例）
nohup ./cmd/server/netwatch > server.log 2>&1 &
```

后端默认暴露 `http://<HOST>:<PORT>/api/v1` 接口（端口在配置或 main 中定义）。

### 7. 构建与运行（前端）
```bash
cd frontend
npm install
npm run build
# 或开发模式
npm run dev
```

将 `dist/` 目录部署到任意静态服务器（Nginx 等）。

### 8. 反向代理（可选，Nginx 示例）
```nginx
server {
    listen 80;
    server_name your.domain;

    location / {
        root /var/www/netwatch/dist;
        try_files $uri $uri/ /index.html;
    }

    location /api/ {
        proxy_pass http://127.0.0.1:8080/; # 指向后端
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

### 9. 运行校验
- 打开前端页面，登录（若开启鉴权）；
- 在“告警管理”拉取列表；
- 查看告警详情；
- 使用“威胁情报”查询功能验证 OTX 集成；
- 确认后端日志无错误。

### 10. 常见问题
- 前端查询失败：检查 `/api` 反代与 Axios baseURL；
- ES 未返回数据：检查索引模式、ES 权限与数据索引；
- 威胁情报空：确认 API Key、生效的 `enabled: true`；
- 编译失败：Go 版本、依赖、环境变量是否匹配。

