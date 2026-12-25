package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveInitEl(t *testing.T) {
	cmd := newRootCmd()
	if got := resolveInitEl(cmd, "/tmp/emacsd"); got != filepath.Join("/tmp/emacsd", "init.el") {
		t.Fatalf("default init-el = %q", got)
	}
	if err := cmd.ParseFlags([]string{"--init-el", "/custom/init.el"}); err != nil {
		t.Fatal(err)
	}
	if got := resolveInitEl(cmd, "/tmp/emacsd"); got != "/custom/init.el" {
		t.Fatalf("custom init-el = %q, want /custom/init.el", got)
	}
}

func TestInfoCmdHasWorkerFlag(t *testing.T) {
	var buf bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"info", "--help"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("info --help failed: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "-w, --worker int") {
		t.Errorf("expected --worker flag in info help, got:\n%s", out)
	}
	if strings.Contains(out, "grinfo-worker") || strings.Contains(out, "minimum-release-age") {
		t.Errorf("unexpected legacy flag in info help:\n%s", out)
	}
}

func TestUpdateAndPruneValidation(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "update requires all or package", args: []string{"update"}},
		{name: "prune repo requires all or pattern", args: []string{"prune", "repo"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			cmd := newRootCmd()
			cmd.SetOut(&buf)
			cmd.SetErr(&buf)
			cmd.SetArgs(tc.args)
			if err := cmd.Execute(); err == nil {
				t.Fatalf("expected error for %v, got nil", tc.args)
			}
		})
	}
}

func TestNewEmacsClientUsesInitElFlag(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "fake-emacs")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"), 0755); err != nil {
		t.Fatal(err)
	}

	cmd := newRootCmd()
	if err := cmd.ParseFlags([]string{"--emacs", bin, "--emacsd", "/tmp/emacsd", "--init-el", "/custom/my-init.el"}); err != nil {
		t.Fatal(err)
	}

	c, err := newEmacsClient(cmd)
	if err != nil {
		t.Fatalf("newEmacsClient failed: %v", err)
	}
	out, err := c.Output(t.Context())
	if err != nil {
		t.Fatalf("Output failed: %v", err)
	}
	if !strings.Contains(out, "--load\n/custom/my-init.el") {
		t.Fatalf("expected custom init-el in args, got:\n%s", out)
	}
}

func TestGetCmdWritesJSON(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "fake-emacs")
	script := `#!/bin/sh
echo '{"meta":{"base_dir":"/b","repo_dir":"/r","build_dir":"/bd","build_cache":"/bc","modified_dir":"/m"},"profile":{"foo":"abc"},"packages":["foo"],"directories":["/r/foo"]}'
`
	if err := os.WriteFile(bin, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"get", "--emacs", bin, "--emacsd", "/tmp/emacsd"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if !strings.Contains(buf.String(), `"packages":["foo"]`) {
		t.Fatalf("unexpected get output: %s", buf.String())
	}
}
