package ui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/alecthomas/chroma/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/triplesixblast/revu/internal/diff"
)

const tabWidth = 4

var (
	addStyle    = lipgloss.NewStyle().Foreground(lipgloss.Green)
	delStyle    = lipgloss.NewStyle().Foreground(lipgloss.Red)
	gutterStyle = lipgloss.NewStyle().Faint(true)
	noteStyle   = lipgloss.NewStyle().Faint(true).Italic(true)
)

type rendered struct {
	lines                 []string
	files                 []int
	hunks                 []int
	refs                  []hunkRef
	matchRow, matchColumn int
	noteRow               int
}

type hunkRef struct{ file, hunk int }

type renderer struct {
	th    theme
	width int
}

type renderInput struct {
	files  []*diff.File
	tokens []fileTokens
	emph   []fileSpans
	viewed []bool
	width  int
	split  bool
	th     theme
	match  searchMatch
	note   *noteLine
}

func renderDiff(in renderInput) rendered {
	files, tokens, emph, width, th, split := in.files, in.tokens, in.emph, in.width, in.th, in.split
	rr := renderer{th: th, width: width}
	r := rendered{files: make([]int, len(files)), matchRow: -1, noteRow: -1}
	for i, f := range files {
		if i > 0 {
			r.lines = append(r.lines, "")
		}
		r.files[i] = len(r.lines)
		collapsed := in.viewed != nil && in.viewed[i]
		r.lines = append(r.lines, rr.fileHeader(f, collapsed))
		// A collapsed file keeps one stop per hunk at its header so hunk
		// indices stay the same whether files are collapsed or not.
		if collapsed && (in.match.end == 0 || in.match.file != i) && (in.note == nil || in.note.file != i) {
			for j := range f.Hunks {
				r.hunks = append(r.hunks, r.files[i])
				r.refs = append(r.refs, hunkRef{i, j})
			}
			continue
		}
		for _, note := range fileNotes(f) {
			r.lines = append(r.lines, noteStyle.Render(note))
		}
		w := numWidth(f)
		for j, h := range f.Hunks {
			ref := hunkRef{i, j}
			// The first hunk is reached at its file header, otherwise jumping
			// from a file to its first hunk would only move a line or two.
			if j == 0 {
				r.hunks = append(r.hunks, r.files[i])
			} else {
				r.hunks = append(r.hunks, len(r.lines))
			}
			r.refs = append(r.refs, ref)
			r.lines = append(r.lines, th.hunk.Render(pad(hunkHeader(h), width)))

			d := hunkDeco{}
			matchLine := in.match.lineIndex(i, j, h)
			noteIndex := -1
			if in.note != nil {
				noteIndex = in.note.lineIndex(ref, h)
			}
			if tokens != nil && tokens[i] != nil {
				d.tokens = tokens[i][j]
			}
			if emph != nil && emph[i] != nil {
				d.emph = emph[i][j]
			}
			if split {
				for _, row := range splitRows(h.Lines) {
					if matchLine >= 0 && (row.left == matchLine || row.right == matchLine) {
						r.matchRow = len(r.lines)
					}
					if noteIndex >= 0 && (row.left == noteIndex || row.right == noteIndex) {
						r.noteRow = len(r.lines)
					}
					r.lines = append(r.lines, rr.splitRow(h, row, w, d, matchLine, noteIndex, in.match.span))
				}
				continue
			}
			for k, l := range h.Lines {
				if k == noteIndex {
					r.noteRow = len(r.lines)
				}
				nums := fmt.Sprintf("%*s %*s%s", w, lineNum(l.OldNum), w, lineNum(l.NewNum), noteMarker(k == noteIndex))
				toks, spans := d.at(k)
				var match span
				if k == matchLine {
					match = in.match.span
					r.matchRow = len(r.lines)
					r.matchColumn = len(nums) + len(signs[l.Kind]) + ansi.StringWidth(lineText(l)[:match.start])
				}
				s, sw := rr.cell(l, nums, toks, spans, match)
				r.lines = append(r.lines, rr.padTo(s, sw, l.Kind, width))
			}
		}
	}
	return r
}

