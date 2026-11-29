package ui

import (
	"fmt"
	"regexp"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/triplesixblast/revu/internal/diff"
)

type searchMode int

const (
	searchClosed searchMode = iota
	searchDiff
	searchFiles
)

type searchMatch struct {
	hunkRef
	kind diff.LineKind
	num  int
	span
}

func (s searchMatch) lineIndex(file, hunk int, h *diff.Hunk) int {
	if s.end > 0 && s.file == file && s.hunk == hunk {
		for i, line := range h.Lines {
			if line.Kind == s.kind && changedLineNumber(line) == s.num {
				return i
			}
		}
	}
	return -1
}

func changedLineNumber(line diff.Line) int {
	if line.Kind == diff.Deletion {
		return line.OldNum
	}
	return line.NewNum
}

func diffMatches(files []*diff.File, query string) []searchMatch {
	if query == "" {
		return nil
	}
	pattern := regexp.MustCompile("(?i)" + regexp.QuoteMeta(query))
	var matches []searchMatch
	for file, f := range files {
		for hunk, h := range f.Hunks {
			for _, line := range h.Lines {
				if line.Kind == diff.Context {
					continue
				}
				for _, index := range pattern.FindAllStringIndex(lineText(line), -1) {
					matches = append(matches, searchMatch{
						hunkRef: hunkRef{file, hunk},
						kind:    line.Kind,
						num:     changedLineNumber(line),
						span:    span{index[0], index[1]},
					})
				}
			}
		}
	}
	return matches
}

type searchState struct {
	mode       searchMode
	input      textinput.Model
	query      string
	matches    []searchMatch
	selected   int
	row, col   int
	fileItems  []int
	fileCursor int
}

func (s searchState) current() searchMatch {
	if len(s.matches) == 0 {
		return searchMatch{}
	}
	return s.matches[s.selected]
}

func (m *Model) openSearch(mode searchMode) tea.Cmd {
	s := &m.search
	s.mode = mode
	s.input = textinput.New()
	s.input.Prompt = "/ "
	if mode == searchFiles {
		s.input.Prompt = "Find file: "
		m.filterFiles()
	}
	m.sizeSearchInput()
	if mode == searchDiff {
		s.input.SetValue(s.query)
		s.input.CursorEnd()
	}
	return s.input.Focus()
}

func (m *Model) sizeSearchInput() {
	input := &m.search.input
	input.SetWidth(max(m.width-ansi.StringWidth(input.Prompt)-1, 1))
	input.SetCursor(input.Position())
}

func (m *Model) updateSearch(msg tea.Msg) tea.Cmd {
	s := &m.search
	query := s.input.Value()
	var cmd tea.Cmd
	s.input, cmd = s.input.Update(msg)
	if s.mode == searchFiles && s.input.Value() != query {
		m.filterFiles()
	}
	return cmd
}

func (m *Model) searchKey(msg tea.KeyPressMsg) tea.Cmd {
	s := &m.search
	switch msg.String() {
	case "esc":
		s.mode = searchClosed
		return nil
	case "ctrl+c":
		return tea.Quit
	case "enter":
		if s.mode == searchDiff {
			s.query = s.input.Value()
			s.matches = diffMatches(m.files, s.query)
			s.selected = 0
			s.mode = searchClosed
			m.jumpToMatch()
		} else if len(s.fileItems) > 0 {
			file := s.fileItems[s.fileCursor]
			s.mode = searchClosed
			m.focus = focusDiff
			m.vp.SetXOffset(0)
			m.selectEntry(m.entryOf[file])
		}
		return nil
	case "up", "down":
		if s.mode == searchFiles {
			step := 1
			if msg.String() == "up" {
				step = -1
			}
			s.fileCursor = max(0, min(s.fileCursor+step, len(s.fileItems)-1))
			return nil
		}
	}
	return m.updateSearch(msg)
}

func (m *Model) stepSearch(step int) {
	s := &m.search
	if n := len(s.matches); n > 0 {
		s.selected = (s.selected + step + n) % n
		m.jumpToMatch()
	}
}

func (m *Model) jumpToMatch() {
	m.render()
	if m.search.row >= 0 {
		m.focus = focusDiff
		m.revealMatch()
		m.hunkCursor = m.hunkAt(m.search.row)
		m.cursor = m.entryOf[m.search.current().file]
		m.scrollTree()
	}
}

func (m *Model) revealMatch() {
	s := &m.search
	if y := m.vp.YOffset(); s.row < y || s.row >= y+m.vp.Height() {
		m.vp.SetYOffset(max(m.starts[s.current().file], s.row-m.vp.Height()/2))
	}
	if !m.isSplit() {
		offset := 0
		if s.col >= m.vp.Width()-1 {
			offset = s.col - m.vp.Width()/3
		}
		m.vp.SetXOffset(offset)
	}
}

func (m *Model) clearSearch() {
	m.search.query = ""
	m.search.matches = nil
	m.vp.SetXOffset(0)
	m.render()
}

func (m *Model) filterFiles() {
	s := &m.search
	s.fileCursor = 0
	s.fileItems = nil
	query := strings.ToLower(s.input.Value())
	for _, entry := range m.tree {
		if entry.file < 0 {
			continue
		}
		f := m.files[entry.file]
		if strings.Contains(strings.ToLower(f.Path()), query) ||
			(f.OldPath != f.NewPath && strings.Contains(strings.ToLower(f.OldPath), query)) {
			s.fileItems = append(s.fileItems, entry.file)
		}
	}
}

func (m Model) fileSearchView() string {
	s := m.search
	height := m.vp.Height()
	if height == 0 {
		return ""
	}
	rows := make([]string, height)
	rows[0] = ansi.Truncate(s.input.View(), m.width, "")
	visible := height - 1
	first := max(0, s.fileCursor-visible+1)
	for i := 0; i < visible && first+i < len(s.fileItems); i++ {
		f := m.files[s.fileItems[first+i]]
		path := f.Path()
		if f.Status == diff.Renamed || f.Status == diff.Copied {
			path = f.OldPath + " → " + path
		}
		row := ansi.Truncate("  "+sanitize(path), m.width, "…")
		if first+i == s.fileCursor {
			row = cursorStyle.Render(fit(row, m.width))
		}
		rows[i+1] = row
	}
	if len(s.fileItems) == 0 && visible > 0 {
		rows[1] = ansi.Truncate("  No matching files", m.width, "…")
	}
	return strings.Join(rows, "\n")
}

func (s searchState) status() string {
	if s.mode == searchDiff {
		return s.input.View()
	}
	if s.mode == searchFiles {
		return fmt.Sprintf(" %d files · ↑/↓ select · Enter open · Esc close ", len(s.fileItems))
	}
	if s.query == "" {
		return ""
	}
	if len(s.matches) == 0 {
		return fmt.Sprintf(" 0/0 · %s · Esc clear ", sanitize(s.query))
	}
	return fmt.Sprintf(" %d/%d · f next · F prev · %s · Esc clear ", s.selected+1, len(s.matches), sanitize(s.query))
}
