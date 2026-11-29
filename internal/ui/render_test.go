package ui

import (
	"image/color"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/alecthomas/chroma/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/triplesixblast/revu/internal/diff"
)

func parse(t *testing.T, s string) []*diff.File {
	t.Helper()
	files, err := diff.Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func plain(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = ansi.Strip(l)
	}
	return out
}

func TestRenderUnified(t *testing.T) {
	files := parse(t, `diff --git a/main.go b/main.go
--- a/main.go
+++ b/main.go
@@ -8,3 +8,3 @@ func main() {
 a
-b
+B
 c
diff --git a/run.sh b/run.sh
old mode 100644
new mode 100755
diff --git a/old.txt b/new.txt
similarity index 100%
rename from old.txt
rename to new.txt
diff --git a/logo.png b/logo.png
Binary files a/logo.png and b/logo.png differ
`)
	want := []string{
		"▎ main.go  +1 -1",
		"  @@ -8,3 +8,3 @@ func main() {",
		" 8  8   a",
		" 9    - b",
		"    9 + B",
		"10 10   c",
		"",
		"▎ run.sh  +0 -0",
		"File mode changed 100644 → 100755",
		"",
		"▎ old.txt → new.txt  +0 -0",
		"File renamed without changes",
		"",
		"▎ logo.png  +0 -0",
		"Binary file not shown",
	}
	r := renderDiff(renderInput{files: files, width: 0, th: newTheme(true)})
	if got := plain(r.lines); !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
	if want := []int{0, 7, 10, 13}; !reflect.DeepEqual(r.files, want) {
		t.Errorf("file starts = %v, want %v", r.files, want)
	}
	if want := []int{0}; !reflect.DeepEqual(r.hunks, want) {
		t.Errorf("hunk stops = %v, want %v", r.hunks, want)
	}
}

func TestSanitize(t *testing.T) {
	tests := []struct{ in, want string }{
		{"plain", "plain"},
		{"\tx", "    x"},
		{"ab\tx", "ab  x"},
		{"\x1b[2J", "^[[2J"},
		{"a\x7fb", "a^?b"},
		{"\u009b31m", "�31m"},
		{"тест\tx", "тест    x"},
	}
	for _, tt := range tests {
		if got := sanitize(tt.in); got != tt.want {
			t.Errorf("sanitize(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestRenderLineStripsCR(t *testing.T) {
	r := renderer{th: newTheme(true)}
	got := ansi.Strip(cellText(r, diff.Line{Kind: diff.Context, Content: "x\r", OldNum: 1, NewNum: 1}))
	if got != "1 1   x" {
		t.Errorf("got %q", got)
	}
}

func TestRenderToleratesStaleHighlighting(t *testing.T) {
	files := parse(t, "diff --git a/f.go b/f.go\n--- a/f.go\n+++ b/f.go\n@@ -1 +1,2 @@\n x\n+y\n")
	// This models an expanded hunk rendered before its asynchronous syntax
	// highlighting has caught up.
	files[0].Hunks[0].Lines = append([]diff.Line{{Kind: diff.Context, OldNum: 0, NewNum: 0, Content: "before"}}, files[0].Hunks[0].Lines...)
	tokens := []fileTokens{{{{chroma.Token{Type: plainToken, Value: "x"}}}, {{chroma.Token{Type: plainToken, Value: "y"}}}}}
	if got := renderDiff(renderInput{files: files, tokens: tokens, width: 80, th: newTheme(true)}); len(got.lines) == 0 {
		t.Error("render produced no lines")
	}
}

func TestChangedLinesFillWidth(t *testing.T) {
	files := parse(t, "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1,2 +1,2 @@\n ctx\n-old\n+new\n")
	r := renderDiff(renderInput{files: files, width: 30, th: newTheme(true)})
	for i, l := range r.lines {
		w := ansi.StringWidth(l)
		if ctx := i == 2; ctx && w > 30 || !ctx && w != 30 {
			t.Errorf("line %d %q: width %d", i, ansi.Strip(l), w)
		}
	}
	for _, gutter := range []struct {
		row        int
		tint, code string
	}{{3, "48;2;59;43;34", "old"}, {4, "48;2;25;57;50", "new"}} {
		line := r.lines[gutter.row]
		if !strings.Contains(line, gutter.tint) || !strings.Contains(line, ansi.ResetStyle+gutter.code) {
			t.Errorf("line %d: expected a tinted gutter and unshaded plain code", gutter.row)
		}
	}
}

func TestBackgroundColorSwitchesTheme(t *testing.T) {
	m := sized(New(parse(t, "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1 +1 @@\n-old\n+new\n"), "test", nil), 40, 6)
	if m.Init() == nil {
		t.Fatal("Init must request the terminal background color")
	}
	const darkAdd = "38;2;109;222;201"
	const lightAdd = "38;2;8;106;96"
	if !strings.Contains(m.vp.GetContent(), darkAdd) {
		t.Fatal("dark theme expected before the terminal replies")
	}
	next, _ := m.Update(tea.BackgroundColorMsg{Color: color.White})
	if content := next.(Model).vp.GetContent(); !strings.Contains(content, lightAdd) || strings.Contains(content, darkAdd) {
		t.Error("light background did not switch to the light theme")
	}
}

func TestQuitKey(t *testing.T) {
	m := New(nil, "test", nil)
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd == nil {
		t.Fatal("expected a command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Errorf("got %T, want tea.QuitMsg", cmd())
	}
}

func TestStatusBarFitsWidth(t *testing.T) {
	m := New(parse(t, "diff --git a/f b/f\n@@ -1 +1 @@\n-a\n+b\n"), "HEAD~1", nil)
	for _, width := range []int{20, 80} {
		bar := sized(m, width, 10).statusBar()
		if w := ansi.StringWidth(bar); w != width {
			t.Errorf("status bar width = %d, want %d", w, width)
		}
		if width == 80 && !strings.Contains(ansi.Strip(bar), "0/1 viewed · +1 -1") {
			t.Errorf("status bar = %q", ansi.Strip(bar))
		}
	}
}

func cellText(r renderer, l diff.Line) string {
	s, _ := r.cell(l, "1 1 ", nil, nil, span{})
	return s
}
