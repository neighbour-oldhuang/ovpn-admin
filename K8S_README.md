# K8s OpenVPN 服务管理

## 功能概述

本系统支持在 Kubernetes 环境中部署和管理 OpenVPN 服务实例，作为 Operator 角色运行。

**⚠️ 重要**: K8s 部署模式仅支持 PostgreSQL 数据库，不支持 SQLite。

## 核心特性

### 1. 自动资源分配

- **子网分配**: 自动分配 /26 (255.255.255.192) 掩码的子网，从 10.8.0.0/26 开始
  - 每个实例分配 64 个 IP 地址
  - 最多支持 1024 个实例
  - 自动避免子网冲突

- **端口分配**:
  - 管理端口: 从 7505 开始自动分配
  - 服务端口: 从 31194 开始自动分配
  - 自动记录和释放

### 2. PKI 证书管理

所有证书和密钥存储在数据库中，包括：
- CA 证书和私钥
- 服务端证书和私钥
- DH 参数
- TLS-Auth 密钥
- CRL (证书吊销列表)

Pod 启动时通过 init 容器从数据库读取证书写入文件系统。

### 3. K8s 资源管理

每个 OpenVPN 服务实例包含：
- **Namespace**: 每个实例必须指定唯一的 namespace
- **StatefulSet**: 使用主机网络模式
- **ConfigMap**: 存储证书和配置文件
- **Service**: 支持 LoadBalancer 或 NodePort 类型
  - 自定义 annotations 和 labels
  - 会话粘性 (sessionAffinity: ClientIP)

### 4. 状态监控

- 周期性收集所有 Pod 实例的状态
- 通过 Management 接口获取在线客户端信息
- 状态缓存在内存中，快速查询
- 支持按 StatefulSet 聚合展示

### 5. 弹性伸缩

- 支持动态调整副本数 (replicas)
- 自动更新 StatefulSet 配置
- 保持服务高可用

## 配置说明

### 后端配置 (config.yaml)

```yaml
database:
  type: postgres  # K8s 模式必须使用 postgres
  dsn: "host=postgres-service port=5432 user=ovpn password=ovpn123 dbname=ovpn_admin sslmode=disable"

k8s:
  enabled: true           # 启用 K8s 功能
  kubeconfig: ""          # 留空使用 in-cluster config
```

**注意**: 当 `k8s.enabled: true` 时，系统会强制检查数据库类型，如果不是 `postgres` 则启动失败。

### API 端点

```
POST   /api/k8s-servers              # 创建服务
GET    /api/k8s-servers              # 列表
GET    /api/k8s-servers/:id          # 详情
DELETE /api/k8s-servers/:id          # 删除
GET    /api/k8s-servers/:id/status   # 状态
POST   /api/k8s-servers/:id/scale    # 扩缩容
```

## 使用流程

### 1. 创建服务

```json
{
  "name": "vpn-prod",
  "namespace": "vpn-prod",
  "protocol": "udp",
  "replicas": 2,
  "dns": ["8.8.8.8", "8.8.4.4"],
  "cipher": "AES-256-GCM",
  "auth": "SHA256",
  "max_clients": 100,
  "service_type": "LoadBalancer",
  "service_annotations": {
    "service.beta.kubernetes.io/aws-load-balancer-type": "nlb"
  },
  "service_labels": {
    "app": "openvpn",
    "env": "prod"
  }
}
```

系统会自动：
1. 分配子网 (如 10.8.0.0/26)
2. 分配管理端口 (如 7505)
3. 分配服务端口 (如 31194)
4. 生成 PKI 证书
5. 创建 K8s 资源

### 2. 查看状态

```bash
GET /api/k8s-servers/1/status
```

返回：
```json
{
  "pods": [
    {
      "name": "vpn-prod-0",
      "status": "Running",
      "online_clients": 15
    },
    {
      "name": "vpn-prod-1",
      "status": "Running",
      "online_clients": 12
    }
  ],
  "total_clients": 27,
  "updated_at": "2026-03-04T14:00:00Z"
}
```

### 3. 扩缩容

```bash
POST /api/k8s-servers/1/scale
{
  "replicas": 3
}
```

## Pod 初始化脚本

Pod 启动时需要执行初始化脚本：

```bash
#!/bin/bash
# 从 API 获取证书
SERVER_ID=${SERVER_ID}
API_URL=${API_URL}

# 获取证书内容
curl -s ${API_URL}/api/k8s-servers/${SERVER_ID}/certs | jq -r '.ca_cert' > /etc/openvpn/pki/ca.crt
curl -s ${API_URL}/api/k8s-servers/${SERVER_ID}/certs | jq -r '.server_cert' > /etc/openvpn/pki/server.crt
curl -s ${API_URL}/api/k8s-servers/${SERVER_ID}/certs | jq -r '.server_key' > /etc/openvpn/pki/server.key
curl -s ${API_URL}/api/k8s-servers/${SERVER_ID}/certs | jq -r '.dh_params' > /etc/openvpn/pki/dh.pem
curl -s ${API_URL}/api/k8s-servers/${SERVER_ID}/certs | jq -r '.tls_auth_key' > /etc/openvpn/ta.key

# 申请管理端口
MGMT_PORT=$(curl -s ${API_URL}/api/k8s-servers/${SERVER_ID}/mgmt-port)

# 启动 OpenVPN
openvpn --config /etc/openvpn/server.conf --management 0.0.0.0 ${MGMT_PORT}
```

## 注意事项

1. **Namespace 唯一性**: 每个服务实例必须使用唯一的 namespace
2. **主机网络**: Pod 使用 hostNetwork: true
3. **端口冲突**: 系统自动管理端口分配，避免冲突
4. **证书安全**: 证书存储在数据库中，通过 API 安全传输
5. **会话粘性**: Service 配置 sessionAffinity: ClientIP 确保客户端连接稳定

## TODO

当前实现为框架代码，需要完善：

1. ✅ 数据模型和资源分配逻辑
2. ✅ API 接口
3. ✅ 前端页面
4. ⏳ K8s 资源创建 (需要 client-go)
5. ⏳ Pod 状态收集
6. ⏳ 证书 API 端点
7. ⏳ 完整的 StatefulSet/Service YAML 模板

## 依赖

需要添加 K8s 客户端库：

```bash
go get k8s.io/client-go@v0.28.0
go get k8s.io/apimachinery@v0.28.0
```

## 部署

作为 Operator 部署在 K8s 集群中：

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: ovpn-admin-operator
spec:
  replicas: 1
  template:
    spec:
      serviceAccountName: ovpn-admin
      containers:
      - name: operator
        image: ovpn-admin:latest
        env:
        - name: K8S_ENABLED
          value: "true"
```

需要配置 RBAC 权限访问 K8s API。


镜像打包仓库使用 cir-p-main.erp.cn/devops/
