package git

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/triplesixblast/revu/internal/diff"
)

type testRepo struct {
	t   *testing.T
	dir string
}

func newTestRepo(t *testing.T) *testRepo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "revu")
	t.Setenv("GIT_AUTHOR_EMAIL", "revu@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "revu")
	t.Setenv("GIT_COMMITTER_EMAIL", "revu@example.com")

	r := &testRepo{t: t, dir: t.TempDir()}
	r.git("init", "-q", "-b", "main")
	return r
}

func (r *testRepo) git(args ...string) {
	r.t.Helper()
	out, err := exec.Command("git", append([]string{"-C", r.dir}, args...)...).CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func (r *testRepo) write(name, content string) {
	r.t.Helper()
	path := filepath.Join(r.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *testRepo) commit(msg string) {
	r.t.Helper()
	r.git("add", "-A")
	r.git("commit", "-q", "-m", msg)
}

func (r *testRepo) diff(subdir string, revs, paths []string) ([]*diff.File, error) {
	r.t.Helper()
	repo, err := Open(context.Background(), filepath.Join(r.dir, subdir))
	if err != nil {
		r.t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	comparison, err := repo.Compare(ctx, revs)
	if err != nil {
		return nil, err
	}
	return comparison.Diff(ctx, paths)
}

func (r *testRepo) assertDiff(subdir string, revs, paths []string, want ...string) {
	r.t.Helper()
	files, err := r.diff(subdir, revs, paths)
	if err != nil {
		r.t.Fatalf("Diff(%q, %q): %v", revs, paths, err)
	}
	var got []string
	for _, f := range files {
		added, deleted := f.Stats()
		got = append(got, fmt.Sprintf("%c %s +%d -%d", "MADRC"[f.Status], f.Path(), added, deleted))
	}
	if !reflect.DeepEqual(got, want) {
		r.t.Errorf("Diff(%q, %q)\n got %q\nwant %q", revs, paths, got, want)
	}
}

func TestOpenNotARepo(t *testing.T) {
	newTestRepo(t)
	if _, err := Open(context.Background(), t.TempDir()); err == nil {
		t.Error("expected an error outside a repository")
	}
}

func TestOpenFromSubdirFindsRoot(t *testing.T) {
	r := newTestRepo(t)
	r.write("src/a.txt", "a\n")
	repo, err := Open(context.Background(), filepath.Join(r.dir, "src"))
	if err != nil {
		t.Fatal(err)
	}
	want, _ := filepath.EvalSymlinks(r.dir)
	if got, _ := filepath.EvalSymlinks(repo.Root()); got != want {
		t.Errorf("Root() = %q, want %q", got, want)
	}
}

func TestDiffWorkingTree(t *testing.T) {
	r := newTestRepo(t)
	r.write("a.txt", "1\n")
	r.write("b.txt", "1\n")
	r.commit("init")

	r.write("a.txt", "2\n")
	r.write("b.txt", "2\n")
	r.git("add", "b.txt")
	r.write("c.txt", "new\n")
	r.git("add", "c.txt")

	r.assertDiff("", nil, nil, "M a.txt +1 -1", "M b.txt +1 -1", "A c.txt +1 -0")
}

func TestDiffUnbornBranch(t *testing.T) {
	r := newTestRepo(t)
	r.write("a.txt", "hello\n")
	r.git("add", "a.txt")

	r.assertDiff("", nil, nil, "A a.txt +1 -0")
}

func TestDiffSingleCommit(t *testing.T) {
	r := newTestRepo(t)
	r.write("a.txt", "1\n")
	r.commit("root")
	r.write("a.txt", "2\n")
	r.write("b.txt", "b\n")
	r.commit("second")

	r.assertDiff("", []string{"HEAD"}, nil, "M a.txt +1 -1", "A b.txt +1 -0")
	r.assertDiff("", []string{"HEAD~1"}, nil, "A a.txt +1 -0")
}

func TestDiffMergeCommitAgainstFirstParent(t *testing.T) {
	r := newTestRepo(t)
	r.write("a.txt", "a\n")
	r.commit("root")
	r.git("checkout", "-q", "-b", "feature")
	r.write("f.txt", "feature\n")
	r.commit("feature")
	r.git("checkout", "-q", "main")
	r.write("m.txt", "main\n")
	r.commit("main")
	r.git("merge", "-q", "--no-ff", "-m", "merge", "feature")

	r.assertDiff("", []string{"HEAD"}, nil, "A f.txt +1 -0")
}

func TestDiffRanges(t *testing.T) {
	r := newTestRepo(t)
	r.write("a.txt", "1\n")
	r.commit("c1")
	r.write("a.txt", "2\n")
	r.commit("c2")
	r.write("b.txt", "b\n")
	r.commit("c3")

	r.assertDiff("", []string{"HEAD~2..HEAD"}, nil, "M a.txt +1 -1", "A b.txt +1 -0")
	r.assertDiff("", []string{"HEAD~2", "HEAD~1"}, nil, "M a.txt +1 -1")
}

func TestDiffPathspecIsRelativeToDir(t *testing.T) {
	r := newTestRepo(t)
	r.write("src/x.go", "1\n")
	r.write("docs/y.md", "1\n")
	r.commit("init")
	r.write("src/x.go", "2\n")
	r.write("docs/y.md", "2\n")

	r.assertDiff("src", nil, []string{"."}, "M src/x.go +1 -1")
}

func TestDiffIgnoresUserFormatConfig(t *testing.T) {
	for _, kv := range [][2]string{
		{"diff.noprefix", "true"},
		{"diff.mnemonicPrefix", "true"},
		{"color.ui", "always"},
		{"diff.relative", "true"},
		{"diff.external", "false"},
		{"diff.renames", "false"},
	} {
		t.Run(kv[0], func(t *testing.T) {
			r := newTestRepo(t)
			r.write("src/a.txt", "1\n")
			r.write("top.txt", "top\n")
			r.write("run.sh", "#!/bin/sh\n")
			r.commit("init")
			r.git("config", kv[0], kv[1])

			r.write("src/a.txt", "2\n")
			r.git("mv", "top.txt", "moved.txt")
			if err := os.Chmod(filepath.Join(r.dir, "run.sh"), 0o755); err != nil {
				t.Fatal(err)
			}

			r.assertDiff("src", nil, nil, "R moved.txt +0 -0", "M run.sh +0 -0", "M src/a.txt +1 -1")
		})
	}
}

func TestDiffErrors(t *testing.T) {
	r := newTestRepo(t)
	r.write("a.txt", "a\n")
	r.commit("init")

	if _, err := r.diff("", []string{"no-such-rev"}, nil); err == nil || !strings.Contains(err.Error(), "no-such-rev") {
		t.Errorf("bad revision: err = %v", err)
	}

	pwned := filepath.Join(r.dir, "pwned")
	for _, revs := range [][]string{{"--output=" + pwned}, {"--output=" + pwned, "HEAD"}} {
		if _, err := r.diff("", revs, nil); err == nil {
			t.Errorf("Diff(%q): expected an error", revs)
		}
		if _, err := os.Stat(pwned); err == nil {
			t.Fatalf("Diff(%q) treated a revision as an option", revs)
		}
	}
}

func TestGitDir(t *testing.T) {
	r := newTestRepo(t)
	repo, err := Open(context.Background(), r.dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := repo.GitDir(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want, _ := filepath.EvalSymlinks(filepath.Join(r.dir, ".git"))
	if got, _ = filepath.EvalSymlinks(got); got != want {
		t.Errorf("GitDir() = %q, want %q", got, want)
	}
}

func TestFileContent(t *testing.T) {
	r := newTestRepo(t)
	r.write("a.txt", "one\ntwo\n")
	r.commit("first")
	r.write("a.txt", "one\nchanged\n")
	repo, err := Open(context.Background(), r.dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	comparison, err := repo.Compare(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	files, err := comparison.Diff(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := comparison.FileContent(ctx, files[0])
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Old, []string{"one", "two"}) || !reflect.DeepEqual(got.New, []string{"one", "changed"}) {
		t.Errorf("FileContent = %#v", got)
	}
}

func TestFileContentForRootCommit(t *testing.T) {
	r := newTestRepo(t)
	r.write("a.txt", "original\n")
	r.commit("root")
	r.write("a.txt", "working tree\n")

	ctx := context.Background()
	repo, err := Open(ctx, r.dir)
	if err != nil {
		t.Fatal(err)
	}
	comparison, err := repo.Compare(ctx, []string{"HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	files, err := comparison.Diff(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Status != diff.Added {
		t.Fatalf("expected one added file, got %v", files)
	}
	got, err := comparison.FileContent(ctx, files[0])
	if err != nil {
		t.Fatal(err)
	}
	if got.Old != nil || !reflect.DeepEqual(got.New, []string{"original"}) {
		t.Errorf("FileContent = %#v", got)
	}
}

func TestExpandContextForThreeDotRange(t *testing.T) {
	r := newTestRepo(t)
	var lines []string
	for i := 1; i <= 12; i++ {
		lines = append(lines, fmt.Sprintf("line %d", i))
	}
	write := func() { r.write("a.txt", strings.Join(lines, "\n")+"\n") }
	write()
	r.commit("base")

	r.git("branch", "feature")
	lines[0] = "main change outside the hunk"
	write()
	r.commit("main")
	r.git("checkout", "-q", "feature")
	lines[0] = "line 1"
	lines[6] = "feature change"
	write()
	r.commit("feature")

	ctx := context.Background()
	repo, err := Open(ctx, r.dir)
	if err != nil {
		t.Fatal(err)
	}
	comparison, err := repo.Compare(ctx, []string{"main...feature"})
	if err != nil {
		t.Fatal(err)
	}
	files, err := comparison.Diff(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || len(files[0].Hunks) != 1 {
		t.Fatalf("expected only the feature hunk, got %v", files)
	}
	lines[0] = "feature changed after the patch was loaded"
	write()
	r.commit("advance feature")

	content, err := comparison.FileContent(ctx, files[0])
	if err != nil {
		t.Fatal(err)
	}
	if got, err := files[0].Expand(0, true, 3, content); err != nil || got != 3 {
		t.Fatalf("Expand = %d, %v; want 3 added context lines", got, err)
	}
	if got := files[0].Hunks[0].Lines[0]; got.Content != "line 1" || got.OldNum != 1 || got.NewNum != 1 {
		t.Errorf("first expanded line = %#v", got)
	}
}
