# Telda MCP Integration — Discovery & Contract

> Status: **Phase 0 discovery complete** (tools, response shapes, and OAuth metadata all verified on **2026-12-20**)  
> Endpoint: `https://mcp.telda.app/mcp`  
> Mode: **Personal, read-only ("watch only")** — request **`trading:read` only**, never `trading:write`  
> Universe decision: **Telda-covered EGX stocks (and note `get_top_movers` also includes funds like `KASABF`, `EGREF`)**

All discovery below was performed safely without reading or exposing tokens, balances, holdings, or transactions.

---

## 1. Verified OAuth 2.1 Metadata (Inspected 2026-12-20)

From unauthenticated `POST https://mcp.telda.app/mcp` (`initialize` -> HTTP `401`), `https://mcp.telda.app/.well-known/oauth-protected-resource`, and `https://auth.telda.app/.well-known/oauth-authorization-server`:

| Property | Verified value |
|---|---|
| Resource | `https://mcp.telda.app/mcp` |
| Authorization server / issuer | `https://auth.telda.app` |
| Authorization endpoint | `https://auth.telda.app/authorize` |
| Token endpoint | `https://auth.telda.app/token` |
| Revocation endpoint | `https://auth.telda.app/revoke` |
| `scopes_supported` | **`trading:read`**, `trading:write` (always request **`trading:read` only**) |
| `grant_types_supported` | `authorization_code`, `refresh_token` |
| `response_types_supported` | `code` |
| `code_challenge_methods_supported` | `S256` (PKCE required) |
| `token_endpoint_auth_methods_supported` | `none` (public client) |
| `revocation_endpoint_auth_methods_supported` | `none` |
| `authorization_response_iss_parameter_supported` | `true` (validate `iss=https://auth.telda.app` on callback) |
| `registration_endpoint` | **Not present** (no RFC 7591 Dynamic Client Registration) |
| `client_id_metadata_document_supported` | **`true`** (OAuth Client ID Metadata Document — `client_id` is an HTTPS URL serving client JSON metadata) |

### Practical meaning for our Go app
- **Dedicated read-only scope exists:** requesting `scope=trading:read` enforces read-only access server-side at Telda, not just in our allowlist.
- **No DCR (`registration_endpoint`):** a local app cannot self-register dynamically via POST `/register`.
- **CIMD supported:** instead, `client_id` can be an HTTPS URL serving a small public JSON Client ID Metadata Document (e.g., hosted on GitHub Pages or your own HTTPS domain) listing `client_id`, `client_name`, `redirect_uris` (e.g., `http://127.0.0.1:8080/oauth/telda/callback`), `grant_types`, `response_types`, and `token_endpoint_auth_method: "none"`.
- **Open check:** verify on a real sign-in attempt whether `auth.telda.app` accepts any valid HTTPS CIMD URL or restricts `client_id` domains to an approved allowlist (e.g., Claude/ChatGPT).

---

## 2. Global MCP Rules (Confirmed)

- **Total tools exposed:** `35`
- **Schema rule:** every tool input schema is `type: "object"` with `additionalProperties: false`.
- **Mandatory `reason` parameter:** **every single tool** requires `reason` (`string`, English, **under 15 words**, **no names, IDs, or amounts**).
- **Nullable arrays:** `null|array` means JSON schema type `["null", "array"]`.
- **Money representation:** `{ "currency": "EGP", "value": "125.31" }` (decimal string — parse safely without losing precision).
- **Localized strings:** `{ "ar": "...", "en": "..." }`.
- **Real-time vs. delayed:** accounts with 15-minute delayed data receive a `prices_note` field. Accounts without `prices_note` appear real-time (e.g. `last_trade_at` within ~1 minute of session clock), though there is no explicit `is_realtime: true` flag — **always surface `prices_note` if present, and never invent a live claim without caveat**.

---

## 3. Verified Public Tool Response Shapes (COMI, Sun 2026-12-20, EGX open)

