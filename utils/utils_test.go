package utils

import (
	"testing"
	"time"
)

func TestParseParams(t *testing.T) {
	// 修复前：错误判断反向，数字串会得到 0、非数字串反而进失败分支。
	out := ParseParams(map[string]string{
		"num":  "3.14",
		"text": "abc",
	})
	if v, ok := out["num"].(float64); !ok || v != 3.14 {
		t.Fatalf("num should parse to float64 3.14, got %#v", out["num"])
	}
	if v, ok := out["text"].(string); !ok || v != "abc" {
		t.Fatalf("text should stay string, got %#v", out["text"])
	}
}

func TestMd5(t *testing.T) {
	// 已知值校验，保证 hex 输出与原 fmt.Sprintf("%x") 一致。
	if got := Md5("hello"); got != "5d41402abc4b2a76b9719d911017c592" {
		t.Fatalf("Md5 mismatch: %s", got)
	}
}

func TestPathExists(t *testing.T) {
	if !PathExists(".") {
		t.Fatal("existing path should be true")
	}
	if PathExists("./definitely_not_exists_xyz") {
		t.Fatal("missing path should be false")
	}
}

func TestSetTimeout(t *testing.T) {
	fired := make(chan struct{})
	cancel := SetTimeout(func() { close(fired) }, 60)
	// 取消后不应触发。
	cancel()
	select {
	case <-fired:
		t.Fatal("cancelled timeout must not fire")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestSetInterval(t *testing.T) {
	count := 0
	stop := SetInterval(func() { count++ }, 20*time.Millisecond)
	<-time.After(90 * time.Millisecond)
	close(stop)
	if count < 2 {
		t.Fatalf("interval should fire multiple times, got %d", count)
	}
}
