package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

// Show returns a file as it exists at rev. A nil slice means the path does not
// exist there (which is useful for added and deleted files).
func (r *Repo) Show(ctx context.Context, rev, path string) ([]string, error) {
	out, err := run(ctx, r.dir, "show", "--no-textconv", "--end-of-options", rev+":"+path)
	if err != nil {
		// git uses exit status 128 both for a bad revision and a path absent from
		// a valid tree. Keep the latter convenient for callers of a file diff.
		if strings.Contains(err.Error(), "exists on disk, but not in") || strings.Contains(err.Error(), "does not exist in") {
			return nil, nil
		}
		return nil, err
	}
	text := strings.TrimSuffix(string(out), "\n")
	if text == "" {
		return []string{}, nil
	}
	return strings.Split(text, "\n"), nil
}

// FileContent loads the two versions represented by revs. For a working-tree
// review the new side comes from disk; committed comparisons use git show.
func (r *Repo) FileContent(ctx context.Context, revs []string, f *diff.File) (diff.FileContent, error) {
	var oldRev, newRev string
	switch {
	case len(revs) == 0:
		var err error
		oldRev, err = r.base(ctx)
		if err != nil {
			return diff.FileContent{}, err
		}
	case len(revs) == 1 && !strings.Contains(revs[0], ".."):
		oldRev, newRev = revs[0]+"^", revs[0]
	case len(revs) == 1:
		oldRev, newRev, _ = strings.Cut(revs[0], "..")
	case len(revs) == 2:
		oldRev, newRev = revs[0], revs[1]
	default:
		return diff.FileContent{}, fmt.Errorf("unsupported revision range")
	}

	old, err := r.Show(ctx, oldRev, f.OldPath)
	if err != nil {
		return diff.FileContent{}, err
	}
	if newRev != "" {
		new, err := r.Show(ctx, newRev, f.NewPath)
		return diff.FileContent{Old: old, New: new}, err
	}
	if f.Status == diff.Deleted {
		return diff.FileContent{Old: old}, nil
	}
	b, err := os.ReadFile(filepath.Join(r.root, f.NewPath))
	if err != nil {
		if os.IsNotExist(err) {
			return diff.FileContent{Old: old}, nil
		}
		return diff.FileContent{}, err
	}
	new := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	if len(new) == 1 && new[0] == "" {
		new = []string{}
	}
	return diff.FileContent{Old: old, New: new}, nil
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
