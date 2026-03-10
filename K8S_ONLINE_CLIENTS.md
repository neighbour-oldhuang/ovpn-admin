# K8s 在线客户端管理功能

## 功能说明

K8s 环境下的 OpenVPN 服务器支持实时获取和管理在线客户端，operator 会自动从各个 Pod 的 management 接口拉取客户端信息。

## 实现原理

1. **多 Pod 并发查询**：operator 并发连接到所有运行中的 OpenVPN Pod
2. **Management 接口**：通过 OpenVPN Management Interface 获取实时状态
3. **数据聚合**：汇总所有 Pod 的在线客户端信息
4. **Pod 标识**：每个客户端记录包含所在 Pod 的名称和 IP

## API 接口

### 获取在线客户端

```http
GET /api/k8s-servers/:id/online-clients
Authorization: Bearer <token>
```

**响应示例**：
```json
{
  "data": [
    {
      "common_name": "client1",
      "real_address": "192.168.1.100:54321",
      "virtual_address": "10.8.0.2",
      "bytes_received": "1024000",
      "bytes_sent": "2048000",
      "connected_since": "2026-03-06 14:30:00",
      "pod_name": "openvpn-myserver-0",
      "pod_ip": "10.244.1.5"
    }
  ]
}
```

### 强制断开客户端

```http
POST /api/k8s-servers/:id/kick/:username
Authorization: Bearer <token>
```

**说明**：
- 会尝试从所有 Pod 中查找并断开指定客户端
- 只要有一个 Pod 成功断开即返回成功

## 前端集成

前端的"在线客户端"标签页会自动调用此接口，显示：
- 客户端名称
- 真实 IP 地址
- 虚拟 IP 地址
- 流量统计
- 连接时间
- 所在 Pod（K8s 特有）

## 性能考虑

- 使用 goroutine 并发查询所有 Pod，响应时间约等于单个 Pod 的查询时间
- Management 接口连接超时设置为 5 秒
- 如果某个 Pod 无法连接，不会影响其他 Pod 的查询结果

## 注意事项

1. **Management 端口**：确保 Pod 的 management 端口可以从 operator 访问
2. **网络策略**：如果使用了 NetworkPolicy，需要允许 operator 访问 Pod IP
3. **Pod 重启**：Pod 重启后客户端需要重新连接，在线列表会自动更新
