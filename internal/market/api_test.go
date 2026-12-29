package market

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSummaryCountsDemoStocks(t *testing.T) {
	api := NewAPI(NewDemoProvider(), nil)
	req := httptest.NewRequest(http.MethodGet, "/api/market/summary", nil)
	rec := httptest.NewRecorder()
	api.Summary(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var s Summary
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatalf("decode summary: %v", err)
	}
	if s.Total != 17 {
		t.Fatalf("expected 17 demo stocks, got %d", s.Total)
	}
	if s.Advancers+s.Decliners+s.Unchanged+s.Unavailable != s.Total {
		t.Fatalf("breadth counts do not sum to total: %+v", s)
	}
}

func TestV1StockDetailAndHRHOFix(t *testing.T) {
	api := NewAPI(NewDemoProvider(), nil)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/stocks/{symbol}", api.V1StockDetail)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/stocks/HRHO", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var env struct {
		Data Stock `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode stock: %v", err)
	}
	if env.Data.Name != "EFG Holding" {
		t.Fatalf("expected HRHO to be EFG Holding, got %q", env.Data.Name)
	}

	req404 := httptest.NewRequest(http.MethodGet, "/api/v1/stocks/NOPE", nil)
	rec404 := httptest.NewRecorder()
	mux.ServeHTTP(rec404, req404)
	if rec404.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown symbol, got %d", rec404.Code)
	}
}

func TestV1StockPricesRejectsInvalidRange(t *testing.T) {
	api := NewAPI(NewDemoProvider(), nil)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/stocks/{symbol}/prices", api.V1StockPrices)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/stocks/COMI/prices?range=99Y", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid range, got %d", rec.Code)
	}
}

func TestHeatmapEqualSizingFallback(t *testing.T) {
	p := &stubProvider{
		stocks: []Stock{
			{Symbol: "AAA", Name: "Alpha", Sector: "", PriceEGP: 10, ChangePct: 1, HasMarketCap: false, DataStatus: "ok"},
			{Symbol: "BBB", Name: "Beta", Sector: "Banks", PriceEGP: 20, ChangePct: -1, HasMarketCap: true, MarketCapEGP: 1000, DataStatus: "ok"},
		},
	}
	api := NewAPI(p, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/heatmap", nil)
	rec := httptest.NewRecorder()
	api.V1Heatmap(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var env struct {
		Data HeatmapResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode heatmap: %v", err)
	}
	if env.Data.SizingMode != "equal" {
		t.Fatalf("expected equal fallback sizing, got %q", env.Data.SizingMode)
	}
	foundUnclassified := false
	for _, sec := range env.Data.Sectors {
		if sec.Name == "Other / Unclassified" {
			foundUnclassified = true
		}
	}
	if !foundUnclassified {
		t.Fatalf("expected blank sector to map to Other / Unclassified")
	}
}

func TestEGXSessionStatus(t *testing.T) {
	cairo := time.FixedZone("EET", 2*3600)
	// Friday in Cairo -> weekend closed
	fri := time.Date(2026, 12, 18, 11, 0, 0, 0, cairo)
	if got := EGXSessionStatus(fri); got != "closed_weekend" {
		t.Fatalf("expected closed_weekend on Friday, got %q", got)
	}
	// Sunday 11:00 Cairo -> indicative open
	sun := time.Date(2026, 12, 20, 11, 0, 0, 0, cairo)
	if got := EGXSessionStatus(sun); got != "open_indicative" {
		t.Fatalf("expected open_indicative on Sunday 11:00, got %q", got)
	}
}

type stubProvider struct{ stocks []Stock }

func (s *stubProvider) Name() string          { return "stub" }
func (s *stubProvider) Freshness() string     { return "delayed" }
func (s *stubProvider) SupportsHistory() bool { return false }
func (s *stubProvider) Stocks(date string) ([]Stock, error) {
	return s.stocks, nil
}
func (s *stubProvider) Indices(date string) ([]IndexQuote, error) { return []IndexQuote{}, nil }
func (s *stubProvider) History(symbol, rangeKey string) (StockHistory, error) {
	return StockHistory{Symbol: symbol, Range: rangeKey, Supported: false, Observations: []PricePoint{}}, ErrHistoryUnsupported
}
