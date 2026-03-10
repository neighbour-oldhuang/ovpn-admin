# OpenVPN 管理后台 - 快速入门

## 🚀 5 分钟快速开始

### 前置要求

- Docker & Docker Compose
- 或者: Go 1.21+ & Node.js 18+

### 方式一: Docker (推荐)

```bash
# 1. 克隆项目
cd /home/he/codeFac/ovpn-admin

# 2. 启动服务
./start.sh

# 3. 访问系统
# 前端: http://localhost
# 后端: http://localhost:8080
```

### 方式二: 本地开发

**启动后端:**
```bash
cd backend
go mod download
go run cmd/server/main.go
```

**启动前端:**
```bash
cd frontend
npm install
npm run dev
```

## 📋 功能清单

### ✅ 已实现功能

#### 1. 服务端管理
- [x] 初始化新实例(本地/SSH远程)
- [x] 启动/停止/重启服务
- [x] 多实例管理
- [x] 配置模板生成
- [x] 实时状态监控

#### 2. 证书管理
- [x] CA 证书生成
- [x] 服务端证书生成
- [x] 客户端证书生成
- [x] 证书吊销 (CRL)
- [x] 证书续期
- [x] TLS-Auth 密钥管理

#### 3. 客户端管理
- [x] 创建客户端
- [x] 下载 .ovpn 配置
- [x] IP 绑定
- [x] 路由配置
- [x] 在线状态监控
- [x] 强制断开连接
- [x] 带宽统计

#### 4. 安全功能
- [x] JWT 认证
- [x] MFA 双因素认证
- [x] 密码加密存储
- [x] 操作审计日志
- [x] 证书有效期管理

## 🎯 使用场景

### 场景 1: 初始化本地 OpenVPN 服务器

1. 登录系统
2. 点击"初始化新实例"
3. 填写配置:
   - 实例名称: `my-vpn`
   - 部署方式: 本地
   - 协议: UDP
   - 端口: 1194
   - 网络: 10.8.0.0/24
4. 点击"初始化"
5. 等待完成后点击"启动"

### 场景 2: 创建客户端并下载配置

1. 进入服务端实例
2. 点击"客户端"
3. 点击"创建客户端"
4. 填写信息:
   - 名称: `john-laptop`
   - 邮箱: `john@example.com`
   - 静态 IP: `10.8.0.10` (可选)
   - 启用 MFA: 是
5. 创建完成后点击"下载配置"
6. 将 .ovpn 文件导入 OpenVPN 客户端

### 场景 3: 远程 SSH 部署

1. 准备 SSH 密钥
2. 初始化时选择"远程 SSH"
3. 填写:
   - SSH 主机: `192.168.1.100`
   - SSH 端口: `22`
   - SSH 用户: `root`
   - SSH 密钥: `/root/.ssh/id_rsa`
4. 系统将自动部署到远程主机

## 📁 项目结构

```
ovpn-admin/
├── backend/              # Go 后端
│   ├── cmd/             # 主程序
│   ├── internal/        # 内部包
│   │   ├── api/        # HTTP 处理器
│   │   ├── service/    # 业务逻辑
│   │   ├── openvpn/    # OpenVPN 管理
│   │   └── auth/       # 认证模块
│   └── config.yaml     # 配置文件
│
├── frontend/            # Vue 3 前端
│   ├── src/
│   │   ├── views/      # 页面
│   │   ├── api/        # API 调用
│   │   └── stores/     # 状态管理
│   └── package.json
│
├── docker-compose.yml   # Docker 编排
├── start.sh            # 启动脚本
└── README.md           # 本文件
```

## 🔧 配置说明

### 后端配置 (backend/config.yaml)

```yaml
server:
  host: 0.0.0.0
  port: 8080

database:
  type: postgres
  dsn: "postgres://user:pass@localhost/db"

openvpn:
  config_dir: /etc/openvpn
  easy_rsa_dir: /usr/share/easy-rsa

security:
  jwt_secret: "change-me-in-production"
  session_timeout: 24h
```

### 环境变量

```bash
# 数据库
DATABASE_TYPE=postgres
DATABASE_DSN=postgres://...

# 安全
JWT_SECRET=your-secret-key

# OpenVPN
OPENVPN_CONFIG_DIR=/etc/openvpn
EASY_RSA_DIR=/usr/share/easy-rsa
```

## 🔐 安全建议

1. **修改默认密钥**
   ```yaml
   security:
     jwt_secret: "使用强随机密钥"
   ```

2. **启用 HTTPS**
   - 生产环境必须使用 HTTPS
   - 配置 Nginx 反向代理

3. **启用 MFA**
   - 所有管理员账号启用双因素认证

4. **定期备份**
   ```bash
   # 备份数据库
   docker-compose exec postgres pg_dump -U ovpn ovpn_admin > backup.sql
   
   # 备份 PKI
   tar -czf pki-backup.tar.gz /etc/openvpn/*/pki
   ```

## 📊 监控与日志

### 查看日志

```bash
# 所有服务日志
docker-compose logs -f

# 后端日志
docker-compose logs -f backend

# 前端日志
docker-compose logs -f frontend
```

### 监控指标

- 服务端状态
- 在线客户端数
- 带宽使用情况
- 证书过期时间

## 🐛 故障排查

### 问题 1: 后端无法启动

```bash
# 检查日志
docker-compose logs backend

# 检查数据库连接
docker-compose exec backend ping postgres
```

### 问题 2: 无法生成证书

```bash
# 检查 easy-rsa 是否安装
which easyrsa

# 检查权限
ls -la /etc/openvpn
```

### 问题 3: SSH 连接失败

```bash
# 测试 SSH 连接
ssh -i /path/to/key user@host

# 检查密钥权限
chmod 600 /path/to/key
```

## 📚 更多文档

- [开发指南](./DEVELOPMENT.md) - 详细的开发文档
- [项目总结](./PROJECT_SUMMARY.md) - 完整的功能说明
- [API 文档](./api-doc.md) - OpenVPN Management Interface

## 🤝 贡献

欢迎提交 Issue 和 Pull Request!

## 📄 许可证

MIT License

## 💬 联系方式

如有问题,请提交 Issue。

---

**快速命令参考:**

```bash
# 启动服务
./start.sh

# 停止服务
docker-compose down

# 查看日志
docker-compose logs -f

# 重启服务
docker-compose restart

# 清理数据
docker-compose down -v
```
