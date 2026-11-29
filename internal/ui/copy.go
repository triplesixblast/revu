package ui

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/triplesixblast/revu/internal/diff"
)

func (m *Model) copyHunk() tea.Cmd {
	ref, ok := m.currentHunk()
	if !ok {
		m.flash = "no hunk selected"
		return nil
	}
	f := m.files[ref.file]
	h := f.Hunks[ref.hunk]
	m.flash = fmt.Sprintf("clipboard · %s · -%d +%d", f.Path(), h.OldStart, h.NewStart)
	return tea.SetClipboard(hunkPatch(f, h))
}

func (m *Model) copyNotes() tea.Cmd {
	if len(m.notes) == 0 {
		m.flash = "no notes to copy"
		return nil
	}
	m.flash = "sent notes to clipboard"
	return tea.SetClipboard(m.notesMarkdown())
}

func (m Model) notesMarkdown() string {
	annotated := make(map[hunkRef]struct{})
	for line := range m.notes {
		annotated[line.hunkRef] = struct{}{}
	}
	var b strings.Builder
	b.WriteString("# Diff review notes\n")
	for _, ref := range m.hunkRefs {
		if _, ok := annotated[ref]; !ok {
			continue
		}
		f := m.files[ref.file]
		h := f.Hunks[ref.hunk]
		path := sanitize(f.Path())
		fence := markdownFence(path, 1)
		fmt.Fprintf(&b, "\n## %s %s %s\n\n", fence, path, fence)
		for _, line := range h.Lines {
			key := noteLine{hunkRef: ref, oldNum: line.OldNum, newNum: line.NewNum}
			if note, ok := m.notes[key]; ok {
				fmt.Fprintf(&b, "- %s: %s\n", key.location(), note)
			}
		}
		patch := hunkPatch(f, h)
		fence = markdownFence(patch, 3)
		fmt.Fprintf(&b, "\n%sdiff\n%s%s\n", fence, patch, fence)
	}
	return b.String()
}

func (l noteLine) location() string {
	switch {
	case l.oldNum == 0:
		return fmt.Sprintf("New line %d", l.newNum)
	case l.newNum == 0:
		return fmt.Sprintf("Old line %d", l.oldNum)
	default:
		return fmt.Sprintf("Old line %d / new line %d", l.oldNum, l.newNum)
	}
}

func markdownFence(text string, length int) string {
	run := 0
	for _, r := range text {
		if r == '`' {
			run++
			length = max(length, run+1)
		} else {
			run = 0
		}
	}
	return strings.Repeat("`", length)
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
