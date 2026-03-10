#!/bin/bash
# 部署前依赖检查脚本

set -e

echo "=== OpenVPN 管理后台 - 依赖检查 ==="
echo ""

# 检查容器运行时
echo "检查容器运行时..."
if command -v docker &> /dev/null; then
    echo "✅ Docker: $(docker --version)"
elif command -v podman &> /dev/null; then
    echo "✅ Podman: $(podman --version)"
else
    echo "❌ 未找到 Docker 或 Podman"
    echo "   安装方法: https://docs.docker.com/get-docker/"
    exit 1
fi

# 检查 easy-rsa
echo ""
echo "检查 easy-rsa..."
if [ -f /usr/share/easy-rsa/easyrsa ]; then
    echo "✅ easy-rsa: /usr/share/easy-rsa/easyrsa"
elif command -v easyrsa &> /dev/null; then
    echo "✅ easy-rsa: $(which easyrsa)"
else
    echo "❌ 未找到 easy-rsa"
    echo ""
    echo "安装方法:"
    echo "  Debian/Ubuntu: sudo apt-get install easy-rsa"
    echo "  CentOS/RHEL:   sudo yum install easy-rsa"
    echo "  Arch Linux:    sudo pacman -S easy-rsa"
    echo "  macOS:         brew install easy-rsa"
    exit 1
fi

# 检查 Go (开发环境)
echo ""
echo "检查 Go (可选，仅开发需要)..."
if command -v go &> /dev/null; then
    echo "✅ Go: $(go version)"
else
    echo "⚠️  未找到 Go (生产环境不需要)"
fi

# 检查 Node.js (开发环境)
echo ""
echo "检查 Node.js (可选，仅开发需要)..."
if command -v node &> /dev/null; then
    echo "✅ Node.js: $(node --version)"
    echo "✅ npm: $(npm --version)"
else
    echo "⚠️  未找到 Node.js (生产环境不需要)"
fi

echo ""
echo "=== 依赖检查完成 ==="
echo ""
echo "下一步:"
echo "  1. 启动服务: docker-compose up -d"
echo "  2. 初始化管理员: docker-compose exec backend ./init-admin"
echo "  3. 访问: http://localhost"
echo "  4. 默认账号: admin / admin123"
