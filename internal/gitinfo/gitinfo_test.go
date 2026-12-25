package gitinfo

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestNewGitLog(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    *GitLog
		wantErr bool
	}{
		{
			name:  "normal commit with pipe and quotes in message",
			input: strings.Join([]string{"abc123", "tree123", "p1 p2", "Alice|Dev", "alice@example.com", "2026-01-02 03:04:05", "1 day ago", "Bob", "bob@example.com", "2026-01-02 04:05:06", "23 hours ago", "'fix|pipe'"}, gitLogSep),
			want: &GitLog{
				Hash:   "abc123",
				Tree:   "tree123",
				Parent: []string{"p1", "p2"},
				Author: GitLogMember{
					Name:    "Alice|Dev",
					Email:   "alice@example.com",
					Date:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
					RelDate: "1 day ago",
				},
				Committer: GitLogMember{
					Name:    "Bob",
					Email:   "bob@example.com",
					Date:    time.Date(2026, 1, 2, 4, 5, 6, 0, time.UTC),
					RelDate: "23 hours ago",
				},
				Message: "'fix|pipe'",
			},
		},
		{
			name:  "root commit has empty parent slice",
			input: strings.Join([]string{"abc123", "tree123", "", "Alice", "alice@example.com", "2026-01-02 03:04:05", "1 day ago", "Alice", "alice@example.com", "2026-01-02 03:04:05", "1 day ago", "init"}, gitLogSep),
			want: &GitLog{
				Hash:   "abc123",
				Tree:   "tree123",
				Parent: []string{},
				Author: GitLogMember{
					Name:    "Alice",
					Email:   "alice@example.com",
					Date:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
					RelDate: "1 day ago",
				},
				Committer: GitLogMember{
					Name:    "Alice",
					Email:   "alice@example.com",
					Date:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
					RelDate: "1 day ago",
				},
				Message: "init",
			},
		},
		{
			name:    "too few fields",
			input:   "abc123" + gitLogSep + "tree123",
			wantErr: true,
		},
		{
			name:    "invalid author date",
			input:   strings.Join([]string{"abc", "tree", "", "A", "a@b", "not-a-date", "now", "B", "b@c", "2026-01-02 03:04:05", "now", "msg"}, gitLogSep),
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := newGitLog(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestParseTagsFromDecoratedLog(t *testing.T) {
	input := strings.Join([]string{
		"aaa111 (HEAD -> main, tag: v1.2.0, origin/main) release v1.2.0",
		"bbb222 normal commit",
		"ccc333 (tag: v1.1.0, tag: v1.1.0-rc1) tagged commit",
	}, "\n")

	got := parseTagsFromDecoratedLog(input)
	want := []string{"v1.2.0", "v1.1.0", "v1.1.0-rc1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if empty := parseTagsFromDecoratedLog(""); len(empty) != 0 {
		t.Fatalf("expected empty slice, got %v", empty)
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Tester",
		"GIT_AUTHOR_EMAIL=tester@example.com",
		"GIT_COMMITTER_NAME=Tester",
		"GIT_COMMITTER_EMAIL=tester@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestLoggerGetLocalRepo(t *testing.T) {
	tmp := t.TempDir()
	remote := filepath.Join(tmp, "remote.git")
	upstream := filepath.Join(tmp, "upstream")
	local := filepath.Join(tmp, "local")

	if err := os.MkdirAll(remote, 0755); err != nil {
		t.Fatal(err)
	}
	runGit(t, remote, "init", "--bare", "--initial-branch=main")
	runGit(t, tmp, "clone", remote, upstream)

	// Commit 1 + tag v0.1.0
	if err := os.WriteFile(filepath.Join(upstream, "a.txt"), []byte("one\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(t, upstream, "add", "a.txt")
	runGit(t, upstream, "commit", "-m", "first|commit")
	runGit(t, upstream, "tag", "v0.1.0")
	runGit(t, upstream, "push", "-u", "origin", "main", "--tags")

	// Local clone stays at v0.1.0
	runGit(t, tmp, "clone", remote, local)

	// Commit 2 + tag v0.2.0 pushed to remote after local clone
	if err := os.WriteFile(filepath.Join(upstream, "a.txt"), []byte("two\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(t, upstream, "add", "a.txt")
	runGit(t, upstream, "commit", "-m", "second commit")
	runGit(t, upstream, "tag", "v0.2.0")
	runGit(t, upstream, "push", "origin", "main", "--tags")

	log, err := NewLogger(NewGit(local)).Get(t.Context())
	if err != nil {
		t.Fatalf("Logger.Get failed: %v", err)
	}

	if log.Dir != local {
		t.Errorf("Dir = %q, want %q", log.Dir, local)
	}
	if log.URL != remote {
		t.Errorf("URL = %q, want %q", log.URL, remote)
	}
	if log.Local.Message != "first|commit" {
		t.Errorf("Local.Message = %q, want %q", log.Local.Message, "first|commit")
	}
	if len(log.Local.Parent) != 0 {
		t.Errorf("Local.Parent = %v, want empty", log.Local.Parent)
	}
	if log.LocalTag == nil || log.LocalTag.Tag != "v0.1.0" {
		t.Errorf("LocalTag = %+v, want v0.1.0", log.LocalTag)
	}
	if log.Remote.Message != "second commit" {
		t.Errorf("Remote.Message = %q, want %q", log.Remote.Message, "second commit")
	}
	if log.RemoteTag == nil || log.RemoteTag.Tag != "v0.2.0" {
		t.Errorf("RemoteTag = %+v, want v0.2.0", log.RemoteTag)
	}
	if log.Diff.Commit.Count != 1 {
		t.Errorf("Diff.Commit.Count = %d, want 1", log.Diff.Commit.Count)
	}
	if !reflect.DeepEqual(log.Diff.Tag.List, []string{"v0.2.0"}) || log.Diff.Tag.Count != 1 {
		t.Errorf("Diff.Tag = %+v, want [v0.2.0]", log.Diff.Tag)
	}
}

func TestWorkerAllAndEarlyBreak(t *testing.T) {
	t.Run("collects logs and errors independently", func(t *testing.T) {
		w := NewWorker(2, 4)
		w.fetch = func(_ context.Context, dir string) (*Log, error) {
			if dir == "bad" {
				return nil, errors.New("boom")
			}
			return &Log{Dir: dir}, nil
		}

		var dirs []string
		var errs int
		for r := range w.All(t.Context(), slices.Values([]string{"a", "bad", "b"})) {
			if r.Err != nil {
				errs++
				continue
			}
			dirs = append(dirs, r.Log.Dir)
		}
		slices.Sort(dirs)
		if !reflect.DeepEqual(dirs, []string{"a", "b"}) {
			t.Fatalf("dirs = %v, want [a b]", dirs)
		}
		if errs != 1 {
			t.Fatalf("errs = %d, want 1", errs)
		}
	})

	t.Run("early break cancels without leaking goroutines", func(t *testing.T) {
		before := runtime.NumGoroutine()
		w := NewWorker(4, 1)
		w.fetch = func(ctx context.Context, dir string) (*Log, error) {
			select {
			case <-time.After(20 * time.Millisecond):
				return &Log{Dir: dir}, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		dirs := make([]string, 50)
		for i := range dirs {
			dirs[i] = "repo"
		}
		count := 0
		for range w.All(t.Context(), slices.Values(dirs)) {
			count++
			if count == 2 {
				break
			}
		}

		deadline := time.Now().Add(time.Second)
		for time.Now().Before(deadline) {
			if runtime.NumGoroutine() <= before+1 {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("goroutines leaked: before=%d after=%d", before, runtime.NumGoroutine())
	})
}
