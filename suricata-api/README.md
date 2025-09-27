# Suricata REST API 服务

## 概述

这是一个轻量级的REST API服务，部署在Suricata节点上，用于向后端提供告警和统计数据。该服务允许后端系统通过API定期拉取Suricata节点的状态、告警事件和性能指标等信息。

## 功能特性

- 节点状态监控：提供节点基本信息和运行状态
- 告警事件查询：支持分页、过滤和排序
- 性能指标统计：CPU、内存、网络流量等
- 规则管理：查询和更新规则状态
- 配置管理：查看和修改Suricata配置
- 服务控制：重启Suricata服务

## 安装与配置

### 前置条件

- 已安装Go 1.16或更高版本
- 已安装并配置Suricata

### 安装步骤

1. 克隆或下载代码到Suricata节点
2. 修改`config.json`配置文件
3. 编译并运行服务

```bash
go build -o suricata-api
./suricata-api
```

### 配置说明

配置文件`config.json`包含以下选项：

```json
{
  "port": 8080,                                    // API服务监听端口
  "eve_path": "/var/log/suricata/eve.json",      // Suricata告警日志路径
  "socket_path": "/var/run/suricata/suricata-command.socket", // Suricata命令socket路径
  "auth_token": "suricata-api-token",            // API认证令牌
  "log_path": "./suricata-api.log",              // API服务日志路径
  "alert_cache_size": 1000,                      // 告警缓存大小
  "stat_interval": 60                            // 统计数据收集间隔(秒)
}
```

## API接口说明

### 认证

除了健康检查接口外，所有API请求都需要在HTTP头中包含认证令牌：

```
X-Auth-Token: suricata-api-token
```

### 接口列表

#### 健康检查

```
GET /api/health
```

#### 获取服务状态

```
GET /api/status
```

#### 获取节点信息

```
GET /api/node
```

#### 获取告警列表

```
GET /api/alerts?limit=100&offset=0&sid=1000&category=web-attack&src_ip=192.168.1.1
```

#### 获取最近告警

```
GET /api/alerts/recent?limit=10
```

#### 获取统计数据

```
GET /api/stats?start_time=2023-01-01T00:00:00Z&end_time=2023-01-02T00:00:00Z
```

#### 获取最近统计数据

```
GET /api/stats/recent?limit=60
```

#### 获取规则列表

```
GET /api/rules
```

#### 更新规则状态

```
POST /api/rules
Content-Type: application/json

{
  "sid": 1000001,
  "enabled": true
}
```

#### 获取配置

```
GET /api/config
```

#### 更新配置

```
POST /api/config
Content-Type: application/json

{
  "settings": {
    "detect-engine": {
      "profile": "high"
    }
  }
}
```

#### 重启服务

```
POST /api/restart
```

## 与后端集成

后端系统可以通过以下方式与API服务集成：

1. 定期轮询节点状态和告警数据
2. 根据需要更新规则状态和配置
3. 将获取的数据存储到数据库或Elasticsearch中

## 注意事项

- 当前版本使用模拟数据，实际部署时需要修改相关代码以连接真实的Suricata服务
- 生产环境中建议启用HTTPS和更强的认证机制
- 根据实际需求调整缓存大小和统计间隔