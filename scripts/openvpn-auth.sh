#!/bin/bash
# OpenVPN 认证包装脚本
# via-file 方式: $1 是包含用户名和密码的临时文件

CRED_FILE="$1"

if [ ! -f "$CRED_FILE" ]; then
    echo "$(date '+%Y-%m-%d %H:%M:%S') - No credential file" >> /tmp/openvpn-auth.log
    exit 1
fi

# 读取用户名和密码
USERNAME=$(head -n 1 "$CRED_FILE")
PASSWORD=$(tail -n 1 "$CRED_FILE")

# 通过环境变量传递给 Python 脚本
export username="$USERNAME"
export password="$PASSWORD"
export OVPN_DB_PATH="/app/ovpn_admin.db"

# 调用 Python 认证脚本
/usr/bin/python3 /app/scripts/openvpn-auth.py
