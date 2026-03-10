# 快速编译和部署

## 使用 build.sh 脚本

### 交互模式（推荐）
```bash
./build.sh v1.4.3
```
会提示你确认：
1. 是否推送镜像？
2. 是否更新 K8s 部署？

### 自动模式（CI/CD）
```bash
./build.sh v1.4.3 true
```
自动推送镜像并更新部署，无需确认

### 只构建不推送
```bash
./build.sh v1.4.3
# 然后选择 n
```

## 手动步骤

如果不想用脚本，可以手动执行：

```bash
# 1. 编译
cd backend && CGO_ENABLED=0 GOOS=linux go build -o ovpn-server ./cmd/server
cd ../frontend && npm run build

# 2. 构建镜像
podman build -t cir-p-main.erp.cn/devops/ovpn-admin:v1.x.x -f /tmp/backend.Dockerfile backend/
podman build -t cir-p-main.erp.cn/devops/ovpn-admin-frontend:v1.x.x -f /tmp/frontend.Dockerfile frontend/

# 3. 推送
podman push cir-p-main.erp.cn/devops/ovpn-admin:v1.x.x
podman push cir-p-main.erp.cn/devops/ovpn-admin-frontend:v1.x.x

# 4. 部署
kubectl set image deployment/ovpn-admin-operator operator=cir-p-main.erp.cn/devops/ovpn-admin:v1.x.x -n ovpn-admin
kubectl set image deployment/ovpn-admin-frontend frontend=cir-p-main.erp.cn/devops/ovpn-admin-frontend:v1.x.x -n ovpn-admin
```

## 优势

- ⚡ 本地编译，避免重复下载依赖
- 🚀 构建速度快（~30秒 vs ~5分钟）
- 🎯 一键完成编译、构建、推送、部署
- 🔄 支持交互和自动两种模式
