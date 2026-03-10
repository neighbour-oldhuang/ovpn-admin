# OpenVPN MFA 认证实现经验总结

## 问题背景

实现 OpenVPN 服务端的 MFA (TOTP) 认证功能时遇到的问题和解决方案。

## 核心问题

### 1. `auth-user-pass-verify via-env` 方式密码传递失败

**现象**: 
- 认证脚本被调用,但 `password` 环境变量为空
- 日志显示: `password_len=0`

**原因**:
- OpenVPN 的 `via-env` 方式在某些版本或配置下不能正确传递密码
- 可能与 OpenVPN 版本、容器环境有关

**解决方案**:
使用 `via-file` 方式,OpenVPN 会将用户名和密码写入临时文件:
```
auth-user-pass-verify /app/scripts/openvpn-auth.sh via-file
```

### 2. via-file 方式需要 Shell 包装脚本

**原因**:
- `via-file` 方式传递的是文件路径作为参数
- 文件格式: 第一行用户名,第二行密码
- Python 脚本需要从环境变量读取,需要转换

**解决方案**:
创建 Shell 包装脚本 `openvpn-auth.sh`:

```bash
#!/bin/bash
CRED_FILE="$1"

# 读取用户名和密码
USERNAME=$(head -n 1 "$CRED_FILE")
PASSWORD=$(tail -n 1 "$CRED_FILE")

# 通过环境变量传递给 Python 脚本
export username="$USERNAME"
export password="$PASSWORD"
export OVPN_DB_PATH="/app/ovpn_admin.db"

# 调用 Python 认证脚本
/usr/bin/python3 /app/scripts/openvpn-auth.py
```

### 3. Python 脚本 Shebang 问题

**最佳实践**:
- 使用绝对路径: `#!/usr/bin/python3`
- 避免使用: `#!/usr/bin/env python3` (在容器环境中可能有 PATH 问题)

### 4. 调试日志的重要性

**关键调试信息**:
```python
debug_log(f"Python: {sys.executable}")
debug_log(f"sys.path: {sys.path}")
debug_log(f"UID: {os.getuid()}, GID: {os.getgid()}")
debug_log(f"Auth attempt: username={username}, password_len={len(password) if password else 0}")
```

这些信息帮助快速定位:
- Python 解释器路径
- 模块搜索路径
- 运行用户权限
- **密码是否正确传递** (最关键)

## 最终配置

### 服务端配置 (server.conf)

```
script-security 2
auth-user-pass-verify /app/scripts/openvpn-auth.sh via-file
username-as-common-name
```

### 客户端配置 (.ovpn)

```
auth-user-pass
```

### 文件结构

```
/app/scripts/
├── openvpn-auth.sh      # Shell 包装脚本 (via-file 入口)
└── openvpn-auth.py      # Python 认证逻辑
```

## 测试方法

### 1. 手动测试认证脚本

```bash
# 生成当前 TOTP
sudo podman exec ovpn-s1 python3 -c "import pyotp; print(pyotp.TOTP('SECRET').now())"

# 测试认证
sudo podman exec ovpn-s1 bash -c "
export username='client-name'
export password='123456'
export OVPN_DB_PATH='/app/ovpn_admin.db'
/usr/bin/python3 /app/scripts/openvpn-auth.py
echo \"Exit code: \$?\"
"
```

### 2. 查看实时日志

```bash
# 认证脚本日志
sudo podman exec ovpn-s1 cat /tmp/openvpn-auth.log

# OpenVPN 服务日志
sudo podman exec ovpn-s1 tail -f /etc/openvpn/log/openvpn.log
```

### 3. 验证容器挂载

```bash
# 检查数据库是否挂载
sudo podman inspect ovpn-s1 --format '{{range .Mounts}}{{.Source}} -> {{.Destination}}{{"\n"}}{{end}}'

# 应该包含:
# /path/to/backend/ovpn_admin.db -> /app/ovpn_admin.db
# /path/to/scripts -> /app/scripts
```

## 常见错误

### 1. `ModuleNotFoundError: No module named 'pyotp'`

**检查**:
```bash
sudo podman exec ovpn-s1 python3 -c "import pyotp; print('OK')"
```

**修复**:
```bash
sudo podman exec ovpn-s1 pip3 install pyotp --break-system-packages
```

### 2. 认证脚本未被调用

**检查**:
- 客户端配置是否有 `auth-user-pass`
- 服务端配置是否有 `auth-user-pass-verify`
- 脚本是否有执行权限: `chmod +x openvpn-auth.sh`

### 3. 数据库找不到用户

**检查**:
```bash
# 查看数据库中的客户端
python3 -c "
import sqlite3
conn = sqlite3.connect('/path/to/ovpn_admin.db')
cursor = conn.cursor()
cursor.execute('SELECT common_name, mfa_enabled FROM clients')
print(cursor.fetchall())
"
```

## 关键经验

1. **via-file 比 via-env 更可靠** - 密码传递更稳定
2. **Shell 包装脚本是必需的** - 用于格式转换
3. **详细的调试日志至关重要** - 尤其是 `password_len`
4. **使用绝对路径** - Python 解释器和脚本路径
5. **容器重启后配置会丢失** - 需要修改代码模板,不能只改容器内文件

## 代码位置

- 服务端配置模板: `backend/internal/openvpn/config.go` (第 84 行)
- Shell 包装脚本: `scripts/openvpn-auth.sh`
- Python 认证脚本: `scripts/openvpn-auth.py`
- 容器启动逻辑: `backend/internal/service/server.go` (StartServer 方法)
