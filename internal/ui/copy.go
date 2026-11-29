package ui

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/triplesixblast/revu/internal/diff"
)

func (m *Model) copyHunk() tea.Cmd {
	i := m.hunkCursor
	if i < 0 {
		i = m.hunkAt(m.currentDiffRow())
	}
	if i < 0 {
		m.flash = "no hunk selected"
		return nil
	}
	ref := m.hunkRefs[i]
	f := m.files[ref.file]
	h := f.Hunks[ref.hunk]
	m.flash = fmt.Sprintf("clipboard · %s · -%d +%d", f.Path(), h.OldStart, h.NewStart)
	return tea.SetClipboard(hunkPatch(f, h))
}

func hunkPatch(f *diff.File, h *diff.Hunk) string {
	oldPath, newPath := patchPath("a/"+f.OldPath), patchPath("b/"+f.NewPath)
	switch f.Status {
	case diff.Added:
		oldPath = "/dev/null"
	case diff.Deleted:
		newPath = "/dev/null"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "--- %s\n+++ %s\n@@ -%d,%d +%d,%d @@", oldPath, newPath, h.OldStart, h.OldLines, h.NewStart, h.NewLines)
	if h.Section != "" {
		b.WriteByte(' ')
		b.WriteString(h.Section)
	}
	b.WriteByte('\n')
	prefix := [3]byte{diff.Context: ' ', diff.Addition: '+', diff.Deletion: '-'}
	for _, line := range h.Lines {
		b.WriteByte(prefix[line.Kind])
		b.WriteString(line.Content)
		b.WriteByte('\n')
		if line.NoNewline {
			b.WriteString("\\ No newline at end of file\n")
		}
	}
	return b.String()
}

func patchPath(path string) string {
	if strings.ContainsAny(path, " \t\r\n\\\"") {
		return strconv.Quote(path)
	}
	return path
}
