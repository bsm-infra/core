package infra

import (
	"testing"
)

func TestErrorNilDoesNotPanic(t *testing.T) {
	ctx, recorder := newTestContext()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Error(nil) panicked: %v", r)
		}
	}()
	Response.Error(ctx, nil)
	body := recorder.Body.String()
	if !contains(body, `"code":500`) || !contains(body, "Internal Server Error") {
		t.Fatalf("unexpected body: %s", body)
	}
}
