package ui

import (
	"fmt"
	"sort"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/triplesixblast/revu/internal/diff"
	"github.com/triplesixblast/revu/internal/viewed"
)

const minWidthForTree = 60

var statusStyle = lipgloss.NewStyle().Reverse(true)

type focus int

const (
	focusDiff focus = iota
	focusTree
)

type layout int

const (
	layoutAuto layout = iota
	layoutUnified
	layoutSplit
)

type fileStats struct {
	added, deleted int
}

type Model struct {
	title      string
	files      []*diff.File
	tokens     []fileTokens
	emph       []fileSpans
	stats      []fileStats
	store      *viewed.Store
	keys       []string
	viewed     []bool
	flash      string
	added      int
	deleted    int
	starts     []int
	hunks      []int
	tree       []treeEntry
	entryOf    []int
	cursor     int
	treeOffset int
	treeWidth  int
	width      int
	dark       bool
	layout     layout
	focus      focus
	vp         viewport.Model
}

func New(files []*diff.File, title string, store *viewed.Store) Model {
	if store == nil {
		store, _ = viewed.Open("")
	}
	m := Model{
		title:   sanitize(title),
		files:   files,
		stats:   make([]fileStats, len(files)),
		store:   store,
		keys:    make([]string, len(files)),
		viewed:  make([]bool, len(files)),
		emph:    make([]fileSpans, len(files)),
		tree:    buildTree(files),
		entryOf: make([]int, len(files)),
		dark:    true,
		vp:      viewport.New(),
	}
	for i, f := range files {
		m.keys[i] = viewed.Key(f)
		m.viewed[i] = store.Has(m.keys[i])
		m.emph[i] = wordDiffFile(f)
		a, d := f.Stats()
		m.stats[i] = fileStats{a, d}
		m.added += a
		m.deleted += d
	}
	for i, e := range m.tree {
		if e.file >= 0 {
			m.entryOf[e.file] = i
		}
	}
	m.render()
	if len(files) > 0 {
		m.cursor = m.entryOf[0]
	}
	return m
}

func (m *Model) render() {
	a, ok := m.anchor()
	split := m.isSplit()
	r := renderDiff(renderInput{
		files:  m.files,
		tokens: m.tokens,
		emph:   m.emph,
		viewed: m.viewed,
		width:  m.vp.Width(),
		split:  split,
		th:     newTheme(m.dark),
	})
	m.starts, m.hunks = r.files, r.hunks
	m.vp.SetContentLines(r.lines)
	if split {
		m.vp.SetXOffset(0)
	}
	if ok {
		m.restore(a, len(r.lines))
	}
}

func (m Model) isSplit() bool {
	return m.layout == layoutSplit || m.layout == layoutAuto && m.vp.Width() >= autoSplitWidth
}

func (m Model) topFile() int {
	if len(m.starts) == 0 {
		return -1
	}
	y := m.vp.YOffset()
	return max(sort.Search(len(m.starts), func(i int) bool { return m.starts[i] > y })-1, 0)
}

// Line indices change between layouts, but files and hunks do not, so the
// scroll position is kept relative to the nearest file or hunk above it.
type anchor struct {
	file, hunk, delta int
}

func (m Model) anchor() (anchor, bool) {
	file := m.topFile()
	if file < 0 {
		return anchor{}, false
	}
	y := m.vp.YOffset()
	a := anchor{file: file, hunk: -1, delta: y - m.starts[file]}
	if h := sort.Search(len(m.hunks), func(i int) bool { return m.hunks[i] > y }) - 1; h >= 0 && m.hunks[h] >= m.starts[file] {
		a.hunk, a.delta = h, y-m.hunks[h]
	}
	return a, true
}

func (m *Model) restore(a anchor, total int) {
	base, end := m.starts[a.file], total
	if a.file+1 < len(m.starts) {
		end = m.starts[a.file+1]
	}
	if a.hunk >= 0 {
		base = m.hunks[a.hunk]
		if a.hunk+1 < len(m.hunks) && m.hunks[a.hunk+1] < end {
			end = m.hunks[a.hunk+1]
		}
	}
	m.vp.SetYOffset(min(base+a.delta, end-1))
}

func Run(files []*diff.File, title string, store *viewed.Store) error {
	_, err := tea.NewProgram(New(files, title, store)).Run()
	return err
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(tea.RequestBackgroundColor, highlightCmd(m.files))
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		return m, nil
	case tea.BackgroundColorMsg:
		m.dark = msg.IsDark()
		m.render()
		return m, nil
	case highlightedMsg:
		m.tokens = msg.tokens
		m.render()
		return m, nil
	case tea.MouseClickMsg:
		m.click(msg.Mouse())
		return m, nil
	case tea.KeyPressMsg:
		m.flash = ""
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "v":
			m.toggleViewed()
			return m, nil
		case "tab":
			if m.treeWidth > 0 && m.focus == focusDiff {
				m.focus = focusTree
			} else {
				m.focus = focusDiff
			}
			return m, nil
		case "]":
			m.selectEntry(m.nextFile(m.cursor, 1))
			return m, nil
		case "[":
			m.prevFile()
			return m, nil
		case "s":
			if m.isSplit() {
				m.layout = layoutUnified
			} else {
				m.layout = layoutSplit
			}
			m.render()
			return m, nil
		case "n":
			m.jumpHunk(1)
			return m, nil
		case "N":
			m.jumpHunk(-1)
			return m, nil
		}
		if m.focus == focusTree {
			m.treeKey(msg.String())
			return m, nil
		}
		switch msg.String() {
		case "g", "home":
			m.vp.GotoTop()
			m.syncCursor()
			return m, nil
		case "G", "end":
			m.vp.GotoBottom()
			m.syncCursor()
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	m.syncCursor()
	return m, cmd
}

