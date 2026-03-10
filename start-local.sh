#!/bin/bash

# 检查是否为 root 用户
if [ "$EUID" -ne 0 ]; then
    echo "❌ 错误: 此脚本需要 root 权限运行"
    echo "请使用: sudo ./start-local.sh"
    exit 1
fi

echo "=========================================="
echo "  OpenVPN 管理后台 - 本地启动脚本"
echo "=========================================="
echo ""

# 检查后端可执行文件
if [ ! -f "backend/ovpn-admin" ]; then
    echo "❌ 后端可执行文件不存在,正在编译..."
    cd backend && go build -o ovpn-admin ./cmd/server && cd ..
    if [ $? -ne 0 ]; then
        echo "❌ 编译失败"
        exit 1
    fi
    echo "✅ 编译成功"
fi

# 检查管理员工具
if [ ! -f "backend/init-admin" ]; then
    echo "正在编译管理员工具..."
    cd backend && go build -o init-admin ./cmd/init-admin && cd ..
fi

# 初始化管理员账号
if [ ! -f "backend/ovpn_admin.db" ]; then
    echo ""
    echo "🔧 首次运行,正在创建默认管理员账号..."
    cd backend && ./init-admin && cd ..
    echo ""
fi

# 启动后端
echo "🚀 启动后端服务..."
(cd backend && ./ovpn-admin) &
BACKEND_PID=$!

sleep 2

# 检查后端是否启动成功
if ps -p $BACKEND_PID > /dev/null; then
    echo "✅ 后端服务启动成功 (PID: $BACKEND_PID)"
else
    echo "❌ 后端服务启动失败"
    exit 1
fi

# 检查前端依赖
if [ ! -d "frontend/node_modules" ]; then
    echo ""
    echo "📦 安装前端依赖..."
    (cd frontend && npm install)
fi

# 启动前端
echo ""
echo "🚀 启动前端服务..."
(cd frontend && npm run dev) &
FRONTEND_PID=$!

sleep 3

echo ""
echo "=========================================="
echo "  服务已启动"
echo "=========================================="
echo ""
echo "停止服务:"
echo "  kill $BACKEND_PID $FRONTEND_PID"
echo "  或: kill \$(cat ~/.ovpn-admin-backend.pid) \$(cat ~/.ovpn-admin-frontend.pid)"
echo ""
echo "查看日志:"
echo "  tail -f backend/ovpn-admin.log"
echo ""

# 保存 PID 到文件
echo $BACKEND_PID > ~/.ovpn-admin-backend.pid
echo $FRONTEND_PID > ~/.ovpn-admin-frontend.pid

# 等待进程
wait
