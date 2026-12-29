package market

import "fmt"

// DemoProvider supplies clearly-labelled illustrative sample data so the UI runs
// immediately without external credentials. Replace it with a verified Telda
// MCP or licensed public EGX provider.
type DemoProvider struct{}

func NewDemoProvider() *DemoProvider { return &DemoProvider{} }

func (p *DemoProvider) Name() string          { return "demo" }
func (p *DemoProvider) Freshness() string     { return "demo" }
func (p *DemoProvider) SupportsHistory() bool { return false }

func (p *DemoProvider) Stocks(date string) ([]Stock, error) {
	now := nowISO()
	raw := []Stock{
		{Symbol: "COMI", Name: "Commercial International Bank", ArabicName: "البنك التجاري الدولي", Sector: "Banks", PriceEGP: 82.40, ChangePct: 1.82, ChangeEGP: 1.47, MarketCapEGP: 125000000000, HasMarketCap: true, Volume: 1850000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "QNBA", Name: "Qatar National Bank Alahli", ArabicName: "بنك قطر الوطني", Sector: "Banks", PriceEGP: 31.20, ChangePct: -0.64, ChangeEGP: -0.20, MarketCapEGP: 42000000000, HasMarketCap: true, Volume: 630000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "ADIB", Name: "Abu Dhabi Islamic Bank Egypt", ArabicName: "مصرف أبوظبي الإسلامي مصر", Sector: "Banks", PriceEGP: 42.75, ChangePct: 2.31, ChangeEGP: 0.97, MarketCapEGP: 28000000000, HasMarketCap: true, Volume: 410000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "HRHO", Name: "EFG Holding", ArabicName: "مجموعة إي إف جي القابضة", Sector: "Financial Services", PriceEGP: 21.85, ChangePct: 1.16, ChangeEGP: 0.25, MarketCapEGP: 31800000000, HasMarketCap: true, Volume: 2350000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "FWRY", Name: "Fawry for Banking Technology", ArabicName: "فوري لتكنولوجيا البنوك", Sector: "Financial Services", PriceEGP: 6.18, ChangePct: 3.52, ChangeEGP: 0.21, MarketCapEGP: 20500000000, HasMarketCap: true, Volume: 9200000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "EFIH", Name: "E-Finance", ArabicName: "إي فاينانس", Sector: "Financial Services", PriceEGP: 18.90, ChangePct: -1.15, ChangeEGP: -0.22, MarketCapEGP: 34000000000, HasMarketCap: true, Volume: 780000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "TMGH", Name: "Talaat Moustafa Group", ArabicName: "مجموعة طلعت مصطفى", Sector: "Real Estate", PriceEGP: 68.10, ChangePct: 2.04, ChangeEGP: 1.36, MarketCapEGP: 142000000000, HasMarketCap: true, Volume: 2100000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "EMFD", Name: "Emaar Misr", ArabicName: "إعمار مصر", Sector: "Real Estate", PriceEGP: 7.95, ChangePct: 0.76, ChangeEGP: 0.06, MarketCapEGP: 36000000000, HasMarketCap: true, Volume: 5100000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "PHDC", Name: "Palm Hills Developments", ArabicName: "بالم هيلز للتعمير", Sector: "Real Estate", PriceEGP: 6.42, ChangePct: -2.12, ChangeEGP: -0.14, MarketCapEGP: 18500000000, HasMarketCap: true, Volume: 4400000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "SWDY", Name: "Elsewedy Electric", ArabicName: "السويدي إليكتريك", Sector: "Industrials", PriceEGP: 62.30, ChangePct: 1.16, ChangeEGP: 0.71, MarketCapEGP: 135000000000, HasMarketCap: true, Volume: 970000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "ABUK", Name: "Abu Qir Fertilizers", ArabicName: "أبوقير للأسمدة", Sector: "Basic Materials", PriceEGP: 58.70, ChangePct: -0.83, ChangeEGP: -0.49, MarketCapEGP: 74000000000, HasMarketCap: true, Volume: 380000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "MFPC", Name: "Misr Fertilizers Production", ArabicName: "موبكو للأسمدة", Sector: "Basic Materials", PriceEGP: 39.10, ChangePct: -0.38, ChangeEGP: -0.15, MarketCapEGP: 85000000000, HasMarketCap: true, Volume: 560000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "EAST", Name: "Eastern Company", ArabicName: "الشرقية للدخان", Sector: "Consumer Goods", PriceEGP: 27.60, ChangePct: 0.00, ChangeEGP: 0.00, MarketCapEGP: 58000000000, HasMarketCap: true, Volume: 250000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "JUFO", Name: "Juhayna Food Industries", ArabicName: "جهينة للصناعات الغذائية", Sector: "Consumer Goods", PriceEGP: 19.35, ChangePct: 1.43, ChangeEGP: 0.27, MarketCapEGP: 18500000000, HasMarketCap: true, Volume: 330000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "ORWE", Name: "Oriental Weavers", ArabicName: "النساجون الشرقيون", Sector: "Consumer Goods", PriceEGP: 24.15, ChangePct: 0.92, ChangeEGP: 0.22, MarketCapEGP: 16500000000, HasMarketCap: true, Volume: 290000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "ISPH", Name: "Ibnsina Pharma", ArabicName: "ابن سينا فارما", Sector: "Healthcare", PriceEGP: 2.91, ChangePct: -1.69, ChangeEGP: -0.05, MarketCapEGP: 6200000000, HasMarketCap: true, Volume: 1600000, DataStatus: "demo", UpdatedAt: now},
		{Symbol: "ETEL", Name: "Telecom Egypt", ArabicName: "المصرية للاتصالات", Sector: "Telecommunications", PriceEGP: 39.80, ChangePct: 2.67, ChangeEGP: 1.04, MarketCapEGP: 68000000000, HasMarketCap: true, Volume: 720000, DataStatus: "demo", UpdatedAt: now},
	}

	for i := range raw {
		raw[i].PriceDisplay = fmt.Sprintf("%.2f", raw[i].PriceEGP)
		prev := raw[i].PriceEGP - raw[i].ChangeEGP
		raw[i].PrevCloseEGP = &prev
		tv := raw[i].PriceEGP * float64(raw[i].Volume)
		raw[i].TradedValueEGP = &tv
	}
	return raw, nil
}

// Indices returns unavailable placeholders so the demo never fabricates EGX index levels.
func (p *DemoProvider) Indices(date string) ([]IndexQuote, error) {
	return []IndexQuote{
		{Symbol: "EGX30", Name: "EGX 30", Status: "unavailable"},
		{Symbol: "EGX70EWI", Name: "EGX 70 EWI", Status: "unavailable"},
		{Symbol: "EGX100EWI", Name: "EGX 100 EWI", Status: "unavailable"},
	}, nil
}

// History reports clearly that historical candles are not supported in demo mode.
func (p *DemoProvider) History(symbol, rangeKey string) (StockHistory, error) {
	return StockHistory{
		Symbol:       symbol,
		Range:        rangeKey,
		Frequency:    "unavailable",
		Adjusted:     "unknown",
		Supported:    false,
		Observations: []PricePoint{},
	}, ErrHistoryUnsupported
}
