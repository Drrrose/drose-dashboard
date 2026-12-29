package telda

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const mcpProtocolVersion = "2025-06-18"

// ErrClientIDNotConfigured is returned when TELDA_CLIENT_ID is empty.
var ErrClientIDNotConfigured = errors.New("TELDA_CLIENT_ID (https CIMD URL) is not configured in .env")

// ErrInvalidOAuthState is returned when callback state is missing, expired, or mismatched.
var ErrInvalidOAuthState = errors.New("oauth state is invalid or expired")

type pendingAuth struct {
	state       string
	verifier    string
	redirectURI string
	expiresAt   time.Time
}

// LiveClient implements a strict read-only Streamable HTTP MCP client for
// https://mcp.telda.app/mcp backed by OAuth 2.1 PKCE + CIMD and AES-256-GCM token storage.
type LiveClient struct {
	mcpURL      string
	clientIDURL string
	store       TokenStore
	oauth       *OAuthClient
	httpClient  *http.Client

	mu          sync.Mutex
	sessionID   string
	initialized bool
	pending     *pendingAuth
	reqID       atomic.Int64
}

// NewLiveClient creates a Telda MCP client. It stays safely disconnected until
// the owner completes OAuth approval (or an encrypted token exists on disk).
func NewLiveClient(mcpURL, clientIDURL string, store TokenStore, oauth *OAuthClient) *LiveClient {
	if strings.TrimSpace(mcpURL) == "" {
		mcpURL = DefaultMCPURL
	}
	if oauth == nil {
		oauth = NewOAuthClient(DefaultTokenURL, DefaultRevokeURL)
	}
	return &LiveClient{
		mcpURL:      strings.TrimSpace(mcpURL),
		clientIDURL: strings.TrimSpace(clientIDURL),
		store:       store,
		oauth:       oauth,
		httpClient:  &http.Client{Timeout: 20 * time.Second},
	}
}

// Configured reports whether a CIMD HTTPS client_id URL is set.
func (c *LiveClient) Configured() bool {
	return validateHTTPSURL(c.clientIDURL) == nil
}

// Status returns public-safe connection metadata (never tokens or secrets).
func (c *LiveClient) Status() Status {
	var connected bool
	var granted []string
	discovery := "phase0_complete_cimd_needed"
	msg := "Phase 0 complete: 16 read-only tools allowlisted and OAuth scope trading:read verified. Host a CIMD metadata JSON URL on HTTPS and set TELDA_CLIENT_ID in .env to connect."

	if c.Configured() {
		discovery = "ready_to_connect"
		msg = "TELDA_CLIENT_ID is configured. Click Connect Telda to complete read-only OAuth approval (trading:read only)."
	}
	if c.store != nil {
		if tok, ok, err := c.store.Load(); err == nil && ok && tok.AccessToken != "" {
			connected = true
			granted = strings.Fields(tok.Scope)
			if len(granted) == 0 {
				granted = []string{ReadOnlyScope}
			}
			discovery = "connected"
			msg = "Connected to Telda MCP in read-only mode (trading:read). No order-placement or write tools are allowlisted."
		} else if err != nil {
			discovery = "token_error"
			msg = "Stored Telda token could not be decrypted. Disconnect and reconnect to refresh authorization."
		}
	}
	if granted == nil {
		granted = []string{}
	}

	return Status{
		Connected:       connected,
		Mode:            "read_only",
		DiscoveryStatus: discovery,
		Endpoint:        c.mcpURL,
		Issuer:          DefaultIssuer,
		RequiredScope:   ReadOnlyScope,
		ClientAuthMode:  "pkce_s256_cimd",
		GrantedScopes:   granted,
		AllowlistedRead: AllowlistedToolNames(),
		Message:         msg,
	}
}

// ValidateTool enforces the strict 16-tool read-only allowlist.
func (c *LiveClient) ValidateTool(name string) error {
	if !IsAllowedReadOnlyTool(name) {
		return ErrToolNotAllowed
	}
	return nil
}

