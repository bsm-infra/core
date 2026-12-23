package aes

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestDecryptECBNoPanicOnBadCiphertext(t *testing.T) {
	key := []byte("0123456789abcdef")
	for _, s := range []string{"", "!!!bad", base64.StdEncoding.EncodeToString([]byte("12345"))} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("AesDecryptECB(%q) panic: %v", s, r)
				}
			}()
			if got := AesDecryptECB(s, key); got != nil {
				t.Fatalf("AesDecryptECB(%q) should return nil", s)
			}
		}()
	}
}

func TestECBRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef")
	for _, plain := range []string{"", "hello", "0123456789abcdef", "12345678901234567890"} {
		ct := AesEncryptECB([]byte(plain), key)
		if ct == "" {
			t.Fatalf("encrypt %q returned empty", plain)
		}
		got := AesDecryptECB(ct, key)
		if string(got) != plain {
			t.Fatalf("round trip %q => %q", plain, string(got))
		}
	}
}

func TestDecryptCBCTampered(t *testing.T) {
	const (
		key = "MDEyMzQ1Njc4OWFiY2RlZg=="
		iv  = "MDEyMzQ1Njc4OWFiY2RlZg=="
	)
	ct := Encrypt(key, iv, "secret")
	raw, _ := base64.StdEncoding.DecodeString(ct)
	raw[len(raw)-1] ^= 0xff
	if got := Decrypt(key, iv, base64.StdEncoding.EncodeToString(raw)); got != "" {
		t.Fatalf("tampered ciphertext should decrypt to empty, got %q", got)
	}
	// 正确结果不受影响
	if got := Decrypt(key, iv, ct); got != "secret" {
		t.Fatalf("round trip mismatch: %q", got)
	}
	_ = bytes.Equal
}
