package telda

import (
	"errors"
	"sort"
	"strings"
)

// Verified Telda MCP & OAuth 2.1 endpoints (inspected 2026-12-20).
const (
	DefaultMCPURL          = "https://mcp.telda.app/mcp"
	DefaultIssuer          = "https://auth.telda.app"
	DefaultAuthorizeURL    = "https://auth.telda.app/authorize"
	DefaultTokenURL        = "https://auth.telda.app/token"
	DefaultRevokeURL       = "https://auth.telda.app/revoke"
	DefaultProtectedResURL = "https://mcp.telda.app/.well-known/oauth-protected-resource"
	ReadOnlyScope          = "trading:read"
)

// ErrNotConnected is returned when Telda MCP OAuth/transport wiring has not
// been connected yet. Personal views must show a clear disconnected state
// instead of fabricating account data.
var ErrNotConnected = errors.New("telda MCP integration is not connected")

// ErrToolNotAllowed is returned when code attempts to reference a tool name
// that is not on the explicit read-only allowlist (including all 15 write tools
// and the 4 chat-only UI card tools).
var ErrToolNotAllowed = errors.New("telda MCP tool is not allowlisted")

// ErrInvalidReason is returned when a tool call's mandatory reason parameter
// violates Telda's schema rule (English, non-empty, strictly under 15 words).
var ErrInvalidReason = errors.New("telda tool reason must be 1 to 14 words without names, IDs, or amounts")

// AllowedPublicReadTools lists the 7 verified public read-only tools from
// https://mcp.telda.app/mcp (inspected 2026-12-20; see docs/TELDA-INTEGRATION.md).
var AllowedPublicReadTools = map[string]bool{
	"search_securities": true,
	"get_security":      true,
	"get_price_history": true,
	"get_top_movers":    true,
	"get_market_status": true,
	"list_events":       true,
	"list_news":         true,
}

// AllowedPersonalReadTools lists the 9 verified personal read-only tools from
// https://mcp.telda.app/mcp. Must only be invoked from private, NoStore handlers.
var AllowedPersonalReadTools = map[string]bool{
	"get_balance":               true,
	"get_holdings":              true,
	"get_portfolio_performance": true,
	"get_watchlists":            true,
	"list_orders":               true,
	"list_transactions":         true,
	"list_price_alerts":         true,
	"list_order_proposals":      true,
	"get_order_proposal":        true,
}

// IsAllowedReadOnlyTool reports whether name is strictly on either the public
// or personal read-only allowlist. All 15 write tools (watchlist edits, alerts,
// order proposals) and 4 [third_party_mcp_app] UI cards return false.
func IsAllowedReadOnlyTool(name string) bool {
	clean := strings.TrimSpace(name)
	return AllowedPublicReadTools[clean] || AllowedPersonalReadTools[clean]
}

// ValidateReason enforces Telda's global mandatory reason contract:
// non-empty string, strictly fewer than 15 words.
func ValidateReason(reason string) error {
	words := strings.Fields(strings.TrimSpace(reason))
	if len(words) == 0 || len(words) >= 15 {
		return ErrInvalidReason
	}
	return nil
}

