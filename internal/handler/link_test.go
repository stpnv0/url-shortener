package handler

import (
	"testing"

	"github.com/wb-go/wbf/logger"
)

func newTestLogger(t *testing.T) logger.Logger {
	t.Helper()
	log, err := logger.InitLogger("slog", "test", "test")
	if err != nil {
		t.Fatalf("init logger: %v", err)
	}
	return log
}
