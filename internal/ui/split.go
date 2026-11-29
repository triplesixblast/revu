package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/triplesixblast/revu/internal/diff"
)

const autoSplitWidth = 160

type splitRow struct {
	left, right int
}

// Context lines sit on both sides; a run of deletions and the additions that
// follow it are laid side by side, the shorter run padded with empty cells.
func splitRows(lines []diff.Line) []splitRow {
	var rows []splitRow
	for i := 0; i < len(lines); {
		if lines[i].Kind == diff.Context {
			rows = append(rows, splitRow{i, i})
			i++
			continue
		}
		var dels, adds []int
		for ; i < len(lines) && lines[i].Kind == diff.Deletion; i++ {
			dels = append(dels, i)
		}
		for ; i < len(lines) && lines[i].Kind == diff.Addition; i++ {
			adds = append(adds, i)
		}
		for k := range max(len(dels), len(adds)) {
			row := splitRow{-1, -1}
			if k < len(dels) {
				row.left = dels[k]
			}
			if k < len(adds) {
				row.right = adds[k]
			}
			rows = append(rows, row)
		}
	}
	return rows
}

func (r renderer) splitRow(h *diff.Hunk, row splitRow, w int, d hunkDeco, matchLine, noteIndex int, match span) string {
	leftWidth := (r.width - 1) / 2
	rightWidth := r.width - 1 - leftWidth
	var leftMatch, rightMatch span
	if matchLine == row.left {
		leftMatch = match
	}
	if matchLine == row.right {
		rightMatch = match
	}
	left := r.side(h, row.left, w, d, leftWidth, true, noteIndex == row.left, leftMatch)
	right := r.side(h, row.right, w, d, rightWidth, false, noteIndex == row.right, rightMatch)
	return left + separator + right
}

func (r renderer) side(h *diff.Hunk, i, w int, d hunkDeco, width int, old, noteSelected bool, match span) string {
	width = max(width, 0)
	if i < 0 {
		return strings.Repeat(" ", width)
	}
	l := h.Lines[i]
	num := l.NewNum
	if old {
		num = l.OldNum
	}
	toks, spans := d.at(i)
	nums := fmt.Sprintf("%*s%s", w, lineNum(num), noteMarker(noteSelected))
	s, sw := r.cell(l, nums, toks, spans, match)
	if sw > width {
		if match.end > 0 && width > 2 {
			column := len(nums) + len(signs[l.Kind]) + ansi.StringWidth(lineText(l)[:match.start])
			if column >= width-1 {
				start := column - width/3
				s = "…" + ansi.Cut(s, start, sw)
			}
		}
		return ansi.Truncate(s, width, "…") + ansi.ResetStyle
	}
	return r.padTo(s, sw, l.Kind, width)
}
