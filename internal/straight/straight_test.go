package straight

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/berquerant/emacs-straight-stride/internal/emacs"
)

func TestClientReadInfo(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "fake-emacs")
	script := `#!/bin/sh
echo '{"meta":{"base_dir":"/b","repo_dir":"/r","build_dir":"/bd","build_cache":"/bc","modified_dir":"/m"},"profile":{"foo":"abc"},"packages":["foo"],"directories":["/r/foo"]}'
`
	if err := os.WriteFile(bin, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	c, err := NewClient(emacs.NewClient(bin))
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer c.Close()

	info, err := c.ReadInfo(t.Context())
	if err != nil {
		t.Fatalf("ReadInfo failed: %v", err)
	}
	if info.Meta.BaseDir != "/b" || len(info.Packages) != 1 || info.Packages[0] != "foo" {
		t.Fatalf("unexpected info: %+v", info)
	}
}

func TestClientUpdateQuoting(t *testing.T) {
	argsFile := filepath.Join(t.TempDir(), "args.txt")
	bin := filepath.Join(t.TempDir(), "fake-emacs")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"" + argsFile + "\"\n"
	if err := os.WriteFile(bin, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	c, err := NewClient(emacs.NewClient(bin))
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer c.Close()

	if err := c.Update(t.Context(), `pkg"name`); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	b, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `(my-straight-update '("pkg\"name"))`) {
		t.Fatalf("expected escaped package name, got:\n%s", b)
	}
}
