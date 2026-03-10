# K8s 客户端管理实现总结

## 已完成的修改

### 1. 数据模型扩展
- **Client 模型** (`backend/internal/model/models.go`)
  - 添加 `K8sServerID` 字段关联 K8s 服务
  - 添加 `ClientCert`, `ClientKey`, `CCDConfig` 字段存储证书和配置
  - 修改 `ServerID` 为可空指针类型

### 2. 后端服务
- **K8sClientService** (`backend/internal/service/k8s_client.go`)
  - `CreateClient`: 创建客户端，证书和配置存储在数据库
  - `GenerateClientConfig`: 生成 .ovpn 配置文件
  - `ListClients`: 列出 K8s 服务的客户端
  - `RevokeClient`: 吊销客户端证书并更新 CRL

- **MemoryPKIManager** (`backend/internal/openvpn/pki.go`)
  - `GenClientCertInMemory`: 在内存中生成客户端证书
  - `RevokeCertInMemory`: 在内存中吊销证书并生成 CRL

- **K8sServerService** (`backend/internal/service/k8s_server.go`)
  - `UpdateClientConfigMap`: 更新客户端配置 ConfigMap
  - `GetServiceExternalIP`: 获取 K8s Service 的外部 IP
  - 集成客户端管理方法，自动更新 ConfigMap

### 3. API 路由
- **K8s 客户端管理路由** (`backend/cmd/server/main.go`)
  ```
  POST   /api/k8s-servers/:id/clients              创建客户端
  GET    /api/k8s-servers/:id/clients              列出客户端
  GET    /api/k8s-servers/clients/:clientId/config 下载配置
  POST   /api/k8s-servers/clients/:clientId/revoke 吊销客户端
  ```

### 4. 前端集成
- **Clients.vue** (`frontend/src/views/Clients.vue`)
  - 支持通过 URL 参数 `server_type=k8s` 区分服务类型
  - 根据服务类型调用不同的 API

- **k8s-server API** (`frontend/src/api/k8s-server.ts`)
  - 添加客户端管理 API 方法

- **ServersK8s.vue** (`frontend/src/views/ServersK8s.vue`)
  - 已有"客户端"按钮，跳转到客户端管理页面

### 5. ConfigMap 挂载方案
- **StatefulSet 配置** (`backend/internal/service/k8s_server.go`)
  - 创建 `openvpn-{name}-ccd` ConfigMap 存储客户端配置
  - 挂载到 Pod 的 `/etc/openvpn/ccd/` 目录
  - 无需 HTTP 工具（wget/curl/jq）

## 工作流程

### 创建客户端
1. 用户在前端创建客户端
2. 后端使用 CA 证书（存储在数据库）生成客户端证书
3. 生成 CCD 配置（静态 IP、路由等）
4. 证书、私钥、CCD 配置存储在数据库
5. **自动更新 ConfigMap**，将 CCD 配置同步到 K8s

### Pod 启动
1. Pod 启动时自动挂载 CCD ConfigMap 到 `/etc/openvpn/ccd/`
2. OpenVPN 读取 CCD 配置
3. 无需额外的初始化脚本或 HTTP 调用

### 配置更新
- 创建/吊销客户端后，ConfigMap **自动更新**
- Pod 需要**重启**才能加载新配置（K8s ConfigMap 限制）
- 前端提示"需要重启生效"

## 技术优势

1. **无依赖**：不需要 curl/wget/jq 等工具
2. **原生 K8s**：使用 ConfigMap 挂载，符合 K8s 最佳实践
3. **自动同步**：客户端变更自动更新 ConfigMap
4. **简单可靠**：无需复杂的初始化脚本

## 注意事项

1. **数据库迁移**: 首次运行需要执行数据库迁移，添加新字段
2. **ConfigMap 更新**: 客户端配置变更后 ConfigMap 自动更新
3. **Pod 重启**: 需要重启 Pod 才能加载新的 ConfigMap 内容
4. **权限**: 确保服务账号有创建/更新 ConfigMap 的权限

## 待优化

1. **自动重启**: 使用 Deployment + ConfigMap hash 注解触发自动滚动更新
2. **热加载**: 通过 management 接口动态加载客户端配置（无需重启）
3. **MFA 支持**: K8s 客户端的 MFA 功能
4. **批量操作**: 批量创建/吊销客户端
