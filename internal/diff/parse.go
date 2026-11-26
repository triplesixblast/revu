package diff

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

var errHunkOverflow = errors.New("hunk has more lines than its header declares")

type parser struct {
	files    []*File
	file     *File
	hunk     *Hunk
	inHeader bool
	oldLeft  int
	newLeft  int
	oldNum   int
	newNum   int
}

func Parse(r io.Reader) ([]*File, error) {
	var p parser
	br := bufio.NewReader(r)
	for n := 1; ; n++ {
		line, err := br.ReadString('\n')
		if line != "" {
			if perr := p.feed(strings.TrimSuffix(line, "\n")); perr != nil {
				return nil, fmt.Errorf("diff: line %d: %w", n, perr)
			}
		}
		if errors.Is(err, io.EOF) {
			return p.files, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

func (p *parser) feed(line string) error {
	// Hunk bodies are consumed by the counts from the @@ header, so content
	// such as "--- x" or "diff --git" inside a hunk is never taken for a header.
	if p.oldLeft > 0 || p.newLeft > 0 {
		return p.hunkLine(line)
	}
	if rest, ok := strings.CutPrefix(line, "diff --git "); ok {
		p.startFile(rest)
		return nil
	}
	if p.file == nil {
		return nil
	}
	switch {
	case strings.HasPrefix(line, "@@ "):
		return p.startHunk(line)
	case strings.HasPrefix(line, `\`):
		p.markNoNewline()
	case p.inHeader:
		p.header(line)
	}
	return nil
}

func (p *parser) startFile(paths string) {
	oldPath, newPath := parseGitPaths(paths)
	p.file = &File{OldPath: oldPath, NewPath: newPath}
	p.files = append(p.files, p.file)
	p.hunk = nil
	p.inHeader = true
}

func (p *parser) header(line string) {
	f := p.file
	if v, ok := strings.CutPrefix(line, "new file mode "); ok {
		f.Status, f.NewMode = Added, v
	} else if v, ok := strings.CutPrefix(line, "deleted file mode "); ok {
		f.Status, f.OldMode = Deleted, v
	} else if v, ok := strings.CutPrefix(line, "old mode "); ok {
		f.OldMode = v
	} else if v, ok := strings.CutPrefix(line, "new mode "); ok {
		f.NewMode = v
	} else if v, ok := strings.CutPrefix(line, "rename from "); ok {
		f.Status, f.OldPath = Renamed, unquote(v)
	} else if v, ok := strings.CutPrefix(line, "rename to "); ok {
		f.Status, f.NewPath = Renamed, unquote(v)
	} else if v, ok := strings.CutPrefix(line, "copy from "); ok {
		f.Status, f.OldPath = Copied, unquote(v)
	} else if v, ok := strings.CutPrefix(line, "copy to "); ok {
		f.Status, f.NewPath = Copied, unquote(v)
	} else if v, ok := strings.CutPrefix(line, "index "); ok {
		hashes, mode, hasMode := strings.Cut(v, " ")
		f.Index = hashes
		if hasMode && f.OldMode == "" && f.NewMode == "" {
			f.OldMode, f.NewMode = mode, mode
		}
	} else if v, ok := strings.CutPrefix(line, "--- "); ok {
		if path := headerPath(v, "a/"); path != "" {
			f.OldPath = path
		}
	} else if v, ok := strings.CutPrefix(line, "+++ "); ok {
		if path := headerPath(v, "b/"); path != "" {
			f.NewPath = path
		}
	} else if strings.HasPrefix(line, "Binary files ") || line == "GIT binary patch" {
		f.Binary = true
	}
}

func (p *parser) startHunk(line string) error {
	h, err := parseHunkHeader(line)
	if err != nil {
		return err
	}
	p.file.Hunks = append(p.file.Hunks, h)
	p.hunk = h
	p.inHeader = false
	p.oldLeft, p.newLeft = h.OldLines, h.NewLines
	p.oldNum, p.newNum = h.OldStart, h.NewStart
	return nil
}

func (p *parser) hunkLine(line string) error {
	if line == "" {
		line = " "
	}
	l := Line{Content: line[1:]}
	switch line[0] {
	case ' ':
		if p.oldLeft == 0 || p.newLeft == 0 {
			return errHunkOverflow
		}
		l.Kind, l.OldNum, l.NewNum = Context, p.oldNum, p.newNum
		p.oldNum++
		p.oldLeft--
		p.newNum++
		p.newLeft--
	case '-':
		if p.oldLeft == 0 {
			return errHunkOverflow
		}
		l.Kind, l.OldNum = Deletion, p.oldNum
		p.oldNum++
		p.oldLeft--
	case '+':
		if p.newLeft == 0 {
			return errHunkOverflow
		}
		l.Kind, l.NewNum = Addition, p.newNum
		p.newNum++
		p.newLeft--
	case '\\':
		p.markNoNewline()
		return nil
	default:
		return fmt.Errorf("unexpected line in hunk: %q", line)
	}
	p.hunk.Lines = append(p.hunk.Lines, l)
	return nil
}

func (p *parser) markNoNewline() {
	if p.hunk != nil && len(p.hunk.Lines) > 0 {
		p.hunk.Lines[len(p.hunk.Lines)-1].NoNewline = true
	}
}

func parseHunkHeader(line string) (*Hunk, error) {
	bad := fmt.Errorf("malformed hunk header: %q", line)
	rest, ok := strings.CutPrefix(line, "@@ -")
	if !ok {
		return nil, bad
	}
	oldRange, rest, ok := strings.Cut(rest, " +")
	if !ok {
		return nil, bad
	}
	newRange, section, ok := strings.Cut(rest, " @@")
	if !ok {
		return nil, bad
	}
	h := &Hunk{Section: strings.TrimPrefix(section, " ")}
	var err error
	if h.OldStart, h.OldLines, err = parseRange(oldRange); err != nil {
		return nil, bad
	}
	if h.NewStart, h.NewLines, err = parseRange(newRange); err != nil {
		return nil, bad
	}
	return h, nil
}

func parseRange(s string) (start, count int, err error) {
	startStr, countStr, hasCount := strings.Cut(s, ",")
	if start, err = strconv.Atoi(startStr); err != nil {
		return 0, 0, err
	}
	count = 1
	if hasCount {
		if count, err = strconv.Atoi(countStr); err != nil {
			return 0, 0, err
		}
	}
	if start < 0 || count < 0 {
		return 0, 0, errors.New("negative range")
	}
	return start, count, nil
}

// The "diff --git" line is ambiguous when unquoted paths contain spaces.
// Unquoted paths never contain '"', and unless the file was renamed both halves
// are identical, which settles the common cases; renames and copies are fixed
// up later by their "rename from/to" and "copy from/to" headers.
func parseGitPaths(s string) (oldPath, newPath string) {
	if strings.HasPrefix(s, `"`) {
		if end := closingQuote(s); end > 0 {
			oldPath = unquote(s[:end+1])
			newPath = unquote(strings.TrimPrefix(s[end+1:], " "))
			return strings.TrimPrefix(oldPath, "a/"), strings.TrimPrefix(newPath, "b/")
		}
	}
	if i := strings.IndexByte(s, '"'); i > 0 {
		oldPath = strings.TrimSuffix(s[:i], " ")
		return strings.TrimPrefix(oldPath, "a/"), strings.TrimPrefix(unquote(s[i:]), "b/")
	}
	if n := len(s); n%2 == 1 {
		mid := n / 2
		if s[mid] == ' ' && strings.HasPrefix(s, "a/") && strings.HasPrefix(s[mid+1:], "b/") && s[2:mid] == s[mid+3:] {
			return s[2:mid], s[mid+3:]
		}
	}
	if i := strings.Index(s, " b/"); i >= 0 {
		return strings.TrimPrefix(s[:i], "a/"), s[i+3:]
	}
	return s, s
}

func closingQuote(s string) int {
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '"':
			return i
		}
	}
	return -1
}

func headerPath(s, prefix string) string {
	if i := strings.IndexByte(s, '\t'); i >= 0 {
		s = s[:i]
	}
	if s == "/dev/null" {
		return ""
	}
	return strings.TrimPrefix(unquote(s), prefix)
}

func unquote(s string) string {
	if strings.HasPrefix(s, `"`) {
		if u, err := strconv.Unquote(s); err == nil {
			return u
		}
	}
	return s
}
