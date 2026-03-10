#!/bin/bash

# 检查是否为 root 用户
if [ "$EUID" -ne 0 ]; then
    echo "❌ 错误: 此脚本需要 root 权限运行"
    echo "请使用: sudo ./restart-local.sh"
    exit 1
fi

echo "=========================================="
echo "  OpenVPN 管理后台 - 本地重启脚本"
echo "=========================================="
echo ""

# 停止现有进程
echo "🛑 停止现有服务..."
if [ -f ~/.ovpn-admin-backend.pid ]; then
    kill $(cat ~/.ovpn-admin-backend.pid) 2>/dev/null && echo "  后端已停止"
fi
if [ -f ~/.ovpn-admin-frontend.pid ]; then
    kill $(cat ~/.ovpn-admin-frontend.pid) 2>/dev/null && echo "  前端已停止"
fi
pkill -f "backend/ovpn-admin" 2>/dev/null
pkill -f "vite" 2>/dev/null
sleep 2

echo ""
echo "🚀 启动服务..."
exec ./start-local.sh
