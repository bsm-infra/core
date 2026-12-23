package token

import (
	"testing"
	"time"

	"github.com/bsm-infra/core/vars"
	"github.com/golang-jwt/jwt/v5"
)

func TestParseJwtRejectsNonHS256(t *testing.T) {
	const secret = "0123456789abcdef"
	tk := New(secret)

	claims := Claims{
		ID: 1,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS512, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tk.ParseJwt(signed); err == nil {
		t.Fatal("HS512 token should be rejected when only HS256 is allowed")
	}

	// HS256 正常签发与解析
	good, err := tk.GenerateJwt(2, "ident", "client", "user", nil, nil)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	parsed, err := tk.ParseJwt(good)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if parsed.ID != 2 || parsed.Identity != "ident" {
		t.Fatalf("claims mismatch: %+v", parsed)
	}
	_ = vars.JwtExpire
}