func (m *Model) treeKey(key string) {
	switch key {
	case "j", "down":
		m.selectEntry(m.nextFile(m.cursor, 1))
	case "k", "up":
		m.selectEntry(m.nextFile(m.cursor, -1))
	case "g", "home":
		m.selectEntry(m.nextFile(-1, 1))
	case "G", "end":
		m.selectEntry(m.nextFile(len(m.tree), -1))
	case "enter", "l", "right":
		m.focus = focusDiff
	}
}

func (m Model) nextFile(from, dir int) int {
	for i := from + dir; i >= 0 && i < len(m.tree); i += dir {
		if m.tree[i].file >= 0 {
			return i
		}
	}
	return -1
}

func (m *Model) selectEntry(i int) {
	if i < 0 {
		return
	}
	m.cursor = i
	m.vp.SetYOffset(m.starts[m.tree[i].file])
	m.scrollTree()
}

func (m *Model) toggleViewed() {
	if len(m.files) == 0 {
		return
	}
	file := m.tree[m.cursor].file
	m.viewed[file] = !m.viewed[file]
	if err := m.store.Set(m.keys[file], m.viewed[file]); err != nil {
		m.flash = "could not save viewed mark: " + err.Error()
	}
	m.render()
	if !m.viewed[file] {
		m.selectEntry(m.cursor)
		return
	}
	next := m.nextFile(m.cursor, 1)
	for next >= 0 && m.viewed[m.tree[next].file] {
		next = m.nextFile(next, 1)
	}
	if next < 0 {
		next = m.cursor
	}
	m.selectEntry(next)
}

func (m *Model) prevFile() {
	if len(m.files) == 0 {
		return
	}
	if m.vp.YOffset() > m.starts[m.tree[m.cursor].file] {
		m.selectEntry(m.cursor)
		return
	}
	m.selectEntry(m.nextFile(m.cursor, -1))
}

func (m *Model) jumpHunk(dir int) {
	y := m.vp.YOffset()
	i := sort.SearchInts(m.hunks, y+1)
	if dir < 0 {
		i = sort.SearchInts(m.hunks, y) - 1
	}
	if i < 0 || i >= len(m.hunks) {
		return
	}
	m.vp.SetYOffset(m.hunks[i])
	m.syncCursor()
}

func (m *Model) click(mouse tea.Mouse) {
	if mouse.Button != tea.MouseLeft {
		return
	}
	if mouse.X >= m.treeWidth {
		m.focus = focusDiff
		return
	}
	if i := m.treeOffset + mouse.Y; mouse.Y < m.vp.Height() && i < len(m.tree) && m.tree[i].file >= 0 {
		m.focus = focusTree
		m.selectEntry(i)
	}
}

func (m *Model) syncCursor() {
	file := m.topFile()
	if file < 0 {
		return
	}
	m.cursor = m.entryOf[file]
	m.scrollTree()
}

func (m *Model) scrollTree() {
	h := m.vp.Height()
	if m.cursor < m.treeOffset {
		m.treeOffset = m.cursor
	}
	if h > 0 && m.cursor >= m.treeOffset+h {
		m.treeOffset = m.cursor - h + 1
	}
}

func (m *Model) resize(width, height int) {
	m.width = width
	m.treeWidth = 0
	if width >= minWidthForTree && len(m.files) > 1 {
		m.treeWidth = min(max(width/4, 24), 40)
	}
	diffWidth := width
	if m.treeWidth > 0 {
		diffWidth -= m.treeWidth + 1
	} else {
		m.focus = focusDiff
	}
	m.vp.SetWidth(diffWidth)
	m.vp.SetHeight(max(height-1, 0))
	m.render()
	m.scrollTree()
}

func (m Model) View() tea.View {
	body := m.vp.View()
	if m.treeWidth > 0 {
		body = lipgloss.JoinHorizontal(lipgloss.Top, m.treeView(), body)
	}
	v := tea.NewView(body + "\n" + m.statusBar())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m Model) statusBar() string {
	hint := "q quit"
	if m.treeWidth > 0 {
		hint = "tab files · q quit"
	}
	seen := 0
	for _, v := range m.viewed {
		if v {
			seen++
		}
	}
	left := fmt.Sprintf(" %s · %d/%d viewed · +%d -%d ", m.title, seen, len(m.files), m.added, m.deleted)
	if m.flash != "" {
		left = " " + sanitize(m.flash) + " "
	}
	mode := "unified"
	if m.isSplit() {
		mode = "split"
	}
	right := fmt.Sprintf(" %s · %3.f%% · %s ", mode, m.vp.ScrollPercent()*100, hint)
	gap := max(m.width-ansi.StringWidth(left)-ansi.StringWidth(right), 0)
	return statusStyle.Render(ansi.Truncate(left+strings.Repeat(" ", gap)+right, m.width, "…"))
}
