package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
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
