package private

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"egx-market-dashboard/internal/http/response"
	"egx-market-dashboard/internal/providers/telda"
	"egx-market-dashboard/internal/watchlist"
)

// API serves private read-only personal routes and the local app-owned watchlist.
// All routes registered through this API must be wrapped in NoStore + access guard middleware.
type API struct {
	telda       telda.Client
	watchlist   *watchlist.Store
	localMode   bool
	redirectURI string
}

// NewAPI creates a new private API handler group.
func NewAPI(teldaClient telda.Client, wl *watchlist.Store, localMode bool) *API {
	return &API{
		telda:       teldaClient,
		watchlist:   wl,
		localMode:   localMode,
		redirectURI: "http://127.0.0.1:8080/oauth/telda/callback",
	}
}

// SetOAuthRedirectURI sets the loopback callback URL matching the hosted CIMD document.
func (a *API) SetOAuthRedirectURI(baseURL string) {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base != "" {
		a.redirectURI = base + "/oauth/telda/callback"
	}
}

func (a *API) meta(provider, freshness, notice string) response.Meta {
	return response.Meta{
		Provider:  provider,
		Currency:  "EGP",
		Freshness: freshness,
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
		Notice:    notice,
	}
}

// Me returns the active local owner context (without exposing credentials).
func (a *API) Me(w http.ResponseWriter, r *http.Request) {
	mode := "authenticated"
	if a.localMode {
		mode = "local_watch_only"
	}
	response.OK(w, map[string]any{
		"role":            "owner",
		"mode":            mode,
		"read_only":       true,
		"telda_connected": a.telda.Status().Connected,
	}, a.meta("app", "local", ""))
}

// Portfolio returns read-only Telda portfolio data or 503 when disconnected.
func (a *API) Portfolio(w http.ResponseWriter, r *http.Request) {
	p, err := a.telda.Portfolio()
	if errors.Is(err, telda.ErrNotConnected) {
		response.Error(w, http.StatusServiceUnavailable, "telda_not_connected", "Telda MCP is not connected yet. No portfolio data is fabricated.")
		return
	}
	if err != nil {
		response.Error(w, http.StatusBadGateway, "telda_unavailable", "Unable to retrieve portfolio data from Telda.")
		return
	}
	response.OK(w, p, a.meta("telda", "external", p.PricesNote))
}

// Holdings returns read-only Telda holdings or 503 when disconnected.
func (a *API) Holdings(w http.ResponseWriter, r *http.Request) {
	h, err := a.telda.Holdings()
	if errors.Is(err, telda.ErrNotConnected) {
		response.Error(w, http.StatusServiceUnavailable, "telda_not_connected", "Telda MCP is not connected yet. No holdings data is fabricated.")
		return
	}
	if err != nil {
		response.Error(w, http.StatusBadGateway, "telda_unavailable", "Unable to retrieve holdings from Telda.")
		return
	}
	response.OK(w, h, a.meta("telda", "external", ""))
}

// Transactions returns read-only Telda transaction history or 503 when disconnected.
func (a *API) Transactions(w http.ResponseWriter, r *http.Request) {
	tx, err := a.telda.Transactions()
	if errors.Is(err, telda.ErrNotConnected) {
		response.Error(w, http.StatusServiceUnavailable, "telda_not_connected", "Telda MCP is not connected yet. No transactions are fabricated.")
		return
	}
	if err != nil {
		response.Error(w, http.StatusBadGateway, "telda_unavailable", "Unable to retrieve transactions from Telda.")
		return
	}
	response.OK(w, tx, a.meta("telda", "external", ""))
}

// WatchlistList returns entries from the app-owned local watchlist.
func (a *API) WatchlistList(w http.ResponseWriter, r *http.Request) {
	items := a.watchlist.List()
	response.OK(w, items, a.meta("app_watchlist", "local", "App-owned local watchlist (separate from any Telda watchlist)."))
}

