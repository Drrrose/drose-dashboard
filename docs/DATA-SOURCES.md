# Data Sources & EGX Market Reference

> Scope: Personal, read-only EGX market & portfolio dashboard (`APP.md`)  
> Updated: **2026-12-20**

---

## 1. EGX Market Basics

- **Exchange:** Egyptian Exchange (EGX)
- **Primary MIC:** `XCAI` (secondary board segments may appear under `NILX`)
- **Trading currency:** EGP (Egyptian Pound)
- **Trading week:** **Sunday – Thursday** (closed Friday & Saturday, plus Egyptian public holidays)
- **Typical session hours:** **10:00 – 14:15 Cairo time (EET/EEST)** — always prefer provider-reported session status when available

---

## 2. Primary Source Decision

- **First choice:** **Telda MCP** (`https://mcp.telda.app/mcp`) — **Phase 0 complete (2026-12-20)**: all 35 tools, 6 live public response shapes, and OAuth 2.1 metadata verified (see [TELDA-INTEGRATION.md](TELDA-INTEGRATION.md)).
  - **Covered by Telda MCP:** `get_security` (price, bid/ask, `previous_close`, `change_percent`, price limits, `last_trade_at`), `get_top_movers` (max 16 per direction; **includes funds** like `KASABF`, `EGREF`), `search_securities` (EN/AR, max 20), `get_price_history` (daily adjusted closes, **max 1 year**, `live: true` on intraday row), `get_market_status`, `list_events` (dividends/splits/rights), `list_news` (~50 articles with `BULLISH|BEARISH|NEUTRAL` signal + commentary/source/url on recent items), plus all 9 personal read-only tools under OAuth scope **`trading:read`**.
  - **Confirmed absent from Telda MCP:** `volume`, `market_cap`, structured `sector` (only appears inside description text), OHLC/intraday candles, history beyond 1 year, and a full bulk stock directory.
- **Fallback / supplement providers:** Needed only if you want `volume`, `market_cap`, structured `sector`, full EGX heatmap universe, or >1Y historical candles.
- **Current implemented provider:** `DemoProvider` (`internal/market/demo.go`) — 17 illustrative sample stocks (with `HRHO` corrected to EFG Holding and `EMFD` added for Emaar Misr); not live, delayed, or historical data.

---

## 3. Evaluated Public EGX Market-Data Fallbacks

Pricing and plan availability reflect public web information checked on **2026-12-20** and may change; verify before subscribing.

| Provider | EGX Coverage | Data Types | Pricing / Tier | Caveats |
|---|---|---|---|---|
| **EODHD** (`eodhd.com`) | `XCAI` / `.EGX` tickers (e.g., `SWDY.EGX`) | EOD history, splits/dividends, fundamentals, intraday/live | Free: 20 calls/day (1y EOD). Paid: ~$19.99/mo (EOD + bulk), ~$29.99/mo (+ intraday/live), ~$59.99/mo (fundamentals), ~$99.99/mo (all-in-one) | Aggregated feed; verify latency & real-time accuracy on EGX before relying on live labels |
| **Twelve Data** (`twelvedata.com`) | `XCAI` | Exchange schedules, fundamentals, historical time series | Free tier excludes full EGX access; requires **Pro** (individual) or **Venture** (business) | Paid plan required for full EGX coverage |
| **Stockastic** (`stockastic.app`) | EGX-specific | Financials, ratios, news + AI sentiment (`api.stockastic.app/v1/`) | REST API is **Enterprise / custom quote** only | Consumer MCP plans prohibit aggregating data for competing apps/products |
| **ICE Data Services** | Official EGX consolidated feed | Real-time, delayed, EOD, deep history | Enterprise | Overkill/costly for a personal dashboard |
| **Yahoo Finance** (`.CA` tickers) | Major EGX tickers (e.g., `COMI.CA`) | Basic EOD/delayed quotes | Free (unofficial) | Unofficial interface; inconsistent history and occasional missing tickers |

---

## 4. News Source Options

Use only if Telda MCP does not provide sufficient market/company news:

| Source | Format | Notes |
|---|---|---|
| **NewsAPI.org** | JSON REST (`country=eg&category=business`) | Easy integration; check free-tier dev/production restrictions |
| **GNews / World News API / Mediastack** | JSON REST (`country=eg`) | Alternative aggregators with business/finance filtering |
| **Local RSS feeds** (e.g., Mubasher Egypt, Al Mal News, Al Borsa) | RSS / XML | Verify each feed URL and respect source attribution & link-back |
| **EnterpriseAM Egypt** | Email / web briefings | No open public developer API or RSS feed |

News display rules:
- Always show **publisher/source** and **link to original article**.
- Distinguish **publication time** from **retrieval time**.
- Do not republish full copyrighted articles.

---

## 5. Field Provenance & Freshness Rules

Every market-data response should track:
- `provider` (e.g., `demo`, `telda`, `eodhd`, `twelvedata`)
- `observed_at` (ISO 8601 UTC from the source, if provided)
- `fetched_at` (ISO 8601 UTC retrieval time)
- `currency` (`EGP`)
- `frequency` (`tick`, `intraday`, `daily`, `demo`)
- `freshness` (`real_time`, `delayed`, `end_of_day`, `stale`, `demo`, `unavailable`)

UI rules:
- Never label quotes **live** unless the source contract explicitly confirms real-time data.
- Missing values must render as **unavailable** (`—`), never as `0` or `0.00%`.
- If market cap is missing for a stock, fall back to equal-sized heatmap tiles and label the fallback clearly.
- Do not silently assign unverified sectors; use `Other / Unclassified`.

---

## 6. Known Demo Data Issue

- In `internal/market/demo.go`, ticker `HRHO` is currently named `"Emaar Misr"` — `HRHO` is **EFG Holding** (`EMFD` is Emaar Misr). Fix when refactoring provider data or replacing with a real provider.
