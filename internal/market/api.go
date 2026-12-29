package market

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"egx-market-dashboard/internal/http/response"
	"egx-market-dashboard/internal/providers/news"
)

// API serves both legacy /api/* endpoints and versioned /api/v1/* endpoints.
type API struct {
	provider Provider
	news     news.Provider
}

// NewAPI constructs a market API backed by the provided market-data and news adapters.
func NewAPI(provider Provider, newsProvider news.Provider) *API {
	if newsProvider == nil {
		newsProvider = news.NewUnconfiguredProvider("none")
	}
	return &API{provider: provider, news: newsProvider}
}

func (a *API) baseMeta(date string) response.Meta {
	meta := response.Meta{
		Provider:    a.provider.Name(),
		Currency:    "EGP",
		Frequency:   "snapshot",
		Freshness:   a.provider.Freshness(),
		ObservedAt:  nowISO(),
		FetchedAt:   nowISO(),
		MarketState: EGXSessionStatus(time.Now()),
	}
	if a.provider.Name() == "demo" {
		meta.Frequency = "demo"
		meta.Notice = "Illustrative sample data only; not live, delayed, or historical EGX quotes."
		if strings.TrimSpace(date) != "" {
			meta.Notice += " Date filter ignored because demo provider has no historical snapshots."
		}
	}
	return meta
}

func (a *API) loadStocks(r *http.Request) ([]Stock, error) {
	return a.provider.Stocks(strings.TrimSpace(r.URL.Query().Get("date")))
}

// --- Legacy /api/* handlers (kept for compatibility) ---

func (a *API) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"status":                "ok",
		"provider":              a.provider.Name(),
		"freshness":             a.provider.Freshness(),
		"personal_account_data": false,
		"telda_connected":       false,
		"read_only":             true,
	})
}

func (a *API) Stocks(w http.ResponseWriter, r *http.Request) {
	stocks, err := a.loadStocks(r)
	if err != nil {
		http.Error(w, "Market data temporarily unavailable", http.StatusBadGateway)
		return
	}
	filtered := filterAndSortStocks(stocks, r)
	writeJSON(w, filtered)
}

func (a *API) Summary(w http.ResponseWriter, r *http.Request) {
	stocks, err := a.loadStocks(r)
	if err != nil {
		http.Error(w, "Market data temporarily unavailable", http.StatusBadGateway)
		return
	}
	writeJSON(w, computeSummary(stocks))
}

func (a *API) Sectors(w http.ResponseWriter, r *http.Request) {
	stocks, err := a.loadStocks(r)
	if err != nil {
		http.Error(w, "Market data temporarily unavailable", http.StatusBadGateway)
		return
	}
	writeJSON(w, computeSectors(stocks))
}

// --- Versioned /api/v1/* handlers ---

func (a *API) V1MarketSummary(w http.ResponseWriter, r *http.Request) {
	stocks, err := a.loadStocks(r)
	if err != nil {
		response.Error(w, http.StatusBadGateway, "provider_unavailable", "Market data temporarily unavailable")
		return
	}
	response.OK(w, computeSummary(stocks), a.baseMeta(r.URL.Query().Get("date")))
}

func (a *API) V1MarketIndices(w http.ResponseWriter, r *http.Request) {
	indices, err := a.provider.Indices(strings.TrimSpace(r.URL.Query().Get("date")))
	if err != nil {
		response.Error(w, http.StatusBadGateway, "provider_unavailable", "Index data temporarily unavailable")
		return
	}
	meta := a.baseMeta(r.URL.Query().Get("date"))
	meta.Notice = "Benchmark index values are unavailable until a live EGX provider or verified Telda tool supplies them."
	response.OK(w, indices, meta)
}

func (a *API) V1MarketBreadth(w http.ResponseWriter, r *http.Request) {
	stocks, err := a.loadStocks(r)
	if err != nil {
		response.Error(w, http.StatusBadGateway, "provider_unavailable", "Market breadth temporarily unavailable")
		return
	}
	response.OK(w, computeBreadth(stocks), a.baseMeta(r.URL.Query().Get("date")))
}

func (a *API) V1Stocks(w http.ResponseWriter, r *http.Request) {
	stocks, err := a.loadStocks(r)
	if err != nil {
		response.Error(w, http.StatusBadGateway, "provider_unavailable", "Market data temporarily unavailable")
		return
	}
	filtered := filterAndSortStocks(stocks, r)
	total := len(filtered)
	page, pageSize, paged := paginateStocks(filtered, r)
	meta := a.baseMeta(r.URL.Query().Get("date"))
	meta.Page = page
	meta.PageSize = pageSize
	meta.Total = total
	response.OK(w, paged, meta)
}

