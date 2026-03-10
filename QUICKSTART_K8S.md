# K8s 快速部署指南

**⚠️ 重要**: K8s 部署模式仅支持 PostgreSQL 数据库，不支持 SQLite。

## 一键部署

```bash
cd k8s-deploy
./deploy.sh
```

## 手动部署步骤

### 1. 构建镜像

```bash
# 修改镜像仓库地址
vim k8s-deploy/build-images.sh
vim k8s-deploy/operator.yaml
vim k8s-deploy/frontend.yaml

# 构建并推送镜像
./k8s-deploy/build-images.sh
```

### 2. 部署到 K8s

```bash
# 创建 Namespace
kubectl create namespace ovpn-admin

# 部署 RBAC
kubectl apply -f k8s-deploy/rbac.yaml

# 部署 Operator
kubectl apply -f k8s-deploy/operator.yaml

# (必需) 部署 PostgreSQL
kubectl apply -f k8s-deploy/postgres.yaml

# 或使用外部 PostgreSQL，在 operator.yaml 中配置连接信息

# (可选) 部署前端
kubectl apply -f k8s-deploy/frontend.yaml
```

### 3. 初始化管理员

```bash
kubectl exec -it deployment/ovpn-admin-operator -n ovpn-admin -- /app/init-admin
```

### 4. 访问服务

```bash
# 端口转发
kubectl port-forward svc/ovpn-admin-operator 8080:8080 -n ovpn-admin
kubectl port-forward svc/ovpn-admin-frontend 3000:80 -n ovpn-admin

# 浏览器访问
http://localhost:3000
```

## 创建 OpenVPN 服务

### 通过 Web UI

1. 登录 http://localhost:3000
2. 点击 "服务管理(K8s)"
3. 点击 "创建服务"
4. 填写配置并提交

### 通过 API

```bash
# 获取 Token
TOKEN=$(curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}' | jq -r '.token')

# 创建服务
curl -X POST http://localhost:8080/api/k8s-servers \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "vpn-prod",
    "namespace": "vpn-prod",
    "protocol": "udp",
    "replicas": 2,
    "dns": ["8.8.8.8", "8.8.4.4"],
    "routes": [],
    "cipher": "AES-256-GCM",
    "auth": "SHA256",
    "compression": "",
    "max_clients": 100,
    "tls_version_min": "1.2",
    "redirect_gateway": false,
    "client_to_client": false,
    "duplicate_cn": false,
    "service_type": "LoadBalancer",
    "service_annotations": {},
    "service_labels": {},
    "ca_expire_days": 3650
  }'
```

## 验证部署

```bash
# 查看 Operator 状态
kubectl get pods -n ovpn-admin

# 查看 OpenVPN 服务
kubectl get pods -n vpn-prod

# 查看 Service
kubectl get svc -n vpn-prod

# 查看日志
kubectl logs -f openvpn-vpn-prod-0 -n vpn-prod
```

## 配置说明

### 使用 PostgreSQL (必需)

K8s 部署必须使用 PostgreSQL。修改 `k8s-deploy/operator.yaml` 中的配置:

```yaml
database:
  type: postgres  # 必须是 postgres
  dsn: "host=postgres port=5432 user=ovpn_admin password=xxx dbname=ovpn_admin sslmode=disable"
```

使用外部 PostgreSQL 数据库示例:

```yaml
database:
  type: postgres
  dsn: "host=your-db-host.com port=5432 user=ovpn_admin password=xxx dbname=ovpn_admin sslmode=require"
```

### 配置 Ingress

修改 `k8s-deploy/frontend.yaml` 中的域名:

```yaml
spec:
  rules:
  - host: ovpn-admin.your-domain.com
```

### 资源限制

根据实际情况调整 `resources`:

```yaml
resources:
  requests:
    cpu: 200m
    memory: 256Mi
  limits:
    cpu: 1000m
    memory: 1Gi
```

## 故障排查

```bash
# Operator 日志
kubectl logs -f deployment/ovpn-admin-operator -n ovpn-admin

# OpenVPN Pod 日志
kubectl logs -f openvpn-vpn-prod-0 -n vpn-prod

# 查看事件
kubectl get events -n ovpn-admin --sort-by='.lastTimestamp'

# 检查 RBAC
kubectl auth can-i create statefulsets \
  --as=system:serviceaccount:ovpn-admin:ovpn-admin

# 进入容器调试
kubectl exec -it deployment/ovpn-admin-operator -n ovpn-admin -- sh
```

## 卸载

```bash
# 删除所有 OpenVPN 服务
kubectl delete namespace vpn-prod

# 删除 Operator
kubectl delete -f k8s-deploy/operator.yaml
kubectl delete -f k8s-deploy/frontend.yaml
kubectl delete -f k8s-deploy/postgres.yaml
kubectl delete -f k8s-deploy/rbac.yaml

# 删除 Namespace
kubectl delete namespace ovpn-admin
```

## 生产环境建议

1. **使用外部 PostgreSQL**: 使用云厂商托管数据库（AWS RDS、GCP Cloud SQL 等），配置主从复制和自动备份
2. **配置 Ingress**: 使用域名访问，配置 TLS 证书
3. **资源限制**: 根据负载设置合理的 CPU/Memory limits
4. **持久化存储**: 使用高性能 StorageClass
5. **高可用**: Operator 多副本 + 反亲和性
6. **监控告警**: 集成 Prometheus + Grafana
7. **日志收集**: 集成 ELK/Loki
8. **备份策略**: 定期备份数据库和证书
9. **安全加固**: 
   - 修改默认密码
   - 配置网络策略
   - 启用 Pod Security Policy
10. **镜像安全**: 定期更新基础镜像，扫描漏洞