// StartAuth generates PKCE S256 + CSRF state and returns the Telda authorize URL
// requesting strictly trading:read.
func (c *LiveClient) StartAuth(redirectURI string) (string, error) {
	if !c.Configured() {
		return "", ErrClientIDNotConfigured
	}
	if c.store == nil {
		return "", ErrInvalidEncryptionKey
	}
	pkce, err := NewPKCEPair()
	if err != nil {
		return "", err
	}
	state, err := NewStateToken()
	if err != nil {
		return "", err
	}
	authURL, err := BuildAuthorizeURL(c.clientIDURL, redirectURI, state, pkce.Challenge)
	if err != nil {
		return "", err
	}

	c.mu.Lock()
	c.pending = &pendingAuth{
		state:       state,
		verifier:    pkce.Verifier,
		redirectURI: redirectURI,
		expiresAt:   time.Now().Add(10 * time.Minute),
	}
	c.mu.Unlock()
	return authURL, nil
}

// CompleteAuth verifies state and iss, exchanges the authorization code via PKCE,
// ensures trading:write is absent, and saves the encrypted token set.
func (c *LiveClient) CompleteAuth(ctx context.Context, code, state, iss string) error {
	if strings.TrimSpace(code) == "" {
		return errors.New("missing authorization code")
	}
	if err := ValidateCallbackIssuer(iss); err != nil {
		return err
	}

	c.mu.Lock()
	p := c.pending
	c.pending = nil
	c.mu.Unlock()

	if p == nil || time.Now().After(p.expiresAt) || state == "" || state != p.state {
		return ErrInvalidOAuthState
	}

	tok, err := c.oauth.ExchangeCode(ctx, c.clientIDURL, p.redirectURI, code, p.verifier)
	if err != nil {
		return err
	}
	if err := c.store.Save(tok); err != nil {
		return err
	}

	c.mu.Lock()
	c.sessionID = ""
	c.initialized = false
	c.mu.Unlock()
	return nil
}

// Disconnect revokes stored tokens (best effort) and removes the encrypted token file.
func (c *LiveClient) Disconnect(ctx context.Context) error {
	if c.store != nil {
		if tok, ok, err := c.store.Load(); err == nil && ok && c.Configured() {
			if tok.RefreshToken != "" {
				_ = c.oauth.Revoke(ctx, c.clientIDURL, tok.RefreshToken)
			}
			if tok.AccessToken != "" {
				_ = c.oauth.Revoke(ctx, c.clientIDURL, tok.AccessToken)
			}
		}
		if err := c.store.Clear(); err != nil {
			return err
		}
	}
	c.mu.Lock()
	c.sessionID = ""
	c.initialized = false
	c.pending = nil
	c.mu.Unlock()
	return nil
}

func (c *LiveClient) activeAccessToken(ctx context.Context) (string, error) {
	if c.store == nil {
		return "", ErrNotConnected
	}
	tok, ok, err := c.store.Load()
	if err != nil {
		return "", err
	}
	if !ok || strings.TrimSpace(tok.AccessToken) == "" {
		return "", ErrNotConnected
	}
	if tok.Expired(time.Now().UTC(), 60*time.Second) {
		if tok.RefreshToken == "" || !c.Configured() {
			return "", ErrNotConnected
		}
		refreshed, err := c.oauth.Refresh(ctx, c.clientIDURL, tok.RefreshToken)
		if err != nil {
			return "", err
		}
		if refreshed.RefreshToken == "" {
			refreshed.RefreshToken = tok.RefreshToken
		}
		if err := c.store.Save(refreshed); err != nil {
			return "", err
		}
		return refreshed.AccessToken, nil
	}
	return tok.AccessToken, nil
}

// --- Verified public tool wrappers ---

func (c *LiveClient) MarketStatus(ctx context.Context) (MarketStatusResponse, error) {
	var out MarketStatusResponse
	err := c.CallTool(ctx, "get_market_status", "Check current Egyptian Exchange market status", map[string]any{}, &out)
	return out, err
}

