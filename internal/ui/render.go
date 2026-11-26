package ui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/triplesixblast/revu/internal/diff"
)

const tabWidth = 4

var (
	fileStyle   = lipgloss.NewStyle().Bold(true)
	hunkStyle   = lipgloss.NewStyle().Foreground(lipgloss.Cyan)
	addStyle    = lipgloss.NewStyle().Foreground(lipgloss.Green)
	delStyle    = lipgloss.NewStyle().Foreground(lipgloss.Red)
	gutterStyle = lipgloss.NewStyle().Faint(true)
	noteStyle   = lipgloss.NewStyle().Faint(true).Italic(true)
)

type rendered struct {
	lines []string
	files []int
	hunks []int
}

func renderUnified(files []*diff.File) rendered {
	r := rendered{files: make([]int, len(files))}
	for i, f := range files {
		if i > 0 {
			r.lines = append(r.lines, "")
		}
		r.files[i] = len(r.lines)
		r.lines = append(r.lines, fileHeader(f))
		for _, note := range fileNotes(f) {
			r.lines = append(r.lines, noteStyle.Render(note))
		}
		w := numWidth(f)
		for j, h := range f.Hunks {
			// The first hunk is reached at its file header, otherwise jumping
			// from a file to its first hunk would only move a line or two.
			if j == 0 {
				r.hunks = append(r.hunks, r.files[i])
			} else {
				r.hunks = append(r.hunks, len(r.lines))
			}
			r.lines = append(r.lines, hunkStyle.Render(hunkHeader(h)))
			for _, l := range h.Lines {
				r.lines = append(r.lines, renderLine(l, w))
			}
		}
	}
	return r
}

func fileHeader(f *diff.File) string {
	name := sanitize(f.Path())
	if f.Status == diff.Renamed || f.Status == diff.Copied {
		name = sanitize(f.OldPath) + " → " + sanitize(f.NewPath)
	}
	added, deleted := f.Stats()
	return fileStyle.Render(name) + "  " +
		addStyle.Render(fmt.Sprintf("+%d", added)) + " " +
		delStyle.Render(fmt.Sprintf("-%d", deleted))
}

func fileNotes(f *diff.File) []string {
	var notes []string
	if f.OldMode != "" && f.NewMode != "" && f.OldMode != f.NewMode {
		notes = append(notes, fmt.Sprintf("File mode changed %s → %s", f.OldMode, f.NewMode))
	}
	switch {
	case f.Binary:
		notes = append(notes, "Binary file not shown")
	case len(f.Hunks) > 0:
	case f.Status == diff.Renamed:
		notes = append(notes, "File renamed without changes")
	case f.Status == diff.Copied:
		notes = append(notes, "File copied without changes")
	case f.Status == diff.Added:
		notes = append(notes, "Empty file added")
	case f.Status == diff.Deleted:
		notes = append(notes, "Empty file deleted")
	}
	return notes
}

func hunkHeader(h *diff.Hunk) string {
	s := fmt.Sprintf("@@ -%d,%d +%d,%d @@", h.OldStart, h.OldLines, h.NewStart, h.NewLines)
	if h.Section != "" {
		s += " " + sanitize(h.Section)
	}
	return s
}

func numWidth(f *diff.File) int {
	maxNum := 0
	for _, h := range f.Hunks {
		maxNum = max(maxNum, h.OldStart+h.OldLines, h.NewStart+h.NewLines)
	}
	return len(strconv.Itoa(maxNum))
}

func renderLine(l diff.Line, w int) string {
	gutter := gutterStyle.Render(fmt.Sprintf("%*s %*s", w, lineNum(l.OldNum), w, lineNum(l.NewNum)))
	text := sanitize(strings.TrimSuffix(l.Content, "\r"))
	switch l.Kind {
	case diff.Addition:
		return gutter + addStyle.Render(" + "+text)
	case diff.Deletion:
		return gutter + delStyle.Render(" - "+text)
	default:
		return gutter + "   " + text
	}
}

func lineNum(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// Diff content is untrusted: expand tabs and make control characters visible
// (caret notation) so a file can't inject escape sequences into the terminal.
func sanitize(s string) string {
	if !strings.ContainsFunc(s, needsEscape) {
		return s
	}
	var b strings.Builder
	col := 0
	for _, r := range s {
		switch {
		case r == '\t':
			n := tabWidth - col%tabWidth
			b.WriteString(strings.Repeat(" ", n))
			col += n
		case r < 0x20 || r == 0x7f:
			b.WriteByte('^')
			b.WriteRune(r ^ 0x40)
			col += 2
		case r >= 0x80 && r < 0xa0:
			b.WriteRune('�')
			col++
		default:
			b.WriteRune(r)
			col++
		}
	}
	return b.String()
}

func needsEscape(r rune) bool {
	return r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0)
}
