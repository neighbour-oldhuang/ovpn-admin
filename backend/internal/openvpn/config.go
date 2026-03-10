package openvpn

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// ConfigGenerator 配置文件生成器
type ConfigGenerator struct {
	baseDir string
}

func NewConfigGenerator(baseDir string) *ConfigGenerator {
	return &ConfigGenerator{baseDir: baseDir}
}

// ServerConfigParams 服务端配置参数
type ServerConfigParams struct {
	Port            int
	Protocol        string
	Network         string
	Netmask         string
	DNS             []string
	Routes          []string
	Cipher          string
	Auth            string
	MgmtHost        string
	MgmtPort        int
	CAPath          string
	CertPath        string
	KeyPath         string
	DHPath          string
	TLSAuthPath     string
	CRLPath         string
	ClientConfigDir string
	LogPath         string
	StatusPath      string
	Compression     string
	MaxClients      int
	TLSVersionMin   string
	RedirectGateway bool
	ClientToClient  bool
	DuplicateCN     bool
	IPv6Network     string
}

const serverConfigTemplate = `# OpenVPN Server Configuration
port {{.Port}}
proto {{.Protocol}}
dev tun
topology subnet

ca {{.CAPath}}
cert {{.CertPath}}
key {{.KeyPath}}
dh {{.DHPath}}
{{if .TLSAuthPath}}tls-auth {{.TLSAuthPath}} 0{{end}}
{{if .CRLPath}}crl-verify {{.CRLPath}}{{end}}
{{if .TLSVersionMin}}tls-version-min {{.TLSVersionMin}}{{end}}

server {{.Network}} {{.Netmask}}
{{if .IPv6Network}}server-ipv6 {{.IPv6Network}}{{end}}
ifconfig-pool-persist /var/log/openvpn/ipp.txt

{{range .DNS}}push "dhcp-option DNS {{.}}"
{{end}}
{{range .Routes}}push "route {{.}}"
{{end}}
{{if .RedirectGateway}}push "redirect-gateway def1 bypass-dhcp"{{end}}

client-config-dir {{.ClientConfigDir}}
{{if .ClientToClient}}client-to-client{{end}}
{{if .DuplicateCN}}duplicate-cn{{end}}
keepalive 10 120
cipher {{.Cipher}}
auth {{.Auth}}
{{if .Compression}}compress {{.Compression}}{{end}}

# MFA 认证
script-security 2
auth-user-pass-verify /app/scripts/openvpn-auth.sh via-file
username-as-common-name

max-clients {{.MaxClients}}
persist-key
persist-tun

status {{.StatusPath}} 10
log-append {{.LogPath}}
verb 3
mute 20

management {{.MgmtHost}} {{.MgmtPort}}
`

// GenerateServerConfig 生成服务端配置
func (g *ConfigGenerator) GenerateServerConfig(params ServerConfigParams, outputPath string) error {
	tmpl, err := template.New("server").Parse(serverConfigTemplate)
	if err != nil {
		return err
	}

	f, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	return tmpl.Execute(f, params)
}

// ClientConfigParams 客户端配置参数
type ClientConfigParams struct {
	ServerHost  string
	ServerPort  int
	Protocol    string
	CommonName  string
	CA          string
	Cert        string
	Key         string
	TLSAuth     string
	Cipher      string
	Auth        string
	Compression string
	MFAEnabled  bool
}

const clientConfigTemplate = `client
dev tun
proto {{.Protocol}}
remote {{.ServerHost}} {{.ServerPort}}
resolv-retry infinite
nobind
persist-key
persist-tun

# MFA 认证（如果启用）
{{if .MFAEnabled}}auth-user-pass{{end}}

remote-cert-tls server
cipher {{.Cipher}}
auth {{.Auth}}
{{if .Compression}}compress {{.Compression}}{{end}}

verb 3

<ca>
{{.CA}}
</ca>

<cert>
{{.Cert}}
</cert>

<key>
{{.Key}}
</key>

{{if .TLSAuth}}<tls-auth>
{{.TLSAuth}}
</tls-auth>
key-direction 1{{end}}
`

// GenerateClientConfig 生成客户端配置
func (g *ConfigGenerator) GenerateClientConfig(params ClientConfigParams) (string, error) {
	tmpl, err := template.New("client").Parse(clientConfigTemplate)
	if err != nil {
		return "", err
	}

	var result strings.Builder
	if err := tmpl.Execute(&result, params); err != nil {
		return "", err
	}

	return result.String(), nil
}

// GenerateClientSpecificConfig 生成客户端特定配置(CCD)
func (g *ConfigGenerator) GenerateClientSpecificConfig(commonName, staticIP string, routes []string, ccdDir string) error {
	var config strings.Builder

	if staticIP != "" {
		config.WriteString(fmt.Sprintf("ifconfig-push %s 255.255.255.0\n", staticIP))
	}

	for _, route := range routes {
		config.WriteString(fmt.Sprintf("iroute %s\n", route))
	}

	ccdPath := filepath.Join(ccdDir, commonName)
	return os.WriteFile(ccdPath, []byte(config.String()), 0644)
}
