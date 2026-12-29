package telda

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEncryptedFileTokenStoreRoundTripAndCorrupt(t *testing.T) {
	keyHex := strings.Repeat("ab", 32)
	path := filepath.Join(t.TempDir(), "telda_token.enc")
	store, err := NewEncryptedFileTokenStore(path, keyHex)
	if err != nil {
		t.Fatalf("NewEncryptedFileTokenStore: %v", err)
	}

	orig := TokenSet{
		AccessToken:  "access-secret-123",
		RefreshToken: "refresh-secret-456",
		TokenType:    "Bearer",
		Scope:        "trading:read",
		ExpiresAt:    time.Now().UTC().Add(time.Hour).Truncate(time.Second),
	}
	if err := store.Save(orig); err != nil {
		t.Fatalf("Save: %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if strings.Contains(string(raw), "access-secret-123") {
		t.Fatal("token file must be encrypted, found plaintext access token")
	}

	got, ok, err := store.Load()
	if err != nil || !ok {
		t.Fatalf("Load: ok=%v err=%v", ok, err)
	}
	if got.AccessToken != orig.AccessToken || got.Scope != orig.Scope {
		t.Fatalf("unexpected token round-trip: %+v", got)
	}

	if err := os.WriteFile(path, []byte("corrupted-bytes"), 0o600); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}
	if _, _, err := store.Load(); !errors.Is(err, ErrCorruptTokenFile) {
		t.Fatalf("expected ErrCorruptTokenFile, got %v", err)
	}

	if err := store.Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if _, ok, err := store.Load(); err != nil || ok {
		t.Fatalf("expected empty store after Clear, ok=%v err=%v", ok, err)
	}
}

func TestOAuthExchangeRejectsWriteScope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok","scope":"trading:read trading:write","expires_in":3600}`))
	}))
	defer srv.Close()

	oauth := NewOAuthClient(srv.URL, srv.URL)
	_, err := oauth.ExchangeCode(context.Background(), "https://example.com/client.json", "http://127.0.0.1:8080/cb", "code", "verifier")
	if !errors.Is(err, ErrUnexpectedWriteScope) {
		t.Fatalf("expected ErrUnexpectedWriteScope, got %v", err)
	}
}

func TestLiveClientCallToolSSEAndGuards(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var req rpcRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Mcp-Session-Id", "sess-1")
		if req.Method == "notifications/initialized" {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		if req.Method == "initialize" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-06-18"}}`))
			return
		}
		// Return SSE frame for tools/call
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("event: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":2,\"result\":{\"structuredContent\":{\"is_public_holiday\":false,\"last_trading_date\":\"2026-12-17\",\"next_open_at\":\"2026-12-21T10:00:00+02:00\",\"state\":\"open\",\"state_changes_at\":\"2026-12-20T14:15:00+02:00\"}}}\n\n"))
	}))
	defer srv.Close()

	keyHex := strings.Repeat("cd", 32)
	store, err := NewEncryptedFileTokenStore(filepath.Join(t.TempDir(), "tok.enc"), keyHex)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	if err := store.Save(TokenSet{
		AccessToken: "test-token",
		Scope:       "trading:read",
		ExpiresAt:   time.Now().UTC().Add(time.Hour),
	}); err != nil {
		t.Fatalf("save token: %v", err)
	}

	client := NewLiveClient(srv.URL, "https://example.com/client.json", store, NewOAuthClient(srv.URL, srv.URL))

	// Blocked write tool must never hit server
	if err := client.CallTool(context.Background(), "propose_stock_order", "Should fail immediately", nil, nil); !errors.Is(err, ErrToolNotAllowed) {
		t.Fatalf("expected ErrToolNotAllowed, got %v", err)
	}

	// Verified read tool over SSE succeeds
	st, err := client.MarketStatus(context.Background())
	if err != nil {
		t.Fatalf("MarketStatus: %v", err)
	}
	if st.State != "open" {
		t.Fatalf("expected open, got %q", st.State)
	}

	// Disconnect clears stored token
	if err := client.Disconnect(context.Background()); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}
	if client.Status().Connected {
		t.Fatal("expected disconnected after Disconnect")
	}
}
