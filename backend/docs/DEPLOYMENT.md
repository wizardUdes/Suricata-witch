# NetWatch 部署指南

## 系统要求

### 硬件要求

- **CPU**: 4核心以上
- **内存**: 8GB以上 (推荐16GB)
- **存储**: 100GB以上SSD
- **网络**: 千兆网卡

### 软件要求

- **操作系统**: Linux (Ubuntu 20.04+, CentOS 8+)
- **Go**: 1.21+
- **Docker**: 20.10+
- **Docker Compose**: 2.0+

## 快速开始

### 1. 克隆项目

```bash
git clone https://github.com/your-org/netwatch.git
cd netwatch
```

### 2. 使用Docker Compose部署

```bash
# 复制配置文件
cp configs/config.yaml.example configs/config.yaml

# 编辑配置文件（根据实际环境调整）
nano configs/config.yaml

# 启动服务
docker-compose up -d
```

### 3. 初始化数据库

```bash
# 等待服务启动完成
sleep 30

# 检查服务状态
docker-compose ps

# 访问系统
curl http://localhost:8080/health
```

### 4. 登录系统

默认管理员账户：
- 用户名: `admin`
- 密码: `password`

访问 http://localhost:8080 进行登录。

## 详细部署

### 数据库部署

#### MySQL

```bash
# 使用Docker部署MySQL
docker run -d \
  --name netwatch-mysql \
  -e MYSQL_ROOT_PASSWORD=netwatch123 \
  -e MYSQL_DATABASE=netwatch \
  -e MYSQL_USER=netwatch \
  -e MYSQL_PASSWORD=netwatch123 \
  -p 3306:3306 \
  -v mysql_data:/var/lib/mysql \
  mysql:8.0

# 等待MySQL启动
sleep 30

# 测试连接
mysql -h localhost -u netwatch -pnetwatch123 netwatch
```

#### Redis

```bash
# 使用Docker部署Redis
docker run -d \
  --name netwatch-redis \
  -p 6379:6379 \
  -v redis_data:/data \
  redis:7-alpine redis-server --appendonly yes
```

#### Elasticsearch

```bash
# 使用Docker部署Elasticsearch
docker run -d \
  --name netwatch-elasticsearch \
  -e "discovery.type=single-node" \
  -e "ES_JAVA_OPTS=-Xms2g -Xmx2g" \
  -p 9200:9200 \
  -p 9300:9300 \
  -v elasticsearch_data:/usr/share/elasticsearch/data \
  elasticsearch:7.17.10
```

### 应用部署

#### 方式1: Docker部署

```bash
# 构建应用镜像
docker build -t netwatch:latest .

# 运行应用
docker run -d \
  --name netwatch-app \
  --link netwatch-mysql:mysql \
  --link netwatch-redis:redis \
  --link netwatch-elasticsearch:elasticsearch \
  -p 8080:8080 \
  -v $(pwd)/configs:/app/configs \
  -v $(pwd)/logs:/app/logs \
  -e NETWATCH_DATABASE_HOST=mysql \
  -e NETWATCH_REDIS_HOST=redis \
  -e NETWATCH_ELASTICSEARCH_ADDRESSES=http://elasticsearch:9200 \
  netwatch:latest
```

#### 方式2: 二进制部署

```bash
# 编译应用
go build -o bin/netwatch cmd/server/main.go

# 复制配置文件
mkdir -p /opt/netwatch/configs
cp configs/config.yaml /opt/netwatch/configs/

# 创建系统用户
useradd -r -s /bin/false netwatch

# 复制二进制文件
cp bin/netwatch /opt/netwatch/
chown -R netwatch:netwatch /opt/netwatch

# 创建systemd服务
cat > /etc/systemd/system/netwatch.service << EOF
[Unit]
Description=NetWatch Security Monitoring System
After=network.target mysql.service redis.service

[Service]
Type=simple
User=netwatch
Group=netwatch
WorkingDirectory=/opt/netwatch
ExecStart=/opt/netwatch/netwatch
Restart=always
RestartSec=5
Environment=NETWATCH_DATABASE_HOST=localhost
Environment=NETWATCH_REDIS_HOST=localhost

[Install]
WantedBy=multi-user.target
EOF

# 启动服务
systemctl daemon-reload
systemctl enable netwatch
systemctl start netwatch
```

