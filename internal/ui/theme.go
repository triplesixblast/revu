package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/x/ansi"

	"github.com/triplesixblast/revu/internal/diff"
)

// Diff lines are painted with precomputed SGR sequences indexed by
// diff.LineKind instead of lipgloss styles: rendering large diffs calls these
// for every token, and building lipgloss styles there is far too slow.
type theme struct {
	addFg, delFg color.Color
	lineBg       [3]color.Color
	emphBg       [3]color.Color
	file, hunk   lipgloss.Style
	num          [3]string
	sign         [3]string
	line         [3]string
	syntax       *chroma.Style
	tokens       map[tokenKey]string
}

const plainToken chroma.TokenType = -1000

type tokenKey struct {
	kind diff.LineKind
	tt   chroma.TokenType
	emph bool
}

// Colors follow GitHub's Primer diff palette, with the dark variants
// pre-blended over GitHub's dark background since terminals have no alpha.
func newTheme(dark bool) theme {
	pick := lipgloss.LightDark(dark)
	c := func(light, darkHex string) color.Color {
		return pick(lipgloss.Color(light), lipgloss.Color(darkHex))
	}
	addBg, delBg := c("#e6ffec", "#142e20"), c("#ffebe9", "#301b1e")

	t := theme{
		addFg:  c("#1a7f37", "#3fb950"),
		delFg:  c("#d1242f", "#f85149"),
		lineBg: [3]color.Color{diff.Addition: addBg, diff.Deletion: delBg},
		emphBg: [3]color.Color{
			diff.Addition: c("#abf2bc", "#1a4a29"),
			diff.Deletion: c("#ffcecb", "#6b2b2b"),
		},
		file:   lipgloss.NewStyle().Bold(true).Background(c("#f6f8fa", "#161b22")),
		hunk:   lipgloss.NewStyle().Foreground(c("#59636e", "#9198a1")).Background(c("#ddf4ff", "#111d2e")),
		syntax: styles.Get("github"),
		tokens: map[tokenKey]string{},
	}
	if dark {
		t.syntax = styles.Get("github-dark")
	}
	t.num = [3]string{
		diff.Context:  sgr(ansi.Style{}.Faint()),
		diff.Addition: sgr(ansi.Style{}.Faint().BackgroundColor(c("#ccffd8", "#1c4328"))),
		diff.Deletion: sgr(ansi.Style{}.Faint().BackgroundColor(c("#ffd7d5", "#532426"))),
	}
	t.sign = [3]string{
		diff.Addition: sgr(ansi.Style{}.BackgroundColor(addBg).ForegroundColor(t.addFg)),
		diff.Deletion: sgr(ansi.Style{}.BackgroundColor(delBg).ForegroundColor(t.delFg)),
	}
	t.line = [3]string{
		diff.Addition: sgr(ansi.Style{}.BackgroundColor(addBg)),
		diff.Deletion: sgr(ansi.Style{}.BackgroundColor(delBg)),
	}
	return t
}

func (t theme) tokenSGR(kind diff.LineKind, tt chroma.TokenType, emph bool) string {
	key := tokenKey{kind, tt, emph}
	if s, ok := t.tokens[key]; ok {
		return s
	}
	var s ansi.Style
	bg := t.lineBg[kind]
	if emph {
		bg = t.emphBg[kind]
	}
	if bg != nil {
		s = s.BackgroundColor(bg)
	}
	if tt != plainToken {
		e := t.syntax.Get(tt)
		if e.Colour.IsSet() {
			s = s.ForegroundColor(lipgloss.Color(e.Colour.String()))
		}
		if e.Bold == chroma.Yes {
			s = s.Bold()
		}
		if e.Italic == chroma.Yes {
			s = s.Italic(true)
		}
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
