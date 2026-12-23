package elastic

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/elastic/go-elasticsearch/v9/esapi"
)

func TestBufferResponseBodyReadableAfterReturn(t *testing.T) {
	res := &esapi.Response{
		StatusCode: 200,
		Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
	}
	got, err := bufferResponse(res, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer got.Body.Close()
	// 函数返回后调用方仍能读取完整响应体（修复前 Body 已被 defer Close）
	b1, err := io.ReadAll(got.Body)
	if err != nil || string(b1) != `{"ok":true}` {
		t.Fatalf("read after return: %q %v", b1, err)
	}
}

func TestBufferResponseError(t *testing.T) {
	if got, err := bufferResponse(nil, errors.New("boom")); got != nil || err == nil {
		t.Fatal("expected nil response and error")
	}
}
