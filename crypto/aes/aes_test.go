package aes

import "testing"

func TestGCMRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef")
	ct, err := AESGCMEncrypt([]byte("hello aes gcm"), key)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	pt, err := AESGCMDecrypt(ct, key)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if string(pt) != "hello aes gcm" {
		t.Fatalf("round trip mismatch: %s", pt)
	}
}

func TestCBCRoundTripAndBadInput(t *testing.T) {
	const (
		key = "MDEyMzQ1Njc4OWFiY2RlZg==" // base64("0123456789abcdef")
		iv  = "MDEyMzQ1Njc4OWFiY2RlZg==" // 16 bytes
	)
	ct := Encrypt(key, iv, "secret message")
	if ct == "" {
		t.Fatal("encrypt returned empty")
	}
	if got := Decrypt(key, iv, ct); got != "secret message" {
		t.Fatalf("round trip mismatch: %q", got)
	}
	// 非法输入不应 panic，应返回空串。
	for _, bad := range []struct{ k, v, d string }{
		{"!!!", iv, "data"},        // 非法 base64 key
		{key, "!!!", "data"},       // 非法 base64 iv
		{key, "MQ==", "data"},      // iv 长度错误
		{key, iv, "!!!bad base64"}, // 非法密文
		{key, iv, "MQ=="},          // 密文长度非块整数倍
	} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("panic on bad input %v: %v", bad, r)
				}
			}()
			_ = Decrypt(bad.k, bad.v, bad.d)
		}()
	}
}

func TestECBNoPanicOnEmpty(t *testing.T) {
	key := []byte("0123456789abcdef")
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("AesDecryptECB panic: %v", r)
			}
		}()
		_ = AesDecryptECB("", key)
		_ = AesDecryptECB("!!!bad", key)
	}()
}
