package watchlist

import (
	"path/filepath"
	"testing"
)

func TestStoreAddListRemovePersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "watchlist.json")
	s, err := NewStore(path)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if _, err := s.Add("comi", "Core bank"); err != nil {
		t.Fatalf("add COMI: %v", err)
	}
	if _, err := s.Add("bad symbol!", ""); err == nil {
		t.Fatal("expected invalid symbol error")
	}

	reloaded, err := NewStore(path)
	if err != nil {
		t.Fatalf("reload store: %v", err)
	}
	items := reloaded.List()
	if len(items) != 1 || items[0].Symbol != "COMI" {
		t.Fatalf("expected persisted COMI item, got %+v", items)
	}

	removed, err := reloaded.Remove("COMI")
	if err != nil || !removed {
		t.Fatalf("expected COMI removed, removed=%v err=%v", removed, err)
	}
}
