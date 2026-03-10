package openvpn

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// PKIManager 证书管理器
type PKIManager struct {
	easyRSABin     string // easyrsa 可执行文件路径
	pkiDir         string // PKI 目录(存放 ca.crt/issued/private 等)
	caExpireDays   int    // CA 证书有效期(天)
	certExpireDays int    // 服务端/客户端证书有效期(天)
}

func NewPKIManager(easyRSAPath, pkiDir string) *PKIManager {
	return &PKIManager{
		easyRSABin:     filepath.Join(easyRSAPath, "easyrsa"),
		pkiDir:         pkiDir,
		caExpireDays:   3650, // 默认 10 年
		certExpireDays: 825,  // 默认 825 天
	}
}

func NewPKIManagerWithExpiry(easyRSAPath, pkiDir string, caExpireDays, certExpireDays int) *PKIManager {
	return &PKIManager{
		easyRSABin:     filepath.Join(easyRSAPath, "easyrsa"),
		pkiDir:         pkiDir,
		caExpireDays:   caExpireDays,
		certExpireDays: certExpireDays,
	}
}

// baseEnv 返回所有命令共用的环境变量
func (p *PKIManager) baseEnv(extra ...string) []string {
	env := append(os.Environ(),
		fmt.Sprintf("EASYRSA_PKI=%s", p.pkiDir),
		"EASYRSA_BATCH=1",
		fmt.Sprintf("EASYRSA_CA_EXPIRE=%d", p.caExpireDays),
		fmt.Sprintf("EASYRSA_CERT_EXPIRE=%d", p.certExpireDays),
	)
	return append(env, extra...)
}

func (p *PKIManager) run(args []string, extraEnv ...string) error {
	cmd := exec.Command(p.easyRSABin, args...)
	cmd.Env = p.baseEnv(extraEnv...)
	// easy-rsa 需要在 PKI 父目录运行
	cmd.Dir = filepath.Dir(p.pkiDir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w\n%s", err, string(out))
	}
	return nil
}

// InitPKI 初始化 PKI
func (p *PKIManager) InitPKI() error {
	return p.run([]string{"init-pki"})
}

// BuildCA 创建 CA
func (p *PKIManager) BuildCA(commonName string) error {
	return p.run(
		[]string{"build-ca", "nopass"},
		fmt.Sprintf("EASYRSA_REQ_CN=%s", commonName),
	)
}

// GenServerCert 生成服务端证书
func (p *PKIManager) GenServerCert(serverName string) error {
	return p.run([]string{"build-server-full", serverName, "nopass"})
}

// GenClientCert 生成客户端证书
func (p *PKIManager) GenClientCert(clientName string) error {
	return p.run([]string{"build-client-full", clientName, "nopass"})
}

// RevokeCert 吊销证书并更新 CRL
func (p *PKIManager) RevokeCert(commonName string) error {
	if err := p.run([]string{"revoke", commonName}); err != nil {
		return err
	}
	return p.GenCRL()
}

// GenCRL 生成/更新 CRL
func (p *PKIManager) GenCRL() error {
	return p.run([]string{"gen-crl"})
}

// GenDH 生成 DH 参数
func (p *PKIManager) GenDH() error {
	return p.GenDHWithSize(2048)
}

func (p *PKIManager) GenDHWithSize(keySize int) error {
	return p.run([]string{"gen-dh"}, fmt.Sprintf("EASYRSA_KEY_SIZE=%d", keySize))
}

// GenTLSAuth 生成 TLS-Auth 密钥
func (p *PKIManager) GenTLSAuth(keyPath string) error {
	// 尝试常见路径
	openvpnBin := "openvpn"
	for _, path := range []string{"/usr/sbin/openvpn", "/usr/bin/openvpn", "/sbin/openvpn"} {
		if _, err := os.Stat(path); err == nil {
			openvpnBin = path
			break
		}
	}
	cmd := exec.Command(openvpnBin, "--genkey", "secret", keyPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w\n%s", err, string(out))
	}
	return nil
}

// GetCertPath 获取证书路径
func (p *PKIManager) GetCertPath(name string) string {
	return filepath.Join(p.pkiDir, "issued", name+".crt")
}

// GetKeyPath 获取私钥路径
func (p *PKIManager) GetKeyPath(name string) string {
	return filepath.Join(p.pkiDir, "private", name+".key")
}

// GetCAPath 获取 CA 证书路径
func (p *PKIManager) GetCAPath() string {
	return filepath.Join(p.pkiDir, "ca.crt")
}

// GetCRLPath 获取 CRL 路径
func (p *PKIManager) GetCRLPath() string {
	return filepath.Join(p.pkiDir, "crl.pem")
}

