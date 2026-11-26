package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/triplesixblast/revu/internal/diff"
)

var statusStyle = lipgloss.NewStyle().Reverse(true)

type Model struct {
	title   string
	files   int
	added   int
	deleted int
	vp      viewport.Model
}

func New(files []*diff.File, title string) Model {
	m := Model{title: sanitize(title), files: len(files), vp: viewport.New()}
	for _, f := range files {
		a, d := f.Stats()
		m.added += a
		m.deleted += d
	}
	m.vp.SetContentLines(renderUnified(files))
	return m
}

func Run(files []*diff.File, title string) error {
	_, err := tea.NewProgram(New(files, title)).Run()
	return err
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.vp.SetWidth(msg.Width)
		m.vp.SetHeight(max(msg.Height-1, 0))
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "g", "home":
			m.vp.GotoTop()
			return m, nil
		case "G", "end":
			m.vp.GotoBottom()
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	return m, cmd
}

func (m Model) View() tea.View {
	v := tea.NewView(m.vp.View() + "\n" + m.statusBar())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m Model) statusBar() string {
	width := m.vp.Width()
	noun := "files"
	if m.files == 1 {
		noun = "file"
	}
	left := fmt.Sprintf(" %s · %d %s +%d -%d ", m.title, m.files, noun, m.added, m.deleted)
	right := fmt.Sprintf(" %3.f%% · q quit ", m.vp.ScrollPercent()*100)
	gap := max(width-ansi.StringWidth(left)-ansi.StringWidth(right), 0)
	return statusStyle.Render(ansi.Truncate(left+strings.Repeat(" ", gap)+right, width, "…"))
}
