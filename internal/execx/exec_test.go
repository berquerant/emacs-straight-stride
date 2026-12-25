package execx

import (
	"errors"
	"strings"
	"testing"
)

func TestCmdOutput(t *testing.T) {
	got, err := NewCmd(t.Context(), "sh", "-c", "printf '  hello world  \n'").Output()
	if err != nil {
		t.Fatalf("Output failed: %v", err)
	}
	if got != "hello world" {
		t.Fatalf("got %q, want %q", got, "hello world")
	}

	_, err = NewCmd(t.Context(), "sh", "-c", "echo boom >&2; exit 2").Output()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrCmd) {
		t.Errorf("expected errors.Is(err, ErrCmd), got %v", err)
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("expected stderr in error, got %v", err)
	}
}

func TestCmdRun(t *testing.T) {
	if err := NewCmd(t.Context(), "true").Run(); err != nil {
		t.Fatalf("Run(true) failed: %v", err)
	}
	err := NewCmd(t.Context(), "false").Run()
	if !errors.Is(err, ErrCmd) {
		t.Fatalf("expected ErrCmd for false, got %v", err)
	}
}
