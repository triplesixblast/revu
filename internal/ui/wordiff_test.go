package ui

import (
	"reflect"
	"regexp"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/charmbracelet/x/ansi"
)

func texts(s string, spans []span) []string {
	var out []string
	for _, sp := range spans {
		out = append(out, s[sp.start:sp.end])
	}
	return out
}

func TestSplitWords(t *testing.T) {
	s := "foo(bar_1, 42)  привет"
	want := []string{"foo", "(", "bar_1", ",", " ", "42", ")", "  ", "привет"}
	if got := texts(s, splitWords(s)); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWordDiff(t *testing.T) {
	tests := []struct {
		name             string
		old, new         string
		wantOld, wantNew []string
	}{
		{"changed argument", "x := compute(a, b)", "x := compute(a, c)", []string{"b"}, []string{"c"}},
		{"inserted words", "return err", "return nil, err", nil, []string{"nil, "}},
		{"multibyte", "привет мир", "привет мир!", nil, []string{"!"}},
		{"unrelated lines", "import fmt", "func main() {", nil, nil},
		{"identical", "same", "same", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o, n := wordDiff(tt.old, tt.new)
			if got := texts(tt.old, o); !reflect.DeepEqual(got, tt.wantOld) {
				t.Errorf("old spans %q, want %q", got, tt.wantOld)
			}
			if got := texts(tt.new, n); !reflect.DeepEqual(got, tt.wantNew) {
				t.Errorf("new spans %q, want %q", got, tt.wantNew)
			}
		})
	}
}

func TestWordDiffHunkPairsLines(t *testing.T) {
	files := parse(t, `diff --git a/f b/f
--- a/f
+++ b/f
@@ -1,3 +1,2 @@
-a := 1
-b := 2
+a := 10
 ctx
`)
	got := wordDiffHunk(files[0].Hunks[0])
	if !reflect.DeepEqual(texts("a := 1", got[0]), []string{"1"}) || !reflect.DeepEqual(texts("a := 10", got[2]), []string{"10"}) {
		t.Errorf("first deletion and the addition should be paired: %v", got)
	}
	if got[1] != nil || got[3] != nil {
		t.Errorf("unpaired deletion and context must have no spans: %v", got)
	}
}

func TestEmphasisRendering(t *testing.T) {
	files := parse(t, "diff --git a/x.go b/x.go\n--- a/x.go\n+++ b/x.go\n@@ -1 +1 @@\n-x := compute(a, b)\n+x := compute(a, c)\n")
	l := files[0].Hunks[0].Lines[1]
	emph := wordDiffFile(files[0])[0][1]
	highlighted := highlightAll(files)[0][0][1]

	const darkAddEmph = "48;2;23;84;73"
	painted := regexp.MustCompile(darkAddEmph + `[;0-9]*m([^\x1b]*)`)
	r := renderer{th: newTheme(true), width: 40}
	for name, toks := range map[string][]chroma.Token{"plain": nil, "highlighted": highlighted} {
		out, _ := r.cell(l, "  1 ", toks, emph, span{})
		if got := ansi.Strip(out); got[:22] != "  1 + x := compute(a, " {
			t.Errorf("%s: text changed: %q", name, got)
		}
		m := painted.FindAllStringSubmatch(out, -1)
		if len(m) != 1 || m[0][1] != "c" {
			t.Errorf("%s: emphasized pieces %q, want exactly [c]", name, m)
		}
	}
}
