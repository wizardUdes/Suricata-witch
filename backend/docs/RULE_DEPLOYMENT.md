# 规则下发功能说明

## 概述

规则下发功能允许将Suricata规则从后端管理系统下发到指定的监控节点，实现规则的统一管理和分发。

## 功能特性

- 支持下发指定规则到指定节点
- 支持按分类下发规则
- 支持下发所有启用规则
- 同步下发，确保执行顺序和错误处理
- 详细的部署结果反馈
- 支持强制同步模式

## API接口

### 规则下发接口

**POST** `/api/v1/rules/deploy`

#### 请求参数

```json
{
  "node_ids": ["node-id-1", "node-id-2"],  // 目标节点ID列表（必需）
  "rule_ids": ["rule-id-1", "rule-id-2"],  // 指定规则ID列表（可选）
  "category": "malware",                    // 规则分类（可选）
  "force_sync": true                        // 是否强制同步（可选，默认false）
}
```

#### 参数说明

- `node_ids`: 必需，目标节点ID列表
- `rule_ids`: 可选，指定要下发的规则ID列表。如果不提供，则根据其他参数确定
- `category`: 可选，规则分类名称。如果提供，将下发该分类下的所有启用规则
- `force_sync`: 可选，是否强制同步。如果为true，将强制重载Suricata配置

#### 响应示例

```json
{
  "code": 200,
  "message": "规则下发成功",
  "data": {
    "message": "规则下发完成",
    "total_nodes": 2,
    "total_rules": 150,
    "success_count": 2,
    "failed_count": 0,
    "deploy_details": {
      "node-id-1": {
        "node_id": "node-id-1",
        "node_name": "Node-1",
        "node_ip": "192.168.1.100",
        "success": true,
        "message": "规则下发成功"
      },
      "node-id-2": {
        "node_id": "node-id-2",
        "node_name": "Node-2",
        "node_ip": "192.168.1.101",
        "success": true,
        "message": "规则下发成功"
      }
    },
    "deployed_at": "2024-01-01T12:00:00Z",
    "operator": "user-id"
  }
}
```

## 配置说明

### 节点通信配置

在 `config.yaml` 中配置节点通信参数：

```yaml
# 节点通信配置
nodes:
  default_auth_token: "your-auth-token-here"  # 与suricata-api通信的认证令牌
  request_timeout: 30s  # 请求超时时间
  max_retries: 3        # 最大重试次数
  retry_interval: 5s    # 重试间隔
```

### Suricata-API配置

确保suricata-api的配置文件中包含正确的认证令牌：

```json
{
  "auth_token": "your-auth-token-here",
  "port": 8080
}
```

## 使用场景

### 1. 下发指定规则

```bash
curl -X POST "http://localhost:8080/api/v1/rules/deploy" \
  -H "Authorization: Bearer <your-jwt-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "node_ids": ["node-1", "node-2"],
    "rule_ids": ["rule-1", "rule-2", "rule-3"],
    "force_sync": true
  }'
```

### 2. 按分类下发规则

```bash
curl -X POST "http://localhost:8080/api/v1/rules/deploy" \
  -H "Authorization: Bearer <your-jwt-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "node_ids": ["node-1"],
    "category": "malware",
    "force_sync": false
  }'
```

### 3. 下发所有启用规则

```bash
curl -X POST "http://localhost:8080/api/v1/rules/deploy" \
  -H "Authorization: Bearer <your-jwt-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "node_ids": ["node-1", "node-2", "node-3"]
  }'
```

## 工作原理

1. **规则收集**: 根据请求参数收集需要下发的规则
2. **节点验证**: 检查目标节点的在线状态
3. **规则构建**: 将规则内容合并为标准的.rules格式
4. **同步下发**: 通过HTTP API按顺序下发到各个节点
5. **结果收集**: 收集每个节点的下发结果
6. **状态反馈**: 返回详细的部署结果

## 注意事项

1. **节点状态**: 只有在线状态的节点才能接收规则下发
2. **认证令牌**: 确保suricata-api和backend使用相同的认证令牌
3. **网络连通**: 确保backend能够访问所有目标节点的IP和端口
4. **规则格式**: 下发的规则必须是有效的Suricata规则格式
5. **执行顺序**: 规则按节点列表顺序同步下发，确保执行的可预测性

## 错误处理

常见的错误情况：

- **节点离线**: 节点状态不是在线状态
- **网络超时**: 请求超时或网络连接失败
- **认证失败**: 认证令牌不正确
- **规则格式错误**: 规则内容格式不正确
- **节点处理失败**: 节点内部处理规则时出错

## 监控和日志

- 所有规则下发操作都会记录操作日志
- 可以通过日志查看详细的部署过程
- 支持通过API查询部署历史记录

## 扩展功能

未来可能添加的功能：

- 规则下发计划任务
- 规则版本管理
- 规则回滚功能
- 规则下发模板
- 批量规则管理 