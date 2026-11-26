package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/triplesixblast/revu/internal/diff"
)

var (
	dirStyle     = lipgloss.NewStyle().Foreground(lipgloss.Blue)
	cursorStyle  = lipgloss.NewStyle().Reverse(true)
	currentStyle = lipgloss.NewStyle().Bold(true)
	separator    = gutterStyle.Render("│")
	statusStyles = map[diff.Status]lipgloss.Style{
		diff.Modified: lipgloss.NewStyle().Foreground(lipgloss.Yellow),
		diff.Added:    addStyle,
		diff.Deleted:  delStyle,
		diff.Renamed:  lipgloss.NewStyle().Foreground(lipgloss.Cyan),
		diff.Copied:   lipgloss.NewStyle().Foreground(lipgloss.Cyan),
	}
)

type treeEntry struct {
	depth int
	name  string
	file  int
}

type treeNode struct {
	name     string
	file     int
	children []*treeNode
}

func buildTree(files []*diff.File) []treeEntry {
	root := &treeNode{file: -1}
	for i, f := range files {
		parts := strings.Split(f.Path(), "/")
		n := root
		for _, dir := range parts[:len(parts)-1] {
			n = n.dir(dir)
		}
		n.children = append(n.children, &treeNode{name: parts[len(parts)-1], file: i})
	}
	var out []treeEntry
	root.flatten(0, &out)
	return out
}

func (n *treeNode) dir(name string) *treeNode {
	for _, c := range n.children {
		if c.file < 0 && c.name == name {
			return c
		}
	}
	c := &treeNode{name: name, file: -1}
	n.children = append(n.children, c)
	return c
}

// Chains of directories with a single subdirectory collapse into one row,
// like GitHub's "src/main/java/".
func (n *treeNode) flatten(depth int, out *[]treeEntry) {
	for _, c := range n.children {
		if c.file >= 0 {
			*out = append(*out, treeEntry{depth: depth, name: c.name, file: c.file})
			continue
		}
		name := c.name
		for len(c.children) == 1 && c.children[0].file < 0 {
			c = c.children[0]
			name += "/" + c.name
		}
		*out = append(*out, treeEntry{depth: depth, name: name + "/", file: -1})
		c.flatten(depth+1, out)
	}
}

func (m Model) treeView() string {
	rows := make([]string, m.vp.Height())
	for r := range rows {
		row := ""
		if i := m.treeOffset + r; i < len(m.tree) {
			row = m.treeRow(i)
		}
		rows[r] = fit(row, m.treeWidth) + separator
	}
	return strings.Join(rows, "\n")
}

func (m Model) treeRow(i int) string {
	e := m.tree[i]
	indent := strings.Repeat("  ", e.depth)
	if e.file < 0 {
		return indent + dirStyle.Render(sanitize(e.name))
	}

	f, s := m.files[e.file], m.stats[e.file]
	letter, letterStyle := string("MADRC"[f.Status]), statusStyles[f.Status]
	if m.viewed[e.file] {
		letter, letterStyle = "✓", addStyle
	}
	stats := fmt.Sprintf("+%d -%d", s.added, s.deleted)
	fixed := len(indent) + ansi.StringWidth(letter) + 1 + 1 + len(stats)
	name := ansi.Truncate(sanitize(e.name), max(m.treeWidth-fixed, 1), "…")
	gap := strings.Repeat(" ", max(m.treeWidth-fixed-ansi.StringWidth(name), 0)+1)

	if i == m.cursor {
		style := currentStyle
		if m.focus == focusTree {
			style = cursorStyle
		}
		return indent + style.Render(fit(letter+" "+name+gap+stats, m.treeWidth-len(indent)))
	}
	if m.viewed[e.file] {
		name = gutterStyle.Render(name)
	}
	return indent + letterStyle.Render(letter) + " " + name + gap + gutterStyle.Render(stats)
}

func fit(s string, w int) string {
	s = ansi.Truncate(s, w, "")
	return s + strings.Repeat(" ", max(w-ansi.StringWidth(s), 0))
}
