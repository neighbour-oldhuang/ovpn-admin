#!/bin/bash
set -e

REGISTRY="cir-p-main.erp.cn/devops"
TAG="latest"

# 检测容器运行时
if command -v docker &> /dev/null; then
    CONTAINER_CLI="docker"
elif command -v podman &> /dev/null; then
    CONTAINER_CLI="podman"
else
    echo "错误: 未找到 docker 或 podman"
    exit 1
fi

echo "使用容器运行时: $CONTAINER_CLI"

echo "==> 构建 Operator 镜像"
cd backend
$CONTAINER_CLI build -t ${REGISTRY}/ovpn-admin:${TAG} -f Dockerfile .
$CONTAINER_CLI push ${REGISTRY}/ovpn-admin:${TAG}

echo "==> 构建前端镜像"
cd ../frontend
$CONTAINER_CLI build -t ${REGISTRY}/ovpn-admin-frontend:${TAG} -f Dockerfile .
$CONTAINER_CLI push ${REGISTRY}/ovpn-admin-frontend:${TAG}

echo "==> 镜像构建完成"
echo "Operator: ${REGISTRY}/ovpn-admin:${TAG}"
echo "Frontend: ${REGISTRY}/ovpn-admin-frontend:${TAG}"
