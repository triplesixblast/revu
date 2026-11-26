package viewed

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/triplesixblast/revu/internal/diff"
)

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return s
}

func TestStorePersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "revu", "viewed")
	s := open(t, path)
	if s.Has("a") {
		t.Fatal("new store must be empty")
	}
	if err := s.Set("a", true); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("b", true); err != nil {
		t.Fatal(err)
	}
	if s = open(t, path); !s.Has("a") || !s.Has("b") {
		t.Fatal("marks were not persisted")
	}
	if err := s.Set("a", false); err != nil {
		t.Fatal(err)
	}
	if s = open(t, path); s.Has("a") || !s.Has("b") {
		t.Error("unmark was not persisted")
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("temp files left behind: %v", entries)
	}
}

func TestMemoryStore(t *testing.T) {
	s := open(t, "")
	if err := s.Set("a", true); err != nil || !s.Has("a") {
		t.Errorf("memory store: err=%v has=%v", err, s.Has("a"))
	}
}

func TestStoreDropsOldestEntries(t *testing.T) {
	defer func(n int) { maxEntries = n }(maxEntries)
	maxEntries = 3
	path := filepath.Join(t.TempDir(), "viewed")
	s := open(t, path)
	for _, k := range []string{"a", "b", "c", "d"} {
		if err := s.Set(k, true); err != nil {
			t.Fatal(err)
		}
	}
	s = open(t, path)
	if s.Has("a") || !s.Has("b") || !s.Has("d") {
		t.Errorf("want oldest entry dropped, got keys %v", s.keys)
	}
}

func parseOne(t *testing.T, s string) *diff.File {
	t.Helper()
	files, err := diff.Parse(strings.NewReader(s))
	if err != nil || len(files) != 1 {
		t.Fatalf("parse: %v (%d files)", err, len(files))
	}
	return files[0]
}

func TestKey(t *testing.T) {
	base := "diff --git a/f b/f\nindex 1111111..2222222 100644\n--- a/f\n+++ b/f\n@@ -1 +1 @@\n-a\n+b\n"
	k := Key(parseOne(t, base))
	if len(k) != 32 || k != Key(parseOne(t, base)) {
		t.Fatalf("key %q is not a stable 32-char fingerprint", k)
	}
	for name, variant := range map[string]string{
		"content":  strings.Replace(base, "+b", "+c", 1),
		"blob ids": strings.Replace(base, "2222222", "3333333", 1),
		"path":     strings.ReplaceAll(base, " a/f", " a/g"),
		"mode":     strings.Replace(base, "100644", "100755", 1),
	} {
		if Key(parseOne(t, variant)) == k {
			t.Errorf("%s change did not change the key", name)
		}
	}
}
