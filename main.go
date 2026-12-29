package main

import (
	"log"
	"net/http"
	"path/filepath"
	"time"

	"egx-market-dashboard/internal/config"
	"egx-market-dashboard/internal/market"
	"egx-market-dashboard/internal/private"
	"egx-market-dashboard/internal/providers/news"
	"egx-market-dashboard/internal/providers/telda"
	"egx-market-dashboard/internal/security"
	"egx-market-dashboard/internal/watchlist"
)

func main() {
	cfg, err := config.Load(".env")
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	dataDir := filepath.Dir(cfg.DatabaseURL)
	watchlistPath := filepath.Join(dataDir, "watchlist.json")
	wlStore, err := watchlist.NewStore(watchlistPath)
	if err != nil {
		log.Fatalf("Watchlist storage error: %v", err)
	}

	var teldaClient telda.Client
	var teldaConfigured bool
	if cfg.TeldaTokenEncryptionKey != "" {
		tokenPath := filepath.Join(dataDir, "telda_token.enc")
		tokStore, err := telda.NewEncryptedFileTokenStore(tokenPath, cfg.TeldaTokenEncryptionKey)
		if err != nil {
			log.Printf("Warning: Telda token store disabled: %v", err)
			teldaClient = telda.NewDisconnectedClient(cfg.TeldaMCPURL)
		} else {
			live := telda.NewLiveClient(cfg.TeldaMCPURL, cfg.TeldaClientID, tokStore, nil)
			teldaConfigured = live.Configured()
			teldaClient = live
		}
	} else {
		teldaClient = telda.NewDisconnectedClient(cfg.TeldaMCPURL)
	}

	marketProvider := market.NewDemoProvider()
	newsProvider := news.NewUnconfiguredProvider(cfg.NewsProvider)

	marketAPI := market.NewAPI(marketProvider, newsProvider)
	privateAPI := private.NewAPI(teldaClient, wlStore, cfg.AppDisableLogin)
	privateAPI.SetOAuthRedirectURI(cfg.AppBaseURL)

	mux := http.NewServeMux()

	// Legacy public endpoints (kept compatible with existing scripts)
	mux.HandleFunc("GET /api/health", marketAPI.Health)
	mux.HandleFunc("GET /api/market/summary", marketAPI.Summary)
	mux.HandleFunc("GET /api/stocks", marketAPI.Stocks)
	mux.HandleFunc("GET /api/sectors", marketAPI.Sectors)

	// Public v1 API
	mux.HandleFunc("GET /api/v1/health", marketAPI.Health)
	mux.HandleFunc("GET /api/v1/market/summary", marketAPI.V1MarketSummary)
	mux.HandleFunc("GET /api/v1/market/indices", marketAPI.V1MarketIndices)
	mux.HandleFunc("GET /api/v1/market/breadth", marketAPI.V1MarketBreadth)
	mux.HandleFunc("GET /api/v1/stocks", marketAPI.V1Stocks)
	mux.HandleFunc("GET /api/v1/stocks/{symbol}", marketAPI.V1StockDetail)
	mux.HandleFunc("GET /api/v1/stocks/{symbol}/prices", marketAPI.V1StockPrices)
	mux.HandleFunc("GET /api/v1/sectors", marketAPI.V1Sectors)
	mux.HandleFunc("GET /api/v1/heatmap", marketAPI.V1Heatmap)
	mux.HandleFunc("GET /api/v1/news", marketAPI.V1News)

	// Private v1 API & OAuth callback (strictly NoStore + local loopback access guard)
	loopbackOnly := config.IsLoopbackAddr(cfg.AppAddr)
	protect := func(h http.HandlerFunc) http.Handler {
		return security.NoStore(security.LocalAccessGuard(cfg.AppDisableLogin, loopbackOnly, h))
	}
	mux.Handle("GET /oauth/telda/callback", protect(privateAPI.TeldaCallback))
	mux.Handle("GET /api/v1/me", protect(privateAPI.Me))
	mux.Handle("GET /api/v1/private/portfolio", protect(privateAPI.Portfolio))
	mux.Handle("GET /api/v1/private/holdings", protect(privateAPI.Holdings))
	mux.Handle("GET /api/v1/private/watchlist", protect(privateAPI.WatchlistList))
	mux.Handle("POST /api/v1/private/watchlist", protect(privateAPI.WatchlistAdd))
	mux.Handle("DELETE /api/v1/private/watchlist/{symbol}", protect(privateAPI.WatchlistRemove))
	mux.Handle("GET /api/v1/private/transactions", protect(privateAPI.Transactions))
	mux.Handle("GET /api/v1/private/connections/telda", protect(privateAPI.TeldaStatus))
	mux.Handle("POST /api/v1/private/connections/telda/start", protect(privateAPI.TeldaStart))
	mux.Handle("POST /api/v1/private/connections/telda/disconnect", protect(privateAPI.TeldaDisconnect))

	// Static frontend assets
	mux.Handle("/", http.FileServer(http.Dir("web")))

	server := &http.Server{
		Addr:              cfg.AppAddr,
		Handler:           security.SecurityHeaders(requestLogger(mux)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      25 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("EGX Market Dashboard listening on http://%s (env=%s)", cfg.AppAddr, cfg.AppEnv)
	log.Printf("Market provider=%s news_provider=%s telda_cimd_configured=%t telda_connected=%t read_only=true",
		marketProvider.Name(), newsProvider.Name(), teldaConfigured, teldaClient.Status().Connected)
	log.Printf("Secrets status: session_secret=%s telda_enc_key=%s",
		security.Redact(cfg.AppSessionSecret), security.Redact(cfg.TeldaTokenEncryptionKey))
	log.Printf("Access mode: disable_login=%t loopback_only=%t", cfg.AppDisableLogin, loopbackOnly)
	log.Fatal(server.ListenAndServe())
}

// requestLogger logs minimal non-sensitive request metadata (never headers, cookies, or query params).
func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}