#### 方式3: Kubernetes部署

```yaml
# namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: netwatch

---
# configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: netwatch-config
  namespace: netwatch
data:
  config.yaml: |
    server:
      port: 8080
      mode: release
    database:
      host: mysql
      port: 3306
      database: netwatch
      username: netwatch
      password: netwatch123
    redis:
      host: redis
      port: 6379
    elasticsearch:
      addresses:
        - "http://elasticsearch:9200"

---
# deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: netwatch
  namespace: netwatch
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
        volumeMounts:
        - name: config
          mountPath: /app/configs
        env:
        - name: NETWATCH_SERVER_MODE
          value: "release"
        resources:
          requests:
            cpu: 200m
            memory: 256Mi
          limits:
            cpu: 500m
            memory: 512Mi
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
      volumes:
      - name: config
        configMap:
          name: netwatch-config

---
# service.yaml
apiVersion: v1
kind: Service
metadata:
  name: netwatch
  namespace: netwatch
spec:
  selector:
    app: netwatch
  ports:
  - port: 80
    targetPort: 8080
    protocol: TCP
  type: LoadBalancer

---
# ingress.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: netwatch
  namespace: netwatch
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: /
spec:
  rules:
  - host: netwatch.example.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: netwatch
            port:
              number: 80
```

部署到Kubernetes：

```bash
# 应用配置
kubectl apply -f k8s/

# 检查部署状态
kubectl get pods -n netwatch
kubectl get services -n netwatch

# 查看日志
kubectl logs -f deployment/netwatch -n netwatch
```

## 配置说明

### 基础配置

编辑 `configs/config.yaml`：

```yaml
server:
  port: 8080
  mode: release  # debug, release
  read_timeout: 60
  write_timeout: 60

database:
  host: localhost
  port: 3306
  database: netwatch
  username: netwatch
  password: your_password
  max_open_conns: 100
  max_idle_conns: 10

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0

elasticsearch:
  addresses:
    - "http://localhost:9200"
  username: ""
  password: ""
  index: "suricata-alerts"

jwt:
  secret: "your-secret-key"
  issuer: "netwatch"
  expire_time: "24h"

log:
  level: info  # debug, info, warn, error
  format: json  # json, text
```

### AI配置

```yaml
ai:
  provider: openai  # openai, azure, local
  api_key: "your-openai-api-key"
  model: "gpt-3.5-turbo"
  max_tokens: 1000
  temperature: 0.7
  timeout: "30s"
```

### 威胁情报配置

```yaml
threat_intel:
  update_interval: "24h"
  cache_size: 10000
  sources:
    - name: "VirusTotal"
      type: "virustotal"
      api_key: "your-virustotal-api-key"
      enabled: true
    - name: "AbuseIPDB"
      type: "abuseipdb"
      api_key: "your-abuseipdb-api-key"
      enabled: true
```

### 机器学习配置

```yaml
ml:
  algorithm: "isolation_forest"
  update_interval: "1h"
  threshold: 0.8
  window_size: 100
```

## 安全配置

### SSL/TLS配置

#### 使用Nginx反向代理

```nginx
server {
    listen 443 ssl http2;
    server_name netwatch.example.com;

    ssl_certificate /path/to/certificate.crt;
    ssl_certificate_key /path/to/private.key;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-RSA-AES256-GCM-SHA512:DHE-RSA-AES256-GCM-SHA512:ECDHE-RSA-AES256-GCM-SHA384:DHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location /api/v1/ws {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
    }
}

server {
    listen 80;
    server_name netwatch.example.com;
    return 301 https://$server_name$request_uri;
}
```

