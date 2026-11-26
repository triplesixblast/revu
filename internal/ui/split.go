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

func (r renderer) splitHunk(h *diff.Hunk, w int, d hunkDeco) []string {
	leftWidth := (r.width - 1) / 2
	rightWidth := r.width - 1 - leftWidth
	var out []string
	for _, row := range splitRows(h.Lines) {
		left := r.side(h, row.left, w, d, leftWidth, true)
		right := r.side(h, row.right, w, d, rightWidth, false)
		out = append(out, left+separator+right)
	}
	return out
}

func (r renderer) side(h *diff.Hunk, i, w int, d hunkDeco, width int, old bool) string {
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
	s, sw := r.cell(l, fmt.Sprintf("%*s ", w, lineNum(num)), toks, spans)
	if sw > width {
		return ansi.Truncate(s, width, "…") + ansi.ResetStyle
	}
	return r.padTo(s, sw, l.Kind, width)
}
