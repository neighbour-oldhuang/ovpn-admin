# 在线客户端 500 错误修复

## 问题描述
访问 K8s 服务器的在线客户端时报错：
```
GET http://192.168.6.166:30080/api/servers/12/online-clients
Status: 500 Internal Server Error
```

**错误原因**：前端错误地调用了 `/api/servers/:id/online-clients`（普通服务器 API），而不是 `/api/k8s-servers/:id/online-clients`（K8s 服务器 API）。

## 根本原因
`frontend/src/views/Clients.vue` 组件从 URL 参数 `server_type` 获取服务器类型，默认值为 `'local'`。当页面刷新或直接访问时，如果 URL 中缺少 `server_type=k8s` 参数，会使用错误的 API 端点。

## 修复内容
在 `frontend/src/views/Clients.vue` 中添加了自动服务器类型检测：

1. **添加 `detectServerType()` 函数**：
   - 页面加载时尝试调用 `/api/k8s-servers/:id`
   - 成功 → 设置为 K8s 服务器
   - 失败 → 设置为普通服务器

2. **将 `serverType` 改为响应式变量**：
   ```typescript
   // 修改前
   const serverType = (route.query.server_type as string) || 'local'
   
   // 修改后
   const serverType = ref((route.query.server_type as string) || 'local')
   ```

3. **更新所有引用**：
   - `serverType` → `serverType.value`（共 9 处）

4. **在组件挂载时先检测类型**：
   ```typescript
   onMounted(async () => {
     await detectServerType()
     loadClients()
   })
   ```

## 应用修复

### 方法 1: 重新构建前端（已完成）
```bash
cd frontend
npm run build
```

### 方法 2: 如果使用 Docker/K8s 部署
需要重新构建并推送前端镜像：

```bash
# 构建前端镜像
cd frontend
docker build -t your-registry/ovpn-admin-frontend:latest .
docker push your-registry/ovpn-admin-frontend:latest

# 重启前端 Pod（K8s）
kubectl rollout restart deployment ovpn-admin-frontend

# 或重启 Docker 容器
docker-compose restart frontend
```

### 方法 3: 如果使用本地开发模式
```bash
cd frontend
npm run dev
```
前端会自动热重载，无需重启。

## 验证修复

1. 访问 K8s 服务器列表页面
2. 点击任意服务器的"客户端"按钮
3. 切换到"在线客户端"标签页
4. 应该能正常显示在线客户端列表

**预期行为**：
- 不再报 500 错误
- 正确调用 `/api/k8s-servers/:id/online-clients`
- 显示所有 Pod 的在线客户端信息

## 可能的其他问题

如果修复后仍然报错，检查以下内容：

### 1. 后端日志
```bash
# K8s 部署
kubectl logs -l app=ovpn-admin --tail=100

# Docker 部署
docker logs ovpn-admin-backend
```

### 2. OpenVPN Management 接口连接
确保后端能访问 OpenVPN Pod 的 management 端口：
```bash
# 从后端 Pod 测试连接
kubectl exec -it <backend-pod> -- nc -zv <openvpn-pod-ip> <mgmt-port>
```

### 3. NetworkPolicy
如果使用了 K8s NetworkPolicy，确保允许后端访问 OpenVPN Pod：
```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-backend-to-openvpn
spec:
  podSelector:
    matchLabels:
      app: openvpn
  ingress:
  - from:
    - podSelector:
        matchLabels:
          app: ovpn-admin
    ports:
    - protocol: TCP
      port: 7505  # management 端口
```

### 4. Pod 状态
确保 OpenVPN Pod 正在运行：
```bash
kubectl get pods -l app=openvpn
```

## 技术细节

### API 路由差异
- **普通服务器**：`/api/servers/:id/online-clients`
  - 连接到本地 Docker 容器的 management 接口
  
- **K8s 服务器**：`/api/k8s-servers/:id/online-clients`
  - 并发连接到所有 OpenVPN Pod 的 management 接口
  - 聚合所有 Pod 的在线客户端信息

### 自动检测逻辑
```typescript
const detectServerType = async () => {
  if (route.query.server_type) return // URL 已指定类型
  
  try {
    const token = localStorage.getItem('token')
    await axios.get(`/api/k8s-servers/${serverId}`, {
      headers: { Authorization: `Bearer ${token}` }
    })
    serverType.value = 'k8s'
    createForm.k8s_server_id = serverId
    createForm.server_id = 0
  } catch {
    serverType.value = 'local'
    createForm.server_id = serverId
    createForm.k8s_server_id = undefined
  }
}
```

## 相关文件
- `frontend/src/views/Clients.vue` - 主要修改文件
- `backend/internal/api/k8s_handlers.go` - K8s API 处理器
- `backend/internal/service/k8s_server.go` - K8s 服务器服务层
- `backend/internal/openvpn/management.go` - OpenVPN Management 客户端

## 修复日期
2026-03-09
