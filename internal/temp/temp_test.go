package temp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirLifecycle(t *testing.T) {
	prefix := filepath.Join("stride-test-temp", t.Name())
	d, err := NewDir(prefix)
	if err != nil {
		t.Fatalf("NewDir failed: %v", err)
	}
	if _, err := os.Stat(d.Path()); err != nil {
		t.Fatalf("expected dir to exist: %v", err)
	}

	target := d.Join("file.txt")
	if err := os.WriteFile(target, []byte("ok"), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	if err := d.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if _, err := os.Stat(d.Path()); !os.IsNotExist(err) {
		t.Fatalf("expected dir to be removed, got err=%v", err)
	}

	d1, err := NewDir("stride/test")
	if err != nil {
		t.Fatalf("NewDir d1 failed: %v", err)
	}
	defer d1.Close()
	d2, err := NewDir("stride/test")
	if err != nil {
		t.Fatalf("NewDir d2 failed: %v", err)
	}
	defer d2.Close()
	if d1.Path() == d2.Path() {
		t.Fatalf("expected unique temp dirs, both returned %q", d1.Path())
	}
}
