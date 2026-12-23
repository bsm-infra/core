package utils

import (
	"context"
	"time"
)

// SetTimeout 在 timeout 秒后执行 f，返回的 CancelFunc 可提前取消。
// 直接基于 time.AfterFunc 实现，避免手动 goroutine + channel。
func SetTimeout(f func(), timeout int) context.CancelFunc {
	timer := time.AfterFunc(time.Duration(timeout)*time.Second, f)
	return func() { timer.Stop() }
}

func SetInterval(what func(), delay time.Duration) chan bool {
	ticker := time.NewTicker(delay)
	stopIt := make(chan bool)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-stopIt:
				return
			case <-ticker.C:
				what()
			}
		}
	}()

	// return the bool channel to use it as a stopper
	return stopIt
}