// AllowlistedToolNames returns all allowlisted read-only tool names sorted.
func AllowlistedToolNames() []string {
	out := make([]string, 0, len(AllowedPublicReadTools)+len(AllowedPersonalReadTools))
	for name, ok := range AllowedPublicReadTools {
		if ok {
			out = append(out, name)
		}
	}
	for name, ok := range AllowedPersonalReadTools {
		if ok {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// --- Shared response primitives (verified from live COMI responses 2026-12-20) ---

// LocalizedText holds Arabic and English copy returned by Telda tools.
type LocalizedText struct {
	AR string `json:"ar"`
	EN string `json:"en"`
}

// Money holds an exact decimal string paired with its currency code.
type Money struct {
	Currency string `json:"currency"`
	Value    string `json:"value"`
}

// SecurityRef identifies a security inside nested responses.
type SecurityRef struct {
	Symbol string        `json:"symbol"`
	Name   LocalizedText `json:"name"`
}

// --- Public tool response structs ---

type MarketStatusResponse struct {
	IsPublicHoliday bool   `json:"is_public_holiday"`
	LastTradingDate string `json:"last_trading_date"`
	NextOpenAt      string `json:"next_open_at"`
	State           string `json:"state"`
	StateChangesAt  string `json:"state_changes_at"`
}

type SecurityResponse struct {
	Symbol        string        `json:"symbol"`
	Type          string        `json:"type"`
	Name          LocalizedText `json:"name"`
	Description   LocalizedText `json:"description"`
	Price         Money         `json:"price"`
	Bid           *Money        `json:"bid,omitempty"`
	Ask           *Money        `json:"ask,omitempty"`
	PreviousClose *Money        `json:"previous_close,omitempty"`
	ChangePercent *float64      `json:"change_percent,omitempty"`
	UpperLimit    *Money        `json:"upper_limit,omitempty"`
	LowerLimit    *Money        `json:"lower_limit,omitempty"`
	LastTradeAt   string        `json:"last_trade_at,omitempty"`
	PricesNote    string        `json:"prices_note,omitempty"`
}

type MoverEntry struct {
	Symbol        string        `json:"symbol"`
	Name          LocalizedText `json:"name"`
	Price         Money         `json:"price"`
	PreviousClose *Money        `json:"previous_close,omitempty"`
	ChangePercent float64       `json:"change_percent"`
	LastTradeAt   string        `json:"last_trade_at,omitempty"`
}

type TopMoversResponse struct {
	SessionDate string       `json:"session_date"`
	Gainers     []MoverEntry `json:"gainers"`
	Losers      []MoverEntry `json:"losers"`
	PricesNote  string       `json:"prices_note,omitempty"`
}

type PriceHistoryRow struct {
	Date  string `json:"date"`
	Price Money  `json:"price"`
	Live  bool   `json:"live,omitempty"`
}

type PriceHistoryResponse struct {
	Security   SecurityRef       `json:"security"`
	Prices     []PriceHistoryRow `json:"prices"`
	PricesNote string            `json:"prices_note,omitempty"`
}

type SecurityEvent struct {
	Type       string `json:"type"`
	Date       string `json:"date"`
	RecordDate string `json:"record_date,omitempty"`
	Terms      string `json:"terms,omitempty"`
}

type EventsResponse struct {
	Security SecurityRef     `json:"security"`
	Events   []SecurityEvent `json:"events"`
}

type NewsArticle struct {
	ID                string         `json:"id"`
	Headline          LocalizedText  `json:"headline"`
	PublishedOn       string         `json:"published_on"`
	Securities        []SecurityRef  `json:"securities"`
	Signal            string         `json:"signal"` // NEUTRAL | BULLISH | BEARISH
	AnalystCommentary *LocalizedText `json:"analyst_commentary,omitempty"`
	Source            string         `json:"source,omitempty"`
	URL               string         `json:"url,omitempty"`
}

type NewsResponse struct {
	Articles []NewsArticle `json:"articles"`
}

// --- Input parameter structs (additionalProperties: false) ---

type ReasonOnlyInput struct {
	Reason string `json:"reason"`
}

type SearchSecuritiesInput struct {
	Reason string `json:"reason"`
	Query  string `json:"query"`
}

type SecurityInput struct {
	Reason string `json:"reason"`
	Symbol string `json:"symbol"`
}

type PriceHistoryInput struct {
	Reason   string `json:"reason"`
	Symbol   string `json:"symbol"`
	FromDate string `json:"from_date,omitempty"` // YYYY-MM-DD, max 1 year window
	ToDate   string `json:"to_date,omitempty"`   // YYYY-MM-DD
}

type TopMoversInput struct {
	Reason    string `json:"reason"`
	Direction string `json:"direction,omitempty"` // gainers | losers | both
	Limit     int    `json:"limit,omitempty"`     // 1..16 (default 10)
}

type NewsInput struct {
	Reason   string `json:"reason"`
	Symbol   string `json:"symbol,omitempty"`
	FromDate string `json:"from_date,omitempty"`
	ToDate   string `json:"to_date,omitempty"`
}

type PortfolioPerformanceInput struct {
	Reason string `json:"reason"`
	Period string `json:"period,omitempty"` // 1w | 1m | 3m | 6m | ytd | 1y | all
}

type ListOrdersInput struct {
	Reason   string   `json:"reason"`
	States   []string `json:"states,omitempty"`
	FromDate string   `json:"from_date,omitempty"`
	ToDate   string   `json:"to_date,omitempty"`
	Limit    int      `json:"limit,omitempty"` // <= 50
	BeforeID string   `json:"before_id,omitempty"`
}

type ListTransactionsInput struct {
	Reason   string   `json:"reason"`
	Types    []string `json:"types,omitempty"`
	Symbol   string   `json:"symbol,omitempty"`
	FromDate string   `json:"from_date,omitempty"`
	ToDate   string   `json:"to_date,omitempty"`
	Limit    int      `json:"limit,omitempty"` // <= 50
	BeforeID string   `json:"before_id,omitempty"`
}

// --- Public-safe connection & personal domain structs ---

type Status struct {
	Connected       bool     `json:"connected"`
	Mode            string   `json:"mode"`
	DiscoveryStatus string   `json:"discovery_status"`
	Endpoint        string   `json:"endpoint"`
	Issuer          string   `json:"issuer"`
	RequiredScope   string   `json:"required_scope"`
	ClientAuthMode  string   `json:"client_auth_mode"`
	GrantedScopes   []string `json:"granted_scopes"`
	AllowlistedRead []string `json:"allowlisted_read_tools"`
	Message         string   `json:"message"`
}

type Portfolio struct {
	Connected   bool      `json:"connected"`
	TotalValue  *string   `json:"total_value_egp,omitempty"`
	CashBalance *string   `json:"cash_balance_egp,omitempty"`
	Invested    *string   `json:"invested_value_egp,omitempty"`
	PricesNote  string    `json:"prices_note,omitempty"`
	Holdings    []Holding `json:"holdings"`
}

type Holding struct {
	Symbol       string  `json:"symbol"`
	Name         string  `json:"name,omitempty"`
	Quantity     string  `json:"quantity"`
	AvgCostEGP   *string `json:"avg_cost_egp,omitempty"`
	PriceEGP     *string `json:"price_egp,omitempty"`
	MarketValue  *string `json:"market_value_egp,omitempty"`
	UnrealizedPL *string `json:"unrealized_pl_egp,omitempty"`
}

type Transaction struct {
	Date      string  `json:"date"`
	Symbol    string  `json:"symbol,omitempty"`
	Type      string  `json:"type"`
	Quantity  *string `json:"quantity,omitempty"`
	UnitPrice *string `json:"unit_price_egp,omitempty"`
	NetAmount *string `json:"net_amount_egp,omitempty"`
	Status    string  `json:"status"`
}

type Client interface {
	Status() Status
	Portfolio() (Portfolio, error)
	Holdings() ([]Holding, error)
	Transactions() ([]Transaction, error)
	ValidateTool(name string) error
}

type DisconnectedClient struct {
	mcpURL string
}

func NewDisconnectedClient(mcpURL string) *DisconnectedClient {
	if strings.TrimSpace(mcpURL) == "" {
		mcpURL = DefaultMCPURL
	}
	return &DisconnectedClient{mcpURL: mcpURL}
}

func (c *DisconnectedClient) Status() Status {
	return Status{
		Connected:       false,
		Mode:            "read_only",
		DiscoveryStatus: "phase0_complete_cimd_needed",
		Endpoint:        c.mcpURL,
		Issuer:          DefaultIssuer,
		RequiredScope:   ReadOnlyScope,
		ClientAuthMode:  "pkce_s256_cimd",
		GrantedScopes:   []string{},
		AllowlistedRead: AllowlistedToolNames(),
		Message:         "Phase 0 complete: 16 read-only tools allowlisted and OAuth scope trading:read verified. Host a CIMD metadata JSON URL on HTTPS and set TELDA_CLIENT_ID in .env to test sign-in.",
	}
}

func (c *DisconnectedClient) Portfolio() (Portfolio, error) {
	return Portfolio{}, ErrNotConnected
}

func (c *DisconnectedClient) Holdings() ([]Holding, error) {
	return nil, ErrNotConnected
}

func (c *DisconnectedClient) Transactions() ([]Transaction, error) {
	return nil, ErrNotConnected
}

func (c *DisconnectedClient) ValidateTool(name string) error {
	if !IsAllowedReadOnlyTool(name) {
		return ErrToolNotAllowed
	}
	return nil
}