type hunkDeco struct {
	tokens [][]chroma.Token
	emph   [][]span
}

func (d hunkDeco) at(i int) ([]chroma.Token, []span) {
	var toks []chroma.Token
	var spans []span
	// Highlighting and word-diff decoration are computed asynchronously. A
	// context expansion can change the number of lines before their result is
	// replaced, so an absent entry simply renders as plain text for that frame.
	if i >= 0 && i < len(d.tokens) {
		toks = d.tokens[i]
	}
	if i >= 0 && i < len(d.emph) {
		spans = d.emph[i]
	}
	return toks, spans
}

func (r renderer) fileHeader(f *diff.File, viewed bool) string {
	name := sanitize(f.Path())
	if f.Status == diff.Renamed || f.Status == diff.Copied {
		name = sanitize(f.OldPath) + " → " + sanitize(f.NewPath)
	}
	added, deleted := f.Stats()
	head := name + "  "
	add := fmt.Sprintf("+%d", added)
	del := fmt.Sprintf("-%d", deleted)
	mark := ""
	if viewed {
		mark = "  ✓ Viewed"
	}
	rest := r.width - ansi.StringWidth(head+add+" "+del+mark)
	return r.th.file.Render(head) +
		r.th.file.Foreground(r.th.addFg).Render(add) +
		r.th.file.Render(" ") +
		r.th.file.Foreground(r.th.delFg).Render(del) +
		r.th.file.Foreground(r.th.addFg).Render(mark) +
		r.th.file.Render(strings.Repeat(" ", max(rest, 0)))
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

var signs = [3]string{diff.Context: "  ", diff.Addition: "+ ", diff.Deletion: "- "}

func noteMarker(selected bool) string {
	if selected {
		return ">"
	}
	return " "
}

// cell paints line numbers, sign and text, and returns the result with its
// display width.
func (r renderer) cell(l diff.Line, nums string, toks []chroma.Token, emph []span, match span) (string, int) {
	var b strings.Builder
	k := l.Kind
	paint(&b, r.th.num[k], nums)
	paint(&b, r.th.sign[k], signs[k])

	text := lineText(l)
	if toks == nil {
		toks = []chroma.Token{{Type: plainToken, Value: text}}
	}
	// Syntax tokens and emphasized spans overlap arbitrarily, so each token is
	// cut at span boundaries and every piece is painted on its own.
	pos, si := 0, 0
	for _, t := range toks {
		for v := t.Value; v != ""; {
			for si < len(emph) && emph[si].end <= pos {
				si++
			}
			inSpan := si < len(emph) && emph[si].start <= pos
			n := len(v)
			switch {
			case inSpan:
				n = min(n, emph[si].end-pos)
			case si < len(emph):
				n = min(n, emph[si].start-pos)
			}
			style := r.th.tokenSGR(k, t.Type, inSpan)
			switch {
			case pos < match.start:
				n = min(n, match.start-pos)
			case pos < match.end:
				n = min(n, match.end-pos)
				style += "\x1b[7m"
			}
			paint(&b, style, v[:n])
			pos += n
			v = v[n:]
		}
	}
	return b.String(), len(nums) + len(signs[k]) + ansi.StringWidth(text)
}

func (r renderer) padTo(s string, w int, kind diff.LineKind, target int) string {
	if w >= target {
		return s
	}
	var b strings.Builder
	b.WriteString(s)
	paint(&b, r.th.line[kind], strings.Repeat(" ", target-w))
	return b.String()
}

func paint(b *strings.Builder, sgr, text string) {
	if sgr == "" {
		b.WriteString(text)
		return
	}
	b.WriteString(sgr)
	b.WriteString(text)
	b.WriteString(ansi.ResetStyle)
}

func lineText(l diff.Line) string {
	return sanitize(strings.TrimSuffix(l.Content, "\r"))
}

func lineNum(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

func pad(s string, w int) string {
	return s + strings.Repeat(" ", max(w-ansi.StringWidth(s), 0))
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
