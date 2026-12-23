package env

import (
	"testing"
)

func resetRuntime() {
	runtimeMu.Lock()
	Runtime = nil
	runtimeMu.Unlock()
}

func TestNewEnvProdRequiresSecretAndKeepsLicenceCase(t *testing.T) {
	old := Runtime
	defer func() {
		runtimeMu.Lock()
		Runtime = old
		runtimeMu.Unlock()
	}()

	t.Setenv("BSM_RuntimeMode", "PROD")
	t.Setenv("BSM_JwtSecretKey", "")
	t.Setenv("BSM_Licence", "/Opt/BSM/Licence")
	t.Setenv("BSM_Prefix", "/Opt/BSM")

	resetRuntime()
	rt := NewEnv()
	if rt.Mode != "prod" {
		t.Fatalf("mode = %q", rt.Mode)
	}
	if rt.JwtSecretKey != "" {
		t.Fatalf("prod without BSM_JwtSecretKey should have empty secret, got %q", rt.JwtSecretKey)
	}
	if rt.LicencePath != "/Opt/BSM/Licence" {
		t.Fatalf("LicencePath case mangled: %q", rt.LicencePath)
	}

	// dev 模式允许内置开发密钥
	t.Setenv("BSM_RuntimeMode", "dev")
	t.Setenv("BSM_JwtSecretKey", "")
	resetRuntime()
	dev := NewEnv()
	if dev.JwtSecretKey != devDefaultJwtSecret {
		t.Fatalf("dev mode should use dev default secret, got %q", dev.JwtSecretKey)
	}

	// prod 显式配置密钥生效
	t.Setenv("BSM_RuntimeMode", "prod")
	t.Setenv("BSM_JwtSecretKey", "0123456789abcdef")
	resetRuntime()
	prod := NewEnv()
	if prod.JwtSecretKey != "0123456789abcdef" {
		t.Fatalf("prod secret not applied: %q", prod.JwtSecretKey)
	}
}
