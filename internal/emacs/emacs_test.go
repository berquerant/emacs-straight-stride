package emacs

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFakeEmacs(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "fake-emacs")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\"\n"
	if err := os.WriteFile(bin, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestClientOutput(t *testing.T) {
	bin := writeFakeEmacs(t)
	base := make([]string, 2, 10)
	base[0] = "--init-directory"
	base[1] = "/tmp/emacsd"
	c := NewClient(bin, base...)

	out, err := c.Output(t.Context(), "--eval", "(+ 1 2)")
	if err != nil {
		t.Fatalf("Output failed: %v", err)
	}
	want := "--init-directory\n/tmp/emacsd\n--batch\n--quick\n--eval\n(+ 1 2)"
	if out != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}

	out2, err := c.Output(t.Context(), "--eval", "ok")
	if err != nil {
		t.Fatalf("second Output failed: %v", err)
	}
	want2 := "--init-directory\n/tmp/emacsd\n--batch\n--quick\n--eval\nok"
	if out2 != want2 {
		t.Fatalf("second call got:\n%s\nwant:\n%s", out2, want2)
	}
}
