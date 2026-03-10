package config

import (
	"os"
	"testing"
)

func TestK8sRequiresPostgres(t *testing.T) {
	// 创建临时配置文件
	configContent := `
server:
  host: 0.0.0.0
  port: 8080

database:
  type: sqlite
  dsn: test.db

k8s:
  enabled: true
  kubeconfig: ""
`
	tmpFile, err := os.CreateTemp("", "config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	// 设置环境变量指向临时配置
	os.Setenv("VIPER_CONFIG_FILE", tmpFile.Name())
	defer os.Unsetenv("VIPER_CONFIG_FILE")

	// 这应该会 panic，因为 K8s 模式不支持 SQLite
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic when using SQLite with K8s mode, but didn't panic")
		}
	}()

	Load()
}

func TestK8sWithPostgres(t *testing.T) {
	// 创建临时配置文件
	configContent := `
server:
  host: 0.0.0.0
  port: 8080

database:
  type: postgres
  dsn: "host=localhost port=5432 user=test password=test dbname=test"

k8s:
  enabled: true
  kubeconfig: ""
`
	tmpFile, err := os.CreateTemp("", "config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	// 这应该正常工作
	cfg := Load()
	if cfg.Database.Type != "postgres" {
		t.Errorf("Expected postgres, got %s", cfg.Database.Type)
	}
	if !cfg.K8s.Enabled {
		t.Error("Expected K8s to be enabled")
	}
}
