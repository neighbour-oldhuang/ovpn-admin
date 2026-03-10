# K8s 部署指南

## 前置条件

- K8s 集群 (v1.20+)
- kubectl 已配置
- 有权限创建 Namespace、Deployment、Service、RBAC 等资源

## 部署步骤

### 1. 创建 Namespace

```bash
kubectl create namespace ovpn-admin
```

### 2. 创建 RBAC 权限

Operator 需要权限管理 K8s 资源：

```bash
kubectl apply -f k8s-deploy/rbac.yaml
```

### 3. 创建 ConfigMap (配置文件)

```bash
kubectl create configmap ovpn-admin-config \
  --from-file=config.yaml=backend/config.yaml \
  -n ovpn-admin
```

### 4. 部署数据库 (必需)

**⚠️ K8s 部署仅支持 PostgreSQL，不支持 SQLite**

部署 PostgreSQL:

```bash
kubectl apply -f k8s-deploy/postgres.yaml
```

或使用外部 PostgreSQL 数据库，在 config.yaml 中配置连接信息。

### 5. 部署 Operator

```bash
kubectl apply -f k8s-deploy/operator.yaml
```

### 6. 部署前端 (可选)

```bash
kubectl apply -f k8s-deploy/frontend.yaml
```

### 7. 验证部署

```bash
# 检查 Pod 状态
kubectl get pods -n ovpn-admin

# 检查日志
kubectl logs -f deployment/ovpn-admin-operator -n ovpn-admin

# 访问服务
kubectl port-forward svc/ovpn-admin-operator 8080:8080 -n ovpn-admin
```

## 访问 Web UI

```bash
# 本地访问
kubectl port-forward svc/ovpn-admin-frontend 3000:80 -n ovpn-admin

# 浏览器打开
http://localhost:3000
```

默认账号: `admin` / `admin123`

## 创建第一个 OpenVPN 服务

通过 Web UI 或 API:

```bash
curl -X POST http://localhost:8080/api/k8s-servers \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "vpn-prod",
    "namespace": "vpn-prod",
    "protocol": "udp",
    "replicas": 2,
    "dns": ["8.8.8.8", "8.8.4.4"],
    "cipher": "AES-256-GCM",
    "auth": "SHA256",
    "max_clients": 100,
    "service_type": "LoadBalancer",
    "ca_expire_days": 3650
  }'
```

## 配置说明

### config.yaml

```yaml
server:
  host: 0.0.0.0
  port: 8080

database:
  type: postgres  # K8s 部署必须使用 postgres
  dsn: "host=postgres-service port=5432 user=ovpn password=ovpn123 dbname=ovpn_admin sslmode=disable"

openvpn:
  management_port_start: 7505
  config_dir: /etc/openvpn
  easy_rsa_dir: /usr/share/easy-rsa

security:
  jwt_secret: "change-me-in-production"
  session_timeout: 24h

k8s:
  enabled: true
  kubeconfig: ""  # 留空使用 in-cluster config
```

## 生产环境建议

1. **使用 PostgreSQL**: K8s 部署强制要求 PostgreSQL（不支持 SQLite）
   - 可以使用集群内 PostgreSQL 或外部托管数据库
   - 建议使用云厂商托管数据库服务（如 AWS RDS、GCP Cloud SQL）
2. **配置 Ingress**: 暴露 Web UI
3. **启用 TLS**: 配置证书
4. **资源限制**: 设置 CPU/Memory limits
5. **持久化存储**: PostgreSQL 使用 PVC 存储数据
6. **高可用**: Operator 多副本 + PostgreSQL 主从复制

## 故障排查

```bash
# 查看 Operator 日志
kubectl logs -f deployment/ovpn-admin-operator -n ovpn-admin

# 查看 OpenVPN Pod 日志
kubectl logs -f openvpn-vpn-prod-0 -n vpn-prod

# 查看事件
kubectl get events -n ovpn-admin --sort-by='.lastTimestamp'

# 检查 RBAC 权限
kubectl auth can-i create statefulsets --as=system:serviceaccount:ovpn-admin:ovpn-admin
```

## 卸载

```bash
# 删除所有 OpenVPN 服务实例
kubectl delete namespace vpn-prod

# 删除 Operator
kubectl delete -f k8s-deploy/operator.yaml
kubectl delete -f k8s-deploy/rbac.yaml
kubectl delete namespace ovpn-admin
```
