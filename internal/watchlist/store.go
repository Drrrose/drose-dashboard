package watchlist

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	// ErrInvalidSymbol rejects empty or malformed ticker inputs.
	ErrInvalidSymbol = errors.New("invalid stock symbol")
	symbolPattern    = regexp.MustCompile(`^[A-Z0-9._-]{1,16}$`)
)

// Item represents an app-owned watchlist entry (distinct from any Telda watchlist).
type Item struct {
	Symbol  string `json:"symbol"`
	Note    string `json:"note,omitempty"`
	AddedAt string `json:"added_at"`
	Source  string `json:"source"`
}

// Store persists the app-owned watchlist locally.
// Using an atomic JSON file keeps the Go build zero-dependency until SQLite is added.
type Store struct {
	mu    sync.RWMutex
	path  string
	items map[string]Item
}

// NewStore opens or initializes a file-backed watchlist store.
func NewStore(path string) (*Store, error) {
	s := &Store{
		path:  path,
		items: make(map[string]Item),
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

// NormalizeSymbol uppercases and validates a ticker symbol.
func NormalizeSymbol(raw string) (string, error) {
	sym := strings.ToUpper(strings.TrimSpace(raw))
	if !symbolPattern.MatchString(sym) {
		return "", ErrInvalidSymbol
	}
	return sym, nil
}

// List returns all saved watchlist entries sorted by symbol.
func (s *Store) List() []Item {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Item, 0, len(s.items))
	for _, it := range s.items {
		out = append(out, it)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Symbol < out[j].Symbol })
	return out
}

// Add inserts or updates a symbol in the app-owned watchlist.
func (s *Store) Add(rawSymbol, note string) (Item, error) {
	sym, err := NormalizeSymbol(rawSymbol)
	if err != nil {
		return Item{}, err
	}
	cleanNote := strings.TrimSpace(note)
	if len(cleanNote) > 160 {
		cleanNote = cleanNote[:160]
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	it := Item{
		Symbol:  sym,
		Note:    cleanNote,
		AddedAt: time.Now().UTC().Format(time.RFC3339),
		Source:  "app_watchlist",
	}
	s.items[sym] = it
	if err := s.saveLocked(); err != nil {
		return Item{}, err
	}
	return it, nil
}

// Remove deletes a symbol from the app-owned watchlist.
func (s *Store) Remove(rawSymbol string) (bool, error) {
	sym, err := NormalizeSymbol(rawSymbol)
	if err != nil {
		return false, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.items[sym]; !exists {
		return false, nil
	}
	delete(s.items, sym)
	if err := s.saveLocked(); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) load() error {
	if s.path == "" {
		return nil
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var list []Item
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	for _, it := range list {
		if sym, err := NormalizeSymbol(it.Symbol); err == nil {
			it.Symbol = sym
			if it.Source == "" {
				it.Source = "app_watchlist"
			}
			s.items[sym] = it
		}
	}
	return nil
}

func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	list := make([]Item, 0, len(s.items))
	for _, it := range s.items {
		list = append(list, it)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Symbol < list[j].Symbol })

	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
