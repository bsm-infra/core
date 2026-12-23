package rsa

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"testing"
)

func TestRSAEncryptDecryptRoundTrip(t *testing.T) {
	pub, pri, ok := RSAGenKey(1024)
	if !ok {
		t.Fatal("generate key failed")
	}
	ct := Encrypt(pub, "hello rsa")
	if ct == "" {
		t.Fatal("Encrypt returned empty")
	}
	if pt := Decrypt(pri, ct); pt != "hello rsa" {
		t.Fatalf("Decrypt mismatch: %q", pt)
	}

	oaepCT, err := EncryptWithPublicKey(pub, "hello oaep")
	if err != nil {
		t.Fatalf("EncryptWithPublicKey(PEM): %v", err)
	}
	pt, err := DecryptWithPrivateKey(pri, oaepCT)
	if err != nil {
		t.Fatalf("DecryptWithPrivateKey: %v", err)
	}
	if pt != "hello oaep" {
		t.Fatalf("OAEP mismatch: %q", pt)
	}
}

func TestEncryptWithNonRSAPublicKeyNoPanic(t *testing.T) {
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&ecKey.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	pubPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("panic on ECDSA public key: %v", r)
		}
	}()
	if got := Encrypt(pubPEM, "data"); got != "" {
		t.Fatalf("Encrypt should return empty for non-RSA key, got %q", got)
	}
	if _, err := EncryptWithPublicKey(pubPEM, "data"); err == nil {
		t.Fatal("EncryptWithPublicKey should fail for non-RSA key")
	}
}
