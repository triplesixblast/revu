package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestLineNotesDistinguishDiffSides(t *testing.T) {
	files := parse(t, `diff --git a/a.txt b/a.txt
--- a/a.txt
+++ b/a.txt
@@ -1 +1 @@
-old
+new
`)
	m := sized(New(files, "test", nil), 80, 10)
	send := func(msg tea.Msg) {
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	escape := tea.KeyPressMsg{Code: tea.KeyEscape}

	m = press(m, "c")
	send(enter)
	send(tea.PasteMsg{Content: "Keep the old behavior"})
	send(enter)

	m = press(m, "c", "j")
	send(enter)
	if got := m.noteEditor.input.Value(); got != "" {
		t.Fatalf("the added line inherited the deleted line's note: %q", got)
	}
	send(tea.PasteMsg{Content: "Check the new behavior"})
	send(enter)
	if m.noteEditor.active() || m.notes[noteLine{oldNum: 1}] != "Keep the old behavior" ||
		m.notes[noteLine{newNum: 1}] != "Check the new behavior" {
		t.Fatalf("notes were not saved against separate diff sides: %#v", m.notes)
	}

	m = press(m, "c")
	if got := strings.Count(m.View().Content, " * "); got != 2 {
		t.Fatalf("expected two marked lines, got %d", got)
	}
	send(enter)
	if got := m.noteEditor.input.Value(); got != "Keep the old behavior" {
		t.Fatalf("existing note was not loaded for editing: %q", got)
	}
	send(tea.PasteMsg{Content: " draft"})
	send(escape)
	if m.noteEditor.active() || m.notes[noteLine{oldNum: 1}] != "Keep the old behavior" {
		t.Fatal("canceling an edit changed the saved note")
	}

	m = press(m, "c")
	send(enter)
	send(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	send(enter)
	if _, exists := m.notes[noteLine{oldNum: 1}]; exists || len(m.notes) != 1 {
		t.Fatalf("clearing one note should leave the other intact: %#v", m.notes)
	}
}

func TestNoteListJumpsToExactLine(t *testing.T) {
	files := parse(t, fakeDiff("a.txt")+`diff --git a/b.txt b/b.txt
--- a/b.txt
+++ b/b.txt
@@ -10,3 +10,3 @@
 preceding context
-original value
+replacement value
 trailing context
`)
	m := sized(New(files, "test", nil), 88, 5)
	target := noteLine{hunkRef: hunkRef{file: 1}, newNum: 11}
	m.notes = map[noteLine]string{
		target:                 "Check the replacement",
		{oldNum: 2, newNum: 2}: "Keep the first file",
	}
	m = press(m, "]", "v", "g", "C")
	if !m.viewed[1] || m.topFile() != 0 {
		t.Fatal("expected the noted file to be collapsed and outside the viewport")
	}
	list := ansi.Strip(m.View().Content)
	first := strings.Index(list, "a.txt · Old line 2 / new line 2 · Keep the first file")
	second := strings.Index(list, "b.txt · New line 11 · Check the replacement")
	if first < 0 || second <= first {
		t.Fatalf("notes are missing or out of diff order:\n%s", list)
	}
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	next, _ := press(m, "j").Update(enter)
	m = next.(Model)
	if m.noteTarget == nil || *m.noteTarget != target || len(m.noteList) != 0 ||
		!strings.Contains(ansi.Strip(m.vp.View()), ">+ replacement value") {
		t.Fatalf("did not reveal and mark the added line:\n%s", m.View().Content)
	}
	m = press(m, "s")
	view := ansi.Strip(m.vp.View())
	if !m.isSplit() || !strings.Contains(view, ">+ replacement value") || strings.Contains(view, ">- original value") {
		t.Fatalf("split view did not mark the correct side:\n%s", view)
	}
	next, _ = press(m, "c").Update(enter)
	m = next.(Model)
	if got := m.noteEditor.input.Value(); got != "Check the replacement" {
		t.Fatalf("c did not preselect the jumped-to line: %q", got)
	}
	for range 2 {
		next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		m = next.(Model)
	}
	if m.noteTarget != nil || !m.viewed[1] || strings.Contains(ansi.Strip(m.vp.View()), "replacement value") {
		t.Fatalf("clearing the marker should restore the collapsed file:\n%s", m.View().Content)
	}
}
