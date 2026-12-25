package gitinfo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// Git executes read/fetch git commands inside a local repository directory.
type Git struct {
	Dir string
}

// NewGit returns a Git helper bound to dir.
func NewGit(dir string) *Git {
	return &Git{
		Dir: dir,
	}
}

// ErrGit wraps errors returned by git command execution or output parsing.
var ErrGit = errors.New("Git")

type (
	// GitLog holds metadata parsed from a single git commit.
	GitLog struct {
		Hash      string
		Tree      string
		Parent    []string
		Author    GitLogMember
		Committer GitLogMember
		Message   string
	}

	// GitLogMember holds author or committer metadata for a commit.
	GitLogMember struct {
		Name    string
		Email   string
		Date    time.Time
		RelDate string
	}
)

const (
	gitLogSep = "\x1f"
	// https://git-scm.com/docs/git-log#_pretty_formats
	gitLogFormat     = "%H%x1f%T%x1f%P%x1f%an%x1f%ae%x1f%ad%x1f%ar%x1f%cn%x1f%ce%x1f%cd%x1f%cr%x1f%s"
	gitLogFieldCount = 12
	gitLogDateFormat = "%Y-%m-%d %H:%M:%S"
)

var tagRegexp = regexp.MustCompile(`tag: ([^,)]+)`)

func newGitLog(s string) (*GitLog, error) {
	xs := strings.SplitN(s, gitLogSep, gitLogFieldCount)
	genErr := func(err error) error {
		return fmt.Errorf("%w: invalid git log result: %q", errors.Join(ErrGit, err), s)
	}
	if len(xs) != gitLogFieldCount {
		return nil, genErr(fmt.Errorf("want %d elements but got %d", gitLogFieldCount, len(xs)))
	}

	author, err := newGitLogMember(xs[3], xs[4], xs[5], xs[6])
	if err != nil {
		return nil, genErr(err)
	}
	committer, err := newGitLogMember(xs[7], xs[8], xs[9], xs[10])
	if err != nil {
		return nil, genErr(err)
	}

	parents := []string{}
	if xs[2] != "" {
		parents = strings.Split(xs[2], " ")
	}

	return &GitLog{
		Hash:      xs[0],
		Tree:      xs[1],
		Parent:    parents,
		Author:    author,
		Committer: committer,
		Message:   xs[11],
	}, nil
}

func newGitLogMember(name, email, date, relDate string) (GitLogMember, error) {
	dateTime, err := time.Parse(time.DateTime, date)
	if err != nil {
		return GitLogMember{}, err
	}
	return GitLogMember{
		Name:    name,
		Email:   email,
		Date:    dateTime,
		RelDate: relDate,
	}, nil
}

// Log returns commit metadata for revision.
func (g *Git) Log(ctx context.Context, revision string) (*GitLog, error) {
	args := []string{
		"log",
		"--pretty=format:" + gitLogFormat,
		"--date=format:" + gitLogDateFormat,
		"-1",
		revision,
	}
	s, err := g.commandOutput(ctx, "git", args...)
	if err != nil {
		return nil, err
	}
	return newGitLog(s)
}

// LatestRemoteCommitHash returns the HEAD commit hash reported by the remote URL.
func (g *Git) LatestRemoteCommitHash(ctx context.Context, url string) (string, error) {
	s, err := g.commandOutput(ctx, "git", "ls-remote", url, "HEAD")
	if err != nil {
		return "", err
	}
	xs := strings.SplitN(s, "\t", 2)
	if len(xs) != 2 || xs[0] == "" {
		return "", fmt.Errorf("%w: invalid ls-remote result: %s", ErrGit, s)
	}
	return xs[0], nil
}

// RemoteOriginURL returns the configured remote.origin.url.
func (g *Git) RemoteOriginURL(ctx context.Context) (string, error) {
	return g.commandOutput(ctx, "git", "config", "--get", "remote.origin.url")
}

// Fetch runs git fetch in the repository directory.
func (g *Git) Fetch(ctx context.Context) error {
	return g.commandRun(ctx, "git", "fetch")
}

// LatestTag returns the most recent tag reachable from revision.
func (g *Git) LatestTag(ctx context.Context, revision string) (string, error) {
	return g.commandOutput(ctx, "git", "describe", "--abbrev=0", "--tags", revision)
}

// ListCommitDiff lists commit hashes present on origin but not reachable from revision.
func (g *Git) ListCommitDiff(ctx context.Context, revision string) ([]string, error) {
	output, err := g.commandOutput(ctx, "git", "rev-list", fmt.Sprintf("%s..origin", revision))
	if err != nil {
		return nil, err
	}
	if output == "" {
		return []string{}, nil
	}
	return strings.Split(output, "\n"), nil
}

// ListTagDiff lists tag names present on origin commits not reachable from revision.
func (g *Git) ListTagDiff(ctx context.Context, revision string) ([]string, error) {
	output, err := g.commandOutput(ctx, "git", "log", "--decorate", "--oneline", fmt.Sprintf("%s..origin", revision))
	if err != nil {
		return nil, err
	}
	return parseTagsFromDecoratedLog(output), nil
}

func parseTagsFromDecoratedLog(output string) []string {
	result := []string{}
	if output == "" {
		return result
	}
	for s := range strings.SplitSeq(output, "\n") {
		matches := tagRegexp.FindAllStringSubmatch(s, -1)
		for _, m := range matches {
			result = append(result, m[1])
		}
	}
	return result
}

func (g *Git) commandOutput(ctx context.Context, name string, args ...string) (string, error) {
	var (
		stdout bytes.Buffer
		stderr bytes.Buffer
		cmd    = g.command(ctx, name, args...)
	)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w: %s", errors.Join(ErrGit, err), stderr.String())
	}
	return strings.TrimSpace(stdout.String()), nil
}

func (g *Git) commandRun(ctx context.Context, name string, args ...string) error {
	if err := g.command(ctx, name, args...).Run(); err != nil {
		return errors.Join(ErrGit, err)
	}
	return nil
}

func (g *Git) command(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = g.Dir
	slog.Debug("command", slog.String("dir", cmd.Dir), slog.Any("args", cmd.Args))
	return cmd
}
