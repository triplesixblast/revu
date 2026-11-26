package ui

import (
	"reflect"
	"testing"

	"github.com/alecthomas/chroma/v2"
)

const goDiff = `diff --git a/x.go b/x.go
--- a/x.go
+++ b/x.go
@@ -1,4 +1,4 @@
 /* start
-old inside
+new inside
 end */
 x := "s"
`

func TestHighlightKeepsStateAcrossLines(t *testing.T) {
	toks := highlightAll(parse(t, goDiff))[0]
	if toks == nil {
		t.Fatal("no tokens for a .go file")
	}
	lines := toks[0]
	for i := 1; i <= 2; i++ {
		if got := lines[i][0].Type; got != chroma.CommentMultiline {
			t.Errorf("line %d inside /* */: token %v, want CommentMultiline", i, got)
		}
	}
	if got := lines[4][0].Type; got == chroma.CommentMultiline {
		t.Error("code after the comment is still highlighted as a comment")
	}
}

func TestHighlightUnknownLanguage(t *testing.T) {
	files := parse(t, "diff --git a/data.zzz b/data.zzz\n--- a/data.zzz\n+++ b/data.zzz\n@@ -1 +1 @@\n-a\n+b\n")
	if toks := highlightAll(files)[0]; toks != nil {
		t.Errorf("got tokens for an unknown extension: %v", toks)
	}
}

func TestHighlightingKeepsText(t *testing.T) {
	files := parse(t, goDiff+`diff --git a/main.go b/main.go
--- a/main.go
+++ b/main.go
@@ -1,3 +1,3 @@
 func main() {
-	fmt.Println("hi\tthere") // comment
+	fmt.Printf("%d\n", 42)
 }
`)
	tokens := highlightAll(files)
	th := newTheme(true)
	plainLines := renderDiff(renderInput{files: files, width: 60, th: th}).lines
	colored := renderDiff(renderInput{files: files, tokens: tokens, width: 60, th: th}).lines
	if !reflect.DeepEqual(plain(colored), plain(plainLines)) {
		t.Errorf("highlighting changed the text:\n got %q\nwant %q", plain(colored), plain(plainLines))
	}
	if reflect.DeepEqual(colored, plainLines) {
		t.Error("highlighting produced no styling")
	}
}

func TestHighlightingArrivesInBackground(t *testing.T) {
	files := parse(t, goDiff)
	m := sized(New(files, "test", nil), 60, 8)
	if m.tokens != nil {
		t.Fatal("highlighting must not block New")
	}
	before := m.vp.GetContent()
	next, _ := m.Update(highlightCmd(files)())
	m = next.(Model)
	if m.tokens == nil || m.vp.GetContent() == before {
		t.Error("highlightedMsg did not re-render the diff with colors")
	}
}
