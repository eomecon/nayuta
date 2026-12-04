package project

import (
	"path/filepath"
	"testing"
)

func TestStoreRoundtrip(t *testing.T) {
	s := NewStore(t.TempDir())
	ps, err := s.List()
	if err != nil || len(ps) != 0 {
		t.Fatalf("empty: %v %v", ps, err)
	}
	dir := t.TempDir()
	ps, err = s.Add(dir)
	if err != nil || len(ps) != 1 || ps[0].Name != filepath.Base(dir) {
		t.Fatalf("add: %v %v", ps, err)
	}
	ps2, err := s.Add(dir)
	if err != nil || len(ps2) != 1 {
		t.Fatalf("dedup: %v %v", ps2, err)
	}
	again, err := s.List()
	if err != nil || len(again) != 1 || again[0].Path != dir {
		t.Fatalf("persist: %v %v", again, err)
	}
	if again[0].AddedAt.IsZero() {
		t.Fatal("addedAt not set")
	}
}
