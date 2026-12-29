# AGENT.md — EGX Market & Personal Telda Dashboard

This file captures the **full goal, architecture, decisions, security boundaries, and verified integration facts** agreed upon for this repository. Read this before making changes.

---

## 1. Source of Truth & Scope

- **Primary spec:** [APP.md](APP.md) supersedes [docs/GOAL.md](docs/GOAL.md).
  - `docs/GOAL.md` described an older public-only prototype that prohibited personal Telda data.
  - **Agreed direction:** Build a **personal, read-only ("watch only")** hybrid dashboard combining EGX market monitoring with the owner's authorized **Telda Invest** account data.
- **Universe decision:** Relying on the stocks (and funds) covered by **Telda MCP** is acceptable for this personal app. Do not invent missing market data.
- **Access & deployment model:**
  - Personal local-first use bound strictly to **`127.0.0.1:8080`**.
  - `APP_DISABLE_LOGIN=true` is allowed **only** on loopback addresses (`127.0.0.1`, `localhost`, `[::1]`). `internal/config` enforces this invariant and refuses to start otherwise.
  - If ever exposed to a LAN or public URL, **read-only is not public**: disable `APP_DISABLE_LOGIN` or place behind HTTPS + VPN / identity-aware access gateway.
- **Strict read-only rule:** No order placement, no order proposals, no watchlist writes, no price alert writes, no money movement.

---

## 2. Tech Stack & Conventions

- **Backend:** Go `1.22+` **standard library only** (zero external runtime dependencies, no Docker, no CGo/SQLite driver required yet).
- **Frontend:** Vanilla HTML/CSS/JavaScript served from `web/` (no React/Vue/Node build step, no external font CDNs — CSP enforces `style-src 'self'` and `font-src 'self'`).
- **Config:** Local `.env` file loaded without overriding process env vars. `.env` is gitignored; `.env.example` contains placeholders only.
- **Storage (zero-dep phase):** Atomic JSON files under `./data/` (gitignored), starting with `./data/watchlist.json` and encrypted Telda token storage `./data/telda_token.enc`.
- **API contract:** Versioned `/api/v1/*` routes using `{data, meta}` success envelopes and `{error: {code, message}}` error bodies. Legacy `/api/*` market routes remain compatible.

---

## 3. Verified Telda MCP & OAuth 2.1 Facts (Inspected 2026-12-20)

Full details live in [docs/TELDA-INTEGRATION.md](docs/TELDA-INTEGRATION.md).

### OAuth 2.1 (from `https://mcp.telda.app/.well-known/oauth-protected-resource` & `https://auth.telda.app/.well-known/oauth-authorization-server`)
- **MCP Endpoint:** `https://mcp.telda.app/mcp` (Streamable HTTP)
- **Issuer:** `https://auth.telda.app`
- **Authorize:** `https://auth.telda.app/authorize`
- **Token:** `https://auth.telda.app/token`
- **Revoke:** `https://auth.telda.app/revoke`
- **Supported scopes:** `trading:read`, `trading:write` -> **ALWAYS request `trading:read` ONLY.**
- **Grants:** `authorization_code`, `refresh_token`
- **PKCE:** `S256` required; public client (`token_endpoint_auth_methods_supported: ["none"]`).
- **Issuer check:** `authorization_response_iss_parameter_supported: true` -> validate `iss=https://auth.telda.app` on callback.
- **Client registration:** **NO `registration_endpoint` (no RFC 7591 DCR).** Uses **`client_id_metadata_document_supported: true` (CIMD)** — `client_id` must be an **HTTPS URL** hosting a public JSON Client ID Metadata Document (e.g., GitHub Pages).
  - *Open verification item:* confirm on a real sign-in whether `auth.telda.app` accepts arbitrary HTTPS CIMD hosts or restricts them to an allowlist (Claude/ChatGPT).

### MCP Tool Inventory (35 total)
- **Global rules:** every tool schema has `additionalProperties: false` and requires `reason` (English string, **1–14 words**, no names, IDs, or amounts).
- **Allowlisted Public Read-Only (7):** `search_securities`, `get_security`, `get_price_history`, `get_top_movers`, `get_market_status`, `list_events`, `list_news`.
- **Allowlisted Personal Read-Only (9, private `NoStore` routes only):** `get_balance`, `get_holdings`, `get_portfolio_performance`, `get_watchlists`, `list_orders`, `list_transactions`, `list_price_alerts`, `list_order_proposals`, `get_order_proposal`.
- **Excluded UI Cards (4, `[third_party_mcp_app]`):** `show_security`, `show_portfolio`, `show_holdings`, `show_watchlist`.
- **Permanently Blocked Write Tools (15):**
  - Account settings (9): `create_watchlist`, `rename_watchlist`, `delete_watchlist`, `add_to_watchlist`, `remove_from_watchlist`, `reorder_watchlist`, `reorder_watchlists`, `create_price_alert`, `cancel_price_alert`.
  - Order proposals (6): `propose_stock_order`, `propose_fund_order`, `propose_ipo_subscription`, `propose_rights_subscription`, `update_order_proposal`, `cancel_order_proposal`.