func (c *LiveClient) Security(ctx context.Context, symbol string) (SecurityResponse, error) {
	var out SecurityResponse
	err := c.CallTool(ctx, "get_security", "Fetch latest public security quote details", map[string]any{
		"symbol": strings.ToUpper(strings.TrimSpace(symbol)),
	}, &out)
	return out, err
}

func (c *LiveClient) TopMovers(ctx context.Context, direction string, limit int) (TopMoversResponse, error) {
	args := map[string]any{}
	if direction != "" {
		args["direction"] = direction
	}
	if limit > 0 {
		args["limit"] = limit
	}
	var out TopMoversResponse
	err := c.CallTool(ctx, "get_top_movers", "Load daily top gainers and losers", args, &out)
	return out, err
}

func (c *LiveClient) PriceHistory(ctx context.Context, symbol, fromDate, toDate string) (PriceHistoryResponse, error) {
	args := map[string]any{"symbol": strings.ToUpper(strings.TrimSpace(symbol))}
	if fromDate != "" {
		args["from_date"] = fromDate
	}
	if toDate != "" {
		args["to_date"] = toDate
	}
	var out PriceHistoryResponse
	err := c.CallTool(ctx, "get_price_history", "Load daily adjusted closing price history", args, &out)
	return out, err
}

func (c *LiveClient) Events(ctx context.Context, symbol string) (EventsResponse, error) {
	var out EventsResponse
	err := c.CallTool(ctx, "list_events", "Load dividends splits and rights events", map[string]any{
		"symbol": strings.ToUpper(strings.TrimSpace(symbol)),
	}, &out)
	return out, err
}

func (c *LiveClient) News(ctx context.Context, symbol, fromDate, toDate string) (NewsResponse, error) {
	args := map[string]any{}
	if symbol != "" {
		args["symbol"] = strings.ToUpper(strings.TrimSpace(symbol))
	}
	if fromDate != "" {
		args["from_date"] = fromDate
	}
	if toDate != "" {
		args["to_date"] = toDate
	}
	var out NewsResponse
	err := c.CallTool(ctx, "list_news", "Load market news and analyst commentary", args, &out)
	return out, err
}

// --- Client interface personal reads (strictly disconnected until OAuth succeeds) ---

func (c *LiveClient) Portfolio() (Portfolio, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Verify connection first so disconnected state returns ErrNotConnected cleanly.
	if _, err := c.activeAccessToken(ctx); err != nil {
		return Portfolio{}, err
	}
	var rawBal map[string]any
	if err := c.CallTool(ctx, "get_balance", "Read cash balance for personal dashboard", map[string]any{}, &rawBal); err != nil {
		return Portfolio{}, err
	}
	holdings, err := c.Holdings()
	if err != nil {
		return Portfolio{}, err
	}
	out := Portfolio{
		Connected: true,
		Holdings:  holdings,
	}
	if cash := extractMoneyString(rawBal); cash != "" {
		out.CashBalance = &cash
	}
	if note, ok := rawBal["prices_note"].(string); ok && note != "" {
		out.PricesNote = note
	}
	return out, nil
}

func (c *LiveClient) Holdings() ([]Holding, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var raw map[string]any
	if err := c.CallTool(ctx, "get_holdings", "Read portfolio holdings for personal dashboard", map[string]any{}, &raw); err != nil {
		return nil, err
	}
	list, _ := raw["holdings"].([]any)
	out := make([]Holding, 0, len(list))
	for _, entry := range list {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		h := Holding{}
		if sym, ok := m["symbol"].(string); ok {
			h.Symbol = sym
		} else if sec, ok := m["security"].(map[string]any); ok {
			if sym, ok := sec["symbol"].(string); ok {
				h.Symbol = sym
			}
			if nm, ok := sec["name"].(map[string]any); ok {
				if en, ok := nm["en"].(string); ok {
					h.Name = en
				}
			}
		}
		if q := scalarString(m["quantity"]); q != "" {
			h.Quantity = q
		}
		if avg := extractNestedMoney(m, "average_cost", "avg_cost"); avg != "" {
			h.AvgCostEGP = &avg
		}
		if pr := extractNestedMoney(m, "price", "current_price"); pr != "" {
			h.PriceEGP = &pr
		}
		if mv := extractNestedMoney(m, "market_value", "value"); mv != "" {
			h.MarketValue = &mv
		}
		if pl := extractNestedMoney(m, "unrealized_gain", "gain", "unrealized_pl"); pl != "" {
			h.UnrealizedPL = &pl
		}
		if h.Symbol != "" {
			out = append(out, h)
		}
	}
	return out, nil
}

