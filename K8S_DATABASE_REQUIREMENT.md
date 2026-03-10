# K8s 部署数据库要求

## 变更说明

从本版本开始，K8s 部署模式**仅支持 PostgreSQL 数据库**，不再支持 SQLite。

## 原因

1. **多副本支持**: K8s 环境下 Operator 可能运行多个副本，SQLite 不支持并发写入
2. **数据持久化**: SQLite 文件存储在容器内，Pod 重启会导致数据丢失
3. **性能考虑**: PostgreSQL 在高并发场景下性能更好
4. **生产环境标准**: 生产环境应使用专业数据库服务

## 配置要求

当 `k8s.enabled: true` 时，必须配置 `database.type: postgres`，否则程序启动时会报错退出。

### 正确配置示例

```yaml
database:
  type: postgres
  dsn: "host=postgres port=5432 user=ovpn_admin password=xxx dbname=ovpn_admin sslmode=disable"

k8s:
  enabled: true
  kubeconfig: ""
```

### 错误配置示例

```yaml
database:
  type: sqlite  # ❌ K8s 模式不支持
  dsn: ovpn_admin.db

k8s:
  enabled: true
```

启动时会报错：
```
FATAL: K8s deployment requires PostgreSQL database, sqlite is not supported
```

## 部署选项

### 选项 1: 使用集群内 PostgreSQL

```bash
kubectl apply -f k8s-deploy/postgres.yaml
```

### 选项 2: 使用外部 PostgreSQL

推荐生产环境使用云厂商托管数据库：

- AWS RDS for PostgreSQL
- GCP Cloud SQL for PostgreSQL
- Azure Database for PostgreSQL
- 阿里云 RDS PostgreSQL
- 腾讯云 PostgreSQL

配置示例：
```yaml
database:
  type: postgres
  dsn: "host=your-db.rds.amazonaws.com port=5432 user=ovpn_admin password=xxx dbname=ovpn_admin sslmode=require"
```

## 迁移指南

如果之前使用 SQLite，需要迁移数据：

1. 导出 SQLite 数据
2. 部署 PostgreSQL
3. 导入数据到 PostgreSQL
4. 更新配置文件
5. 重启服务

## 本地开发

本地开发仍然可以使用 SQLite（`k8s.enabled: false`）：

```yaml
database:
  type: sqlite
  dsn: ovpn_admin.db

k8s:
  enabled: false  # 本地开发模式
```

## 相关文档

- [K8S_DEPLOY.md](./K8S_DEPLOY.md) - K8s 部署指南
- [QUICKSTART_K8S.md](./QUICKSTART_K8S.md) - K8s 快速开始
- [K8S_README.md](./K8S_README.md) - K8s 功能说明
