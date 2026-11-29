package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/triplesixblast/revu/internal/diff"
)

type noteLine struct {
	hunkRef
	oldNum, newNum int
}

func (ref hunkRef) noteLine(l diff.Line) noteLine {
	return noteLine{hunkRef: ref, oldNum: l.OldNum, newNum: l.NewNum}
}

func (n noteLine) lineIndex(ref hunkRef, h *diff.Hunk) int {
	if n.hunkRef == ref {
		for i, line := range h.Lines {
			if ref.noteLine(line) == n {
				return i
			}
		}
	}
	return -1
}

type hunkNotes struct {
	hunkRef
	lines []noteLine
}

func (m Model) notesByHunk() []hunkNotes {
	annotated := make(map[hunkRef]struct{})
	for line := range m.notes {
		annotated[line.hunkRef] = struct{}{}
	}
	groups := make([]hunkNotes, 0, len(annotated))
	for _, ref := range m.hunkRefs {
		if _, ok := annotated[ref]; !ok {
			continue
		}
		group := hunkNotes{hunkRef: ref}
		for _, line := range m.files[ref.file].Hunks[ref.hunk].Lines {
			key := ref.noteLine(line)
			if _, ok := m.notes[key]; ok {
				group.lines = append(group.lines, key)
			}
		}
		groups = append(groups, group)
	}
	return groups
}

type noteEditor struct {
	hunkRef
	lines   []diff.Line
	cursor  int
	editing bool
	input   textinput.Model
}

func (e noteEditor) active() bool { return len(e.lines) > 0 }

func (e noteEditor) line(i int) noteLine {
	return e.hunkRef.noteLine(e.lines[i])
}

func (e *noteEditor) sizeInput(width int) {
	e.input.SetWidth(max(1, width-ansi.StringWidth(e.input.Prompt)-1))
	e.input.SetCursor(e.input.Position())
}

func (e *noteEditor) updateInput(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	e.input, cmd = e.input.Update(msg)
	return cmd
}

func (m *Model) openNoteEditor() {
	ref, ok := m.currentHunk()
	if !ok || len(m.files[ref.file].Hunks[ref.hunk].Lines) == 0 {
		m.flash = "no diff line to annotate"
		return
	}
	h := m.files[ref.file].Hunks[ref.hunk]
	cursor := m.search.current().lineIndex(ref.file, ref.hunk, h)
	if m.noteTarget != nil && m.noteTarget.hunkRef == ref {
		cursor = m.noteTarget.lineIndex(ref, h)
	}
	m.noteEditor = noteEditor{
		hunkRef: ref,
		lines:   h.Lines,
		cursor:  max(0, cursor),
	}
}

func (m *Model) noteKey(msg tea.KeyPressMsg) tea.Cmd {
	e := &m.noteEditor
	switch msg.String() {
	case "ctrl+c":
		return tea.Quit
	case "esc":
		m.noteEditor = noteEditor{}
		return nil
	case "enter":
		if e.editing {
			m.saveNote()
			return nil
		}
		e.editing = true
		e.input = textinput.New()
		e.input.Prompt = "Note: "
		e.sizeInput(m.width)
		e.input.SetValue(m.notes[e.line(e.cursor)])
		e.input.CursorEnd()
		return e.input.Focus()
	}
	if e.editing {
		return e.updateInput(msg)
	}
	switch msg.String() {
	case "up", "k":
		e.cursor = max(0, e.cursor-1)
	case "down", "j":
		e.cursor = min(len(e.lines)-1, e.cursor+1)
	}
	return nil
}

func (m *Model) saveNote() {
	e := m.noteEditor
	key, text := e.line(e.cursor), strings.TrimSpace(e.input.Value())
	if text == "" {
		if _, exists := m.notes[key]; !exists {
			return
		}
		delete(m.notes, key)
		if m.noteTarget != nil && *m.noteTarget == key {
			m.noteTarget = nil
			m.render()
		}
		m.flash = "note removed"
	} else {
		if m.notes == nil {
			m.notes = make(map[noteLine]string)
		}
		m.notes[key] = text
		m.flash = "note saved"
	}
	m.noteEditor = noteEditor{}
}

func (m Model) noteEditorView() string {
	e := m.noteEditor
	height := m.vp.Height()
	if height == 0 {
		return ""
	}
	rows := make([]string, height)
	start := 0
	if height > 1 {
		title := " " + sanitize(m.files[e.file].Path())
		if e.editing {
			title = " Enter save · Esc cancel ·" + title
		}
		rows[0] = ansi.Truncate(title, m.width, "…")
		start = 1
	}
	first := max(0, e.cursor-(height-start)+1)
	for i := start; i < height && first+i-start < len(e.lines); i++ {
		index := first + i - start
		line := e.lines[index]
		mark := " "
		if _, exists := m.notes[e.line(index)]; exists {
			mark = "*"
		}
		row := fmt.Sprintf(" %s %5s %5s %s%s", mark, lineNum(line.OldNum), lineNum(line.NewNum), signs[line.Kind], lineText(line))
		row = ansi.Truncate(row, m.width, "…")
		if index == e.cursor {
			row = m.theme.selection.Render(fit(row, m.width))
		}
		rows[i] = row
	}
	return strings.Join(rows, "\n")
}

func (e noteEditor) status() string {
	if e.editing {
		return e.input.View()
	}
	return " ↑/↓ select · Enter edit · Esc close "
}