func (a *API) V1StockDetail(w http.ResponseWriter, r *http.Request) {
	symbol := strings.ToUpper(strings.TrimSpace(r.PathValue("symbol")))
	if symbol == "" {
		response.Error(w, http.StatusBadRequest, "invalid_symbol", "Stock symbol is required")
		return
	}
	stocks, err := a.loadStocks(r)
	if err != nil {
		response.Error(w, http.StatusBadGateway, "provider_unavailable", "Market data temporarily unavailable")
		return
	}
	for _, s := range stocks {
		if strings.ToUpper(s.Symbol) == symbol {
			response.OK(w, s, a.baseMeta(r.URL.Query().Get("date")))
			return
		}
	}
	response.Error(w, http.StatusNotFound, "stock_not_found", "Stock symbol not found in active universe")
}

func (a *API) V1StockPrices(w http.ResponseWriter, r *http.Request) {
	symbol := strings.ToUpper(strings.TrimSpace(r.PathValue("symbol")))
	if symbol == "" {
		response.Error(w, http.StatusBadRequest, "invalid_symbol", "Stock symbol is required")
		return
	}
	rangeKey := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("range")))
	if rangeKey == "" {
		rangeKey = "1M"
	}
	switch rangeKey {
	case "1D", "1W", "1M", "3M", "6M", "1Y", "5Y":
	default:
		response.Error(w, http.StatusBadRequest, "invalid_range", "Unsupported range; expected one of 1D, 1W, 1M, 3M, 6M, 1Y, 5Y")
		return
	}

	hist, err := a.provider.History(symbol, rangeKey)
	meta := a.baseMeta("")
	if err == ErrHistoryUnsupported {
		meta.Notice = "Historical price series are unavailable with the active provider; no prices have been fabricated."
		response.OK(w, hist, meta)
		return
	}
	if err != nil {
		response.Error(w, http.StatusBadGateway, "provider_unavailable", "Historical price data temporarily unavailable")
		return
	}
	response.OK(w, hist, meta)
}

func (a *API) V1Sectors(w http.ResponseWriter, r *http.Request) {
	stocks, err := a.loadStocks(r)
	if err != nil {
		response.Error(w, http.StatusBadGateway, "provider_unavailable", "Sector data temporarily unavailable")
		return
	}
	response.OK(w, computeSectors(stocks), a.baseMeta(r.URL.Query().Get("date")))
}

func (a *API) V1Heatmap(w http.ResponseWriter, r *http.Request) {
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	sectorFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("sector")))
	stocks, err := a.loadStocks(r)
	if err != nil {
		response.Error(w, http.StatusBadGateway, "provider_unavailable", "Heatmap data temporarily unavailable")
		return
	}
	if sectorFilter != "" {
		filtered := make([]Stock, 0, len(stocks))
		for _, s := range stocks {
			if strings.ToLower(s.Sector) == sectorFilter {
				filtered = append(filtered, s)
			}
		}
		stocks = filtered
	}

	allHaveCap := len(stocks) > 0
	for _, s := range stocks {
		if !s.HasMarketCap || s.MarketCapEGP <= 0 {
			allHaveCap = false
			break
		}
	}

	sizingMode := "market_cap"
	sizingNote := "Tile area represents relative market capitalization."
	if !allHaveCap {
		sizingMode = "equal"
		sizingNote = "Market capitalization is missing for one or more stocks; tiles fall back to equal sizing."
	}

	groups := make(map[string]*HeatmapSector)
	for _, s := range stocks {
		sectorName := strings.TrimSpace(s.Sector)
		if sectorName == "" {
			sectorName = "Other / Unclassified"
		}
		g := groups[sectorName]
		if g == nil {
			g = &HeatmapSector{Name: sectorName, Tiles: []HeatmapTile{}}
			groups[sectorName] = g
		}
		g.Total++
		if s.HasMarketCap && s.MarketCapEGP > 0 {
			g.MarketCap += s.MarketCapEGP
		}
		switch {
		case s.DataStatus == "unavailable":
			g.Unavailable++
		case s.ChangePct > 0:
			g.Advancers++
		case s.ChangePct < 0:
			g.Decliners++
		default:
			g.Unchanged++
		}
		g.Tiles = append(g.Tiles, HeatmapTile{
			Symbol:       s.Symbol,
			Name:         s.Name,
			ArabicName:   s.ArabicName,
			Sector:       sectorName,
			PriceEGP:     s.PriceEGP,
			ChangeEGP:    s.ChangeEGP,
			ChangePct:    s.ChangePct,
			MarketCapEGP: s.MarketCapEGP,
			HasMarketCap: s.HasMarketCap,
			DataStatus:   s.DataStatus,
			UpdatedAt:    s.UpdatedAt,
		})
	}

	sectorList := make([]HeatmapSector, 0, len(groups))
	for _, g := range groups {
		sort.Slice(g.Tiles, func(i, j int) bool {
			if sizingMode == "market_cap" {
				return g.Tiles[i].MarketCapEGP > g.Tiles[j].MarketCapEGP
			}
			return g.Tiles[i].Symbol < g.Tiles[j].Symbol
		})
		sectorList = append(sectorList, *g)
	}
	sort.Slice(sectorList, func(i, j int) bool {
		if sectorList[i].MarketCap != sectorList[j].MarketCap {
			return sectorList[i].MarketCap > sectorList[j].MarketCap
		}
		return sectorList[i].Name < sectorList[j].Name
	})

	payload := HeatmapResponse{
		Date:              date,
		HistoricalSupport: a.provider.SupportsHistory(),
		SizingMode:        sizingMode,
		SizingDisclosure:  sizingNote,
		Breadth:           computeBreadth(stocks),
		Sectors:           sectorList,
	}
	response.OK(w, payload, a.baseMeta(date))
}

