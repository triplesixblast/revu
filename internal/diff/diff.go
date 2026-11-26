package diff

import "fmt"

type Status int

const (
	Modified Status = iota
	Added
	Deleted
	Renamed
	Copied
)

type LineKind int

const (
	Context LineKind = iota
	Addition
	Deletion
)

type Line struct {
	Kind      LineKind
	Content   string
	OldNum    int
	NewNum    int
	NoNewline bool
}

type Hunk struct {
	OldStart, OldLines int
	NewStart, NewLines int
	Section            string
	Lines              []Line
}

type File struct {
	OldPath, NewPath string
	OldMode, NewMode string
	Index            string
	Status           Status
	Binary           bool
	Hunks            []*Hunk
}

// FileContent contains the two file versions used to build a diff. A missing
// side is nil, as for an added or deleted file.
type FileContent struct {
	Old, New []string
}

// Expand adds up to n unchanged lines immediately before or after hunk. The
// caller supplies the complete old and new file contents. Expansion never
// crosses another hunk, so it cannot accidentally hide a change.
func (f *File) Expand(hunk int, before bool, n int, content FileContent) (int, error) {
	if hunk < 0 || hunk >= len(f.Hunks) || n <= 0 {
		return 0, nil
	}
	h := f.Hunks[hunk]
	if content.Old == nil || content.New == nil {
		return 0, nil
	}

	var oldStart, newStart, available int
	if before {
		oldStart, newStart = h.OldStart, h.NewStart
		oldFloor, newFloor := 1, 1
		if hunk > 0 {
			p := f.Hunks[hunk-1]
			oldFloor, newFloor = p.OldStart+p.OldLines, p.NewStart+p.NewLines
		}
		available = min(oldStart-oldFloor, newStart-newFloor)
	} else {
		oldStart, newStart = h.OldStart+h.OldLines, h.NewStart+h.NewLines
		oldLimit, newLimit := len(content.Old)+1, len(content.New)+1
		if hunk+1 < len(f.Hunks) {
			next := f.Hunks[hunk+1]
			oldLimit, newLimit = next.OldStart, next.NewStart
		}
		available = min(oldLimit-oldStart, newLimit-newStart)
	}
	n = min(n, max(available, 0))
	if n == 0 {
		return 0, nil
	}
	if before {
		oldStart -= n
		newStart -= n
	}

	lines := make([]Line, n)
	for i := range n {
		oldNum, newNum := oldStart+i, newStart+i
		if oldNum <= 0 || oldNum > len(content.Old) || newNum <= 0 || newNum > len(content.New) {
			return 0, fmt.Errorf("context line is outside file")
		}
		if content.Old[oldNum-1] != content.New[newNum-1] {
			return 0, fmt.Errorf("context line differs between file versions")
		}
		lines[i] = Line{Kind: Context, Content: content.New[newNum-1], OldNum: oldNum, NewNum: newNum}
	}
	if before {
		h.OldStart -= n
		h.NewStart -= n
		h.Lines = append(lines, h.Lines...)
	} else {
		h.Lines = append(h.Lines, lines...)
	}
	h.OldLines += n
	h.NewLines += n
	return n, nil
}

func (f *File) Path() string {
	if f.Status == Deleted {
		return f.OldPath
	}
	return f.NewPath
}

func (f *File) Stats() (added, deleted int) {
	for _, h := range f.Hunks {
		for _, l := range h.Lines {
			switch l.Kind {
			case Addition:
				added++
			case Deletion:
				deleted++
			}
		}
	}
	return added, deleted
}
