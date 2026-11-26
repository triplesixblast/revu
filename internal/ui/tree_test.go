package ui

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func fakeDiff(paths ...string) string {
	var b strings.Builder
	for _, p := range paths {
		fmt.Fprintf(&b, "diff --git a/%s b/%s\n--- a/%s\n+++ b/%s\n@@ -1,10 +1,10 @@\n", p, p, p, p)
		for i := range 10 {
			fmt.Fprintf(&b, " line %d\n", i)
		}
	}
	return b.String()
}

func press(m tea.Model, keys ...string) Model {
	for _, k := range keys {
		msg := tea.KeyPressMsg{Code: []rune(k)[0], Text: k}
		if k == "tab" {
			msg = tea.KeyPressMsg{Code: tea.KeyTab}
		}
		m, _ = m.Update(msg)
	}
	return m.(Model)
}

func sized(m Model, w, h int) Model {
	next, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return next.(Model)
}

func TestBuildTree(t *testing.T) {
	files := parse(t, fakeDiff(
		"README.md",
		"internal/diff/diff.go",
		"internal/diff/parse.go",
		"internal/git/git.go",
		"main.go",
		"src/main/java/App.java",
	))
	want := []treeEntry{
		{0, "README.md", 0},
		{0, "internal/", -1},
		{1, "diff/", -1},
		{2, "diff.go", 1},
		{2, "parse.go", 2},
		{1, "git/", -1},
		{2, "git.go", 3},
		{0, "main.go", 4},
		{0, "src/main/java/", -1},
		{1, "App.java", 5},
	}
	if got := buildTree(files); !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %v\nwant %v", got, want)
	}
}

func TestTreeNavigationScrollsDiff(t *testing.T) {
	m := sized(New(parse(t, fakeDiff("a.txt", "dir/b.txt", "dir/c.txt")), "test", nil), 80, 8)
	if m.treeWidth == 0 {
		t.Fatal("tree should be visible at width 80")
	}

	m = press(m, "tab", "j")
	if m.focus != focusTree || m.tree[m.cursor].file != 1 || m.vp.YOffset() != m.starts[1] {
		t.Errorf("after j: focus=%v file=%d offset=%d, want tree/1/%d", m.focus, m.tree[m.cursor].file, m.vp.YOffset(), m.starts[1])
	}

	m = press(m, "G")
	if m.tree[m.cursor].file != 2 || m.vp.YOffset() != m.starts[2] {
		t.Errorf("after G: file=%d offset=%d, want 2/%d", m.tree[m.cursor].file, m.vp.YOffset(), m.starts[2])
	}

	m = press(m, "k", "k", "k")
	if m.tree[m.cursor].file != 0 || m.vp.YOffset() != 0 {
		t.Errorf("after k×3: file=%d offset=%d, want 0/0", m.tree[m.cursor].file, m.vp.YOffset())
	}
}

func TestDiffScrollSyncsTreeCursor(t *testing.T) {
	m := sized(New(parse(t, fakeDiff("a.txt", "dir/b.txt", "dir/c.txt")), "test", nil), 80, 8)

	m = press(m, strings.Split(strings.Repeat("j", m.starts[1]-1), "")...)
	if got := m.tree[m.cursor].file; got != 0 {
		t.Errorf("just above file 1: cursor on file %d, want 0", got)
	}
	m = press(m, "j")
	if got := m.tree[m.cursor].file; got != 1 {
		t.Errorf("at file 1 header: cursor on file %d, want 1", got)
	}
}

func TestTreeHiddenWhenNarrowOrSingleFile(t *testing.T) {
	m := sized(New(parse(t, fakeDiff("a.txt", "b.txt")), "test", nil), 50, 8)
	if m.treeWidth != 0 {
		t.Errorf("width 50: treeWidth = %d, want 0", m.treeWidth)
	}
	if m = press(m, "tab"); m.focus != focusDiff {
		t.Error("tab must not focus a hidden tree")
	}

	m = sized(New(parse(t, fakeDiff("a.txt")), "test", nil), 120, 8)
	if m.treeWidth != 0 {
		t.Errorf("single file: treeWidth = %d, want 0", m.treeWidth)
	}
}

