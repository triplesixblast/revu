package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"
	"github.com/alecthomas/chroma/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/triplesixblast/revu/internal/diff"
)

// Diff lines are painted with precomputed SGR sequences indexed by
// diff.LineKind instead of lipgloss styles: rendering large diffs calls these
// for every token, and building lipgloss styles there is far too slow.
type theme struct {
	add, del, accent, muted, rule lipgloss.Style
	file, hunk, selection, status lipgloss.Style
	treeStatus                    [5]lipgloss.Style
	separator                     string
	num                           [3]string
	sign                          [3]string
	emphBg                        [3]color.Color
	syntax                        *chroma.Style
	tokens                        map[tokenKey]string
}

const plainToken chroma.TokenType = -1000

type tokenKey struct {
	kind diff.LineKind
	tt   chroma.TokenType
	emph bool
}

func newTheme(dark bool) *theme {
	hex := func(light, darkHex string) string {
		if dark {
			return darkHex
		}
		return light
	}
	c := func(light, darkHex string) color.Color {
		return lipgloss.Color(hex(light, darkHex))
	}
	base := lipgloss.NewStyle()
	ink := c("#293544", "#E3E9F0")
	muted := c("#4B5868", "#B2BDC9")
	accent := c("#505C92", "#B2BDF0")
	add := c("#086A60", "#6DDEC9")
	del := c("#8A4829", "#F5AD83")
	addGutter := ansi.Style{}.ForegroundColor(add).BackgroundColor(c("#E0F1EA", "#193932"))
	delGutter := ansi.Style{}.ForegroundColor(del).BackgroundColor(c("#F6E8DB", "#3B2B22"))

	t := theme{
		add:       base.Foreground(add),
		del:       base.Foreground(del),
		accent:    base.Foreground(accent),
		muted:     base.Foreground(muted),
		rule:      base.Foreground(c("#64758A", "#6A7E96")),
		file:      base.Foreground(ink).Bold(true),
		hunk:      base.Foreground(c("#3C4779", "#D8E0FF")).Background(c("#E0E6F5", "#30374C")).Bold(true),
		selection: base.Foreground(ink).Background(c("#E1E6F6", "#343E53")).Bold(true),
		status:    base.Foreground(ink).Background(c("#EBEFF5", "#28313E")),
		num: [3]string{
			diff.Context:  sgr(ansi.Style{}.ForegroundColor(muted)),
			diff.Addition: sgr(addGutter),
			diff.Deletion: sgr(delGutter),
		},
		sign: [3]string{
			diff.Addition: sgr(addGutter.Bold()),
			diff.Deletion: sgr(delGutter.Bold()),
		},
		emphBg: [3]color.Color{
			diff.Addition: c("#B3E7DB", "#175449"),
			diff.Deletion: c("#F4D3BD", "#684028"),
		},
		tokens: map[tokenKey]string{},
		syntax: chroma.MustNewStyle("revu", chroma.StyleEntries{
			chroma.Text:          hex("#293544", "#E3E9F0"),
			chroma.Comment:       "italic " + hex("#4B5868", "#B2BDC9"),
			chroma.Keyword:       "bold " + hex("#55438B", "#C9B6F3"),
			chroma.LiteralString: hex("#08655A", "#8FD5BB"),
			chroma.LiteralNumber: hex("#85501F", "#F2BD82"),
			chroma.NameFunction:  hex("#385A89", "#AFCBF4"),
			chroma.NameBuiltin:   hex("#385A89", "#AFCBF4"),
			chroma.NameClass:     hex("#385A89", "#AFCBF4"),
			chroma.NameTag:       hex("#55438B", "#C9B6F3"),
		}),
	}
	t.separator = t.rule.Render("│")
	t.treeStatus = [5]lipgloss.Style{
		diff.Modified: t.muted,
		diff.Added:    t.add,
		diff.Deleted:  t.del,
		diff.Renamed:  t.accent,
		diff.Copied:   t.accent,
	}
	return &t
}

func (t *theme) tokenSGR(kind diff.LineKind, tt chroma.TokenType, emph bool) string {
	key := tokenKey{kind, tt, emph}
	if s, ok := t.tokens[key]; ok {
		return s
	}
	var s ansi.Style
	bg := t.emphBg[kind]
	bold := emph && bg != nil
	if bold {
		s = s.BackgroundColor(bg)
	}
	if tt != plainToken {
		e := t.syntax.Get(tt)
		if e.Colour.IsSet() {
			s = s.ForegroundColor(lipgloss.Color(e.Colour.String()))
		}
		bold = bold || e.Bold == chroma.Yes
		if e.Italic == chroma.Yes {
			s = s.Italic(true)
		}
	}
	if bold {
		s = s.Bold()
	}
	t.tokens[key] = sgr(s)
	return t.tokens[key]
}

func sgr(s ansi.Style) string {
	if len(s) == 0 {
		return ""
	}
	return s.String()
}
