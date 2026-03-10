# OpenVPN 管理后台 - 开发指南

## 项目概述

这是一个功能完整的 OpenVPN 管理后台系统,支持:

- ✅ 多实例管理(本地/远程 SSH)
- ✅ 证书全生命周期管理
- ✅ 客户端配置一键生成
- ✅ MFA 双因素认证
- ✅ IP 绑定与路由控制
- ✅ 实时监控与日志

## 技术栈

**后端:**
- Go 1.21+
- Gin (Web 框架)
- GORM (ORM)
- PostgreSQL/SQLite
- JWT 认证
- TOTP (MFA)

**前端:**
- Vue 3 + TypeScript
- Vite
- Element Plus
- Pinia (状态管理)
- Vue Router
- Axios

## 快速开始

### 使用 Docker (推荐)

```bash
# 启动所有服务
./start.sh

# 或手动启动
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

访问 http://localhost

### 本地开发

#### 1. 后端开发

```bash
cd backend

# 安装依赖
go mod download

# 运行
go run cmd/server/main.go
```

后端将在 http://localhost:8080 启动

#### 2. 前端开发

```bash
cd frontend

# 安装依赖
npm install

# 开发模式
npm run dev

# 构建生产版本
npm run build
```

前端开发服务器将在 http://localhost:3000 启动

## 项目结构

```
ovpn-admin/
├── backend/                    # Go 后端
│   ├── cmd/server/            # 主程序入口
│   ├── internal/
│   │   ├── api/               # HTTP 处理器
│   │   ├── service/           # 业务逻辑层
│   │   ├── repository/        # 数据访问层
│   │   ├── model/             # 数据模型
│   │   ├── openvpn/           # OpenVPN 管理
│   │   │   ├── management.go # Management Interface 客户端
│   │   │   ├── pki.go         # PKI 证书管理
│   │   │   └── config.go      # 配置文件生成
│   │   ├── ssh/               # SSH 客户端
│   │   └── auth/              # 认证模块
│   └── config.yaml            # 配置文件
│
├── frontend/                   # Vue 3 前端
│   ├── src/
│   │   ├── views/             # 页面组件
│   │   │   ├── Login.vue      # 登录页
│   │   │   ├── Layout.vue     # 布局组件
│   │   │   ├── Servers.vue    # 服务端管理
│   │   │   └── Clients.vue    # 客户端管理
│   │   ├── components/        # 通用组件
│   │   ├── api/               # API 调用
│   │   ├── stores/            # Pinia 状态
│   │   ├── router/            # 路由配置
│   │   └── types/             # TypeScript 类型
│   └── package.json
│
└── docker-compose.yml         # Docker 编排
```

## 核心功能实现

### 1. 服务端初始化

后端通过 `ServerService.InitializeServer()` 实现:

1. 创建实例目录结构
2. 初始化 PKI (easy-rsa)
3. 生成 CA 证书
4. 生成服务端证书
5. 生成 DH 参数
6. 生成 TLS-Auth 密钥
7. 生成服务端配置文件
8. (可选) 通过 SSH 部署到远程主机

### 2. 客户端管理

- **创建**: 生成证书 + 配置文件
- **配置下载**: 单文件 .ovpn 格式
- **IP 绑定**: 通过 CCD (Client Config Dir)
- **吊销**: 更新 CRL 列表
- **续期**: 吊销旧证书 + 生成新证书

### 3. Management Interface

通过 TCP 连接到 OpenVPN Management Interface:

- 实时状态监控
- 带宽统计
- 强制断开客户端
- 日志流

### 4. MFA 认证

- 基于 TOTP (Time-based One-Time Password)
- 生成 QR 码供用户扫描
- 登录时验证 6 位数字码

## API 接口

### 认证

```
POST /api/auth/login          # 登录
POST /api/auth/mfa/enable     # 启用 MFA
POST /api/auth/mfa/confirm    # 确认 MFA
```

### 服务端管理

```
POST   /api/servers           # 初始化服务端
GET    /api/servers           # 列出服务端
POST   /api/servers/:id/start # 启动服务
POST   /api/servers/:id/stop  # 停止服务
DELETE /api/servers/:id       # 删除服务端
```

### 客户端管理

```
POST   /api/clients                # 创建客户端
GET    /api/clients                # 列出客户端
GET    /api/clients/:id/config     # 下载配置
POST   /api/clients/:id/revoke     # 吊销证书
POST   /api/clients/:id/renew      # 续期证书
DELETE /api/clients/:id            # 删除客户端
```

## 配置说明

### 后端配置 (config.yaml)

```yaml
server:
  host: 0.0.0.0
  port: 8080

database:
  type: postgres
  dsn: "postgres://user:pass@localhost/db"

openvpn:
  management_port_start: 7505
  config_dir: /etc/openvpn
  easy_rsa_dir: /usr/share/easy-rsa

security:
  jwt_secret: "your-secret-key"
  session_timeout: 24h
  mfa_issuer: "OpenVPN Admin"
```

### 环境变量

```bash
DATABASE_TYPE=postgres
DATABASE_DSN=postgres://...
JWT_SECRET=your-secret
```

## 部署

### 生产环境部署

1. **修改配置**
   - 更改 JWT_SECRET
   - 配置数据库连接
   - 设置 HTTPS

2. **构建镜像**
```bash
docker-compose build
```

3. **启动服务**
```bash
docker-compose up -d
```

4. **配置反向代理 (Nginx)**
```nginx
server {
    listen 443 ssl;
    server_name vpn-admin.example.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://localhost:80;
    }
}
```

## 安全建议

1. **强制 HTTPS**: 生产环境必须使用 HTTPS
2. **强密码策略**: 要求管理员使用强密码
3. **启用 MFA**: 所有管理员账号启用 MFA
4. **定期备份**: 备份数据库和 PKI 目录
5. **审计日志**: 定期检查操作日志
6. **证书轮换**: 定期更新服务端证书
7. **最小权限**: 使用非 root 用户运行服务

## 故障排查

### 后端无法启动

```bash
# 检查日志
docker-compose logs backend

# 检查数据库连接
docker-compose exec backend ping postgres
```

### 前端无法访问后端

```bash
# 检查网络
docker-compose exec frontend ping backend

# 检查 Nginx 配置
docker-compose exec frontend cat /etc/nginx/conf.d/default.conf
```

### OpenVPN 服务无法启动

```bash
# 检查配置文件
openvpn --config /path/to/server.conf --verb 4

# 检查证书
openssl verify -CAfile ca.crt server.crt
```

## 开发计划

- [ ] WebSocket 实时监控
- [ ] 图表统计
- [ ] 多语言支持
- [ ] 移动端适配
- [ ] 批量操作
- [ ] 配置模板
- [ ] 自动备份
- [ ] 告警通知

## 贡献

欢迎提交 Issue 和 Pull Request!

## 许可证

MIT License
