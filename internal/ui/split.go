package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/triplesixblast/revu/internal/diff"
)

const autoSplitWidth = 160

type splitRow struct {
	left, right int
}

// A shared index spans the full row. Deletions and additions are paired in
// order, with empty cells padding the shorter side.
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
	var leftMatch, rightMatch span
	if matchLine == row.left {
		leftMatch = match
	}
	if row.left == row.right {
		return r.splitCell(h, row.left, w, r.width, d, noteIndex == row.left, leftMatch)
	}
	if matchLine == row.right {
		rightMatch = match
	}
	leftWidth := (r.width - 1) / 2
	rightWidth := r.width - 1 - leftWidth
	left := r.splitCell(h, row.left, w, leftWidth, d, noteIndex == row.left, leftMatch)
	right := r.splitCell(h, row.right, w, rightWidth, d, noteIndex == row.right, rightMatch)
	return left + r.th.separator + right
}

func (r renderer) splitCell(h *diff.Hunk, i, w, width int, d hunkDeco, noteSelected bool, match span) string {
	width = max(width, 0)
	if i < 0 {
		return strings.Repeat(" ", width)
	}
	l := h.Lines[i]
	toks, spans := d.at(i)
	nums := lineNumbers(l, w, noteSelected)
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
	return padTo(s, sw, width)
}
