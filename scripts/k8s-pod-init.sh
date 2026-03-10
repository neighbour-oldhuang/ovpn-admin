#!/bin/bash
set -e

# 环境变量
# SERVER_ID: K8s 服务实例 ID (由 StatefulSet 通过 env 传入)
# OPERATOR_API: Operator API 地址 (如 http://ovpn-admin-operator:8080)

echo "==> OpenVPN Pod 初始化脚本"
echo "Server ID: ${SERVER_ID}"
echo "Operator API: ${OPERATOR_API}"

# 1. 申请子网
echo "==> 申请子网..."
SUBNET_RESPONSE=$(curl -s -X POST "${OPERATOR_API}/api/k8s-servers/${SERVER_ID}/allocate-subnet")
NETWORK=$(echo $SUBNET_RESPONSE | jq -r '.network')
NETMASK=$(echo $SUBNET_RESPONSE | jq -r '.netmask')
echo "分配的子网: ${NETWORK}/${NETMASK}"

# 2. 申请管理端口
echo "==> 申请管理端口..."
PORT_RESPONSE=$(curl -s -X POST "${OPERATOR_API}/api/k8s-servers/${SERVER_ID}/allocate-mgmt-port")
MGMT_PORT=$(echo $PORT_RESPONSE | jq -r '.port')
echo "分配的管理端口: ${MGMT_PORT}"

# 3. 获取证书
echo "==> 获取证书..."
CERTS_RESPONSE=$(curl -s "${OPERATOR_API}/api/k8s-servers/${SERVER_ID}/certs")

# 创建目录
mkdir -p /etc/openvpn/pki/issued
mkdir -p /etc/openvpn/pki/private
mkdir -p /etc/openvpn/config
mkdir -p /etc/openvpn/ccd
mkdir -p /etc/openvpn/log

# 写入证书
echo "$CERTS_RESPONSE" | jq -r '.ca_cert' > /etc/openvpn/pki/ca.crt
echo "$CERTS_RESPONSE" | jq -r '.ca_key' > /etc/openvpn/pki/private/ca.key
echo "$CERTS_RESPONSE" | jq -r '.server_cert' > /etc/openvpn/pki/issued/server.crt
echo "$CERTS_RESPONSE" | jq -r '.server_key' > /etc/openvpn/pki/private/server.key
echo "$CERTS_RESPONSE" | jq -r '.dh_params' > /etc/openvpn/pki/dh.pem
echo "$CERTS_RESPONSE" | jq -r '.tls_auth_key' > /etc/openvpn/config/ta.key
echo "$CERTS_RESPONSE" | jq -r '.crl' > /etc/openvpn/pki/crl.pem

# 设置权限
chmod 600 /etc/openvpn/pki/private/*
chmod 600 /etc/openvpn/config/ta.key

# 4. 生成 OpenVPN 配置文件
echo "==> 生成配置文件..."
cat > /etc/openvpn/server.conf <<EOF
# 基本配置
port ${SERVICE_PORT:-1194}
proto ${PROTOCOL:-udp}
dev tun

# 证书和密钥
ca /etc/openvpn/pki/ca.crt
cert /etc/openvpn/pki/issued/server.crt
key /etc/openvpn/pki/private/server.key
dh /etc/openvpn/pki/dh.pem
tls-auth /etc/openvpn/config/ta.key 0
crl-verify /etc/openvpn/pki/crl.pem

# 网络配置
server ${NETWORK} ${NETMASK}
topology subnet

# 客户端配置目录
client-config-dir /etc/openvpn/ccd

# 管理接口
management 0.0.0.0 ${MGMT_PORT}

# 日志
status /etc/openvpn/log/status.log
log-append /etc/openvpn/log/openvpn.log
verb 3

# 性能优化
keepalive 10 120
persist-key
persist-tun
user nobody
group nogroup

# 加密配置
cipher ${CIPHER:-AES-256-GCM}
auth ${AUTH:-SHA256}
tls-version-min ${TLS_VERSION_MIN:-1.2}

# 其他配置
max-clients ${MAX_CLIENTS:-100}
EOF

# 添加 DNS 配置
if [ -n "${DNS_SERVERS}" ]; then
    echo "$DNS_SERVERS" | jq -r '.[]' | while read dns; do
        echo "push \"dhcp-option DNS $dns\"" >> /etc/openvpn/server.conf
    done
fi

# 添加路由配置
if [ -n "${ROUTES}" ]; then
    echo "$ROUTES" | jq -r '.[]' | while read route; do
        echo "push \"route $route\"" >> /etc/openvpn/server.conf
    done
fi

# 网关重定向
if [ "${REDIRECT_GATEWAY}" = "true" ]; then
    echo "push \"redirect-gateway def1\"" >> /etc/openvpn/server.conf
fi

# 客户端间通信
if [ "${CLIENT_TO_CLIENT}" = "true" ]; then
    echo "client-to-client" >> /etc/openvpn/server.conf
fi

# 允许证书重复连接
if [ "${DUPLICATE_CN}" = "true" ]; then
    echo "duplicate-cn" >> /etc/openvpn/server.conf
fi

echo "==> 配置完成"
echo "网络: ${NETWORK}/${NETMASK}"
echo "管理端口: ${MGMT_PORT}"
echo "服务端口: ${SERVICE_PORT:-1194}"

# 5. 启动 OpenVPN
echo "==> 启动 OpenVPN..."
exec openvpn --config /etc/openvpn/server.conf
