package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAsyncLoggerWritesFile(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "activity.log")
	logger, err := NewLogger(logPath, 8)
	if err != nil {
		t.Fatalf("init logger: %v", err)
	}

	logger.Log("report.create", 1, "MLR-2026-0001", "test event")
	if err := logger.Close(); err != nil {
		t.Fatalf("close logger: %v", err)
	}

	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	if !strings.Contains(string(raw), "MLR-2026-0001") {
		t.Fatalf("expected ticket code in log output, got: %s", string(raw))
	}
}