func (a *API) V1News(w http.ResponseWriter, r *http.Request) {
	symbol := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("symbol")))
	sector := strings.TrimSpace(r.URL.Query().Get("sector"))
	articles, err := a.news.Articles(symbol, sector)
	if err != nil {
		response.Error(w, http.StatusBadGateway, "news_unavailable", "News feed temporarily unavailable")
		return
	}
	meta := response.Meta{
		Provider:  a.news.Name(),
		Freshness: "unconfigured",
		FetchedAt: nowISO(),
		Total:     len(articles),
	}
	if a.news.Configured() {
		meta.Freshness = "external"
	} else {
		meta.Notice = "No news provider is configured yet (see docs/DATA-SOURCES.md)."
	}
	response.OK(w, articles, meta)
}

// --- Pure helpers ---

func filterAndSortStocks(stocks []Stock, r *http.Request) []Stock {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	sector := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("sector")))
	filtered := make([]Stock, 0, len(stocks))
	for _, s := range stocks {
		if q != "" {
			hay := strings.ToLower(s.Symbol + " " + s.Name + " " + s.ArabicName)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		if sector != "" && strings.ToLower(s.Sector) != sector {
			continue
		}
		filtered = append(filtered, s)
	}

	sortBy := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("sort")))
	order := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("order")))
	asc := order == "asc"

	sort.Slice(filtered, func(i, j int) bool {
		var less bool
		switch sortBy {
		case "symbol":
			less = filtered[i].Symbol < filtered[j].Symbol
		case "name":
			less = filtered[i].Name < filtered[j].Name
		case "price":
			less = filtered[i].PriceEGP < filtered[j].PriceEGP
		case "change":
			less = filtered[i].ChangeEGP < filtered[j].ChangeEGP
		case "change_pct":
			less = filtered[i].ChangePct < filtered[j].ChangePct
		case "volume":
			less = filtered[i].Volume < filtered[j].Volume
		default:
			less = filtered[i].MarketCapEGP < filtered[j].MarketCapEGP
			if order == "" {
				return !less
			}
		}
		if asc {
			return less
		}
		return !less
	})
	return filtered
}

func paginateStocks(items []Stock, r *http.Request) (int, int, []Stock) {
	page := parsePositiveInt(r.URL.Query().Get("page"), 1, 10000)
	pageSize := parsePositiveInt(r.URL.Query().Get("page_size"), len(items), 250)
	if len(items) == 0 {
		return page, pageSize, []Stock{}
	}
	if pageSize <= 0 {
		pageSize = len(items)
	}
	start := (page - 1) * pageSize
	if start >= len(items) {
		return page, pageSize, []Stock{}
	}
	end := start + pageSize
	if end > len(items) {
		end = len(items)
	}
	return page, pageSize, items[start:end]
}

