package conf

import (
	"os"
	"path/filepath"
	"testing"

	yaml "gopkg.in/yaml.v3"
)

func TestExpandEnvKeepMissing(t *testing.T) {
	t.Setenv("BSM_TEST_VAR", "val")
	t.Setenv("BSM_TEST_PORT", "8080")
	in := "password: $2a$10$abcdefghijklmnopqrstuv\nhost: $BSM_TEST_VAR\nother: ${BSM_TEST_VAR}/x\nmiss: ${NOT_SET_XYZ_123}\nport: ${BSM_TEST_PORT}\nprice: $5\n"
	want := "password: $2a$10$abcdefghijklmnopqrstuv\nhost: val\nother: val/x\nmiss: ${NOT_SET_XYZ_123}\nport: 8080\nprice: $5\n"
	if got := expandEnvKeepMissing(in); got != want {
		t.Fatalf("expandEnvKeepMissing:\n got=%q\nwant=%q", got, want)
	}
}

func TestYamlHasTopKey(t *testing.T) {
	var root yaml.Node
	if err := yaml.Unmarshal([]byte("Service: demo\nPort: 80\n"), &root); err != nil {
		t.Fatal(err)
	}
	if !yamlHasTopKey(&root, "Service") || yamlHasTopKey(&root, "Missing") {
		t.Fatal("yamlHasTopKey mismatch")
	}
	var empty yaml.Node
	if err := yaml.Unmarshal([]byte(""), &empty); err != nil {
		t.Fatal(err)
	}
	if yamlHasTopKey(&empty, "Service") {
		t.Fatal("empty doc should not contain Service")
	}
}

type demoCfg struct {
	Service   string `yaml:"Service"`
	SecretKey string `yaml:"SecretKey"`
	Port      string `yaml:"Port"`
}

func TestNewLoadsConfigWithBcryptHashAndEnv(t *testing.T) {
	dir := t.TempDir()
	etc := filepath.Join(dir, "etc")
	if err := os.MkdirAll(etc, 0755); err != nil {
		t.Fatal(err)
	}
	content := "Service: demo\nSecretKey: $2a$10$abcdefghijklmnopqrstuv\nPort: ${BSM_TEST_CONF_PORT}\n"
	if err := os.WriteFile(filepath.Join(etc, "demo_dev.yaml"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BSM_Prefix", dir)
	t.Setenv("BSM_RuntimeMode", "dev")
	t.Setenv("BSM_TEST_CONF_PORT", "9090")

	var cfg demoCfg
	New("demo", &cfg)
	if cfg.Service != "demo" {
		t.Fatalf("Service = %q", cfg.Service)
	}
	if cfg.SecretKey != "$2a$10$abcdefghijklmnopqrstuv" {
		t.Fatalf("bcrypt hash mangled: %q", cfg.SecretKey)
	}
	if cfg.Port != "9090" {
		t.Fatalf("Port = %q", cfg.Port)
	}
}