// GetCertExpiry 读取证书过期时间
func GetCertExpiry(certPath string) (time.Time, error) {
	cmd := exec.Command("openssl", "x509", "-in", certPath, "-noout", "-enddate")
	out, err := cmd.Output()
	if err != nil {
		return time.Time{}, err
	}
	// 输出格式: notAfter=Feb 29 09:24:36 2036 GMT
	dateStr := strings.TrimPrefix(strings.TrimSpace(string(out)), "notAfter=")
	return time.Parse("Jan 2 15:04:05 2006 MST", dateStr)
}

// MemoryPKIManager 内存 PKI 管理器（用于 K8s 场景）
type MemoryPKIManager struct {
	caCert         string
	caKey          string
	caExpireDays   int
	certExpireDays int
}

func NewMemoryPKIManager(caCert, caKey string, caExpireDays, certExpireDays int) *MemoryPKIManager {
	return &MemoryPKIManager{
		caCert:         caCert,
		caKey:          caKey,
		caExpireDays:   caExpireDays,
		certExpireDays: certExpireDays,
	}
}

// GenClientCertInMemory 在内存中生成客户端证书
func (m *MemoryPKIManager) GenClientCertInMemory(commonName string) (cert, key string, err error) {
	tmpDir, err := os.MkdirTemp("", "pki-*")
	if err != nil {
		return "", "", err
	}
	defer os.RemoveAll(tmpDir)

	// 写入 CA 证书和密钥
	caPath := filepath.Join(tmpDir, "ca.crt")
	keyPath := filepath.Join(tmpDir, "ca.key")
	if err := os.WriteFile(caPath, []byte(m.caCert), 0600); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(keyPath, []byte(m.caKey), 0600); err != nil {
		return "", "", err
	}

	// 使用 openssl 生成客户端证书
	clientKeyPath := filepath.Join(tmpDir, "client.key")
	clientCsrPath := filepath.Join(tmpDir, "client.csr")
	clientCertPath := filepath.Join(tmpDir, "client.crt")

	// 生成私钥
	cmd := exec.Command("openssl", "genrsa", "-out", clientKeyPath, "2048")
	if err := cmd.Run(); err != nil {
		return "", "", fmt.Errorf("gen key failed: %w", err)
	}

	// 生成 CSR
	cmd = exec.Command("openssl", "req", "-new", "-key", clientKeyPath,
		"-out", clientCsrPath, "-subj", fmt.Sprintf("/CN=%s", commonName))
	if err := cmd.Run(); err != nil {
		return "", "", fmt.Errorf("gen csr failed: %w", err)
	}

	// 签发证书
	cmd = exec.Command("openssl", "x509", "-req", "-in", clientCsrPath,
		"-CA", caPath, "-CAkey", keyPath, "-CAcreateserial",
		"-out", clientCertPath, "-days", fmt.Sprintf("%d", m.certExpireDays))
	if err := cmd.Run(); err != nil {
		return "", "", fmt.Errorf("sign cert failed: %w", err)
	}

	// 读取证书和密钥
	certData, err := os.ReadFile(clientCertPath)
	if err != nil {
		return "", "", err
	}
	keyData, err := os.ReadFile(clientKeyPath)
	if err != nil {
		return "", "", err
	}

	return string(certData), string(keyData), nil
}

// RevokeCertInMemory 在内存中吊销证书（更新 CRL）
func (m *MemoryPKIManager) RevokeCertInMemory(clientCert, currentCRL string) (newCRL string, err error) {
	tmpDir, err := os.MkdirTemp("", "pki-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	// 写入 CA 和客户端证书
	caPath := filepath.Join(tmpDir, "ca.crt")
	keyPath := filepath.Join(tmpDir, "ca.key")
	certPath := filepath.Join(tmpDir, "client.crt")
	crlPath := filepath.Join(tmpDir, "crl.pem")

	os.WriteFile(caPath, []byte(m.caCert), 0600)
	os.WriteFile(keyPath, []byte(m.caKey), 0600)
	os.WriteFile(certPath, []byte(clientCert), 0600)
	if currentCRL != "" {
		os.WriteFile(crlPath, []byte(currentCRL), 0600)
	}

	// 吊销证书并生成新 CRL
	cmd := exec.Command("openssl", "ca", "-revoke", certPath,
		"-keyfile", keyPath, "-cert", caPath, "-config", "/dev/null")
	cmd.Run() // 忽略错误（可能已吊销）

	// 生成 CRL
	cmd = exec.Command("openssl", "ca", "-gencrl", "-keyfile", keyPath,
		"-cert", caPath, "-out", crlPath, "-config", "/dev/null")
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("gen crl failed: %w", err)
	}

	crlData, err := os.ReadFile(crlPath)
	if err != nil {
		return "", err
	}

	return string(crlData), nil
}
