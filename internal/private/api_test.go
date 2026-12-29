package private

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"egx-market-dashboard/internal/providers/telda"
	"egx-market-dashboard/internal/watchlist"
)

func TestPrivatePortfolioDisconnectedAndWatchlistCRUD(t *testing.T) {
	wl, err := watchlist.NewStore(filepath.Join(t.TempDir(), "wl.json"))
	if err != nil {
		t.Fatalf("watchlist store: %v", err)
	}
	api := NewAPI(telda.NewDisconnectedClient("https://mcp.telda.app/mcp"), wl, true)

	// Disconnected Telda must return 503 with no fake portfolio data
	rec := httptest.NewRecorder()
	api.Portfolio(rec, httptest.NewRequest(http.MethodGet, "/api/v1/private/portfolio", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 for disconnected portfolio, got %d", rec.Code)
	}

	// Telda start remains disabled until Phase 0 discovery completes
	recStart := httptest.NewRecorder()
	api.TeldaStart(recStart, httptest.NewRequest(http.MethodPost, "/api/v1/private/connections/telda/start", nil))
	if recStart.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501 for unverified Telda start, got %d", recStart.Code)
	}

	// LiveClient without TELDA_CLIENT_ID returns 400 client_id_missing
	live := telda.NewLiveClient(telda.DefaultMCPURL, "", nil, nil)
	liveAPI := NewAPI(live, wl, true)
	recMissing := httptest.NewRecorder()
	liveAPI.TeldaStart(recMissing, httptest.NewRequest(http.MethodPost, "/api/v1/private/connections/telda/start", nil))
	if recMissing.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when TELDA_CLIENT_ID is empty, got %d", recMissing.Code)
	}

	// Watchlist add
	recAdd := httptest.NewRecorder()
	reqAdd := httptest.NewRequest(http.MethodPost, "/api/v1/private/watchlist", bytes.NewBufferString(`{"symbol":"COMI","note":"Bank"}`))
	api.WatchlistAdd(recAdd, reqAdd)
	if recAdd.Code != http.StatusCreated {
		t.Fatalf("expected 201 adding watchlist item, got %d (%s)", recAdd.Code, recAdd.Body.String())
	}
}