#### 防火墙配置

```bash
# 使用iptables
iptables -A INPUT -p tcp --dport 8080 -j ACCEPT
iptables -A INPUT -p tcp --dport 443 -j ACCEPT
iptables -A INPUT -p tcp --dport 80 -j ACCEPT

# 使用ufw
ufw allow 8080/tcp
ufw allow 443/tcp
ufw allow 80/tcp
ufw enable
```

## 监控和日志

### 日志配置

```yaml
log:
  level: info
  format: json
  output: stdout  # stdout, stderr, file
```

### 监控配置

#### Prometheus监控

在配置文件中启用监控：

```yaml
monitoring:
  metrics_enabled: true
  tracing_enabled: false
```

Prometheus配置：

```yaml
# prometheus.yml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'netwatch'
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: /metrics
```

#### 日志收集

使用ELK Stack收集日志：

```yaml
# filebeat.yml
filebeat.inputs:
- type: log
  enabled: true
  paths:
    - /var/log/netwatch/*.log
  json.keys_under_root: true
  json.add_error_key: true

output.elasticsearch:
  hosts: ["localhost:9200"]
  index: "netwatch-logs-%{+yyyy.MM.dd}"
```

## 备份和恢复

### 数据库备份

```bash
#!/bin/bash
# backup.sh

DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="/opt/netwatch/backups"
mkdir -p $BACKUP_DIR

# MySQL备份
mysqldump -h localhost -u netwatch -pnetwatch123 netwatch > $BACKUP_DIR/netwatch_db_$DATE.sql

# Redis备份
redis-cli --rdb $BACKUP_DIR/redis_$DATE.rdb

# 压缩备份文件
tar -czf $BACKUP_DIR/netwatch_backup_$DATE.tar.gz $BACKUP_DIR/*_$DATE.*

# 删除7天前的备份
find $BACKUP_DIR -name "netwatch_backup_*.tar.gz" -mtime +7 -delete

echo "Backup completed: netwatch_backup_$DATE.tar.gz"
```

### 数据恢复

```bash
#!/bin/bash
# restore.sh

BACKUP_FILE=$1
if [ -z "$BACKUP_FILE" ]; then
    echo "Usage: $0 <backup_file>"
    exit 1
fi

# 解压备份文件
tar -xzf $BACKUP_FILE

# 恢复MySQL
mysql -h localhost -u netwatch -pnetwatch123 netwatch < netwatch_db_*.sql

# 恢复Redis
redis-cli --pipe < redis_*.rdb

echo "Restore completed"
```

### 定时备份

```bash
# 添加到crontab
crontab -e

# 每天凌晨2点备份
0 2 * * * /opt/netwatch/scripts/backup.sh
```

## 性能优化

### 数据库优化

#### MySQL优化

```sql
-- 为常用查询字段添加索引
CREATE INDEX idx_alert_timestamp ON alerts(timestamp);
CREATE INDEX idx_alert_src_ip ON alerts(src_ip);
CREATE INDEX idx_alert_dest_ip ON alerts(dest_ip);
CREATE INDEX idx_alert_category ON alerts(category);
CREATE INDEX idx_alert_severity ON alerts(severity);

-- 分区表（按月分区）
ALTER TABLE alerts PARTITION BY RANGE (MONTH(timestamp)) (
    PARTITION p202401 VALUES LESS THAN (2),
    PARTITION p202402 VALUES LESS THAN (3),
    PARTITION p202403 VALUES LESS THAN (4)
    -- 添加更多分区...
);
```

#### Redis优化

```bash
# redis.conf
maxmemory 2gb
maxmemory-policy allkeys-lru
save 900 1
save 300 10
save 60 10000
```

### 应用优化

#### 连接池配置

```yaml
database:
  max_open_conns: 100
  max_idle_conns: 10
  conn_max_lifetime: 3600

redis:
  pool_size: 20
```

#### 缓存策略

