package third

import "testing"

func TestWeChatPKCS7UnpadValidation(t *testing.T) {
	// 填充值大于 blockSize 但 <= len(data)（32），应被拒绝
	data := make([]byte, 32)
	for i := 16; i < 32; i++ {
		data[i] = 20
	}
	if _, err := WeChatPKCS7Unpad(data, 16); err == nil {
		t.Fatal("padding > blockSize should be rejected")
	}

	// 合法填充
	good := make([]byte, 32)
	for i := 16; i < 32; i++ {
		good[i] = 16
	}
	out, err := WeChatPKCS7Unpad(good, 16)
	if err != nil || len(out) != 16 {
		t.Fatalf("valid padding failed: len=%d err=%v", len(out), err)
	}
}
