package ui

import (
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

const splitDiff = `diff --git a/f.txt b/f.txt
--- a/f.txt
+++ b/f.txt
@@ -1,4 +1,4 @@
 ctx one
-old a
-old b
+new a
 ctx two
+added
`

func TestSplitRows(t *testing.T) {
	h := parse(t, splitDiff)[0].Hunks[0]
	want := []splitRow{{0, 0}, {1, 3}, {2, -1}, {4, 4}, {-1, 5}}
	if got := splitRows(h.Lines); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSplitRendering(t *testing.T) {
	files := parse(t, splitDiff)
	r := renderDiff(renderInput{files: files, width: 41, th: newTheme(true), split: true})
	want := []string{
		"▎ f.txt                             +2 -2",
		"  @@ -1,4 +1,4 @@ ───────────────────────",
		"1 1   ctx one" + strings.Repeat(" ", 28),
		"2   - old a         │  2 + new a         ",
		"3   - old b         │                    ",
		"4 3   ctx two" + strings.Repeat(" ", 28),
		"                    │  4 + added         ",
	}
	if got := plain(r.lines); !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
	for i, l := range r.lines {
		if w := ansi.StringWidth(l); w != 41 {
			t.Errorf("line %d: width %d, want 41", i, w)
		}
	}
}

func TestSplitTruncatesLongLines(t *testing.T) {
	files := parse(t, "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1 +1 @@\n-"+strings.Repeat("x", 50)+"\n+short\n")
	r := renderDiff(renderInput{files: files, width: 31, th: newTheme(true), split: true})
	row := ansi.Strip(r.lines[2])
	left, right, _ := strings.Cut(row, "│")
	if ansi.StringWidth(left) != 15 || !strings.HasSuffix(left, "…") || !strings.HasPrefix(right, "  1 + short") {
		t.Errorf("row %q", row)
	}
}

func TestSplitContextUsesFullWidth(t *testing.T) {
	const context = "context that won't fit in one column"
	files := parse(t, "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1,2 +1,2 @@\n "+context+"\n-before\n+after\n")
	note := noteLine{oldNum: 1, newNum: 1}
	r := renderDiff(renderInput{files: files, width: 45, th: newTheme(true), split: true, note: &note})
	row := ansi.Strip(r.lines[2])
	if r.noteRow != 2 || !strings.HasPrefix(row, "1 1>  "+context) || strings.Count(row, context) != 1 || strings.Contains(row, "│") {
		t.Fatalf("expected a single full-width context line with its note marker, got %q", row)
	}
}

func TestSplitToggleKeepsCurrentFile(t *testing.T) {
	m := sized(New(parse(t, fakeDiff("a.txt", "b.txt", "c.txt")), "test", nil), 100, 8)
	if m.isSplit() {
		t.Fatal("width 100 should start unified")
	}
	m = press(m, "]")
	m = press(m, "s")
	if !m.isSplit() || m.vp.YOffset() != m.starts[1] {
		t.Errorf("after s: split=%v offset=%d, want true/%d", m.isSplit(), m.vp.YOffset(), m.starts[1])
	}
	m = press(m, "s")
	if m.isSplit() || m.vp.YOffset() != m.starts[1] {
		t.Errorf("after s s: split=%v offset=%d, want false/%d", m.isSplit(), m.vp.YOffset(), m.starts[1])
	}
}

func TestAutoSplitByWidth(t *testing.T) {
	files := parse(t, fakeDiff("a.txt"))
	if m := sized(New(files, "test", nil), 200, 8); !m.isSplit() {
		t.Error("width 200 should switch to split automatically")
	}
	m := press(sized(New(files, "test", nil), 200, 8), "s")
	if m = sized(m, 220, 8); m.isSplit() {
		t.Error("an explicit unified choice must survive a resize")
	}
}

func TestSplitToggleKeepsCurrentHunk(t *testing.T) {
	m := sized(New(parse(t, `diff --git a/f b/f
--- a/f
+++ b/f
@@ -1,3 +1,3 @@
-a
-b
+A
+B
 c
@@ -20,3 +20,3 @@
-x
-y
+X
+Y
 z
`), "test", nil), 100, 4)
	m = press(m, "n")
	if m.vp.YOffset() != m.hunks[1] {
		t.Fatalf("n: offset %d, want hunk stop %d", m.vp.YOffset(), m.hunks[1])
	}
	for _, step := range []string{"split", "unified"} {
		m = press(m, "s")
		if m.vp.YOffset() != m.hunks[1] {
			t.Errorf("%s: offset %d, want hunk stop %d", step, m.vp.YOffset(), m.hunks[1])
		}
	}
}
