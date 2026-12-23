package infra

import (
	"errors"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func newTestContext() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	return ctx, recorder
}

func TestErrorUsesGRPCCode(t *testing.T) {
	ctx, recorder := newTestContext()
	Response.Error(ctx, status.Error(codes.NotFound, "gone"))
	if recorder.Code != 200 {
		t.Fatalf("HTTP status should stay 200 per convention, got %d", recorder.Code)
	}
	body := recorder.Body.String()
	if !contains(body, `"code":5`) || !contains(body, "gone") {
		t.Fatalf("unexpected body: %s", body)
	}
}

func TestErrorPlainMessage(t *testing.T) {
	ctx, recorder := newTestContext()
	Response.Error(ctx, errors.New("plain boom"))
	if !contains(recorder.Body.String(), "plain boom") {
		t.Fatalf("unexpected body: %s", recorder.Body.String())
	}
}

// 并发调用 Success/Error 不得互相串扰（修复前共享全局实例存在数据竞争）。
func TestReplyConcurrentSafe(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ctx, recorder := newTestContext()
			if i%2 == 0 {
				Response.Success(ctx, map[string]int{"i": i})
			} else {
				Response.Error(ctx, status.Error(codes.InvalidArgument, "bad"))
			}
			_ = recorder.Body.String()
		}(i)
	}
	wg.Wait()
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}