// WatchlistAdd adds or updates a symbol in the app-owned local watchlist.
func (a *API) WatchlistAdd(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Symbol string `json:"symbol"`
		Note   string `json:"note"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "Expected JSON body with a valid symbol")
		return
	}
	it, err := a.watchlist.Add(body.Symbol, body.Note)
	if errors.Is(err, watchlist.ErrInvalidSymbol) {
		response.Error(w, http.StatusBadRequest, "invalid_symbol", "Symbol must contain 1–16 characters (A–Z, 0–9, ., _, -)")
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "storage_error", "Failed to save watchlist entry")
		return
	}
	response.JSON(w, http.StatusCreated, response.Envelope{
		Data: it,
		Meta: a.meta("app_watchlist", "local", "Saved to local app-owned watchlist."),
	})
}

// WatchlistRemove removes a symbol from the app-owned local watchlist.
func (a *API) WatchlistRemove(w http.ResponseWriter, r *http.Request) {
	symbol := r.PathValue("symbol")
	removed, err := a.watchlist.Remove(symbol)
	if errors.Is(err, watchlist.ErrInvalidSymbol) {
		response.Error(w, http.StatusBadRequest, "invalid_symbol", "Invalid stock symbol")
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "storage_error", "Failed to update watchlist")
		return
	}
	if !removed {
		response.Error(w, http.StatusNotFound, "not_found", "Symbol is not in the watchlist")
		return
	}
	response.OK(w, map[string]any{"removed": true, "symbol": symbol}, a.meta("app_watchlist", "local", ""))
}

// TeldaStatus returns safe connection status metadata with no credentials.
func (a *API) TeldaStatus(w http.ResponseWriter, r *http.Request) {
	st := a.telda.Status()
	fresh := "disconnected"
	if st.Connected {
		fresh = "connected"
	}
	response.OK(w, st, a.meta("telda", fresh, st.Message))
}

// TeldaStart initiates PKCE S256 OAuth requesting strictly trading:read when
// a LiveClient with an HTTPS CIMD TELDA_CLIENT_ID is configured.
func (a *API) TeldaStart(w http.ResponseWriter, r *http.Request) {
	live, ok := a.telda.(*telda.LiveClient)
	if !ok {
		response.Error(w, http.StatusNotImplemented, "discovery_required", "Telda authorization client is not enabled in this runtime.")
		return
	}
	authURL, err := live.StartAuth(a.redirectURI)
	if errors.Is(err, telda.ErrClientIDNotConfigured) {
		response.Error(w, http.StatusBadRequest, "client_id_missing", "Host docs/telda-oauth-client.example.json on HTTPS and set TELDA_CLIENT_ID in .env first.")
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "oauth_start_failed", "Failed to prepare Telda read-only authorization URL.")
		return
	}
	response.OK(w, map[string]any{
		"authorize_url": authURL,
		"redirect_uri":  a.redirectURI,
		"scope":         telda.ReadOnlyScope,
	}, a.meta("telda", "oauth_pending", "Approve read-only (trading:read) access inside the Telda app."))
}

// TeldaCallback completes PKCE code exchange, validates state & iss, and redirects back to the UI.
func (a *API) TeldaCallback(w http.ResponseWriter, r *http.Request) {
	live, ok := a.telda.(*telda.LiveClient)
	if !ok {
		response.Error(w, http.StatusNotImplemented, "discovery_required", "Telda authorization client is not enabled.")
		return
	}
	q := r.URL.Query()
	if errParam := strings.TrimSpace(q.Get("error")); errParam != "" {
		http.Redirect(w, r, "/#connections?telda_error="+url.QueryEscape(errParam), http.StatusSeeOther)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	if err := live.CompleteAuth(ctx, q.Get("code"), q.Get("state"), q.Get("iss")); err != nil {
		code := "oauth_failed"
		switch {
		case errors.Is(err, telda.ErrInvalidOAuthState):
			code = "invalid_state"
		case errors.Is(err, telda.ErrIssuerMismatch):
			code = "issuer_mismatch"
		case errors.Is(err, telda.ErrUnexpectedWriteScope):
			code = "write_scope_rejected"
		}
		http.Redirect(w, r, "/#connections?telda_error="+code, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/#connections?telda=connected", http.StatusSeeOther)
}

// TeldaDisconnect revokes and deletes stored Telda tokens.
func (a *API) TeldaDisconnect(w http.ResponseWriter, r *http.Request) {
	if live, ok := a.telda.(*telda.LiveClient); ok {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		if err := live.Disconnect(ctx); err != nil {
			response.Error(w, http.StatusInternalServerError, "disconnect_failed", "Failed to clear stored Telda token.")
			return
		}
	}
	response.OK(w, map[string]any{"disconnected": true}, a.meta("telda", "disconnected", "Stored Telda tokens cleared."))
}
