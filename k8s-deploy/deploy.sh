#!/bin/bash
set -e

NAMESPACE="ovpn-admin"

echo "==> 部署 OpenVPN Admin 到 K8s"

# 1. 创建 Namespace
echo "1. 创建 Namespace..."
kubectl create namespace $NAMESPACE --dry-run=client -o yaml | kubectl apply -f -

# 2. 创建 RBAC
echo "2. 创建 RBAC 权限..."
kubectl apply -f rbac.yaml

# 3. 部署数据库 (必需)
read -p "是否部署 PostgreSQL? (y/n，K8s 模式必须使用 PostgreSQL) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "3. 部署 PostgreSQL..."
    kubectl apply -f postgres.yaml
    echo "等待 PostgreSQL 就绪..."
    kubectl wait --for=condition=ready pod -l app=postgres -n $NAMESPACE --timeout=300s
else
    echo "3. 跳过 PostgreSQL 部署，请确保已配置外部 PostgreSQL 连接"
    echo "   ⚠️  K8s 模式不支持 SQLite，必须使用 PostgreSQL"
fi

# 4. 部署 Operator
echo "4. 部署 Operator..."
kubectl apply -f operator.yaml

echo "等待 Operator 就绪..."
kubectl wait --for=condition=available deployment/ovpn-admin-operator -n $NAMESPACE --timeout=300s

# 5. 部署前端 (可选)
read -p "是否部署前端? (y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "5. 部署前端..."
    kubectl apply -f frontend.yaml
    kubectl wait --for=condition=available deployment/ovpn-admin-frontend -n $NAMESPACE --timeout=300s
fi

echo ""
echo "==> 部署完成!"
echo ""
echo "查看状态:"
echo "  kubectl get pods -n $NAMESPACE"
echo ""
echo "查看日志:"
echo "  kubectl logs -f deployment/ovpn-admin-operator -n $NAMESPACE"
echo ""
echo "本地访问:"
echo "  kubectl port-forward svc/ovpn-admin-operator 8080:8080 -n $NAMESPACE"
echo "  kubectl port-forward svc/ovpn-admin-frontend 3000:80 -n $NAMESPACE"
echo ""
echo "初始化管理员账号:"
echo "  kubectl exec -it deployment/ovpn-admin-operator -n $NAMESPACE -- /app/init-admin"
