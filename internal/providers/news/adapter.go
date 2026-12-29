package news

import "strings"

// Article represents a single attributed market or company news item.
type Article struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Summary     string   `json:"summary,omitempty"`
	Source      string   `json:"source"`
	URL         string   `json:"url"`
	PublishedAt string   `json:"published_at"`
	FetchedAt   string   `json:"fetched_at"`
	Symbols     []string `json:"symbols,omitempty"`
	Sector      string   `json:"sector,omitempty"`
}

// Provider defines the interface for market and company news sources.
type Provider interface {
	Name() string
	Configured() bool
	Articles(symbol, sector string) ([]Article, error)
}

// UnconfiguredProvider is the safe default when no news provider is configured.
type UnconfiguredProvider struct {
	name string
}

// NewUnconfiguredProvider creates a provider that reports zero articles without
// inventing fake headlines.
func NewUnconfiguredProvider(name string) *UnconfiguredProvider {
	if strings.TrimSpace(name) == "" {
		name = "none"
	}
	return &UnconfiguredProvider{name: name}
}

func (p *UnconfiguredProvider) Name() string {
	return p.name
}

func (p *UnconfiguredProvider) Configured() bool {
	return false
}

func (p *UnconfiguredProvider) Articles(symbol, sector string) ([]Article, error) {
	return []Article{}, nil
}
