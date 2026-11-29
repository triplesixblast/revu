package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestHelpScrollsIndependentlyOfDiff(t *testing.T) {
	m := sized(New(parse(t, fakeDiff("a.txt")), "test", nil), 80, 7)
	m = press(m, "j", "j", "j")
	diffView := m.View().Content
	if !strings.Contains(diffView, "? help") {
		t.Fatal("status bar should show the help shortcut")
	}

	m = press(m, "?")
	if m.help == nil || !strings.Contains(m.View().Content, "Keyboard shortcuts") {
		t.Fatal("? did not open keyboard help")
	}
	m = press(m, "j", "v")
	if m.help.YOffset() == 0 || m.viewed[0] {
		t.Fatal("help input should scroll help and leave the diff unchanged")
	}
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if cmd != nil || m.help != nil || m.View().Content != diffView {
		t.Fatal("Esc should close help and restore the diff position")
	}
	if m = press(m, "?", "?"); m.help != nil {
		t.Fatal("? should also close help")
	}

	m = sized(press(m, "?"), 28, 6)
	for _, row := range strings.Split(m.View().Content, "\n") {
		if ansi.StringWidth(row) > 28 {
			t.Fatalf("help did not wrap after resize: %q", row)
		}
	}
	if m.help.AtBottom() {
		t.Fatal("help should be scrollable in a narrow terminal")
	}
}

func TestQuestionMarkStaysLiteralInTextFields(t *testing.T) {
	m := sized(New(parse(t, fakeDiff("a.txt")), "test", nil), 80, 12)
	search := press(m, "/", "?")
	if search.help != nil || search.search.input.Value() != "?" {
		t.Fatal("search should accept a literal question mark")
	}
	next, _ := press(m, "c").Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	note := press(next, "?")
	if note.help != nil || note.noteEditor.input.Value() != "?" {
		t.Fatal("notes should accept a literal question mark")
	}
}
