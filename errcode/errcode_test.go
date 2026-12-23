package errcode

import (
	"sync"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestNewErrorConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_ = NewError(9000+i%5, "dyn")
			_, _ = ErrorMessage(9000 + i%5)
		}(i)
	}
	wg.Wait()
	if msg, ok := ErrorMessage(9001); !ok || msg == "" {
		t.Fatal("expected error message recorded")
	}
}

func TestStringNilError(t *testing.T) {
	if err := String(nil, "detail"); err == nil {
		t.Fatal("String(nil) should not return nil")
	}
	err := String(ErrInvalidArgument, "detail")
	if status.Code(err) != status.Code(ErrInvalidArgument) {
		t.Fatalf("code changed: %v", status.Code(err))
	}
	_ = codes.OK
}
