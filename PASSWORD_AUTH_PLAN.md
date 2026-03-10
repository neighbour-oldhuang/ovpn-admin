# 客户端密码认证功能实现计划

## 已完成
- ✅ Client 模型添加 Password 字段
- ✅ 添加 EmailConfig 模型
- ✅ 更新认证脚本支持 "密码@TOTP" 格式

## 待实现

### 后端

1. **邮件服务** (`backend/internal/email/`)
   - `email.go`: SMTP 邮件发送功能
   - 支持发送密码重置邮件

2. **API 接口** (`backend/internal/api/`)
   - `POST /api/settings/email`: 保存邮件配置
   - `GET /api/settings/email`: 获取邮件配置
   - `POST /api/clients/:id/reset-password`: 重置客户端密码
   - 修改 `CreateClient`: 添加密码参数

3. **Service 层** (`backend/internal/service/`)
   - `client.go`: 添加密码哈希、生成随机密码
   - `k8s_client.go`: 同步修改
   - 创建客户端时生成随机密码并发送邮件

4. **数据库迁移**
   - 在 `main.go` 中添加 `EmailConfig` 到 AutoMigrate

### 前端

1. **邮件配置页面** (`frontend/src/views/Settings.vue`)
   - SMTP 服务器配置表单
   - 测试邮件发送功能

2. **客户端管理** (`frontend/src/views/Clients.vue`)
   - 创建客户端时显示生成的密码
   - 添加"重置密码"按钮
   - 显示密码重置成功提示

3. **类型定义** (`frontend/src/types/index.ts`)
   - EmailConfig 接口
   - CreateClientRequest 添加 password 字段

### K8s 部署

1. **ConfigMap/Secret**
   - 邮件配置存储在数据库，无需额外配置

2. **认证脚本**
   - 已更新，支持 PostgreSQL 和 SQLite

## 实现步骤

1. 后端邮件服务
2. 后端 API 接口
3. 前端邮件配置页面
4. 前端客户端密码管理
5. 测试本地部署
6. 测试 K8s 部署
7. 更新文档

## 使用流程

### 创建客户端
1. 管理员创建客户端，输入邮箱
2. 系统生成随机密码
3. 发送邮件到客户端邮箱（包含密码和 TOTP 二维码）
4. 客户端使用 "密码@TOTP" 格式登录

### 重置密码
1. 管理员点击"重置密码"
2. 系统生成新密码
3. 发送邮件到客户端邮箱
4. 客户端使用新密码登录

## 安全考虑

- 密码使用 SHA256 哈希存储
- 邮件密码加密存储
- 支持 TLS 加密邮件传输
- 密码长度至少 12 位，包含大小写字母、数字、特殊字符
