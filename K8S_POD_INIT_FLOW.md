# StatefulSet 实例配置获取流程

## 架构概述

```
┌─────────────────┐
│   Operator      │  创建 StatefulSet
│  (ovpn-admin)   │  生成 PKI 证书
└────────┬────────┘
         │
         │ 1. 创建 StatefulSet (传递 SERVER_ID)
         ▼
┌─────────────────┐
│  StatefulSet    │
│   Pod 启动      │
└────────┬────────┘
         │
         │ 2. Init 脚本执行
         ▼
┌─────────────────────────────────────┐
│  Pod Init 脚本 (k8s-pod-init.sh)    │
│                                     │
│  ① POST /api/k8s-servers/:id/      │
│     allocate-subnet                 │
│     → 获取: network, netmask        │
│                                     │
│  ② POST /api/k8s-servers/:id/      │
│     allocate-mgmt-port              │
│     → 获取: mgmt_port               │
│                                     │
│  ③ GET /api/k8s-servers/:id/certs  │
│     → 获取: ca_cert, server_cert,  │
│              server_key, dh_params,│
│              tls_auth_key, crl     │
│                                     │
│  ④ 生成 server.conf                │
│  ⑤ 启动 OpenVPN                    │
└─────────────────────────────────────┘
```

## 详细流程

### 阶段 1: Operator 创建服务 (用户操作)

用户通过 Web UI 或 API 创建 K8s OpenVPN 服务：

```bash
POST /api/k8s-servers
{
  "name": "vpn-prod",
  "namespace": "vpn-prod",
  "protocol": "udp",
  "replicas": 2,
  ...
}
```

**Operator 执行**:
1. 创建 `K8sServerInstance` 数据库记录
2. 分配 **服务端口** (31194+) - Service 需要
3. 生成 PKI 证书存入数据库:
   - CA 证书和私钥
   - 服务端证书和私钥
   - DH 参数
   - TLS-Auth 密钥
4. 创建 K8s 资源:
   - Namespace
   - ConfigMap (存储初始化脚本)
   - StatefulSet (传递 `SERVER_ID` 环境变量)
   - Service (LoadBalancer/NodePort)

**注意**: 此时 **不分配** 子网和管理端口！

### 阶段 2: Pod 启动初始化

每个 Pod 启动时执行 `/scripts/k8s-pod-init.sh`:

#### 步骤 1: 申请子网

```bash
curl -X POST http://ovpn-admin-operator:8080/api/k8s-servers/${SERVER_ID}/allocate-subnet
```

**响应**:
```json
{
  "network": "10.8.0.0",
  "netmask": "255.255.255.192"
}
```

**Operator 逻辑**:
- 检查该服务是否已分配子网
- 如果已分配，返回现有子网（幂等性）
- 如果未分配，从 10.8.0.0/26 开始分配新子网
- 更新数据库记录

#### 步骤 2: 申请管理端口

```bash
curl -X POST http://ovpn-admin-operator:8080/api/k8s-servers/${SERVER_ID}/allocate-mgmt-port
```

**响应**:
```json
{
  "port": 7505
}
```

**Operator 逻辑**:
- 检查该服务是否已分配管理端口
- 如果已分配，返回现有端口（幂等性）
- 如果未分配，从 7505 开始分配新端口
- 更新数据库记录

#### 步骤 3: 获取证书

```bash
curl http://ovpn-admin-operator:8080/api/k8s-servers/${SERVER_ID}/certs
```

**响应**:
```json
{
  "ca_cert": "-----BEGIN CERTIFICATE-----\n...",
  "ca_key": "-----BEGIN PRIVATE KEY-----\n...",
  "server_cert": "-----BEGIN CERTIFICATE-----\n...",
  "server_key": "-----BEGIN PRIVATE KEY-----\n...",
  "dh_params": "-----BEGIN DH PARAMETERS-----\n...",
  "tls_auth_key": "-----BEGIN OpenVPN Static key V1-----\n...",
  "crl": "-----BEGIN X509 CRL-----\n..."
}
```

