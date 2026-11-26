package diff

import (
	"reflect"
	"strings"
	"testing"
)

func mustParse(t *testing.T, input string) []*File {
	t.Helper()
	files, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return files
}

func TestParseModified(t *testing.T) {
	files := mustParse(t, `diff --git a/main.go b/main.go
index 3b18e51..a9c2f4d 100644
--- a/main.go
+++ b/main.go
@@ -1,4 +1,5 @@ package main
 import "fmt"
-func old() {}
+func new() {}
+func extra() {}

 func main() {
@@ -10 +11 @@ func main() {
-a := 1
+a := 2
`)
	if len(files) != 1 {
		t.Fatalf("got %d files, want 1", len(files))
	}
	f := files[0]
	if f.Path() != "main.go" || f.Status != Modified || f.OldMode != "100644" || f.NewMode != "100644" || f.Index != "3b18e51..a9c2f4d" {
		t.Errorf("file = %+v", f)
	}
	if len(f.Hunks) != 2 {
		t.Fatalf("got %d hunks, want 2", len(f.Hunks))
	}

	h := f.Hunks[0]
	if h.OldStart != 1 || h.OldLines != 4 || h.NewStart != 1 || h.NewLines != 5 || h.Section != "package main" {
		t.Errorf("hunk 0 header = %+v", h)
	}
	wantLines := []Line{
		{Kind: Context, Content: `import "fmt"`, OldNum: 1, NewNum: 1},
		{Kind: Deletion, Content: "func old() {}", OldNum: 2},
		{Kind: Addition, Content: "func new() {}", NewNum: 2},
		{Kind: Addition, Content: "func extra() {}", NewNum: 3},
		{Kind: Context, Content: "", OldNum: 3, NewNum: 4},
		{Kind: Context, Content: "func main() {", OldNum: 4, NewNum: 5},
	}
	if !reflect.DeepEqual(h.Lines, wantLines) {
		t.Errorf("hunk 0 lines:\n got %+v\nwant %+v", h.Lines, wantLines)
	}

	h = f.Hunks[1]
	if h.OldStart != 10 || h.OldLines != 1 || h.NewStart != 11 || h.NewLines != 1 {
		t.Errorf("hunk 1 header = %+v", h)
	}
	wantLines = []Line{
		{Kind: Deletion, Content: "a := 1", OldNum: 10},
		{Kind: Addition, Content: "a := 2", NewNum: 11},
	}
	if !reflect.DeepEqual(h.Lines, wantLines) {
		t.Errorf("hunk 1 lines:\n got %+v\nwant %+v", h.Lines, wantLines)
	}

	if added, deleted := f.Stats(); added != 3 || deleted != 2 {
		t.Errorf("Stats() = +%d -%d, want +3 -2", added, deleted)
	}
}

