#!/bin/bash
set -e

IMAGE="cir-p-main.erp.cn/devops/ovpn:latest"

echo "Building OpenVPN image..."
podman build -t "$IMAGE" .

echo "Pushing to registry..."
podman push "$IMAGE"

echo "✅ Image built and pushed: $IMAGE"
