package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestCopyCurrentHunk(t *testing.T) {
	files := parse(t, `diff --git a/file name.txt b/file name.txt
--- a/file name.txt
+++ b/file name.txt
@@ -1 +1 @@
-old
+new
@@ -10,2 +10,2 @@ section
 context
-before
\ No newline at end of file
+after
\ No newline at end of file
`)
	m := sized(New(files, "test", nil), 80, 24)
	m = press(m, "n")
	if m.vp.YOffset() != 0 {
		t.Fatal("the whole diff should fit in the viewport")
	}
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	const patch = `--- "a/file name.txt"
+++ "b/file name.txt"
@@ -10,2 +10,2 @@ section
 context
-before
\ No newline at end of file
+after
\ No newline at end of file
`
	if cmd == nil {
		t.Fatal("y did not issue a clipboard command")
	}
	if got, want := cmd(), tea.SetClipboard(patch)(); got != want {
		t.Fatalf("clipboard contents = %q, want %q", got, want)
	}
	if !strings.Contains(next.(Model).statusBar(), "clipboard · file name.txt · -10 +10") {
		t.Fatal("status bar did not identify the copied hunk")
	}
}

func TestCopyOnFileWithoutHunks(t *testing.T) {
	files := parse(t, fakeDiff("a.txt")+`diff --git a/b.bin b/b.bin
Binary files a/b.bin and b/b.bin differ
`)
	m := sized(New(files, "test", nil), 80, 24)
	m = press(m, "]")
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if cmd != nil || next.(Model).flash != "no hunk selected" {
		t.Fatal("copy should report no hunk for a binary file")
	}
}
