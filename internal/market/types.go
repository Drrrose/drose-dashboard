package market

import (
	"errors"
	"time"
)

// ErrNotFound is returned when a requested stock symbol does not exist in the provider universe.
var ErrNotFound = errors.New("stock not found")

// ErrHistoryUnsupported is returned when the active provider does not supply historical snapshots or candles.
var ErrHistoryUnsupported = errors.New("historical data is not supported by the active provider")

// Stock represents a public EGX equity record.
// Optional/unavailable metrics use pointers so the UI displays unavailable rather than zero.
type Stock struct {
	Symbol         string   `json:"symbol"`
	Name           string   `json:"name"`
	ArabicName     string   `json:"name_ar,omitempty"`
	Sector         string   `json:"sector"`
	PriceEGP       float64  `json:"price_egp"`
	PriceDisplay   string   `json:"price_egp_display,omitempty"`
	PrevCloseEGP   *float64 `json:"prev_close_egp,omitempty"`
	ChangePct      float64  `json:"change_pct"`
	ChangeEGP      float64  `json:"change_egp"`
	MarketCapEGP   float64  `json:"market_cap_egp"`
	HasMarketCap   bool     `json:"has_market_cap"`
	TradedValueEGP *float64 `json:"traded_value_egp,omitempty"`
	Volume         int64    `json:"volume"`
	DataStatus     string   `json:"data_status"`
	UpdatedAt      string   `json:"updated_at"`
}

// Breadth holds advancing, declining, unchanged, and unavailable security counts.
type Breadth struct {
	Advancers   int     `json:"advancers"`
	Decliners   int     `json:"decliners"`
	Unchanged   int     `json:"unchanged"`
	Unavailable int     `json:"unavailable"`
	Total       int     `json:"total"`
	UpPct       float64 `json:"up_pct"`
	DownPct     float64 `json:"down_pct"`
	AsOf        string  `json:"as_of"`
}

// Summary keeps legacy /api/market/summary compatibility and enriches /api/v1/market/summary.
type Summary struct {
	Advancers      int           `json:"advancers"`
	Decliners      int           `json:"decliners"`
	Unchanged      int           `json:"unchanged"`
	Unavailable    int           `json:"unavailable"`
	Total          int           `json:"total"`
	UpPct          float64       `json:"up_pct"`
	DownPct        float64       `json:"down_pct"`
	TotalVolume    int64         `json:"total_volume"`
	TotalValueEGP  float64       `json:"total_value_egp"`
	TopGainers     []Stock       `json:"top_gainers"`
	TopLosers      []Stock       `json:"top_losers"`
	LeadingSectors []SectorBrief `json:"leading_sectors"`
	SessionStatus  string        `json:"session_status"`
	AsOf           string        `json:"as_of"`
}

// SectorBrief summarizes one sector for overview highlights.
type SectorBrief struct {
	Name          string   `json:"name"`
	Total         int      `json:"total"`
	Advancers     int      `json:"advancers"`
	Decliners     int      `json:"decliners"`
	UnweightedAvg *float64 `json:"unweighted_avg_change_pct,omitempty"`
}

// SectorSummary aggregates counts and metrics for a single sector.
type SectorSummary struct {
	Name          string   `json:"name"`
	Advancers     int      `json:"advancers"`
	Decliners     int      `json:"decliners"`
	Unchanged     int      `json:"unchanged"`
	Unavailable   int      `json:"unavailable"`
	Total         int      `json:"total"`
	MarketCap     float64  `json:"market_cap_egp"`
	TradedValue   float64  `json:"traded_value_egp"`
	UnweightedAvg *float64 `json:"unweighted_avg_change_pct,omitempty"`
	TopGainer     *Stock   `json:"top_gainer,omitempty"`
	TopLoser      *Stock   `json:"top_loser,omitempty"`
}

// IndexQuote represents an EGX benchmark index snapshot (e.g., EGX30).
type IndexQuote struct {
	Symbol    string   `json:"symbol"`
	Name      string   `json:"name"`
	Value     *float64 `json:"value"`
	Change    *float64 `json:"change"`
	ChangePct *float64 `json:"change_pct"`
	Status    string   `json:"status"`
	UpdatedAt string   `json:"updated_at,omitempty"`
}

// PricePoint represents one historical price observation.
type PricePoint struct {
	Date   string  `json:"date"`
	Close  float64 `json:"close_egp"`
	Volume *int64  `json:"volume,omitempty"`
}

// StockHistory wraps historical series metadata and observations.
type StockHistory struct {
	Symbol       string       `json:"symbol"`
	Range        string       `json:"range"`
	Frequency    string       `json:"frequency"`
	Adjusted     string       `json:"adjusted"`
	Supported    bool         `json:"supported"`
	Observations []PricePoint `json:"observations"`
}

// HeatmapResponse carries sector-grouped tiles, breadth, and sizing semantics.
type HeatmapResponse struct {
	Date               string          `json:"date"`
	HistoricalSupport  bool            `json:"historical_supported"`
	SizingMode         string          `json:"sizing_mode"`
	SizingDisclosure   string          `json:"sizing_disclosure"`
	Breadth            Breadth         `json:"breadth"`
	Sectors            []HeatmapSector `json:"sectors"`
}

// HeatmapSector groups tiles belonging to a single sector.
type HeatmapSector struct {
	Name        string        `json:"name"`
	Advancers   int           `json:"advancers"`
	Decliners   int           `json:"decliners"`
	Unchanged   int           `json:"unchanged"`
	Unavailable int           `json:"unavailable"`
	Total       int           `json:"total"`
	MarketCap   float64       `json:"market_cap_egp"`
	Tiles       []HeatmapTile `json:"tiles"`
}

// HeatmapTile represents one stock tile in the heatmap.
type HeatmapTile struct {
	Symbol       string  `json:"symbol"`
	Name         string  `json:"name"`
	ArabicName   string  `json:"name_ar,omitempty"`
	Sector       string  `json:"sector"`
	PriceEGP     float64 `json:"price_egp"`
	ChangeEGP    float64 `json:"change_egp"`
	ChangePct    float64 `json:"change_pct"`
	MarketCapEGP float64 `json:"market_cap_egp"`
	HasMarketCap bool    `json:"has_market_cap"`
	DataStatus   string  `json:"data_status"`
	UpdatedAt    string  `json:"updated_at"`
}

// Provider defines the public market-data adapter interface.
type Provider interface {
	Name() string
	Freshness() string
	SupportsHistory() bool
	Stocks(date string) ([]Stock, error)
	Indices(date string) ([]IndexQuote, error)
	History(symbol, rangeKey string) (StockHistory, error)
}

func nowISO() string { return time.Now().UTC().Format(time.RFC3339) }
