package logx

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

func TestSetupAndErr(t *testing.T) {
	var buf bytes.Buffer
	Setup(&buf, false)

	slog.Debug("hidden")
	slog.Info("shown", Err(errors.New("boom")), Err(nil))

	out := buf.String()
	if strings.Contains(out, "hidden") {
		t.Errorf("expected debug log to be suppressed, got %q", out)
	}
	if !strings.Contains(out, "shown") || !strings.Contains(out, "err=boom") {
		t.Errorf("unexpected output: %q", out)
	}
	if strings.Contains(out, "time=") {
		t.Errorf("expected time attribute to be stripped, got %q", out)
	}
}
