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

const contextLines = 20

// contextLoader provides the complete old and new versions of one changed
// file. It is intentionally a UI-level function so the renderer stays usable
// for diffs read from stdin too.
type contextLoader func(*diff.File) (diff.FileContent, error)

type expandedMsg struct {
	file, hunk int
	before     bool
	content    diff.FileContent
	err        error
}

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
	hunkRefs   []hunkRef
	hunkCursor int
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
	help       *viewport.Model
	context    contextLoader
	search     searchState
	noteEditor noteEditor
	notes      map[noteLine]string
	noteList   []noteLine
	noteCursor int
	noteTarget *noteLine
	noteRow    int
}

func New(files []*diff.File, title string, store *viewed.Store) Model {
	return newModel(files, title, store, nil)
}

// NewWithContext enables expanding unchanged context around hunks.
func NewWithContext(files []*diff.File, title string, store *viewed.Store, loader contextLoader) Model {
	return newModel(files, title, store, loader)
}

func newModel(files []*diff.File, title string, store *viewed.Store, loader contextLoader) Model {
	if store == nil {
		store, _ = viewed.Open("")
	}
	m := Model{
		title:      sanitize(title),
		files:      files,
		stats:      make([]fileStats, len(files)),
		store:      store,
		keys:       make([]string, len(files)),
		viewed:     make([]bool, len(files)),
		emph:       make([]fileSpans, len(files)),
		hunkCursor: -1,
		tree:       buildTree(files),
		entryOf:    make([]int, len(files)),
		dark:       true,
		vp:         viewport.New(),
		context:    loader,
		search:     searchState{row: -1},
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
	y := m.vp.YOffset()
	matchVisible := m.search.row >= y && m.search.row < y+m.vp.Height()
	noteVisible := m.noteTarget != nil && m.noteRow >= y && m.noteRow < y+m.vp.Height()
	split := m.isSplit()
	r := renderDiff(renderInput{
		files:  m.files,
		tokens: m.tokens,
		emph:   m.emph,
		viewed: m.viewed,
		width:  m.vp.Width(),
		split:  split,
		th:     newTheme(m.dark),
		match:  m.search.current(),
		note:   m.noteTarget,
	})
	m.starts, m.hunks, m.hunkRefs = r.files, r.hunks, r.refs
	m.search.row, m.search.col = r.matchRow, r.matchColumn
	m.noteRow = r.noteRow
	m.vp.SetContentLines(r.lines)
	if split {
		m.vp.SetXOffset(0)
	}
	if ok {
		m.restore(a, len(r.lines))
	}
	if noteVisible && m.noteRow >= 0 {
		m.revealRow(m.noteTarget.file, m.noteRow)
	} else if matchVisible && m.search.row >= 0 {
		m.revealMatch()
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

func RunWithContext(files []*diff.File, title string, store *viewed.Store, loader contextLoader) error {
	_, err := tea.NewProgram(NewWithContext(files, title, store, loader)).Run()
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
	case expandedMsg:
		if msg.err != nil {
			m.flash = "could not load context: " + msg.err.Error()
			return m, nil
		}
		if added, err := m.files[msg.file].Expand(msg.hunk, msg.before, contextLines, msg.content); err != nil {
			m.flash = "could not expand context: " + err.Error()
		} else if added == 0 {
			m.flash = "no more context"
		} else {
			// Any previous highlighter result describes the old line layout.
			// Drop it before rendering the expanded hunk; a fresh result follows.
			m.tokens = nil
			m.emph = make([]fileSpans, len(m.files))
			for i, f := range m.files {
				m.emph[i] = wordDiffFile(f)
			}
			m.render()
			return m, highlightCmd(m.files)
		}
		return m, nil
	}
	if m.help != nil {
		cmd := m.updateHelp(msg)
		return m, cmd
	}
	switch msg := msg.(type) {
	case tea.MouseClickMsg:
		if m.search.mode == searchClosed && !m.noteEditor.active() && len(m.noteList) == 0 {
			m.click(msg.Mouse())
		}
		return m, nil
	case tea.KeyPressMsg:
		if msg.String() == "?" && m.search.mode == searchClosed && !m.noteEditor.editing {
			m.openHelp()
			return m, nil
		}
		m.flash = ""
		if len(m.noteList) > 0 {
			cmd := m.noteListKey(msg.String())
			return m, cmd
		}
		if m.noteEditor.active() {
			cmd := m.noteKey(msg)
			return m, cmd
		}
		if m.search.mode != searchClosed {
			cmd := m.searchKey(msg)
			return m, cmd
		}
		switch msg.String() {
		case "/":
			cmd := m.openSearch(searchDiff)
			return m, cmd
		case "ctrl+p":
			cmd := m.openSearch(searchFiles)
			return m, cmd
		case "f":
			m.stepSearch(1)
			return m, nil
		case "F":
			m.stepSearch(-1)
			return m, nil
		case "esc":
			if m.noteTarget != nil {
				m.noteTarget = nil
				m.render()
				return m, nil
			}
			if m.search.query != "" {
				m.clearSearch()
				return m, nil
			}
			return m, tea.Quit
		case "q", "ctrl+c":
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
		case "y":
			cmd := m.copyHunk()
			return m, cmd
		case "Y":
			cmd := m.copyNotes()
			return m, cmd
		case "c":
			m.openNoteEditor()
			return m, nil
		case "C":
			m.openNoteList()
			return m, nil
		case "e":
			if m.context == nil {
				m.flash = "context is unavailable for this diff"
				return m, nil
			}
			return m, m.expand(true)
		case "E":
			if m.context == nil {
				m.flash = "context is unavailable for this diff"
				return m, nil
			}
			return m, m.expand(false)
		}
		if m.focus == focusTree {
			m.treeKey(msg.String())
			return m, nil
		}
		switch msg.String() {
		case "g", "home":
			m.hunkCursor = -1
			m.vp.GotoTop()
			m.syncCursor()
			return m, nil
		case "G", "end":
			m.hunkCursor = -1
			m.vp.GotoBottom()
			m.syncCursor()
			return m, nil
		}
	}
	if len(m.noteList) > 0 {
		return m, nil
	}
	if m.noteEditor.active() {
		if m.noteEditor.editing {
			cmd := m.noteEditor.updateInput(msg)
			return m, cmd
		}
		return m, nil
	}
	if m.search.mode != searchClosed {
		cmd := m.updateSearch(msg)
		return m, cmd
	}
	var cmd tea.Cmd
	y := m.vp.YOffset()
	m.vp, cmd = m.vp.Update(msg)
	if m.vp.YOffset() != y {
		m.hunkCursor = -1
	}
	if m.hunkCursor < 0 {
		m.syncCursor()
	}
	return m, cmd
}

func (m Model) expand(before bool) tea.Cmd {
	y := m.vp.YOffset()
	i := sort.Search(len(m.hunks), func(i int) bool { return m.hunks[i] > y }) - 1
	if i < 0 || i >= len(m.hunkRefs) {
		m.flash = "no hunk selected"
		return nil
	}
	ref := m.hunkRefs[i]
	return func() tea.Msg {
		content, err := m.context(m.files[ref.file])
		return expandedMsg{file: ref.file, hunk: ref.hunk, before: before, content: content, err: err}
	}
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
	m.hunkCursor = -1
	m.vp.SetYOffset(m.starts[m.tree[i].file])
	m.scrollTree()
}

func (m *Model) toggleViewed() {
	if len(m.files) == 0 {
		return
	}
	m.noteTarget = nil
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

func (m Model) currentDiffRow() int {
	if m.hunkCursor >= 0 {
		return m.hunks[m.hunkCursor]
	}
	if len(m.files) == 0 {
		return 0
	}
	return max(m.vp.YOffset(), m.starts[m.tree[m.cursor].file])
}

func (m Model) currentHunk() (hunkRef, bool) {
	i := m.hunkCursor
	if i < 0 {
		i = m.hunkAt(m.currentDiffRow())
	}
	if i < 0 {
		return hunkRef{}, false
	}
	return m.hunkRefs[i], true
}

func (m Model) hunkAt(row int) int {
	i := sort.SearchInts(m.hunks, row)
	if i == len(m.hunks) || m.hunks[i] != row {
		i--
	}
	if i < 0 {
		return -1
	}
	nextFile := m.hunkRefs[i].file + 1
	if nextFile < len(m.starts) && m.starts[nextFile] <= row {
		return -1
	}
	return i
}

func (m *Model) revealRow(file, row int) {
	if y := m.vp.YOffset(); row < y || row >= y+m.vp.Height() {
		m.vp.SetYOffset(max(m.starts[file], row-m.vp.Height()/2))
	}
}

func (m *Model) jumpHunk(dir int) {
	y := m.currentDiffRow()
	i := sort.SearchInts(m.hunks, y+1)
	if dir < 0 {
		i = sort.SearchInts(m.hunks, y) - 1
	}
	if i < 0 || i >= len(m.hunks) {
		return
	}
	m.hunkCursor = i
	m.vp.SetYOffset(m.hunks[i])
	ref := m.hunkRefs[i]
	m.cursor = m.entryOf[ref.file]
	m.scrollTree()
	if m.vp.YOffset() != m.hunks[i] {
		m.flash = fmt.Sprintf("hunk %d/%d · %s", ref.hunk+1, len(m.files[ref.file].Hunks), m.files[ref.file].Path())
	}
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
	if m.help != nil {
		m.help.SetWidth(width)
		m.help.SetHeight(m.vp.Height())
		m.help.SetYOffset(m.help.YOffset())
	}
	if m.search.mode != searchClosed {
		m.sizeSearchInput()
	}
	if m.noteEditor.editing {
		m.noteEditor.sizeInput(width)
	}
	m.render()
	m.scrollTree()
}

func (m Model) View() tea.View {
	var body string
	if m.help != nil {
		body = m.help.View()
	} else if len(m.noteList) > 0 {
		body = m.noteListView()
	} else if m.noteEditor.active() {
		body = m.noteEditorView()
	} else if m.search.mode == searchFiles {
		body = m.fileSearchView()
	} else {
		body = m.vp.View()
		if m.treeWidth > 0 {
			body = lipgloss.JoinHorizontal(lipgloss.Top, m.treeView(), body)
		}
	}
	v := tea.NewView(body + "\n" + m.statusBar())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m Model) statusBar() string {
	if m.help != nil {
		return statusStyle.Render(ansi.Truncate(" ? / Esc close · ↑/↓ scroll · PgUp/PgDn page ", m.width, "…"))
	}
	if n := len(m.noteList); n > 0 {
		status := fmt.Sprintf(" %d/%d · ↑/↓ select · Enter jump · Esc close ", m.noteCursor+1, n)
		return statusStyle.Render(ansi.Truncate(status, m.width, "…"))
	}
	if m.noteEditor.active() {
		return statusStyle.Render(ansi.Truncate(m.noteEditor.status(), m.width, "…"))
	}
	if status := m.search.status(); status != "" && m.flash == "" {
		return statusStyle.Render(ansi.Truncate(status, m.width, "…"))
	}
	hint := "? help · / search · c note · C list · y hunk · Y copy notes · Ctrl+P files · q quit"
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
	if n := len(m.notes); n > 0 {
		left += fmt.Sprintf("· notes %d ", n)
	}
	mode := "unified"
	if m.isSplit() {
		mode = "split"
	}
	right := fmt.Sprintf(" %s · %3.f%% · %s ", mode, m.vp.ScrollPercent()*100, hint)
	gap := max(m.width-ansi.StringWidth(left)-ansi.StringWidth(right), 0)
	return statusStyle.Render(ansi.Truncate(left+strings.Repeat(" ", gap)+right, m.width, "…"))
}
