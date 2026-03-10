#!/bin/bash
set -e

echo "🔨 开始编译..."

# 编译后端
echo "📦 编译后端..."
cd backend
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ovpn-server ./cmd/server
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o init-admin ./cmd/init-admin
echo "✅ 后端编译完成"

# 编译前端
echo "📦 编译前端..."
cd ../frontend
npm run build
echo "✅ 前端编译完成"

cd ..

# 构建镜像
VERSION=${1:-latest}
AUTO_DEPLOY=${2:-false}  # 第二个参数控制是否自动部署

echo "🐳 构建镜像 (版本: $VERSION)..."

# 后端镜像
echo "构建后端镜像..."
cat > /tmp/backend.Dockerfile <<'EOF'
FROM docker.io/alpine:latest
WORKDIR /app
RUN apk add --no-cache ca-certificates easy-rsa openvpn iptables
COPY ovpn-server /app/
COPY init-admin /app/
RUN mkdir -p /data /etc/openvpn /var/log
EXPOSE 8080
CMD ["/app/ovpn-server"]
EOF

podman build -t cir-p-main.erp.cn/devops/ovpn-admin:$VERSION -f /tmp/backend.Dockerfile backend/

# 前端镜像
echo "构建前端镜像..."
cat > /tmp/frontend.Dockerfile <<'EOF'
FROM cir-p-main.erp.cn/common/nginx:1.25.1
COPY dist /data/app
EXPOSE 8080
EOF

podman build -t cir-p-main.erp.cn/devops/ovpn-admin-frontend:$VERSION -f /tmp/frontend.Dockerfile frontend/

echo "✅ 镜像构建完成"

# 导入镜像到 MicroK8s
echo "📦 导入镜像到 MicroK8s..."
podman save cir-p-main.erp.cn/devops/ovpn-admin:$VERSION | microk8s ctr image import -
podman save cir-p-main.erp.cn/devops/ovpn-admin-frontend:$VERSION | microk8s ctr image import -
echo "✅ 镜像导入完成"

# 推送镜像
if [ "$AUTO_DEPLOY" = "true" ]; then
    PUSH_REPLY="y"
else
    read -p "是否推送镜像到远程仓库? (y/n) " -n 1 -r PUSH_REPLY
    echo
fi

if [[ $PUSH_REPLY =~ ^[Yy]$ ]]; then
    echo "📤 推送镜像到远程仓库..."
    podman push cir-p-main.erp.cn/devops/ovpn-admin:$VERSION
    podman push cir-p-main.erp.cn/devops/ovpn-admin-frontend:$VERSION
    echo "✅ 推送完成"
fi

# 重启部署
if [ "$AUTO_DEPLOY" = "true" ]; then
    DEPLOY_REPLY="y"
else
    read -p "是否重启 K8s 部署? (y/n) " -n 1 -r DEPLOY_REPLY
    echo
fi

if [[ $DEPLOY_REPLY =~ ^[Yy]$ ]]; then
    echo "🚀 重启部署..."
    kubectl rollout restart deployment/ovpn-admin-operator -n ovpn-admin
    kubectl rollout restart deployment/ovpn-admin-frontend -n ovpn-admin
    echo "⏳ 等待部署完成..."
    kubectl rollout status deployment/ovpn-admin-operator -n ovpn-admin --timeout=120s
    kubectl rollout status deployment/ovpn-admin-frontend -n ovpn-admin --timeout=120s
    echo "✅ 部署完成"
fi

echo "🎉 完成！"
