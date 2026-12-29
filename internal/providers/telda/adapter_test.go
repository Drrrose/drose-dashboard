package telda

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"
)

func TestDisconnectedClientNeverFabricatesData(t *testing.T) {
	c := NewDisconnectedClient(DefaultMCPURL)
	st := c.Status()
	if st.Connected {
		t.Fatal("expected disconnected status")
	}
	if st.RequiredScope != "trading:read" {
		t.Fatalf("expected required scope trading:read, got %q", st.RequiredScope)
	}
	if len(st.AllowlistedRead) != 16 {
		t.Fatalf("expected 16 allowlisted read-only tools (7 public + 9 personal), got %d", len(st.AllowlistedRead))
	}
	if _, err := c.Portfolio(); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("expected ErrNotConnected from Portfolio, got %v", err)
	}
	if _, err := c.Holdings(); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("expected ErrNotConnected from Holdings, got %v", err)
	}
	if _, err := c.Transactions(); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("expected ErrNotConnected from Transactions, got %v", err)
	}
}

func TestToolAllowlistAllowsVerifiedReadOnlyAndBlocksWritesAndCards(t *testing.T) {
	c := NewDisconnectedClient("")

	allowed := []string{
		"search_securities", "get_security", "get_price_history",
		"get_top_movers", "get_market_status", "list_events", "list_news",
		"get_balance", "get_holdings", "get_portfolio_performance",
		"get_watchlists", "list_orders", "list_transactions",
		"list_price_alerts", "list_order_proposals", "get_order_proposal",
	}
	for _, name := range allowed {
		if err := c.ValidateTool(name); err != nil {
			t.Fatalf("expected %q to be allowlisted, got %v", name, err)
		}
	}

	blocked := []string{
		"",
		// UI cards
		"show_security", "show_portfolio", "show_holdings", "show_watchlist",
		// Account-settings writes
		"create_watchlist", "rename_watchlist", "delete_watchlist",
		"add_to_watchlist", "remove_from_watchlist", "reorder_watchlist", "reorder_watchlists",
		"create_price_alert", "cancel_price_alert",
		// Order-proposal writes
		"propose_stock_order", "propose_fund_order", "propose_ipo_subscription",
		"propose_rights_subscription", "update_order_proposal", "cancel_order_proposal",
	}
	for _, name := range blocked {
		if err := c.ValidateTool(name); !errors.Is(err, ErrToolNotAllowed) {
			t.Fatalf("expected ErrToolNotAllowed for %q, got %v", name, err)
		}
	}
}

func TestValidateReasonContract(t *testing.T) {
	if err := ValidateReason("Fetch latest public market quote"); err != nil {
		t.Fatalf("expected short reason to pass, got %v", err)
	}
	if err := ValidateReason("   "); !errors.Is(err, ErrInvalidReason) {
		t.Fatalf("expected empty reason to fail, got %v", err)
	}
	tooLong := "one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen"
	if err := ValidateReason(tooLong); !errors.Is(err, ErrInvalidReason) {
		t.Fatalf("expected 15-word reason to fail, got %v", err)
	}
}

func TestDecodeVerifiedPublicResponseShapes(t *testing.T) {
	var sec SecurityResponse
	rawSec := `{"symbol":"COMI","type":"stock","name":{"ar":"البنك التجاري الدولي","en":"CIB"},"description":{"ar":"","en":"Bank"},"price":{"currency":"EGP","value":"125.31"},"previous_close":{"currency":"EGP","value":"126.47"},"change_percent":-0.92,"last_trade_at":"2026-12-20T13:29:59+02:00"}`
	if err := json.Unmarshal([]byte(rawSec), &sec); err != nil {
		t.Fatalf("decode SecurityResponse: %v", err)
	}
	if sec.Symbol != "COMI" || sec.Price.Value != "125.31" || sec.Price.Currency != "EGP" {
		t.Fatalf("unexpected SecurityResponse: %+v", sec)
	}
	if sec.ChangePercent == nil || *sec.ChangePercent != -0.92 {
		t.Fatalf("expected change_percent -0.92, got %+v", sec.ChangePercent)
	}

	var status MarketStatusResponse
	rawStatus := `{"is_public_holiday":false,"last_trading_date":"2026-12-17","next_open_at":"2026-12-21T10:00:00+02:00","state":"open","state_changes_at":"2026-12-20T14:15:00+02:00"}`
	if err := json.Unmarshal([]byte(rawStatus), &status); err != nil {
		t.Fatalf("decode MarketStatusResponse: %v", err)
	}
	if status.State != "open" {
		t.Fatalf("expected open state, got %q", status.State)
	}

	var hist PriceHistoryResponse
	rawHist := `{"security":{"symbol":"COMI","name":{"ar":"","en":"CIB"}},"prices":[{"date":"2026-12-20","price":{"currency":"EGP","value":"125.31"},"live":true}]}`
	if err := json.Unmarshal([]byte(rawHist), &hist); err != nil {
		t.Fatalf("decode PriceHistoryResponse: %v", err)
	}
	if len(hist.Prices) != 1 || !hist.Prices[0].Live {
		t.Fatalf("expected live:true newest row, got %+v", hist.Prices)
	}
}

func TestBuildAuthorizeURLRequestsReadOnlyScopeOnly(t *testing.T) {
	pkce, err := NewPKCEPair()
	if err != nil {
		t.Fatalf("NewPKCEPair: %v", err)
	}
	authURL, err := BuildAuthorizeURL(
		"https://example.com/oauth-client.json",
		"http://127.0.0.1:8080/oauth/telda/callback",
		"state123",
		pkce.Challenge,
	)
	if err != nil {
		t.Fatalf("BuildAuthorizeURL: %v", err)
	}
	parsed, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("parse authURL: %v", err)
	}
	q := parsed.Query()
	if got := q.Get("scope"); got != "trading:read" {
		t.Fatalf("expected scope=trading:read, got %q", got)
	}
	if strings.Contains(authURL, "trading:write") {
		t.Fatal("authorize URL must never request trading:write")
	}
	if q.Get("code_challenge_method") != "S256" {
		t.Fatalf("expected S256 PKCE, got %q", q.Get("code_challenge_method"))
	}
	if _, err := BuildAuthorizeURL("http://insecure.local/client.json", "http://127.0.0.1:8080/cb", "s", "c"); !errors.Is(err, ErrInvalidClientID) {
		t.Fatalf("expected ErrInvalidClientID for http client_id, got %v", err)
	}
	if err := ValidateCallbackIssuer(DefaultIssuer); err != nil {
		t.Fatalf("expected valid issuer, got %v", err)
	}
	if err := ValidateCallbackIssuer("https://evil.example"); !errors.Is(err, ErrIssuerMismatch) {
		t.Fatalf("expected ErrIssuerMismatch, got %v", err)
	}
}
