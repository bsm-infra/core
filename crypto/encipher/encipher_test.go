package encipher

import (
	"encoding/base64"
	"testing"
	"time"
)

func TestParseTokenAesShortCiphertextNoPanic(t *testing.T) {
	New("0123456789abcdef")
	bad := []string{
		base64.StdEncoding.EncodeToString([]byte("abc")), // 非块长度整数倍
		"",
		"!!!not-base64!!!",
	}
	for _, tok := range bad {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("ParseTokenAes(%q) panic: %v", tok, r)
				}
			}()
			if _, err := ParseTokenAes(tok); err == nil {
				t.Fatalf("ParseTokenAes(%q) should fail", tok)
			}
		}()
	}
}

func TestParseTokenAesNullPlaintextNoPanic(t *testing.T) {
	New("0123456789abcdef")
	tok, err := AesEncryptCBC([]byte("null"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ParseTokenAes(null) panic: %v", r)
		}
	}()
	if _, err := ParseTokenAes(tok); err == nil {
		t.Fatal("null claims should be rejected")
	}
}

func TestGenerateAndParseTokenAes(t *testing.T) {
	New("0123456789abcdef")
	tok, err := GenerateTokenAes(7, "ident-1", "client-1", "admin", "owner-1", map[string]string{"role": "admin"})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	claims, err := ParseTokenAes(tok)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.ID != 7 || claims.Identity != "ident-1" || claims.Role != "admin" {
		t.Fatalf("claims mismatch: %+v", claims)
	}
	if claims.ExpiresAt < time.Now().Unix() {
		t.Fatalf("token should not be expired: %d", claims.ExpiresAt)
	}
}

func TestPKCS7UnPaddingValidation(t *testing.T) {
	blockSize := 16
	// 非法填充字节 0
	if got := PKCS7UnPadding(make([]byte, 16), blockSize); got != nil {
		t.Fatalf("zero padding should be rejected, got %v", got)
	}
	// 填充长度大于块大小（20 > 16）
	bad := make([]byte, 32)
	for i := len(bad) - 20; i < len(bad); i++ {
		bad[i] = 20
	}
	if got := PKCS7UnPadding(bad, blockSize); got != nil {
		t.Fatalf("padding > blocksize should be rejected")
	}
	// 填充字节不一致
	bad2 := make([]byte, 32)
	for i := range bad2 {
		bad2[i] = 3
	}
	bad2[31] = 2
	if got := PKCS7UnPadding(bad2, blockSize); got != nil {
		t.Fatalf("inconsistent padding should be rejected")
	}
	// 正常填充
	good := make([]byte, 16)
	for i := 13; i < 16; i++ {
		good[i] = 3
	}
	got := PKCS7UnPadding(good, blockSize)
	if len(got) != 13 {
		t.Fatalf("expected 13 bytes, got %d", len(got))
	}
}
