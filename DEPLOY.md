# 新机器部署指南

## 1. 安装依赖

### 必需组件

#### Docker / Podman

```bash
# Debian/Ubuntu
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER

# CentOS/RHEL
sudo yum install -y podman

# 验证
docker --version
# 或
podman --version
```

#### easy-rsa

```bash
# Debian/Ubuntu
sudo apt-get update
sudo apt-get install -y easy-rsa

# CentOS/RHEL
sudo yum install -y easy-rsa

# Arch Linux
sudo pacman -S easy-rsa

# macOS
brew install easy-rsa

# 验证
ls /usr/share/easy-rsa/easyrsa
```

## 2. 检查依赖

```bash
./check-deps.sh
```

## 3. 部署方式

### 方式一：Docker Compose（推荐）

```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 初始化管理员账号
docker-compose exec backend ./init-admin

# 访问
http://localhost
```

### 方式二：本地运行

#### 后端

```bash
cd backend

# 编译
go build -o ovpn-admin cmd/server/main.go

# 初始化管理员
./init-admin

# 启动
./ovpn-admin
```

#### 前端

```bash
cd frontend

# 安装依赖
npm install

# 开发模式
npm run dev

# 生产构建
npm run build
```

## 4. 初始化第一个 VPN 实例

1. 登录后台：http://localhost
2. 默认账号：`admin` / `admin123`
3. 点击"初始化新实例"
4. 填写配置：
   - 实例名称：`vpn1`
   - 部署方式：本地
   - 协议：UDP
   - 端口：1194
   - VPN 网络：10.8.0.0
   - 子网掩码：255.255.255.0
5. 等待初始化完成（约 2-5 分钟）
6. 点击"启动"

## 5. 创建客户端

1. 进入实例的"客户端"页面
2. 点击"创建客户端"
3. 填写信息：
   - 通用名称：`user1`
   - 邮箱：`user1@example.com`
4. 下载 `.ovpn` 配置文件
5. 使用 OpenVPN 客户端连接

## 常见问题

### easy-rsa 路径不对

如果 easy-rsa 不在 `/usr/share/easy-rsa`，需要在初始化时指定正确路径：

```bash
# 查找 easy-rsa
which easyrsa
find /usr -name easyrsa 2>/dev/null

# 在前端界面填写正确路径
```

### 容器启动失败

```bash
# 查看日志
docker-compose logs backend
docker-compose logs openvpn

# 检查权限
sudo chmod 777 /etc/openvpn
```

### 端口冲突

修改 `docker-compose.yml` 中的端口映射：

```yaml
services:
  backend:
    ports:
      - "8080:8080"  # 改为其他端口
  frontend:
    ports:
      - "80:80"      # 改为其他端口
```

## 安全建议

1. ✅ 修改默认管理员密码
2. ✅ 启用 MFA 双因素认证
3. ✅ 使用 HTTPS（配置反向代理）
4. ✅ 限制管理后台访问 IP
5. ✅ 定期备份证书和配置
