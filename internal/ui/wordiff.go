package ui

import (
	"unicode"
	"unicode/utf8"

	"github.com/triplesixblast/revu/internal/diff"
)

const (
	maxWordDiffCells = 100_000
	minSimilarity    = 0.5
)

type span struct {
	start, end int
}

// fileSpans[hunk][line] holds the changed byte ranges of a line's text.
type fileSpans [][][]span

func wordDiffFile(f *diff.File) fileSpans {
	out := make(fileSpans, len(f.Hunks))
	for i, h := range f.Hunks {
		out[i] = wordDiffHunk(h)
	}
	return out
}

// A run of deletions followed by a run of additions is paired line by line,
// the way GitHub does it; leftover lines in the longer run get no emphasis.
func wordDiffHunk(h *diff.Hunk) [][]span {
	out := make([][]span, len(h.Lines))
	for i := 0; i < len(h.Lines); {
		if h.Lines[i].Kind != diff.Deletion {
			i++
			continue
		}
		delStart := i
		for i < len(h.Lines) && h.Lines[i].Kind == diff.Deletion {
			i++
		}
		addStart := i
		for i < len(h.Lines) && h.Lines[i].Kind == diff.Addition {
			i++
		}
		for k := range min(addStart-delStart, i-addStart) {
			d, a := delStart+k, addStart+k
			out[d], out[a] = wordDiff(lineText(h.Lines[d]), lineText(h.Lines[a]))
		}
	}
	return out
}

func wordDiff(oldText, newText string) (oldSpans, newSpans []span) {
	a, b := splitWords(oldText), splitWords(newText)
	if len(a)*len(b) > maxWordDiffCells {
		return nil, nil
	}
	keepA, keepB := commonWords(oldText, a, newText, b)

	same := 0
	for i, w := range a {
		if keepA[i] {
			same += 2 * (w.end - w.start)
		}
	}
	if total := len(oldText) + len(newText); total == 0 || float64(same)/float64(total) < minSimilarity {
		return nil, nil
	}
	return changedSpans(a, keepA), changedSpans(b, keepB)
}

func splitWords(s string) []span {
	var words []span
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		end := i + size
		if class := runeClass(r); class != 0 {
			for end < len(s) {
				next, nsize := utf8.DecodeRuneInString(s[end:])
				if runeClass(next) != class {
					break
				}
				end += nsize
			}
		}
		words = append(words, span{i, end})
		i = end
	}
	return words
}

func runeClass(r rune) int {
	switch {
	case r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
		return 1
	case unicode.IsSpace(r):
		return 2
	default:
		return 0
	}
}

// Longest common subsequence over words; marks which words of each side
// belong to it.
func commonWords(oldText string, a []span, newText string, b []span) (keepA, keepB []bool) {
	n, m := len(a), len(b)
	lcs := make([]int32, (n+1)*(m+1))
	at := func(i, j int) *int32 { return &lcs[i*(m+1)+j] }
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if oldText[a[i].start:a[i].end] == newText[b[j].start:b[j].end] {
				*at(i, j) = *at(i+1, j+1) + 1
			} else {
				*at(i, j) = max(*at(i+1, j), *at(i, j+1))
			}
		}
	}
	keepA, keepB = make([]bool, n), make([]bool, m)
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case oldText[a[i].start:a[i].end] == newText[b[j].start:b[j].end]:
			keepA[i], keepB[j] = true, true
			i++
			j++
		case *at(i+1, j) >= *at(i, j+1):
			i++
		default:
			j++
		}
	}
	return keepA, keepB
}

func changedSpans(words []span, keep []bool) []span {
	var out []span
	for i, w := range words {
		if keep[i] {
			continue
		}
		if len(out) > 0 && out[len(out)-1].end == w.start {
			out[len(out)-1].end = w.end
		} else {
			out = append(out, w)
		}
	}
	return out
}
