package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/triplesixblast/revu/internal/viewed"
)

func openStore(t *testing.T, path string) *viewed.Store {
	t.Helper()
	s, err := viewed.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestToggleViewed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "viewed")
	files := parse(t, fakeDiff("a.txt", "b.txt", "c.txt"))
	m := sized(New(files, "test", openStore(t, path)), 80, 10)

	m = press(m, "v")
	if !m.viewed[0] || m.tree[m.cursor].file != 1 || m.vp.YOffset() != m.starts[1] {
		t.Fatalf("v: viewed=%v cursor file=%d offset=%d", m.viewed, m.tree[m.cursor].file, m.vp.YOffset())
	}
	if got := m.starts[1] - m.starts[0]; got != 2 {
		t.Errorf("collapsed file takes %d lines, want header + blank", got)
	}
	if !strings.Contains(ansi.Strip(m.statusBar()), "1/3 viewed") {
		t.Errorf("status bar %q", ansi.Strip(m.statusBar()))
	}
	if row := m.treeRow(m.entryOf[0]); !strings.HasPrefix(ansi.Strip(row), "✓ a.txt") || ansi.StringWidth(row) != m.treeWidth {
		t.Errorf("tree row %q (width %d), want a checkmark and width %d", ansi.Strip(row), ansi.StringWidth(row), m.treeWidth)
	}
	if !openStore(t, path).Has(viewed.Key(files[0])) {
		t.Error("mark was not saved")
	}

	m = press(m, "g", "v")
	if m.viewed[0] || m.tree[m.cursor].file != 0 || m.vp.YOffset() != 0 {
		t.Errorf("unmark: viewed=%v cursor file=%d offset=%d", m.viewed, m.tree[m.cursor].file, m.vp.YOffset())
	}
	if openStore(t, path).Has(viewed.Key(files[0])) {
		t.Error("unmark was not saved")
	}
}

func TestViewedSkipsToNextUnviewedFile(t *testing.T) {
	files := parse(t, fakeDiff("a.txt", "b.txt", "c.txt"))
	store := openStore(t, "")
	if err := store.Set(viewed.Key(files[1]), true); err != nil {
		t.Fatal(err)
	}
	m := sized(New(files, "test", store), 80, 10)
	if !m.viewed[1] {
		t.Fatal("mark from the store was not loaded")
	}
	if m = press(m, "v"); m.tree[m.cursor].file != 2 {
		t.Errorf("after v on a.txt: cursor on file %d, want c.txt (2)", m.tree[m.cursor].file)
	}
}

func TestCollapsedFileRendering(t *testing.T) {
	files := parse(t, fakeDiff("a.txt", "b.txt"))
	r := renderDiff(renderInput{files: files, viewed: []bool{true, false}, th: newTheme(true)})
	lines := plain(r.lines)
	if lines[0] != "▎ a.txt  +0 -0  ✓ Viewed" || lines[1] != "" || lines[2] != "▎ b.txt  +0 -0" {
		t.Errorf("lines %q", lines[:3])
	}
	if len(r.hunks) != 2 || r.hunks[0] != r.files[0] {
		t.Errorf("hunk stops %v: collapsed file must keep its stop at the header", r.hunks)
	}
}

func TestViewedSaveErrorIsShown(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	dir := filepath.Join(t.TempDir(), "revu")
	if err := os.Mkdir(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	m := sized(New(parse(t, fakeDiff("a.txt", "b.txt")), "test", openStore(t, filepath.Join(dir, "viewed"))), 120, 10)
	m = press(m, "v")
	if !m.viewed[0] || !strings.Contains(ansi.Strip(m.statusBar()), "could not save viewed mark") {
		t.Errorf("viewed=%v status=%q", m.viewed, ansi.Strip(m.statusBar()))
	}
	if m = press(m, "j"); strings.Contains(m.statusBar(), "could not save") {
		t.Error("the error should clear on the next key")
	}
}