**写入文件**:
```bash
/etc/openvpn/pki/ca.crt
/etc/openvpn/pki/private/ca.key
/etc/openvpn/pki/issued/server.crt
/etc/openvpn/pki/private/server.key
/etc/openvpn/pki/dh.pem
/etc/openvpn/config/ta.key
/etc/openvpn/pki/crl.pem
```

#### 步骤 4: 生成配置文件

使用获取的参数生成 `/etc/openvpn/server.conf`:

```conf
port 31194
proto udp
dev tun

ca /etc/openvpn/pki/ca.crt
cert /etc/openvpn/pki/issued/server.crt
key /etc/openvpn/pki/private/server.key
dh /etc/openvpn/pki/dh.pem
tls-auth /etc/openvpn/config/ta.key 0

server 10.8.0.0 255.255.255.192
management 0.0.0.0 7505

cipher AES-256-GCM
auth SHA256
...
```

#### 步骤 5: 启动 OpenVPN

```bash
exec openvpn --config /etc/openvpn/server.conf
```

## 环境变量传递

StatefulSet 通过环境变量传递配置:

```yaml
env:
- name: SERVER_ID
  value: "123"                    # K8s 服务实例 ID
- name: OPERATOR_API
  value: "http://ovpn-admin-operator:8080"
- name: SERVICE_PORT
  value: "31194"                  # 服务端口 (预分配)
- name: PROTOCOL
  value: "udp"
- name: CIPHER
  value: "AES-256-GCM"
- name: AUTH
  value: "SHA256"
- name: MAX_CLIENTS
  value: "100"
- name: DNS_SERVERS
  value: '["8.8.8.8","8.8.4.4"]'
- name: ROUTES
  value: '["192.168.1.0 255.255.255.0"]'
```

## 资源分配策略

### 子网分配 (/26 掩码)

- 起始: 10.8.0.0/26
- 每个实例: 64 个 IP (62 个可用)
- 递增规则: 
  - 10.8.0.0/26 (0-63)
  - 10.8.0.64/26 (64-127)
  - 10.8.0.128/26 (128-191)
  - 10.8.0.192/26 (192-255)
  - 10.8.1.0/26
  - ...
- 最大实例: 1024

### 端口分配

**管理端口** (Pod 启动时申请):
- 起始: 7505
- 递增: 7506, 7507, ...
- 用途: OpenVPN Management 接口

**服务端口** (创建时预分配):
- 起始: 31194
- 递增: 31195, 31196, ...
- 用途: Service 对外暴露端口

## 幂等性保证

所有分配 API 都是幂等的:

- 如果资源已分配，返回现有值
- 如果资源未分配，分配新值
- 支持 Pod 重启后重新初始化

## 会话粘性配置

Service 配置确保客户端连接稳定:

```yaml
spec:
  sessionAffinity: ClientIP
  sessionAffinityConfig:
    clientIP:
      timeoutSeconds: 10800  # 3小时
  externalTrafficPolicy: Local  # 保持源 IP
```

## API 端点总结

| 端点 | 方法 | 用途 | 认证 |
|------|------|------|------|
| `/api/k8s-servers/:id/allocate-subnet` | POST | Pod 申请子网 | 无 |
| `/api/k8s-servers/:id/allocate-mgmt-port` | POST | Pod 申请管理端口 | 无 |
| `/api/k8s-servers/:id/certs` | GET | Pod 获取证书 | 无 |
| `/api/k8s-servers` | POST | 创建服务 | JWT |
| `/api/k8s-servers/:id/status` | GET | 查询状态 | JWT |
| `/api/k8s-servers/:id/scale` | POST | 扩缩容 | JWT |

**注意**: Pod 初始化 API 不需要认证，因为在集群内部调用。
