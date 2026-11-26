package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/triplesixblast/revu/internal/diff"
)

// Override user config that would change the output format the parser expects.
var formatFlags = []string{
	"--no-color", "--no-ext-diff", "--no-relative", "--submodule=short",
	"--src-prefix=a/", "--dst-prefix=b/", "-M",
}

type Repo struct {
	dir  string
	root string
}

func Open(ctx context.Context, dir string) (*Repo, error) {
	out, err := run(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	return &Repo{dir: dir, root: strings.TrimSpace(string(out))}, nil
}

func (r *Repo) Root() string {
	return r.root
}

func (r *Repo) GitDir(ctx context.Context) (string, error) {
	out, err := run(ctx, r.dir, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (r *Repo) Diff(ctx context.Context, revs, paths []string) ([]*diff.File, error) {
	var args []string
	switch {
	case len(revs) == 0:
		base, err := r.base(ctx)
		if err != nil {
			return nil, err
		}
		args = diffArgs("diff", nil, []string{base})
	case len(revs) == 1 && !strings.Contains(revs[0], ".."):
		args = diffArgs("show", []string{"--format=", "--diff-merges=first-parent"}, revs)
	default:
		args = diffArgs("diff", nil, revs)
	}
	args = append(append(args, "--"), paths...)

	out, err := run(ctx, r.dir, args...)
	if err != nil {
		return nil, err
	}
	return diff.Parse(bytes.NewReader(out))
}

// An unborn branch has no HEAD, so compare against the empty tree instead.
func (r *Repo) base(ctx context.Context) (string, error) {
	if _, err := run(ctx, r.dir, "rev-parse", "--verify", "-q", "HEAD"); err == nil {
		return "HEAD", nil
	}
	out, err := run(ctx, r.dir, "hash-object", "-t", "tree", "--stdin")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func diffArgs(cmd string, opts, revs []string) []string {
	args := append([]string{cmd}, formatFlags...)
	args = append(args, opts...)
	args = append(args, "--end-of-options")
	return append(args, revs...)
}

func run(ctx context.Context, dir string, args ...string) ([]byte, error) {
	out, err := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			return nil, fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out, nil
}