```go
// 在代码中使用缓存
cache := redis.NewClient(&redis.Options{
    Addr:     "localhost:6379",
    PoolSize: 20,
})

// 缓存热点数据
func (s *AlertService) GetAlertStats(ctx context.Context) (*AlertStats, error) {
    // 先检查缓存
    cacheKey := "alert:stats:24h"
    cached, err := s.cache.Get(ctx, cacheKey).Result()
    if err == nil {
        var stats AlertStats
        json.Unmarshal([]byte(cached), &stats)
        return &stats, nil
    }
    
    // 从数据库获取
    stats, err := s.calculateStats(ctx)
    if err != nil {
        return nil, err
    }
    
    // 缓存结果（5分钟）
    data, _ := json.Marshal(stats)
    s.cache.Set(ctx, cacheKey, data, 5*time.Minute)
    
    return stats, nil
}
```

## 故障排除

### 常见问题

#### 1. 服务无法启动

```bash
# 检查端口占用
netstat -tulpn | grep 8080

# 检查配置文件
netwatch --config-check

# 查看日志
journalctl -u netwatch -f
```

#### 2. 数据库连接失败

```bash
# 测试数据库连接
mysql -h localhost -u netwatch -pnetwatch123 netwatch

# 检查数据库状态
systemctl status mysql

# 查看数据库日志
tail -f /var/log/mysql/error.log
```

#### 3. Redis连接失败

```bash
# 测试Redis连接
redis-cli ping

# 检查Redis状态
systemctl status redis

# 查看Redis日志
tail -f /var/log/redis/redis-server.log
```

#### 4. Elasticsearch连接失败

```bash
# 测试ES连接
curl http://localhost:9200/_cluster/health

# 检查ES状态
docker logs netwatch-elasticsearch

# 检查ES磁盘空间
df -h
```

### 性能问题

#### 1. 响应时间慢

```bash
# 检查系统资源
top
htop
iotop

# 检查数据库慢查询
mysql -e "SHOW PROCESSLIST;"
mysql -e "SHOW FULL PROCESSLIST;"

# 检查应用日志
grep -i "slow" /var/log/netwatch/app.log
```

#### 2. 内存使用过高

```bash
# 检查内存使用
free -h
ps aux --sort=-%mem | head

# 检查Go内存分析
go tool pprof http://localhost:8080/debug/pprof/heap
```

### 日志分析

```bash
# 查看错误日志
grep -i error /var/log/netwatch/app.log

# 查看访问统计
awk '{print $7}' /var/log/nginx/access.log | sort | uniq -c | sort -nr

# 查看响应时间
awk '{print $NF}' /var/log/nginx/access.log | sort -n | tail -10
```

## 升级指南

### 版本升级

1. **备份数据**

```bash
# 执行完整备份
./scripts/backup.sh
```

2. **停止服务**

```bash
systemctl stop netwatch
```

3. **更新代码**

```bash
git pull origin main
go build -o bin/netwatch cmd/server/main.go
```

4. **数据库迁移**

```bash
# 运行数据库迁移
./bin/netwatch --migrate
```

5. **启动服务**

```bash
systemctl start netwatch
```

6. **验证升级**

```bash
curl http://localhost:8080/health
```

### 回滚操作

如果升级失败，可以回滚到之前版本：

```bash
# 停止服务
systemctl stop netwatch

# 恢复备份
./scripts/restore.sh /path/to/backup.tar.gz

# 切换到之前版本
git checkout <previous-version>
go build -o bin/netwatch cmd/server/main.go

# 启动服务
systemctl start netwatch
```

## 支持与维护

### 技术支持

- 官方文档: https://docs.netwatch.com
- GitHub Issues: https://github.com/your-org/netwatch/issues
- 邮箱支持: support@netwatch.com

### 社区

- QQ群: 123456789
- 微信群: 扫描二维码加入
- 论坛: https://forum.netwatch.com

### 商业支持

如需商业支持服务，请联系：
- 邮箱: enterprise@netwatch.com
- 电话: +86-400-xxx-xxxx