func TestViewLinesFitWidth(t *testing.T) {
	long := strings.Repeat("very-long-directory-name/", 3) + "and-an-even-longer-file-name.go"
	m := sized(New(parse(t, fakeDiff("a.txt", long, "тест/файл.txt")), "test", nil), 80, 10)
	for _, focus := range []string{"", "tab"} {
		if focus != "" {
			m = press(m, focus)
		}
		lines := strings.Split(m.View().Content, "\n")
		if len(lines) != 10 {
			t.Errorf("focus %q: %d lines, want 10", focus, len(lines))
		}
		for i, l := range lines {
			if w := ansi.StringWidth(l); w != 80 {
				t.Errorf("focus %q: line %d width %d, want 80: %q", focus, i, w, ansi.Strip(l))
			}
		}
	}
}

func TestFileJumpKeys(t *testing.T) {
	m := sized(New(parse(t, fakeDiff("a.txt", "dir/b.txt", "dir/c.txt")), "test", nil), 80, 8)
	check := func(step string, file int) {
		t.Helper()
		if got := m.tree[m.cursor].file; got != file || m.vp.YOffset() != m.starts[file] {
			t.Errorf("%s: file=%d offset=%d, want %d/%d", step, got, m.vp.YOffset(), file, m.starts[file])
		}
	}

	m = press(m, "]")
	check("]", 1)
	m = press(m, "]", "]")
	check("] past the end", 2)
	m = press(m, "[")
	check("[", 1)
	m = press(m, "j", "j", "[")
	check("[ from the middle of a file", 1)
	m = press(m, "[")
	check("[ again", 0)
	m = press(m, "tab", "]")
	check("] in tree focus", 1)
}

func TestHunkJumpKeys(t *testing.T) {
	m := sized(New(parse(t, `diff --git a/a b/a
--- a/a
+++ b/a
@@ -1,2 +1,2 @@
 1
-2
+two
@@ -20,2 +20,2 @@
 20
-21
+twenty-one
diff --git a/b b/b
--- a/b
+++ b/b
@@ -1 +1 @@
-x
+y
`), "test", nil), 40, 4)
	if want := []int{0, 5, 10}; !reflect.DeepEqual(m.hunks, want) {
		t.Fatalf("hunk stops = %v, want %v", m.hunks, want)
	}
	for _, step := range []struct {
		key    string
		offset int
	}{{"n", 5}, {"n", 10}, {"n", 10}, {"N", 5}, {"N", 0}, {"N", 0}} {
		m = press(m, step.key)
		if got := m.vp.YOffset(); got != step.offset {
			t.Fatalf("after %s: offset %d, want %d", step.key, got, step.offset)
		}
	}
	m = press(m, "n", "n")
	if got := m.tree[m.cursor].file; got != 1 {
		t.Errorf("hunk jump into file b: cursor on file %d, want 1", got)
	}
}

func TestClickTreeSelectsFile(t *testing.T) {
	m := sized(New(parse(t, fakeDiff("a.txt", "dir/b.txt", "dir/c.txt")), "test", nil), 80, 8)
	click := func(x, y int) {
		next, _ := m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
		m = next.(Model)
	}

	click(3, 3)
	if m.focus != focusTree || m.tree[m.cursor].file != 2 || m.vp.YOffset() != m.starts[2] {
		t.Errorf("click on c.txt: focus=%v file=%d offset=%d", m.focus, m.tree[m.cursor].file, m.vp.YOffset())
	}
	click(3, 1)
	if m.tree[m.cursor].file != 2 {
		t.Error("click on a directory row must not move the cursor")
	}
	click(50, 1)
	if m.focus != focusDiff {
		t.Error("click on the diff must focus it")
	}
}
