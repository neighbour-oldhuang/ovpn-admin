# 密码认证功能 - 后端实现完成

## 已完成的后端修改

### 1. 数据库模型 (`backend/internal/model/models.go`)
- ✅ Client 添加 `Password` 字段（SHA256哈希）
- ✅ 新增 `EmailConfig` 模型

### 2. 认证脚本 (`scripts/openvpn-auth.py`)
- ✅ 支持 "密码@TOTP" 格式
- ✅ 密码验证（SHA256）
- ✅ TOTP 验证
- ✅ 兼容旧格式（仅TOTP）

### 3. 邮件服务 (`backend/internal/email/email.go`)
- ✅ SMTP 邮件发送（支持TLS）
- ✅ 生成随机密码（16位，包含大小写字母、数字、特殊字符）
- ✅ SHA256 密码哈希
- ✅ 发送账号信息邮件
- ✅ 发送密码重置邮件

### 4. API 接口
**设置接口** (`backend/internal/api/settings.go`):
- ✅ `GET /api/settings/email` - 获取邮件配置
- ✅ `POST /api/settings/email` - 保存邮件配置
- ✅ `POST /api/settings/email/test` - 测试邮件发送

**客户端接口** (`backend/internal/api/handlers.go`):
- ✅ `POST /api/clients` - 创建客户端，返回密码
- ✅ `POST /api/clients/:id/password-reset` - 重置密码

### 5. Service 层 (`backend/internal/service/client.go`)
- ✅ `CreateClient` - 生成随机密码并返回明文
- ✅ `ResetPassword` - 重置密码并返回新密码

### 6. 路由注册 (`backend/cmd/server/main.go`)
- ✅ 注册邮件配置路由
- ✅ 注册密码重置路由
- ✅ EmailConfig 数据库迁移

### 7. 编译测试
- ✅ 后端编译成功

## 待实现 - 前端

### 1. 邮件配置页面 (`frontend/src/views/Settings.vue`)
```vue
- SMTP 服务器配置表单
  - 主机地址
  - 端口
  - 用户名
  - 密码
  - 发件人邮箱
  - 发件人名称
  - 启用 TLS
- 测试邮件按钮
- 保存按钮
```

### 2. 客户端管理 (`frontend/src/views/Clients.vue`)
```vue
- 创建客户端后显示生成的密码（弹窗）
- 添加"重置密码"按钮
- 重置密码后显示新密码（弹窗）
```

### 3. 类型定义 (`frontend/src/types/index.ts`)
```typescript
export interface EmailConfig {
  id?: number
  smtp_host: string
  smtp_port: number
  username: string
  password?: string
  from_email: string
  from_name: string
  use_tls: boolean
}
```

### 4. API 调用 (`frontend/src/api/`)
```typescript
// settings.ts
export const settingsApi = {
  getEmailConfig: () => request.get('/settings/email'),
  saveEmailConfig: (data: EmailConfig) => request.post('/settings/email', data),
  testEmail: (email: string) => request.post('/settings/email/test', { email })
}

// client.ts 修改
create: (data) => request.post('/clients', data) // 返回 {client, password}
resetPassword: (id) => request.post(`/clients/${id}/password-reset`)
```

## K8s 部署注意事项

### 1. K8s 客户端服务同步修改
需要修改 `backend/internal/service/k8s_client.go` 的 `CreateClient` 方法，使其也返回密码。

### 2. 认证脚本支持 PostgreSQL
已完成，认证脚本会自动检测数据库类型（通过环境变量 `OVPN_DB_PATH`）。

### 3. ConfigMap 更新
K8s 部署时，认证脚本通过 ConfigMap 挂载，需要重新构建镜像或更新 ConfigMap。

## 使用流程

### 管理员创建客户端
1. 填写客户端信息（用户名、邮箱等）
2. 系统自动生成随机密码
3. 显示密码给管理员（一次性）
4. 如果配置了邮件服务器，自动发送邮件到客户端邮箱

### 客户端登录
在 OpenVPN 客户端密码框输入：`密码@TOTP码`
例如：`Abc123!@#$%^&*@654321`

### 重置密码
1. 管理员点击"重置密码"按钮
2. 系统生成新密码
3. 显示新密码给管理员
4. 如果配置了邮件，发送邮件通知客户端

## 安全特性

- ✅ 密码使用 SHA256 哈希存储
- ✅ 随机密码生成（16位，高强度）
- ✅ 支持 TLS 加密邮件传输
- ✅ 密码不会记录在日志中
- ✅ API 返回的密码仅在创建/重置时显示一次

## 下一步
实现前端界面和 K8s 客户端服务同步
