package diff

import "testing"

func TestExpand(t *testing.T) {
	f := &File{Hunks: []*Hunk{{OldStart: 4, OldLines: 1, NewStart: 4, NewLines: 1, Lines: []Line{{Kind: Deletion, OldNum: 4, Content: "old"}, {Kind: Addition, NewNum: 4, Content: "changed"}}}}}
	content := FileContent{Old: []string{"a", "b", "c", "old", "e", "f"}, New: []string{"a", "b", "c", "changed", "e", "f"}}

	got, err := f.Expand(0, true, 20, content)
	if err != nil || got != 3 {
		t.Fatalf("Expand before = %d, %v", got, err)
	}
	h := f.Hunks[0]
	if h.OldStart != 1 || h.NewStart != 1 || h.OldLines != 4 || h.NewLines != 4 || h.Lines[0].Content != "a" || h.Lines[2].NewNum != 3 {
		t.Errorf("unexpected hunk after before expansion: %#v", h)
	}

	got, err = f.Expand(0, false, 20, content)
	if err != nil || got != 2 {
		t.Fatalf("Expand after = %d, %v", got, err)
	}
	if h.OldLines != 6 || h.NewLines != 6 || h.Lines[len(h.Lines)-1].Content != "f" {
		t.Errorf("unexpected hunk after after expansion: %#v", h)
	}
}

func TestExpandStopsAtNextHunk(t *testing.T) {
	f := &File{Hunks: []*Hunk{
		{OldStart: 2, OldLines: 1, NewStart: 2, NewLines: 1},
		{OldStart: 5, OldLines: 1, NewStart: 5, NewLines: 1},
	}}
	content := FileContent{Old: []string{"a", "b", "c", "d", "e"}, New: []string{"a", "b", "c", "d", "e"}}
	got, err := f.Expand(0, false, 20, content)
	if err != nil || got != 2 {
		t.Fatalf("Expand = %d, %v; want 2, nil", got, err)
	}
}
