package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

type theme struct {
	addFg, delFg     color.Color
	file, hunk       lipgloss.Style
	addLine, delLine lipgloss.Style
	addNum, delNum   lipgloss.Style
	addSign, delSign lipgloss.Style
}

// Colors follow GitHub's Primer diff palette, with the dark variants
// pre-blended over GitHub's dark background since terminals have no alpha.
func newTheme(dark bool) theme {
	pick := lipgloss.LightDark(dark)
	c := func(light, darkHex string) color.Color {
		return pick(lipgloss.Color(light), lipgloss.Color(darkHex))
	}

	t := theme{
		addFg: c("#1a7f37", "#3fb950"),
		delFg: c("#d1242f", "#f85149"),
	}
	t.file = lipgloss.NewStyle().Bold(true).Background(c("#f6f8fa", "#161b22"))
	t.hunk = lipgloss.NewStyle().Foreground(c("#59636e", "#9198a1")).Background(c("#ddf4ff", "#111d2e"))
	t.addLine = lipgloss.NewStyle().Background(c("#e6ffec", "#142e20"))
	t.delLine = lipgloss.NewStyle().Background(c("#ffebe9", "#301b1e"))
	t.addNum = lipgloss.NewStyle().Faint(true).Background(c("#ccffd8", "#1c4328"))
	t.delNum = lipgloss.NewStyle().Faint(true).Background(c("#ffd7d5", "#532426"))
	t.addSign = t.addLine.Foreground(t.addFg)
	t.delSign = t.delLine.Foreground(t.delFg)
	return t
}
