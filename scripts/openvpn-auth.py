#!/usr/bin/python3
"""
OpenVPN MFA 认证脚本
验证用户名和 TOTP 动态密码
"""
import sys
import os

# 调试日志 - 先定义,用于记录导入错误
def debug_log(msg):
    try:
        with open('/tmp/openvpn-auth.log', 'a') as f:
            import time
            f.write(f"{time.strftime('%Y-%m-%d %H:%M:%S')} - {msg}\n")
    except:
        pass

try:
    import sqlite3
    import pyotp
    from pathlib import Path
    import time
except Exception as e:
    debug_log(f"Import error: {e}")
    debug_log(f"sys.path: {sys.path}")
    sys.exit(1)

# 调试日志 - 先定义,用于记录导入错误
def debug_log(msg):
    try:
        with open('/tmp/openvpn-auth.log', 'a') as f:
            import time
            f.write(f"{time.strftime('%Y-%m-%d %H:%M:%S')} - {msg}\n")
    except:
        pass

try:
    import sqlite3
    import pyotp
    from pathlib import Path
    import time
except Exception as e:
    debug_log(f"Import error: {e}")
    debug_log(f"sys.path: {sys.path}")
    sys.exit(1)

def verify_auth(username, password):
    """验证用户名和密码@TOTP"""
    debug_log(f"Auth attempt: username={username}, password_len={len(password) if password else 0}")
    
    # 数据库路径（从环境变量获取或使用默认值）
    db_path = os.environ.get('OVPN_DB_PATH', '/app/ovpn_admin.db')
    debug_log(f"DB path: {db_path}")
    
    if not os.path.exists(db_path):
        debug_log(f"Database not found: {db_path}")
        return False
    
    try:
        conn = sqlite3.connect(db_path)
        cursor = conn.cursor()
        
        # 查询客户端信息
        cursor.execute("""
            SELECT password, mfa_secret, mfa_enabled, enabled, revoked 
            FROM clients 
            WHERE username = ?
        """, (username,))
        
        result = cursor.fetchone()
        conn.close()
        
        if not result:
            debug_log(f"User not found: {username}")
            return False
        
        password_hash, mfa_secret, mfa_enabled, enabled, revoked = result
        debug_log(f"User found: mfa_enabled={mfa_enabled}, enabled={enabled}, revoked={revoked}")
        
        # 检查客户端状态
        if not enabled or revoked:
            debug_log(f"User disabled or revoked: {username}")
            return False
        
        # 解析密码格式: password@TOTP
        user_password = ""
        totp_code = ""
        
        if password and '@' in password:
            parts = password.rsplit('@', 1)  # 从右边分割，支持密码中包含@
            user_password = parts[0]
            totp_code = parts[1] if len(parts) > 1 else ""
        else:
            # 兼容旧格式：仅TOTP
            totp_code = password if password else ""
        
        debug_log(f"Parsed: password_len={len(user_password)}, totp={totp_code}")
        
        # 验证密码（如果设置了密码）
        if password_hash:
            import hashlib
            input_hash = hashlib.sha256(user_password.encode()).hexdigest()
            if input_hash != password_hash:
                debug_log(f"Password mismatch")
                return False
            debug_log(f"Password verified")
        
        # 如果未启用 MFA，密码验证通过即可
        if not mfa_enabled:
            debug_log(f"MFA not enabled, auth OK")
            return True
        
        # 验证 TOTP
        if not mfa_secret:
            debug_log(f"MFA enabled but no secret: {username}")
            return False
        
        if not totp_code:
            debug_log(f"MFA enabled but no TOTP provided")
            return False
        
        debug_log(f"Verifying TOTP: secret={mfa_secret[:8]}..., code={totp_code}")
        totp = pyotp.TOTP(mfa_secret)
        current_code = totp.now()
        debug_log(f"Current valid TOTP: {current_code}")
        
        if totp.verify(totp_code, valid_window=1):  # 允许前后30秒的时间窗口
            debug_log(f"TOTP valid, auth OK")
            return True
        
        debug_log(f"Invalid TOTP: expected={current_code}, got={totp_code}")
        return False
        
    except Exception as e:
        debug_log(f"Auth error: {e}")
        import traceback
        debug_log(f"Traceback: {traceback.format_exc()}")
        return False

if __name__ == '__main__':
    # OpenVPN 通过环境变量传递认证信息
    username = os.environ.get('username', '')
    password = os.environ.get('password', '')
    
    debug_log(f"=== New auth request ===")
    debug_log(f"Python: {sys.executable}")
    debug_log(f"sys.path: {sys.path}")
    debug_log(f"UID: {os.getuid()}, GID: {os.getgid()}")
    
    if not username:
        debug_log("No username provided")
        sys.exit(1)
    
    if verify_auth(username, password):
        debug_log("AUTH SUCCESS")
        sys.exit(0)  # 认证成功
    else:
        debug_log("AUTH FAILED")
        sys.exit(1)  # 认证失败