func TestParseFileHeaders(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  File
		hunks int
	}{
		{
			name: "new file",
			input: `diff --git a/new.txt b/new.txt
new file mode 100644
index 0000000..ce01362
--- /dev/null
+++ b/new.txt
@@ -0,0 +1 @@
+hello
`,
			want:  File{OldPath: "new.txt", NewPath: "new.txt", Status: Added, NewMode: "100644", Index: "0000000..ce01362"},
			hunks: 1,
		},
		{
			name: "empty new file",
			input: `diff --git a/empty b/empty
new file mode 100644
index 0000000..e69de29
`,
			want: File{OldPath: "empty", NewPath: "empty", Status: Added, NewMode: "100644", Index: "0000000..e69de29"},
		},
		{
			name: "deleted file",
			input: `diff --git a/gone.txt b/gone.txt
deleted file mode 100644
index ce01362..0000000
--- a/gone.txt
+++ /dev/null
@@ -1 +0,0 @@
-hello
`,
			want:  File{OldPath: "gone.txt", NewPath: "gone.txt", Status: Deleted, OldMode: "100644", Index: "ce01362..0000000"},
			hunks: 1,
		},
		{
			name: "pure rename with spaces",
			input: `diff --git a/old name.txt b/new name.txt
similarity index 100%
rename from old name.txt
rename to new name.txt
`,
			want: File{OldPath: "old name.txt", NewPath: "new name.txt", Status: Renamed},
		},
		{
			name: "copy",
			input: `diff --git a/a.txt b/b.txt
similarity index 100%
copy from a.txt
copy to b.txt
`,
			want: File{OldPath: "a.txt", NewPath: "b.txt", Status: Copied},
		},
		{
			name: "mode change",
			input: `diff --git a/run.sh b/run.sh
old mode 100644
new mode 100755
`,
			want: File{OldPath: "run.sh", NewPath: "run.sh", Status: Modified, OldMode: "100644", NewMode: "100755"},
		},
		{
			name: "binary",
			input: `diff --git a/logo.png b/logo.png
index 1111111..2222222 100644
Binary files a/logo.png and b/logo.png differ
`,
			want: File{OldPath: "logo.png", NewPath: "logo.png", Status: Modified, OldMode: "100644", NewMode: "100644", Index: "1111111..2222222", Binary: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := mustParse(t, tt.input)
			if len(files) != 1 {
				t.Fatalf("got %d files, want 1", len(files))
			}
			got := *files[0]
			if len(got.Hunks) != tt.hunks {
				t.Errorf("got %d hunks, want %d", len(got.Hunks), tt.hunks)
			}
			got.Hunks = nil
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("\n got %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

func TestParsePaths(t *testing.T) {
	tests := []struct {
		name             string
		input            string
		wantOld, wantNew string
	}{
		{
			name:    "quoted non-ascii",
			input:   "diff --git \"a/d\\303\\266c.txt\" \"b/d\\303\\266c.txt\"\n--- \"a/d\\303\\266c.txt\"\n+++ \"b/d\\303\\266c.txt\"\n",
			wantOld: "döc.txt",
			wantNew: "döc.txt",
		},
		{
			name:    "quoted without ---/+++",
			input:   "diff --git \"a/\\303\\266\" \"b/\\303\\266\"\nnew file mode 100644\n",
			wantOld: "ö",
			wantNew: "ö",
		},
		{
			name:    "spaces without ---/+++",
			input:   "diff --git a/my file.txt b/my file.txt\nold mode 100644\nnew mode 100755\n",
			wantOld: "my file.txt",
			wantNew: "my file.txt",
		},
		{
			name:    "spaces with trailing tab",
			input:   "diff --git a/my file.txt b/my file.txt\n--- a/my file.txt\t\n+++ b/my file.txt\t\n",
			wantOld: "my file.txt",
			wantNew: "my file.txt",
		},
		{
			name:    "path containing ' b/'",
			input:   "diff --git a/x b/y b/x b/y\nold mode 100644\nnew mode 100755\n",
			wantOld: "x b/y",
			wantNew: "x b/y",
		},
		{
			name:    "rename from plain to quoted",
			input:   "diff --git a/plain \"b/\\303\\266\"\nrename from plain\nrename to \"\\303\\266\"\n",
			wantOld: "plain",
			wantNew: "ö",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := mustParse(t, tt.input)
			if len(files) != 1 {
				t.Fatalf("got %d files, want 1", len(files))
			}
			if files[0].OldPath != tt.wantOld || files[0].NewPath != tt.wantNew {
				t.Errorf("paths = %q -> %q, want %q -> %q", files[0].OldPath, files[0].NewPath, tt.wantOld, tt.wantNew)
			}
		})
	}
}

func TestParseHeaderLookalikesInHunk(t *testing.T) {
	files := mustParse(t, `diff --git a/notes.md b/notes.md
--- a/notes.md
+++ b/notes.md
@@ -1,2 +1,2 @@
--- old
+++ new
 diff --git a/x b/x
`)
	if len(files) != 1 {
		t.Fatalf("got %d files, want 1", len(files))
	}
	if files[0].Path() != "notes.md" {
		t.Errorf("Path() = %q", files[0].Path())
	}
	want := []Line{
		{Kind: Deletion, Content: "-- old", OldNum: 1},
		{Kind: Addition, Content: "++ new", NewNum: 1},
		{Kind: Context, Content: "diff --git a/x b/x", OldNum: 2, NewNum: 2},
	}
	if got := files[0].Hunks[0].Lines; !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %+v\nwant %+v", got, want)
	}
}

func TestParseNoNewlineAtEOF(t *testing.T) {
	files := mustParse(t, `diff --git a/f b/f
--- a/f
+++ b/f
@@ -1 +1,2 @@
-foo
\ No newline at end of file
+foo
+bar
\ No newline at end of file
`)
	want := []Line{
		{Kind: Deletion, Content: "foo", OldNum: 1, NoNewline: true},
		{Kind: Addition, Content: "foo", NewNum: 1},
		{Kind: Addition, Content: "bar", NewNum: 2, NoNewline: true},
	}
	if got := files[0].Hunks[0].Lines; !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %+v\nwant %+v", got, want)
	}
}

func TestParseMultipleFilesWithCommitHeader(t *testing.T) {
	files := mustParse(t, `commit 2e38469c0ffee
Author: Someone <someone@example.com>

    add stuff

diff --git a/a.txt b/a.txt
--- a/a.txt
+++ b/a.txt
@@ -1 +1 @@
-a
+A
diff --git a/b.txt b/b.txt
--- a/b.txt
+++ b/b.txt
@@ -1 +1 @@
-b
+B
`)
	if len(files) != 2 {
		t.Fatalf("got %d files, want 2", len(files))
	}
	for i, want := range []string{"a.txt", "b.txt"} {
		if files[i].Path() != want || len(files[i].Hunks) != 1 {
			t.Errorf("file %d = %q with %d hunks", i, files[i].Path(), len(files[i].Hunks))
		}
	}
}

func TestParseEmptyInput(t *testing.T) {
	if files := mustParse(t, ""); len(files) != 0 {
		t.Errorf("got %d files, want 0", len(files))
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"malformed hunk header", "diff --git a/f b/f\n@@ -x +1 @@\n"},
		{"unexpected line in hunk", "diff --git a/f b/f\n@@ -1 +1 @@\n?oops\n"},
		{"more lines than declared", "diff --git a/f b/f\n@@ -1 +1 @@\n-a\n-b\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Parse(strings.NewReader(tt.input)); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