### Confirmed Response Shapes & Gaps
- **Money format:** `{ "currency": "EGP", "value": "125.31" }` (decimal string).
- **Localized strings:** `{ "ar": "...", "en": "..." }`.
- **Delay semantics:** Delayed accounts (~15 min) carry `prices_note`; real-time accounts omit it (no explicit `is_realtime` flag). Always surface `prices_note` when present.
- **Confirmed present:** `get_security` returns `price`, `bid`, `ask`, `previous_close`, `change_percent`, `upper_limit`, `lower_limit`, `last_trade_at`. `get_market_status` gives authoritative EGX open/close/next open/holiday. `get_top_movers` returns gainers/losers (max 16/dir, includes funds like `KASABF`, `EGREF`). `get_price_history` gives daily adjusted closes up to **1 year** (`live: true` on today's row). `list_events` gives dividends/splits/rights. `list_news` gives ~50 articles with `signal` (`BULLISH|BEARISH|NEUTRAL`).
- **Confirmed absent:** `volume`, `market_cap`, structured `sector` (text only inside description), OHLC/intraday candles, history > 1 year, and bulk stock directory.
  - Because `market_cap` and `sector` are absent, keep the **equal-sized heatmap tile fallback** and `"Other / Unclassified"` sector mapping (unless a supplemental source is added later).

---

## 4. Security & Privacy Rules (Non-Negotiable)

- Never commit `.env`, `data/`, `*.db`, tokens, or personal payloads.
- Never log `Authorization` headers, tokens, secrets, or raw personal account payloads. Use `security.Redact`.
- Never expose MCP directly to browser JS or add a generic `/api/mcp/call` proxy endpoint.
- Always apply `Cache-Control: no-store, private` to private routes.
- Encrypt persisted Telda tokens at rest with AES-256-GCM using `TELDA_TOKEN_ENCRYPTION_KEY` (stored in `.env`, separate from token file).
- Keep the dashboard useful on `DemoProvider` when Telda is disconnected; **never fabricate balances, holdings, or transactions**.

---

## 5. Repository Layout

- `main.go` — server startup, `.env` loading, route wiring, redacted request logging.
- `internal/config/` — `.env` loader & loopback-only safety validation.
- `internal/security/` — CSP, `NoStore`, `LocalAccessGuard`, `Redact`, token helpers.
- `internal/http/response/` — consistent `/api/v1` JSON envelopes & errors.
- `internal/market/` — `Provider` interface, `DemoProvider` (17 EGX stocks; `HRHO` corrected to EFG Holding, `EMFD` added for Emaar Misr), EGX Cairo session check, heatmap equal-sizing fallback, sorting/pagination.
- `internal/providers/telda/` — read-only allowlist, typed response/input structs, `ValidateReason`, OAuth 2.1 PKCE/CIMD helpers, encrypted token store, Streamable HTTP MCP client.
- `internal/providers/news/` — news provider interface + safe unconfigured default.
- `internal/watchlist/` — atomic JSON app-owned watchlist store (`./data/watchlist.json`).
- `internal/private/` — read-only private API handlers (`me`, `portfolio`, `holdings`, `watchlist`, `transactions`, `connections/telda*`).
- `web/` — zero-build vanilla UI (`index.html`, `styles.css`, `app.js`).
- `docs/` — `TELDA-INTEGRATION.md`, `DATA-SOURCES.md`, `SECURITY.md`, legacy `GOAL.md`, `reference-heatmap.webp`.

---

## 6. Known Environment Constraints & Roadmap Status

- **Toolchain note:** On the development Windows machine, `node.exe` is available at `C:\program portable\node\node.exe`, while `go` and `git` are not currently on `PATH`. Always check JS syntax with `node --check web/app.js` and carefully audit Go imports/types when Go isn't available; install Go 1.22+ to run `go test ./...` and `go run .`.
- **Completed:** Phase 0 discovery (tools, live public response shapes, OAuth 2.1 metadata), Phase 1 foundation, `/api/v1` public & private routes, local app watchlist, upgraded UI, tests, docs, local `.env` with generated secrets.
- **Next to complete real Telda connection:**
  1. Host `docs/telda-oauth-client.example.json` (adapted with your HTTPS URL) on HTTPS (e.g., GitHub Pages).
  2. Set `TELDA_CLIENT_ID=<your-https-url>` in `.env`.
  3. Install Go 1.22+, run `go test ./...` and `go run .`, and click **Connect Telda** on `/#connections` (verifying `auth.telda.app` accepts your CIMD host and returns only `trading:read`).
  4. Optional later enhancements: live Telda-backed `MarketDataProvider` / `NewsProvider` switch once OAuth works, SQLite storage if needed, dividends/events drawer tab.
