# OpenVPN 管理后台

一个功能完整的 OpenVPN 服务端管理系统,支持多实例管理、客户端配置生成、MFA、证书管理等功能。

## 核心功能

### 1. 服务端实例管理
- ✅ 初始化新的 OpenVPN 服务端实例(本地/SSH 远程主机)
- ✅ 多实例管理与切换
- ✅ 服务端配置模板管理
- ✅ 实时状态监控
- ✅ 启动/停止/重启服务

### 2. 证书与密钥管理
- ✅ CA 证书生成与管理
- ✅ 服务端证书生成
- ✅ 客户端证书批量生成
- ✅ 证书吊销(CRL)
- ✅ 证书续期
- ✅ TLS-Auth/TLS-Crypt 密钥管理

### 3. 客户端管理
- ✅ 客户端创建(证书+配置)
- ✅ 单文件 .ovpn 配置生成与下载
- ✅ 客户端 IP 绑定(静态 IP 分配)
- ✅ 客户端特定路由(iroute)
- ✅ 客户端在线状态监控
- ✅ 强制断开客户端连接
- ✅ 客户端带宽统计

### 4. 安全功能
- ✅ 双因素认证(TOTP)
- ✅ 用户名密码认证
- ✅ 证书吊销列表(CRL)自动更新
- ✅ 客户端证书有效期管理
- ✅ 连接审计日志

### 5. 网络配置
- ✅ IP 地址池管理
- ✅ 路由配置
- ✅ DNS 推送
- ✅ 网关重定向
- ✅ 防火墙规则生成

### 6. 监控与日志
- ✅ 实时连接监控
- ✅ 带宽使用统计
- ✅ 连接历史记录
- ✅ 操作审计日志
- ✅ 告警通知

## 技术栈

- **后端**: Go 1.21+
- **前端**: Vue 3 + TypeScript + Vite
- **UI 框架**: Element Plus
- **数据库**: PostgreSQL / SQLite (K8s 部署仅支持 PostgreSQL)
- **认证**: JWT + TOTP
- **部署**: Docker / 二进制 / Kubernetes

## 项目结构

```
ovpn-admin/
├── backend/                 # Go 后端
│   ├── cmd/
│   │   └── server/
│   │       └── main.go
│   ├── internal/
│   │   ├── api/            # HTTP handlers
│   │   ├── service/        # 业务逻辑
│   │   ├── repository/     # 数据访问
│   │   ├── model/          # 数据模型
│   │   ├── openvpn/        # OpenVPN 管理
│   │   ├── ssh/            # SSH 客户端
│   │   └── auth/           # 认证模块
│   ├── pkg/
│   └── go.mod
├── frontend/               # Vue 3 前端
│   ├── src/
│   │   ├── views/         # 页面组件
│   │   ├── components/    # 通用组件
│   │   ├── api/           # API 调用
│   │   ├── stores/        # Pinia 状态管理
│   │   ├── router/        # 路由配置
│   │   └── types/         # TypeScript 类型
│   ├── package.json
│   └── vite.config.ts
├── docker-compose.yml
└── README.md
```

## 快速开始

### 系统依赖

**必需组件**：
- Docker / Podman（容器运行时）
- easy-rsa（证书管理工具）

**安装 easy-rsa**：

```bash
# Debian/Ubuntu
sudo apt-get update
sudo apt-get install easy-rsa

# CentOS/RHEL
sudo yum install easy-rsa

# Arch Linux
sudo pacman -S easy-rsa

# macOS
brew install easy-rsa
```

安装后验证：
```bash
ls /usr/share/easy-rsa/easyrsa
# 或
which easyrsa
```

### 使用 Docker Compose

```bash
docker-compose up -d
```

访问 http://localhost

**默认账号**: `admin` / `admin123`

### 本地开发

#### 后端

```bash
cd backend

# 初始化管理员账号(首次运行)
./init-admin

# 启动服务
go run cmd/server/main.go
```

#### 前端

```bash
cd frontend
npm install
npm run dev
```

**默认账号**: `admin` / `admin123`  
**⚠️ 登录后请立即修改密码!**

## 配置说明

配置文件: `backend/config.yaml`

```yaml
server:
  port: 8080
  host: 0.0.0.0

database:
  type: postgres  # postgres 或 sqlite
  dsn: "postgres://user:pass@localhost/ovpn_admin"

openvpn:
  management_port_start: 7505
  config_dir: /etc/openvpn
  easy_rsa_dir: /usr/share/easy-rsa

security:
  jwt_secret: "your-secret-key"
  session_timeout: 24h
  mfa_issuer: "OpenVPN Admin"

logging:
  level: info
  file: /var/log/ovpn-admin.log
```

## 功能截图

TODO: 添加截图

## API 文档

详见 [docs/API.md](./docs/API.md)

## 许可证

MIT License