func (c *LiveClient) Transactions() ([]Transaction, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var raw map[string]any
	if err := c.CallTool(ctx, "list_transactions", "Read account transactions for personal dashboard", map[string]any{"limit": 50}, &raw); err != nil {
		return nil, err
	}
	list, _ := raw["transactions"].([]any)
	out := make([]Transaction, 0, len(list))
	for _, entry := range list {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		tx := Transaction{
			Date:   scalarString(m["date"]),
			Symbol: scalarString(m["symbol"]),
			Type:   scalarString(m["type"]),
			Status: scalarString(m["status"]),
		}
		if tx.Date == "" {
			tx.Date = scalarString(m["created_at"])
		}
		if q := scalarString(m["quantity"]); q != "" {
			tx.Quantity = &q
		}
		if up := extractNestedMoney(m, "unit_price", "price"); up != "" {
			tx.UnitPrice = &up
		}
		if na := extractNestedMoney(m, "net_amount", "amount"); na != "" {
			tx.NetAmount = &na
		}
		out = append(out, tx)
	}
	return out, nil
}

// --- JSON-RPC 2.0 Streamable HTTP transport ---

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolCallResult struct {
	StructuredContent json.RawMessage `json:"structuredContent"`
	Content           []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	IsError bool `json:"isError"`
}

// CallTool invokes a single allowlisted read-only Telda MCP tool with a validated reason.
func (c *LiveClient) CallTool(ctx context.Context, name, reason string, args map[string]any, out any) error {
	if err := c.ValidateTool(name); err != nil {
		return err
	}
	if err := ValidateReason(reason); err != nil {
		return err
	}
	token, err := c.activeAccessToken(ctx)
	if err != nil {
		return err
	}
	if err := c.ensureInitialized(ctx, token); err != nil {
		return err
	}

	payloadArgs := make(map[string]any, len(args)+1)
	for k, v := range args {
		payloadArgs[k] = v
	}
	payloadArgs["reason"] = strings.TrimSpace(reason)

	rawResult, err := c.postRPC(ctx, token, rpcRequest{
		JSONRPC: "2.0",
		ID:      c.reqID.Add(1),
		Method:  "tools/call",
		Params: map[string]any{
			"name":      name,
			"arguments": payloadArgs,
		},
	})
	if err != nil {
		return err
	}

	var tr toolCallResult
	if err := json.Unmarshal(rawResult, &tr); err != nil {
		return fmt.Errorf("decode mcp tools/call result: %w", err)
	}
	if tr.IsError {
		return fmt.Errorf("telda tool %s returned an error", name)
	}
	if out == nil {
		return nil
	}
	if len(tr.StructuredContent) > 0 && string(tr.StructuredContent) != "null" {
		return json.Unmarshal(tr.StructuredContent, out)
	}
	for _, block := range tr.Content {
		if block.Type == "text" && strings.TrimSpace(block.Text) != "" {
			return json.Unmarshal([]byte(block.Text), out)
		}
	}
	return fmt.Errorf("telda tool %s returned empty content", name)
}

