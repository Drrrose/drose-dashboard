# EGX Market Dashboard

A personal, self-hostable, **read-only** Egyptian Exchange (EGX) market dashboard and Telda Invest monitor following [APP.md](APP.md) as the source of truth.

Built with a zero-dependency Go (`1.22+`) HTTP backend and plain HTML/CSS/JavaScript frontend (no Node build step, Docker, or external runtime dependencies).

## Current status

- **Market data:** `DemoProvider` (`17` illustrative EGX stocks, including English + Arabic names). Not live, delayed, or historical data.
- **Telda MCP (`https://mcp.telda.app/mcp`):** intentionally **disconnected** pending Phase 0 inspection of the real MCP tool manifest and read-only approval (see [docs/TELDA-INTEGRATION.md](docs/TELDA-INTEGRATION.md)). No fake portfolio, balance, or transaction data is displayed.
- **News provider:** unconfigured by default (see [docs/DATA-SOURCES.md](docs/DATA-SOURCES.md)).
- **App-owned watchlist:** working locally and persisted to `./data/watchlist.json` (separate from any Telda watchlist).
- **Access model:** personal read-only ("watch only") mode bound strictly to `127.0.0.1:8080` via `.env`. No order placement or money movement.

## Documentation

- [APP.md](APP.md) — full product and engineering specification (primary source of truth)
- [docs/TELDA-INTEGRATION.md](docs/TELDA-INTEGRATION.md) — confirmed public facts + `TBD` MCP discovery checklist
- [docs/DATA-SOURCES.md](docs/DATA-SOURCES.md) — EGX market hours, fallback market-data/news providers, and provenance rules
- [docs/SECURITY.md](docs/SECURITY.md) — local-only vs. hosted security model, `.env` rules, logging redaction
- [.env.example](.env.example) — tracked configuration template (placeholders only)

## Run locally

Requirements: Go 1.22 or later.

```powershell
# Copy .env.example to .env if you don't already have one, then run:
go run .
```

Open:

```text
http://127.0.0.1:8080
```

Run tests:

```powershell
go test ./...
```

Build a binary:

```powershell
go build -o egx-market-dashboard.exe .
```

## API endpoints

### Public (`/api/v1`)
- `GET /api/v1/health`
- `GET /api/v1/market/summary`
- `GET /api/v1/market/indices`
- `GET /api/v1/market/breadth`
- `GET /api/v1/stocks` (`q`, `sector`, `sort`, `order`, `page`, `page_size`, `date`)
- `GET /api/v1/stocks/{symbol}`
- `GET /api/v1/stocks/{symbol}/prices?range=1M`
- `GET /api/v1/sectors`
- `GET /api/v1/heatmap` (`sector`, `date`)
- `GET /api/v1/news` (`symbol`, `sector`)

### Private read-only (`/api/v1`, `Cache-Control: no-store`, loopback-guarded when `APP_DISABLE_LOGIN=true`)
- `GET /api/v1/me`
- `GET /api/v1/private/portfolio`
- `GET /api/v1/private/holdings`
- `GET /api/v1/private/watchlist`
- `POST /api/v1/private/watchlist`
- `DELETE /api/v1/private/watchlist/{symbol}`
- `GET /api/v1/private/transactions`
- `GET /api/v1/private/connections/telda`
- `POST /api/v1/private/connections/telda/start`
- `POST /api/v1/private/connections/telda/disconnect`

Legacy routes (`/api/health`, `/api/market/summary`, `/api/stocks`, `/api/sectors`) remain available for backwards compatibility.
