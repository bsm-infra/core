package logger

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bsm-infra/core/conf"
	"github.com/bsm-infra/core/vars"
)

func newTestLogger(t *testing.T, console, file bool) (*Logger, string) {
	t.Helper()
	dir := t.TempDir()
	l, err := NewLogger(&conf.LogConf{
		Name:    "UnitTest",
		Level:   vars.INFO,
		Dir:     dir,
		Console: console,
		File:    file,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l, dir
}

func logFilePath(dir, name string) string {
	return filepath.Join(dir, name+"_"+time.Now().Format("2006-01-02")+".log")
}

func TestLoggerLevelAndFileConfig(t *testing.T) {
	l, dir := newTestLogger(t, false, true)
	l.Debug("hidden-debug")
	l.Info("visible-info")
	l.SetLevel(vars.DEBUG)
	l.Debug("now-visible")

	data, err := os.ReadFile(logFilePath(dir, "unittest"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if strings.Contains(s, "hidden-debug") {
		t.Fatalf("debug should be filtered at INFO: %s", s)
	}
	if !strings.Contains(s, "visible-info") || !strings.Contains(s, "now-visible") {
		t.Fatalf("expected messages missing: %s", s)
	}
}

func TestLoggerDisabledFileCreatesNoLogFile(t *testing.T) {
	l, dir := newTestLogger(t, false, false)
	l.Info("discarded")
	if _, err := os.Stat(logFilePath(dir, "unittest")); !os.IsNotExist(err) {
		t.Fatalf("log file should not be created when File=false, err=%v", err)
	}
}

func TestLoggerRotationAndConcurrency(t *testing.T) {
	l, dir := newTestLogger(t, false, true)
	l.Info("before-rotate")

	// 模拟跨天
	l.mu.Lock()
	l.currentDate = "2000-01-01"
	l.mu.Unlock()
	l.Info("after-rotate")

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				if i%10 == 0 {
					l.SetLevel(vars.DEBUG)
				}
				l.Infof("concurrent-%d-%d", i, j)
			}
		}(i)
	}
	wg.Wait()

	data, err := os.ReadFile(logFilePath(dir, "unittest"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if !strings.Contains(s, "before-rotate") || !strings.Contains(s, "after-rotate") || !strings.Contains(s, "concurrent-0-0") {
		t.Fatalf("missing log content after rotation: %s", s)
	}
}