func parsePositiveInt(raw string, fallback, maxVal int) int {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v <= 0 {
		return fallback
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func computeBreadth(stocks []Stock) Breadth {
	b := Breadth{Total: len(stocks), AsOf: nowISO()}
	for _, stock := range stocks {
		switch {
		case stock.DataStatus == "unavailable":
			b.Unavailable++
		case stock.ChangePct > 0:
			b.Advancers++
		case stock.ChangePct < 0:
			b.Decliners++
		default:
			b.Unchanged++
		}
	}
	counted := b.Total - b.Unavailable
	if counted > 0 {
		b.UpPct = float64(b.Advancers) * 100 / float64(counted)
		b.DownPct = float64(b.Decliners) * 100 / float64(counted)
	}
	return b
}

func computeSummary(stocks []Stock) Summary {
	b := computeBreadth(stocks)
	s := Summary{
		Advancers:     b.Advancers,
		Decliners:     b.Decliners,
		Unchanged:     b.Unchanged,
		Unavailable:   b.Unavailable,
		Total:         b.Total,
		UpPct:         b.UpPct,
		DownPct:       b.DownPct,
		SessionStatus: EGXSessionStatus(time.Now()),
		AsOf:          b.AsOf,
		TopGainers:    []Stock{},
		TopLosers:     []Stock{},
	}

	available := make([]Stock, 0, len(stocks))
	for _, st := range stocks {
		if st.DataStatus == "unavailable" {
			continue
		}
		available = append(available, st)
		s.TotalVolume += st.Volume
		if st.TradedValueEGP != nil {
			s.TotalValueEGP += *st.TradedValueEGP
		}
	}

	gainers := append([]Stock(nil), available...)
	sort.Slice(gainers, func(i, j int) bool { return gainers[i].ChangePct > gainers[j].ChangePct })
	for _, st := range gainers {
		if st.ChangePct <= 0 || len(s.TopGainers) >= 5 {
			break
		}
		s.TopGainers = append(s.TopGainers, st)
	}

	losers := append([]Stock(nil), available...)
	sort.Slice(losers, func(i, j int) bool { return losers[i].ChangePct < losers[j].ChangePct })
	for _, st := range losers {
		if st.ChangePct >= 0 || len(s.TopLosers) >= 5 {
			break
		}
		s.TopLosers = append(s.TopLosers, st)
	}

	sectors := computeSectors(stocks)
	limit := len(sectors)
	if limit > 5 {
		limit = 5
	}
	s.LeadingSectors = make([]SectorBrief, 0, limit)
	for _, sec := range sectors[:limit] {
		s.LeadingSectors = append(s.LeadingSectors, SectorBrief{
			Name:          sec.Name,
			Total:         sec.Total,
			Advancers:     sec.Advancers,
			Decliners:     sec.Decliners,
			UnweightedAvg: sec.UnweightedAvg,
		})
	}
	return s
}

func computeSectors(stocks []Stock) []SectorSummary {
	type acc struct {
		summary SectorSummary
		sumPct  float64
		cntPct  int
	}
	m := map[string]*acc{}
	for _, s := range stocks {
		name := strings.TrimSpace(s.Sector)
		if name == "" {
			name = "Other / Unclassified"
		}
		a := m[name]
		if a == nil {
			a = &acc{summary: SectorSummary{Name: name}}
			m[name] = a
		}
		a.summary.Total++
		if s.HasMarketCap {
			a.summary.MarketCap += s.MarketCapEGP
		}
		if s.TradedValueEGP != nil {
			a.summary.TradedValue += *s.TradedValueEGP
		}
		switch {
		case s.DataStatus == "unavailable":
			a.summary.Unavailable++
		case s.ChangePct > 0:
			a.summary.Advancers++
		case s.ChangePct < 0:
			a.summary.Decliners++
		default:
			a.summary.Unchanged++
		}
		if s.DataStatus != "unavailable" {
			a.sumPct += s.ChangePct
			a.cntPct++
			stCopy := s
			if a.summary.TopGainer == nil || s.ChangePct > a.summary.TopGainer.ChangePct {
				a.summary.TopGainer = &stCopy
			}
			if a.summary.TopLoser == nil || s.ChangePct < a.summary.TopLoser.ChangePct {
				a.summary.TopLoser = &stCopy
			}
		}
	}

	out := make([]SectorSummary, 0, len(m))
	for _, a := range m {
		if a.cntPct > 0 {
			avg := a.sumPct / float64(a.cntPct)
			a.summary.UnweightedAvg = &avg
		}
		out = append(out, a.summary)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].MarketCap != out[j].MarketCap {
			return out[i].MarketCap > out[j].MarketCap
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(value)
}
