package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func searchMessage(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

func TestDiffSearchNavigation(t *testing.T) {
	files := parse(t, `diff --git a/file.txt b/file.txt
--- a/file.txt
+++ b/file.txt
@@ -1,2 +1,2 @@
 needle? context
-deleted NeedLe?
+added needle? needle?
`)
	m := sized(New(files, "test", nil), 80, 10)
	m = press(m, "v", "/")
	m = searchMessage(m, tea.PasteMsg{Content: "needle?"})
	m = searchMessage(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if got := m.search.current(); !m.viewed[0] || got.num != 2 || len(m.search.matches) != 3 ||
		!strings.Contains(m.vp.View(), "\x1b[7mNeedLe?") || !strings.Contains(m.statusBar(), "1/3") {
		t.Fatalf("unexpected first match or viewed state\n%s", m.View().Content)
	}

	m = press(m, "F")
	if !strings.Contains(m.vp.View(), "\x1b[7mneedle?") {
		t.Fatalf("added line match was not highlighted\n%s", m.vp.View())
	}
	if got := m.search.current(); got.start != len("added needle? ") || !strings.Contains(m.statusBar(), "3/3") {
		t.Fatalf("did not wrap to the last occurrence: %#v", got)
	}
	m = press(m, "f")
	if m.search.selected != 0 {
		t.Fatalf("did not wrap to the first occurrence: %d", m.search.selected)
	}

	m = searchMessage(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.search.query != "" || !m.viewed[0] || strings.Contains(ansi.Strip(m.vp.View()), "deleted NeedLe?") {
		t.Fatalf("clearing search did not restore the collapsed view\n%s", m.vp.View())
	}
}

func TestDiffSearchShowsMatchOnLongLine(t *testing.T) {
	files := parse(t, "diff --git a/file.txt b/file.txt\n--- a/file.txt\n+++ b/file.txt\n@@ -1 +1 @@\n-old\n+"+
		strings.Repeat("prefix ", 40)+"needle\n")
	m := sized(New(files, "test", nil), 70, 12)
	m = press(m, "/")
	m = searchMessage(m, tea.PasteMsg{Content: "needle"})
	m = searchMessage(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.vp.XOffset() == 0 || !strings.Contains(ansi.Strip(m.vp.View()), "needle") {
		t.Fatalf("unified view did not reveal the match\n%s", m.vp.View())
	}

	m = press(m, "s")
	if !m.isSplit() || !strings.Contains(ansi.Strip(m.vp.View()), "needle") {
		t.Fatalf("split view did not reveal the match\n%s", m.vp.View())
	}
}

func TestFileSearchFiltersAndJumps(t *testing.T) {
	files := parse(t, fakeDiff("README.md", "internal/git/git.go", "internal/git/git_test.go"))
	m := sized(New(files, "test", nil), 48, 6)
	m = searchMessage(m, tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m = searchMessage(m, tea.PasteMsg{Content: "GIT/"})
	palette := ansi.Strip(m.View().Content)
	if m.search.mode != searchFiles || strings.Contains(palette, "README") || !strings.Contains(palette, "git_test.go") {
		t.Fatalf("unexpected file results\n%s", palette)
	}
	m = searchMessage(m, tea.KeyPressMsg{Code: tea.KeyDown})
	m = searchMessage(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.search.mode != searchClosed || m.topFile() != 2 || m.cursor != m.entryOf[2] {
		t.Fatalf("file search did not jump to selected file\n%s", m.View().Content)
	}
}
