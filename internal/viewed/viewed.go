package viewed

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/triplesixblast/revu/internal/diff"
)

var maxEntries = 10_000

type Store struct {
	path string
	keys []string
	set  map[string]bool
}

// Open loads marks from path; an empty path gives a store that lives only in
// memory.
func Open(path string) (*Store, error) {
	s := &Store{path: path, set: map[string]bool{}}
	if path == "" {
		return s, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	for _, k := range strings.Fields(string(data)) {
		if !s.set[k] {
			s.set[k] = true
			s.keys = append(s.keys, k)
		}
	}
	return s, nil
}

func (s *Store) Has(key string) bool {
	return s.set[key]
}

func (s *Store) Set(key string, viewed bool) error {
	if s.set[key] == viewed {
		return nil
	}
	if viewed {
		s.set[key] = true
		s.keys = append(s.keys, key)
		if extra := len(s.keys) - maxEntries; extra > 0 {
			for _, k := range s.keys[:extra] {
				delete(s.set, k)
			}
			s.keys = slices.Clone(s.keys[extra:])
		}
	} else {
		delete(s.set, key)
		s.keys = slices.DeleteFunc(s.keys, func(k string) bool { return k == key })
	}
	return s.save()
}

func (s *Store) save() error {
	if s.path == "" {
		return nil
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".viewed-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.WriteString(tmp, strings.Join(s.keys, "\n")+"\n"); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path)
}

// Key fingerprints a file's change: paths, status, modes, blob ids and every
// diff line. Any difference means the reviewer has not seen this version, so
// a mark made on an older version no longer applies.
func Key(f *diff.File) string {
	h := sha256.New()
	fmt.Fprintf(h, "%q %q %d %q %q %q %t\n", f.OldPath, f.NewPath, f.Status, f.OldMode, f.NewMode, f.Index, f.Binary)
	for _, hunk := range f.Hunks {
		io.WriteString(h, "@@\n")
		for _, l := range hunk.Lines {
			fmt.Fprintf(h, "%d %t %q\n", l.Kind, l.NoNewline, l.Content)
		}
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}