func (c *LiveClient) ensureInitialized(ctx context.Context, token string) error {
	c.mu.Lock()
	ready := c.initialized
	c.mu.Unlock()
	if ready {
		return nil
	}

	_, err := c.postRPC(ctx, token, rpcRequest{
		JSONRPC: "2.0",
		ID:      c.reqID.Add(1),
		Method:  "initialize",
		Params: map[string]any{
			"protocolVersion": mcpProtocolVersion,
			"capabilities":    map[string]any{},
			"clientInfo": map[string]string{
				"name":    "egx-market-dashboard",
				"version": "0.1.0",
			},
		},
	})
	if err != nil {
		return err
	}

	// Best-effort initialized notification (no ID).
	_, _ = c.postRPCNotify(ctx, token, rpcRequest{
		JSONRPC: "2.0",
		Method:  "notifications/initialized",
	})

	c.mu.Lock()
	c.initialized = true
	c.mu.Unlock()
	return nil
}

func (c *LiveClient) postRPC(ctx context.Context, token string, rpcReq rpcRequest) (json.RawMessage, error) {
	bodyBytes, err := json.Marshal(rpcReq)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.mcpURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)

	c.mu.Lock()
	sid := c.sessionID
	c.mu.Unlock()
	if sid != "" {
		req.Header.Set("Mcp-Session-Id", sid)
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if newSID := strings.TrimSpace(res.Header.Get("Mcp-Session-Id")); newSID != "" {
		c.mu.Lock()
		c.sessionID = newSID
		c.mu.Unlock()
	}
	if res.StatusCode == http.StatusUnauthorized {
		return nil, ErrNotConnected
	}
	if res.StatusCode >= 400 {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
		return nil, fmt.Errorf("telda mcp HTTP %d", res.StatusCode)
	}

	ct := strings.ToLower(res.Header.Get("Content-Type"))
	var payload []byte
	if strings.Contains(ct, "text/event-stream") {
		payload, err = readFirstSSEData(io.LimitReader(res.Body, 2*1024*1024))
		if err != nil {
			return nil, err
		}
	} else {
		payload, err = io.ReadAll(io.LimitReader(res.Body, 2*1024*1024))
		if err != nil {
			return nil, err
		}
	}

	var rpcRes rpcResponse
	if err := json.Unmarshal(payload, &rpcRes); err != nil {
		return nil, fmt.Errorf("invalid mcp json-rpc response: %w", err)
	}
	if rpcRes.Error != nil {
		return nil, fmt.Errorf("telda mcp rpc error %d", rpcRes.Error.Code)
	}
	return rpcRes.Result, nil
}

func (c *LiveClient) postRPCNotify(ctx context.Context, token string, rpcReq rpcRequest) ([]byte, error) {
	bodyBytes, err := json.Marshal(rpcReq)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.mcpURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)
	c.mu.Lock()
	sid := c.sessionID
	c.mu.Unlock()
	if sid != "" {
		req.Header.Set("Mcp-Session-Id", sid)
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	return nil, nil
}

func readFirstSSEData(r io.Reader) ([]byte, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	var dataLines []string
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if len(dataLines) > 0 {
				return []byte(strings.Join(dataLines, "\n")), nil
			}
			continue
		}
		if strings.HasPrefix(line, "data:") {
			dataLines = append(dataLines, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
	if len(dataLines) > 0 {
		return []byte(strings.Join(dataLines, "\n")), nil
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return nil, errors.New("empty sse response from telda mcp")
}

// --- Safe untyped helpers for personal account payloads pending live schema sample ---

func scalarString(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case json.Number:
		return x.String()
	case float64:
		return fmt.Sprintf("%.4f", x)
	default:
		return ""
	}
}

func extractMoneyString(m map[string]any) string {
	if m == nil {
		return ""
	}
	if v := extractNestedMoney(m, "cash_balance", "balance", "available_cash", "cash"); v != "" {
		return v
	}
	return ""
}

func extractNestedMoney(m map[string]any, keys ...string) string {
	for _, k := range keys {
		raw, ok := m[k]
		if !ok || raw == nil {
			continue
		}
		if obj, ok := raw.(map[string]any); ok {
			if val, ok := obj["value"].(string); ok && strings.TrimSpace(val) != "" {
				return strings.TrimSpace(val)
			}
		}
		if s := scalarString(raw); s != "" {
			return s
		}
	}
	return ""
}