| Tool | Response JSON shape | Notes / Verified details |
|---|---|---|
| `get_market_status` | `{ is_public_holiday, last_trading_date, next_open_at, state, state_changes_at }` | Example: `state: "open"`, `state_changes_at: "2026-12-20T14:15:00+02:00"` |
| `get_security` | `{ symbol, type, name{ar,en}, description{ar,en}, price, bid, ask, previous_close, change_percent, upper_limit, lower_limit, last_trade_at }` | Money fields are `{currency:"EGP", value:"..."}`. **Does include `previous_close` & `change_percent`!** Example: `change_percent: -0.92`, `last_trade_at: "2026-12-20T13:29:59+02:00"`. No `volume`, `market_cap`, or structured `sector` (sector text only appears inside `description`). |
| `get_top_movers` | `{ session_date, gainers[], losers[] }` | Each entry: `{ symbol, name{ar,en}, price, previous_close, change_percent, last_trade_at }`. **Includes funds** (e.g. `KASABF`, `EGREF`), not just equities. |
| `get_price_history` | `{ security{symbol,name}, prices[] }` | Each row: `{ date, price{currency,value}, live? }`. Newest intraday row carries `live: true`. Daily adjusted closes only, **max 1 year**. No OHLC/volume. |
| `list_events` | `{ security, events[] }` | Each row: `{ type, date, record_date, terms }`. Examples: `type: "dividend_distribution"`, `terms: "EGP 6 per share"`, `"0.1 bonus share per share"`. |
| `list_news` | `{ articles[] }` | Each row: `{ id, headline{ar,en}, published_on, securities[{symbol,name}], signal, analyst_commentary?{ar,en}, source?, url? }`. `signal`: `NEUTRAL \| BULLISH \| BEARISH`. Older rows omit commentary/source/url. No `limit` param (~50 articles back to Feb). |

### Still absent from Telda MCP responses
- `volume`
- `market_cap` (heatmap uses **equal-sized tile fallback**)
- Structured `sector` field (use `"Other / Unclassified"` or a curated static EGX sector map)
- OHLC / intraday candles & history older than 1 year
- Bulk full-market stock directory (`search_securities` max 20, `get_top_movers` max 16)

---

## 4. Tool Allowlist Summary (35 Tools)

### Public Read-Only Allowlist (7 tools)
`search_securities`, `get_security`, `get_price_history`, `get_top_movers`, `get_market_status`, `list_events`, `list_news`

### Personal Read-Only Allowlist (9 tools, private `NoStore` routes only)
`get_balance`, `get_holdings`, `get_portfolio_performance`, `get_watchlists`, `list_orders`, `list_transactions`, `list_price_alerts`, `list_order_proposals`, `get_order_proposal`

### Excluded Chat UI Cards (4 tools, `[third_party_mcp_app]`)
`show_security`, `show_portfolio`, `show_holdings`, `show_watchlist`

### Permanently Blocked Write Tools (15 tools)
- **Account settings (9):** `create_watchlist`, `rename_watchlist`, `delete_watchlist`, `add_to_watchlist`, `remove_from_watchlist`, `reorder_watchlist`, `reorder_watchlists`, `create_price_alert`, `cancel_price_alert`
- **Order proposals (6):** `propose_stock_order`, `propose_fund_order`, `propose_ipo_subscription`, `propose_rights_subscription`, `update_order_proposal`, `cancel_order_proposal`

---

## 5. Next Step to Go Live

1. Host a tiny static **CIMD JSON metadata file** on HTTPS (for example via GitHub Pages) declaring `http://127.0.0.1:8080/oauth/telda/callback` and `token_endpoint_auth_method: "none"`.
2. Set `TELDA_CLIENT_ID=<that-https-url>` in `.env`.
3. Run the PKCE (`S256`) login flow requesting **only `scope=trading:read`** and verify whether `auth.telda.app` approves a custom CIMD host (if it rejects the host, Telda restricts OAuth to pre-approved clients like Claude/ChatGPT).
