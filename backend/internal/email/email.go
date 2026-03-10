package email

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"fmt"
	"math/big"
	"net/smtp"
)

type EmailService struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	FromName string
	UseTLS   bool
}

func NewEmailService(host string, port int, username, password, from, fromName string, useTLS bool) *EmailService {
	return &EmailService{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		From:     from,
		FromName: fromName,
		UseTLS:   useTLS,
	}
}

func (e *EmailService) SendMail(to, subject, body string) error {
	auth := smtp.PlainAuth("", e.Username, e.Password, e.Host)
	
	from := e.From
	if e.FromName != "" {
		from = fmt.Sprintf("%s <%s>", e.FromName, e.From)
	}
	
	msg := []byte(fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
		from, to, subject, body))
	
	addr := fmt.Sprintf("%s:%d", e.Host, e.Port)
	
	if e.UseTLS {
		tlsConfig := &tls.Config{
			ServerName: e.Host,
		}
		conn, err := tls.Dial("tcp", addr, tlsConfig)
		if err != nil {
			return err
		}
		defer conn.Close()
		
		client, err := smtp.NewClient(conn, e.Host)
		if err != nil {
			return err
		}
		defer client.Close()
		
		if err = client.Auth(auth); err != nil {
			return err
		}
		if err = client.Mail(e.From); err != nil {
			return err
		}
		if err = client.Rcpt(to); err != nil {
			return err
		}
		w, err := client.Data()
		if err != nil {
			return err
		}
		_, err = w.Write(msg)
		if err != nil {
			return err
		}
		err = w.Close()
		if err != nil {
			return err
		}
		return client.Quit()
	}
	
	return smtp.SendMail(addr, auth, e.From, []string{to}, msg)
}

func (e *EmailService) SendPasswordEmail(to, username, password, totpURL string) error {
	subject := "OpenVPN 账号信息"
	body := fmt.Sprintf(`
<html>
<body>
<h2>OpenVPN 账号信息</h2>
<p>您好，</p>
<p>您的 OpenVPN 账号已创建，以下是登录信息：</p>
<ul>
<li><strong>用户名：</strong>%s</li>
<li><strong>密码：</strong>%s</li>
</ul>
<p><strong>登录方式：</strong></p>
<p>在 OpenVPN 客户端密码框中输入：<code>密码@TOTP</code></p>
<p>例如：<code>%s@123456</code></p>
<br>
<p><strong>TOTP 二维码：</strong></p>
<p>请使用 Google Authenticator 或其他 TOTP 应用扫描以下链接生成的二维码：</p>
<p><a href="%s">点击查看二维码</a></p>
<p>或手动输入密钥配置 TOTP。</p>
<br>
<p>请妥善保管您的密码和 TOTP 密钥。</p>
</body>
</html>
`, username, password, password, totpURL)
	
	return e.SendMail(to, subject, body)
}

func (e *EmailService) SendPasswordResetEmail(to, username, newPassword string) error {
	subject := "OpenVPN 密码重置"
	body := fmt.Sprintf(`
<html>
<body>
<h2>OpenVPN 密码重置</h2>
<p>您好，</p>
<p>您的 OpenVPN 账号密码已重置：</p>
<ul>
<li><strong>用户名：</strong>%s</li>
<li><strong>新密码：</strong>%s</li>
</ul>
<p><strong>登录方式：</strong></p>
<p>在 OpenVPN 客户端密码框中输入：<code>新密码@TOTP</code></p>
<p>例如：<code>%s@123456</code></p>
<br>
<p>请妥善保管您的新密码。</p>
</body>
</html>
`, username, newPassword, newPassword)
	
	return e.SendMail(to, subject, body)
}

func GenerateRandomPassword() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
	const length = 16
	
	password := make([]byte, length)
	for i := range password {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		password[i] = charset[n.Int64()]
	}
	
	return string(password)
}

func HashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return fmt.Sprintf("%x", hash)
}
