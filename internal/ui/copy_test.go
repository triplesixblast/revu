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

func TestCopyNotesAsMarkdown(t *testing.T) {
	files := parse(t, `diff --git a/a.md b/a.md
--- a/a.md
+++ b/a.md
@@ -4,2 +8,2 @@
 `+"```\n"+`-old
+new
@@ -20 +24 @@
-unannotated
+change
diff --git a/b.txt b/b.txt
--- a/b.txt
+++ b/b.txt
@@ -2 +2 @@
-before
+after
`)
	m := sized(New(files, "test", nil), 80, 24)
	m.notes = map[noteLine]string{
		{hunkRef: hunkRef{file: 1}, newNum: 2}: "Explain the second file",
		{newNum: 9}:                            "Check the new behavior",
		{oldNum: 5}:                            "Keep the old behavior",
		{oldNum: 4, newNum: 8}:                 "Keep this context",
	}
	m = press(m, "v")
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'y', Mod: tea.ModShift, ShiftedCode: 'Y', Text: "Y"})
	if cmd == nil {
		t.Fatal("Shift+Y did not issue a clipboard command")
	}
	want := strings.Join([]string{
		"# Diff review notes",
		"",
		"## ` a.md `",
		"",
		"- Old line 4 / new line 8: Keep this context",
		"- Old line 5: Keep the old behavior",
		"- New line 9: Check the new behavior",
		"",
		"````diff",
		"--- a/a.md",
		"+++ b/a.md",
		"@@ -4,2 +8,2 @@",
		" ```",
		"-old",
		"+new",
		"````",
		"",
		"## ` b.txt `",
		"",
		"- New line 2: Explain the second file",
		"",
		"```diff",
		"--- a/b.txt",
		"+++ b/b.txt",
		"@@ -2,1 +2,1 @@",
		"-before",
		"+after",
		"```",
		"",
	}, "\n")
	if got := cmd(); got != tea.SetClipboard(want)() {
		t.Fatalf("clipboard contents =\n%s\nwant:\n%s", got, want)
	}
	if len(next.(Model).notes) != 4 {
		t.Fatal("export changed the saved notes")
	}
}

func TestCopyNotesWhenEmpty(t *testing.T) {
	m := sized(New(parse(t, fakeDiff("a.txt")), "test", nil), 80, 24)
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'Y', Text: "Y"})
	if cmd != nil || next.(Model).flash != "no notes to copy" {
		t.Fatal("exporting an empty review should leave the clipboard intact")
	}
}
