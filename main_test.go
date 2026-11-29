package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadStdinPatchDisablesContext(t *testing.T) {
	const patch = `diff --git a/file.txt b/file.txt
--- a/file.txt
+++ b/file.txt
@@ -1 +1 @@
-before
+after
`
	path := filepath.Join(t.TempDir(), "patch")
	if err := os.WriteFile(path, []byte(patch), 0o600); err != nil {
		t.Fatal(err)
	}
	stdin, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()

	input, err := load(context.Background(), nil, nil, stdin)
	if err != nil {
		t.Fatal(err)
	}
	if input.title != "stdin" || len(input.files) != 1 || input.files[0].Path() != "file.txt" {
		t.Fatalf("unexpected review input for stdin patch: %+v", input)
	}
	if input.loadContext != nil {
		t.Error("stdin patch has a context loader")
	}
}
