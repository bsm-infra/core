package token

import "testing"

const testSecret = "0123456789abcdef" // 16 bytes

func TestGenerateParseJwt(t *testing.T) {
	tok, err := New(testSecret).GenerateJwt(1, "alice", "web", "admin", nil, nil)
	if err != nil {
		t.Fatalf("GenerateJwt: %v", err)
	}
	claims, err := New(testSecret).ParseJwt(tok)
	if err != nil {
		t.Fatalf("ParseJwt: %v", err)
	}
	if claims.ID != 1 || claims.Identity != "alice" || claims.Role != "admin" {
		t.Fatalf("claims mismatch: %+v", claims)
	}
}

func TestParseJwtInvalidNoPanic(t *testing.T) {
	for _, bad := range []string{"", "abc", "a.b.c", "...."} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("ParseJwt(%q) panicked: %v", bad, r)
				}
			}()
			if _, err := New(testSecret).ParseJwt(bad); err == nil {
				t.Fatalf("ParseJwt(%q) should error", bad)
			}
		}()
	}
}

func TestIsExpiredNoPanic(t *testing.T) {
	// 缺少 exp 声明的 token（payload 为 {}），旧实现会 nil 解引用 panic。
	bad := "eyJhbGciOiJIUzI1NiJ9.e30.signature"
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("IsExpired panicked: %v", r)
			}
		}()
		if expired, err := New(testSecret).IsExpired(bad); err != nil || !expired {
			t.Fatalf("IsExpired: expired=%v err=%v", expired, err)
		}
	}()
}
