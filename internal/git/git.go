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

type Comparison struct {
	repo     *Repo
	old, new string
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

func (c Comparison) FileContent(ctx context.Context, f *diff.File) (diff.FileContent, error) {
	var content diff.FileContent
	var err error
	if f.Status != diff.Added {
		content.Old, err = c.repo.Show(ctx, c.old, f.OldPath)
		if err != nil {
			return diff.FileContent{}, err
		}
	}
	if f.Status == diff.Deleted {
		return content, nil
	}
	if c.new != "" {
		content.New, err = c.repo.Show(ctx, c.new, f.NewPath)
		return content, err
	}
	b, err := os.ReadFile(filepath.Join(c.repo.root, f.NewPath))
	if err != nil {
		if os.IsNotExist(err) {
			return content, nil
		}
		return diff.FileContent{}, err
	}
	content.New = strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	if len(content.New) == 1 && content.New[0] == "" {
		content.New = []string{}
	}
	return content, nil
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

func (r *Repo) Compare(ctx context.Context, revs []string) (Comparison, error) {
	c := Comparison{repo: r}
	var err error
	switch len(revs) {
	case 0:
		c.old, err = r.resolve(ctx, "HEAD^{tree}")
		if err != nil {
			c.old, err = r.emptyTree(ctx)
		}
		return c, err
	case 1:
		if left, right, ok := strings.Cut(revs[0], "..."); ok {
			return r.compareRange(ctx, left, right, true)
		}
		if left, right, ok := strings.Cut(revs[0], ".."); ok {
			return r.compareRange(ctx, left, right, false)
		}
		c.new, err = r.resolve(ctx, revs[0]+"^{commit}")
		if err != nil {
			return c, err
		}
		out, err := run(ctx, r.dir, "rev-list", "--parents", "-n", "1", c.new)
		if err != nil {
			return c, err
		}
		if commitAndParents := strings.Fields(string(out)); len(commitAndParents) > 1 {
			c.old = commitAndParents[1]
			return c, nil
		}
		c.old, err = r.emptyTree(ctx)
		return c, err
	case 2:
		return r.compareRange(ctx, revs[0], revs[1], false)
	default:
		return c, fmt.Errorf("expected a commit or two revisions")
	}
}

func (r *Repo) compareRange(ctx context.Context, left, right string, mergeBase bool) (Comparison, error) {
	c := Comparison{repo: r}
	if left == "" {
		left = "HEAD"
	}
	if right == "" {
		right = "HEAD"
	}
	var suffix string
	if mergeBase {
		suffix = "^{commit}"
	}
	var err error
	c.old, err = r.resolve(ctx, left+suffix)
	if err != nil {
		return c, err
	}
	c.new, err = r.resolve(ctx, right+suffix)
	if err != nil || !mergeBase {
		return c, err
	}
	out, err := run(ctx, r.dir, "merge-base", c.old, c.new)
	if err != nil {
		return c, fmt.Errorf("could not find merge base for %s...%s: %w", left, right, err)
	}
	c.old = strings.TrimSpace(string(out))
	return c, nil
}

func (r *Repo) resolve(ctx context.Context, rev string) (string, error) {
	out, err := run(ctx, r.dir, "rev-parse", "--verify", "--end-of-options", rev)
	if err != nil {
		return "", fmt.Errorf("resolve %q: %w", rev, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (c Comparison) Diff(ctx context.Context, paths []string) ([]*diff.File, error) {
	args := append([]string{"diff"}, formatFlags...)
	args = append(args, "--end-of-options", c.old)
	if c.new != "" {
		args = append(args, c.new)
	}
	args = append(append(args, "--"), paths...)

	out, err := run(ctx, c.repo.dir, args...)
	if err != nil {
		return nil, err
	}
	return diff.Parse(bytes.NewReader(out))
}

func (r *Repo) emptyTree(ctx context.Context) (string, error) {
	out, err := run(ctx, r.dir, "hash-object", "-t", "tree", "--stdin")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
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
