package ui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) openNoteList() {
	if len(m.notes) == 0 {
		m.flash = "no notes yet"
		return
	}
	m.noteList = make([]noteLine, 0, len(m.notes))
	for _, group := range m.notesByHunk() {
		m.noteList = append(m.noteList, group.lines...)
	}
	m.noteCursor = 0
	if m.noteTarget != nil {
		m.noteCursor = max(0, slices.Index(m.noteList, *m.noteTarget))
	}
}

func (m *Model) noteListKey(key string) tea.Cmd {
	switch key {
	case "ctrl+c":
		return tea.Quit
	case "esc":
		m.noteList = nil
	case "enter":
		note := m.noteList[m.noteCursor]
		m.noteList = nil
		m.jumpToNote(note)
	case "up", "k":
		m.noteCursor = max(0, m.noteCursor-1)
	case "down", "j":
		m.noteCursor = min(len(m.noteList)-1, m.noteCursor+1)
	}
	return nil
}

func (m *Model) jumpToNote(note noteLine) {
	m.noteTarget, m.noteRow = &note, -1
	m.render()
	m.focus = focusDiff
	m.hunkCursor = m.hunkAt(m.noteRow)
	m.cursor = m.entryOf[note.file]
	m.scrollTree()
	m.vp.SetXOffset(0)
	m.revealRow(note.file, m.noteRow)
	m.flash = fmt.Sprintf("%s · %s · c edit · Esc clear", m.files[note.file].Path(), note.location())
}

func (m Model) noteListView() string {
	rows := make([]string, m.vp.Height())
	first := max(0, m.noteCursor-len(rows)+1)
	for i := 0; i < len(rows) && first+i < len(m.noteList); i++ {
		note := m.noteList[first+i]
		path := sanitize(m.files[note.file].Path())
		row := fmt.Sprintf(" %s · %s · %s", path, note.location(), sanitize(m.notes[note]))
		row = ansi.Truncate(row, m.width, "…")
		if first+i == m.noteCursor {
			row = m.theme.selection.Render(fit(row, m.width))
		}
		rows[i] = row
	}
	return strings.Join(rows, "\n")
}
