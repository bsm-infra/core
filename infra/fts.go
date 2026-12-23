package infra

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/bsm-infra/core/errcode"
)

var FTS fts

// FTSTimeout FTS 请求默认超时时间。
const FTSTimeout = 30 * time.Second

type fts struct {
	Endpoint string
	// Timeout 单次请求超时；<=0 时使用 FTSTimeout。
	Timeout time.Duration
}

// SaveTo 将缓冲区内容以 POST 方式上传到 Endpoint。
// header: 附加的请求头（会覆盖默认的 Content-Type）。
func (o *fts) SaveTo(buf *bytes.Buffer, header map[string]string) (string, error) {
	req, err := http.NewRequest(http.MethodPost, o.Endpoint, buf)
	if err != nil {
		return "", errcode.NewError(110, "Request to the URL: "+err.Error())
	}

	req.Header.Set("Content-Type", "application/octet-stream")
	for key, val := range header {
		req.Header.Set(key, val)
	}

	timeout := o.Timeout
	if timeout <= 0 {
		timeout = FTSTimeout
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", errcode.NewError(111, "Client Do: "+err.Error())
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", errcode.NewError(112, "Read response body: "+err.Error())
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return string(respBody), fmt.Errorf("fts status %d: %s", resp.StatusCode, string(respBody))
	}
	return string(respBody), nil
}
