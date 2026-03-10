#!/bin/bash

# host 网络模式下，ip_forward 由宿主机设置，忽略错误
echo 1 > /proc/sys/net/ipv4/ip_forward 2>/dev/null || true

# 检查 tun 设备（由 --device 挂载，无需创建）
if [ ! -c /dev/net/tun ]; then
    echo "Warning: /dev/net/tun not found"
fi

# 检查配置文件是否存在
if [ ! -f /etc/openvpn/config/server.conf ]; then
    echo "OpenVPN config not found, waiting for initialization..."
    sleep infinity
fi

exec openvpn --config /etc/openvpn/config/server.conf
