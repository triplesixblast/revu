package diff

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
