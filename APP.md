# APP.md — Personal Telda-Connected EGX Dashboard

> Product and engineering specification  
> Status: **Planning / integration discovery required**  
> Market: Egyptian Exchange (EGX)  
> Primary integration: Telda MCP (`https://mcp.telda.app/mcp`)  
> Initial implementation preference: Go backend + vanilla HTML/CSS/JavaScript frontend  
> Deployment target: Local use and private online access  
> Data access: Public market data + private, user-authorized Telda account data

---

## 1. Product overview

Build a responsive web application that combines an Egyptian stock-market dashboard with a private personal investment dashboard.

The application has two clearly separated areas:

1. **Public market experience** — EGX market overview, stock prices, company information, charts, sector performance, heatmap, and market news. This area must never reveal personal account information.
2. **Private personal experience** — the authenticated account owner's portfolio, cash balance (only if available and authorized), holdings, watchlist, transactions, and any other personal investment information explicitly exposed by the verified Telda integration.

The app should be useful as a standalone market website even when Telda is disconnected. Personal features should show a clear connection state and must not fabricate or infer account data.

### Core product principles

- Correctness over feature count.
- Never invent Telda tools, MCP methods, OAuth scopes, API endpoints, or data fields.
- Never expose personal account data to public visitors.
- Never put Telda credentials, access tokens, or refresh tokens in frontend code, browser storage, source control, or public logs.
- Prefer read-only integration for the first release.
- Keep market data and personal account data separate throughout the backend, API, cache, and UI.
- Display data source and last-updated time wherever practical.
- Clearly label delayed, stale, unavailable, estimated, and demo data.
- Do not represent the dashboard as an official EGX or Telda product.

---

## 2. Goals and non-goals

### Goals

- Present a clear overview of the Egyptian stock market.
- Let users browse and search EGX-listed securities.
- Display stock prices, daily changes, and historical charts when a verified data source supports them.
- Provide a sector-based market heatmap.
- Show market breadth, including advancing, declining, and unchanged securities.
- Provide a personal portfolio view using only data returned by the authorized Telda integration.
- Provide a personal watchlist and transaction history if supported by the verified integration.
- Present market/company news with source attribution and publication timestamps.
- Support local use and secure private online access.
- Keep the application modular so another legitimate market-data provider can be added later.

### Non-goals for the initial release

- Executing buy or sell orders.
- Initiating transfers, withdrawals, deposits, or other financial actions.
- Managing Telda account settings.
- Circumventing Telda authentication, access controls, rate limits, or terms.
- Scraping private account pages as a substitute for an official integration.
- Providing personalized investment recommendations or guaranteed price targets.
- Making personal portfolio data available to unauthenticated public visitors.
- Claiming real-time data unless the provider explicitly documents and supplies real-time data.

---

## 3. Users and access model

### Public visitor

Can access:
- Market overview
- Stock directory and search
- Stock detail pages
- Historical price charts, when available
- Sector overview
- Market heatmap
- Public company/market news

Cannot access:
- Portfolio
- Cash balance
- Personal holdings
- Personal watchlist
- Personal transactions
- Personal account information
- Telda connection or authorization controls

### Authenticated owner

Can access all public features plus:
- Portfolio summary
- Holdings and allocation
- Cash balance, only if exposed and authorized
- Personal watchlist
- Personal transaction history
- Telda connection status
- Data refresh status

### Authorization rules

- Authentication is required for every private route and every private API endpoint.
- Authorization must be enforced by the backend, not merely by hiding frontend navigation.
- The first release is read-only.
- Every integration capability must be allowlisted individually after its tool definition and authorization requirements have been verified.
- Do not expose a generic endpoint that lets the browser call arbitrary MCP tools or methods.
- Public endpoints must never serialize private account fields, even accidentally.
- If multiple users are ever supported, all private records and cache keys must be tenant/user scoped from the beginning.

---

## 4. Application structure and navigation

Suggested navigation:

### Public
- Overview
- Market
- Stocks
- Sectors
- Heatmap
- News

### Private
- Portfolio
- Watchlist
- Transactions
- Account / Connections

Suggested routes (frontend paths; adjust to the chosen router):

| Route | Access | Purpose |
|---|---|---|
| `/` | Public | Market overview |
| `/market` | Public | Market indices and breadth |
| `/stocks` | Public | Searchable stock directory |
| `/stocks/:symbol` | Public | Stock details and chart |
| `/sectors` | Public | Sector performance |
| `/heatmap` | Public | Sector-grouped market heatmap |
| `/news` | Public | Market and company news |
| `/login` | Public | Owner authentication |
| `/portfolio` | Private | Portfolio overview |
| `/watchlist` | Private | Personal watchlist |
| `/transactions` | Private | Personal transaction history |
| `/settings/connections` | Private | Telda connection status and permissions |

The exact routes can change, but public and private route groups must remain distinct.

---

## 5. Functional requirements

## 5.1 Market overview

The home page should answer: “What is happening in the Egyptian market today?”

Display, when supplied by the chosen market-data source:
- Main EGX indices and their latest values
- Daily point and percentage changes
- Advancing, declining, and unchanged stock counts
- Total traded value and volume
- Best-performing securities
- Worst-performing securities
- Leading sectors
- Recent market news
- Market session status, if the source provides it

Requirements:
- Show currency as EGP where applicable.
- Show the market date and timestamp of the latest update.
- Distinguish live data from delayed or end-of-day data.
- Handle market holidays and closed sessions without presenting stale values as current.
- Empty or unavailable values must be shown as unavailable, not as zero.

## 5.2 Market and stock directory

Provide a searchable, filterable stock table.

Suggested columns:
- Company name
- Trading symbol
- Sector
- Last price
- Daily change
- Daily change percentage
- Volume
- Traded value
- Market capitalization (if available)
- Last updated

Features:
- Search by company name or symbol.
- Filter by sector.
- Sort by price, daily change, percentage change, volume, and market capitalization when available.
- Paginate or progressively load large result sets.
- Link each security to its detail page.

Do not assume every field is available from Telda. Public market data may require a separate provider. The data-source adapter must define which fields are actually supported.

## 5.3 Stock detail page and charts

Each stock page should include:
- Company name and symbol
- Sector and basic company information
- Latest price and daily movement
- Historical price chart
- Selected time ranges (for example: 1D, 1W, 1M, 3M, 6M, 1Y, 5Y), but only where the source has sufficient history
- Trading volume chart, if available
- Key market statistics, if available
- Related news
- Add/remove from personal watchlist for authenticated owner

Chart requirements:
- Display the period and data frequency.
- Display the source and latest data timestamp.
- Do not interpolate missing market observations in a way that implies actual trades or prices.
- Handle split, dividend, and corporate-action adjustments only when the source documents the adjustment methodology.
- Make it clear whether historical values are adjusted or unadjusted.

## 5.4 Sector overview

Display EGX securities grouped by sector.

For each sector, show supported metrics such as:
- Number of listed securities represented
- Advancing / declining / unchanged counts
- Aggregate or index sector change, if provided
- Total traded value, if available
- Top gainers and losers

Do not calculate a sector return by simply averaging constituent percentage changes unless the UI explicitly labels it as an unweighted average. Prefer a provider-defined sector index or a documented weighting method.

## 5.5 Heatmap

Create a sector-based stock heatmap inspired by the supplied visual reference.

### Layout
- Group tiles into sector containers (for example, Banking, Real Estate, Industrials, and other sectors present in the verified instrument dataset).
- Each tile represents one stock.
- Tile color represents price performance for the selected period:
  - Green: positive change
  - Red: negative change
  - Neutral: unchanged or unavailable, with unavailable visually distinct from zero
- Tile area represents market capitalization when reliable market-cap data is available.
- If market capitalization is unavailable, use equal-sized tiles or another explicitly labelled fallback. Never imply that arbitrary tile sizes represent market cap.

### Interactions
- Select a date or supported period.
- Hover/focus a tile to show company, symbol, price, change, percentage change, market cap (if available), and timestamp.
- Click a tile to open the stock detail page.
- Filter or isolate a sector.
- Provide a legend and explain tile-size semantics.
- Provide accessible text/table alternatives for users who cannot interpret color alone.

### Market breadth summary
For the selected date/period, show:
- Advancing count
- Declining count
- Unchanged count
- Unavailable count, if applicable

The selected historical date must be supported by the data provider. If historical snapshots are unavailable, disable date selection or explain the limitation instead of fabricating historical heatmaps.

## 5.6 Portfolio

Private feature. Requires verified Telda account access and backend authentication.

Display only fields returned by the actual authorized Telda tools, which may include:
- Total portfolio value
- Cash balance
- Invested value
- Holdings
- Quantity per holding
- Average purchase cost
- Current price
- Market value
- Unrealized gain/loss
- Allocation by security or sector

These are desired fields, **not a claim that Telda MCP supplies all of them**.

Requirements:
- Build the UI from the actual discovered tool schemas and returned data.
- Preserve currency and precision from the source.
- Identify whether values are current, delayed, or calculated.
- Clearly distinguish source-provided values from app-calculated values.
- If a value cannot be derived safely, omit it.
- Do not calculate profit/loss without the required cost basis and pricing data.
- Do not assume that cash balance and portfolio value are interchangeable.
- Do not expose portfolio data through public routes, page metadata, public caches, or analytics.

## 5.7 Watchlist

Private feature unless the user explicitly chooses to create a separate public watchlist.

Desired capabilities:
- List saved securities.
- Add/remove a security.
- Display latest price and daily movement.
- Sort and search watchlist items.
- Show last refresh time.
- Support empty, loading, stale, and disconnected states.

Integration rule:
- First determine whether the verified Telda MCP provides watchlist read/write tools.
- If it provides read-only watchlist access, do not pretend the app can modify the Telda watchlist.
- If it does not provide watchlist functionality, an application-owned watchlist may be implemented in the app's own database. Label it as the app watchlist, not the Telda watchlist.
- Do not write to Telda unless a specific write tool, scope, and user approval have been verified. Initial release should avoid writes.

## 5.8 Transactions

Private, read-only feature.

Display transactions only if a verified Telda tool returns them and the user has authorized the relevant access.

Potential fields, subject to actual schema:
- Transaction date/time
- Security
- Transaction type
- Quantity
- Unit price
- Gross amount
- Fees/taxes
- Net amount
- Status/reference

Requirements:
- Do not invent missing transaction fields.
- Preserve source identifiers internally only when necessary; do not expose sensitive identifiers in URLs.
- Support pagination and date filtering if the source allows it.
- Label pending, failed, cancelled, and completed states according to the source's actual status vocabulary.
- Never initiate or modify a transaction in the initial release.
- Do not log transaction payloads or sensitive identifiers.

## 5.9 News

Provide:
- Market-wide news
- Company-specific news
- Publication date/time
- Publisher/source
- Headline
- Short summary only where licensing and source terms permit
- Link to the original article

Requirements:
- Attribute every item to its source.
- Distinguish publication time from retrieval time.
- Do not present generated summaries as direct quotations.
- Avoid republishing full copyrighted articles.
- Filter news by company/symbol or sector when supported.
- If Telda's MCP does not provide news, use a separate legitimate news source.

---

## 6. Telda MCP integration — discovery gate

**This section is a strict implementation gate. Do not implement against guessed APIs.**

The configured endpoint supplied for discovery is:

`https://mcp.telda.app/mcp`

At the time this specification is written, the actual MCP tool manifest, input schemas, authentication flow, and authorization scopes have not been verified in this project. No tool names or scope names should be assumed.

### 6.1 Required discovery evidence

Before coding the Telda adapter, obtain and document:
1. The supported MCP transport/protocol and connection handshake.
2. The actual list of tools exposed by the authenticated Telda MCP server.
3. Exact input and output schemas for each relevant tool.
4. Authentication and account-linking flow.
5. Exact authorization scopes/permissions shown to the user.
6. Token expiry and refresh behavior, if applicable.
7. Rate limits, pagination rules, and error semantics.
8. Whether market data is real-time, delayed, or end-of-day.
9. Whether data may be cached, stored, or displayed to other users.
10. Telda's applicable terms and restrictions on personal use and redistribution.

Record the date and version/revision of the evidence where possible.

### 6.2 Tool capability matrix

Fill this table only from the real manifest and authorization screen.

| Capability | Actual tool name | Required permission/scope | Read/write | Verified |
|---|---|---|---|---|
| Market overview | TBD | TBD | TBD | No |
| Stock quotes | TBD | TBD | TBD | No |
| Historical prices | TBD | TBD | TBD | No |
| Company/sector data | TBD | TBD | TBD | No |
| Portfolio summary | TBD | TBD | TBD | No |
| Holdings | TBD | TBD | TBD | No |
| Cash balance | TBD | TBD | TBD | No |
| Watchlist read | TBD | TBD | TBD | No |
| Watchlist write | TBD | TBD | TBD | No |
| Transactions | TBD | TBD | TBD | No |
| News | TBD | TBD | TBD | No |

A row should be marked verified only after the tool schema and required permission are inspected and a safe test response is understood.

### 6.3 Integration behavior

- Use the official supported MCP client/protocol implementation compatible with the server.
- Do not reverse-engineer private undocumented endpoints.
- Do not send credentials to a third-party proxy.
- Keep tokens on the backend only.
- Request the minimum permissions required.
- Prefer read-only scopes.
- Do not request order placement or money movement permissions for the initial release.
- Do not automatically invoke tools with side effects.
- Validate all tool inputs and outputs against their discovered schemas.
- Apply timeouts, bounded retries, and rate-limit handling.
- Treat tool output as untrusted external data; validate and normalize it before use.
- Never expose the MCP server as an unrestricted browser-accessible proxy.
- Provide a disconnect/revoke path consistent with Telda's supported flow.

### 6.4 Graceful degradation

If Telda is disconnected or unavailable:
- Public market pages should continue to work using the configured public market-data provider.
- Private pages should show a clear “Telda not connected” or “data unavailable” state.
- Do not show cached personal data without an explicit, secure policy for stale data.
- Do not substitute demo values into a connected personal account view.

---

## 7. Data sources and data provenance

Telda should not automatically be treated as the sole market-data source. The actual MCP manifest must establish which public market data capabilities it offers.

Use provider adapters:

- `MarketDataProvider`: quotes, instruments, indices, historical prices, sectors, market statistics.
- `NewsProvider`: news headlines and source links.
- `PersonalAccountProvider`: private portfolio, holdings, cash, watchlist, and transactions.

Telda may implement one or more of these interfaces only where verified. Another provider may be needed for missing public-market features.

### Data provenance requirements

Every market-data response should carry or be associated with:
- Provider/source identifier
- Instrument symbol
- Observation timestamp
- Retrieval timestamp
- Currency
- Price/data frequency
- Delay status, if known
- Data quality/status

The UI should never label data “live” unless the provider explicitly supports that claim.

### Caching

- Public market data may be cached according to provider terms and data freshness requirements.
- Personal data must use private, owner-scoped cache keys and private cache-control headers.
- Never place personal data in a shared/public cache.
- Avoid persisting personal data unless needed and permitted.
- Define retention and deletion behavior before storing transaction history or portfolio snapshots.

---

## 8. Technical architecture

### Preferred stack

- Backend: Go (current stable release at implementation time)
- Frontend: HTML, CSS, vanilla JavaScript
- API: JSON over HTTPS
- Database: SQLite for a single-owner local-first deployment; PostgreSQL if multi-user or hosted concurrency needs justify it
- Charts: a maintained browser charting library with a suitable license
- Heatmap: a client-side treemap/heatmap implementation or a small custom renderer
- Deployment: single Go service serving static assets and API routes

Do not introduce Docker unless separately requested. Keep the first deployment straightforward.

### Logical architecture

```text
Browser
  |
  | HTTPS / authenticated session
  v
Go application
  |-- Public API handlers
  |     |-- Market service
  |     |-- Stock/sector service
  |     |-- Heatmap service
  |     |-- News service
  |
  |-- Private API handlers (authentication + authorization)
  |     |-- Portfolio service
  |     |-- Watchlist service
  |     |-- Transactions service
  |     |-- Connection/settings service
  |
  |-- Provider adapters
  |     |-- Verified Telda MCP adapter
  |     |-- Market-data provider adapter (if needed)
  |     |-- News provider adapter (if needed)
  |
  |-- Storage
        |-- App settings
        |-- App-owned watchlist (if needed)
        |-- Minimal permitted cache
        |-- Session/authentication data
```

### Backend module boundaries

Suggested Go packages/directories:

```text
cmd/
  server/
internal/
  config/
  http/
    middleware/
    handlers/
    response/
  auth/
  market/
  stocks/
  sectors/
  heatmap/
  portfolio/
  watchlist/
  transactions/
  news/
  providers/
    telda/
    marketdata/
    news/
  storage/
  security/
web/
  index.html
  assets/
    css/
    js/
docs/
  APP.md
  TELDA-INTEGRATION.md
  SECURITY.md
```

Keep provider-specific protocol code inside `providers/`. Business logic should depend on interfaces, not directly on Telda response structures.

---

## 9. API design

These are proposed application-owned routes, not Telda endpoints. Adjust response schemas after provider discovery.

### Public API

| Method | Route | Purpose |
|---|---|---|
| GET | `/api/v1/market/summary` | Market overview |
| GET | `/api/v1/market/indices` | Index values |
| GET | `/api/v1/market/breadth` | Advancing/declining/unchanged counts |
| GET | `/api/v1/stocks` | Search/filter stock directory |
| GET | `/api/v1/stocks/{symbol}` | Stock details |
| GET | `/api/v1/stocks/{symbol}/prices` | Historical prices |
| GET | `/api/v1/sectors` | Sector summaries |
| GET | `/api/v1/heatmap` | Heatmap data for a supported date/period |
| GET | `/api/v1/news` | Market/company news |

### Private API

Every route below requires an authenticated owner session.

| Method | Route | Purpose |
|---|---|---|
| GET | `/api/v1/me` | Current authenticated user |
| GET | `/api/v1/private/portfolio` | Portfolio summary |
| GET | `/api/v1/private/holdings` | Holdings |
| GET | `/api/v1/private/watchlist` | Personal/app watchlist |
| POST | `/api/v1/private/watchlist` | Add app-owned watchlist item, if enabled |
| DELETE | `/api/v1/private/watchlist/{symbol}` | Remove app-owned watchlist item, if enabled |
| GET | `/api/v1/private/transactions` | Personal transaction history |
| GET | `/api/v1/private/connections/telda` | Telda connection status |
| POST | `/api/v1/private/connections/telda/start` | Start supported authorization flow, only after verified |
| POST | `/api/v1/private/connections/telda/disconnect` | Disconnect/revoke, only as supported |

Do not implement a generic `/api/mcp/call` endpoint.

### API conventions

- Version routes (`/api/v1`).
- Use consistent JSON envelopes and error codes.
- Validate query parameters and pagination.
- Return timestamps in ISO 8601 UTC; format for the user's locale in the frontend.
- Use decimal-safe handling for financial values; do not use binary floating-point for money calculations where precision matters.
- Never return secrets or raw provider tokens.
- Apply appropriate `Cache-Control: no-store` to private responses.

---

## 10. Security and privacy requirements

Security is a release blocker, not a later enhancement.

### Authentication
- Require login for all private pages and endpoints.
- Use secure, HTTP-only, SameSite cookies for browser sessions.
- Use CSRF protection for state-changing requests.
- Use strong password hashing if local credentials are implemented.
- Add login rate limiting and session expiry.
- Support logout and session invalidation.

### Telda credentials and tokens
- Store credentials/tokens only on the server.
- Prefer an OS secret store for local use or a protected secret manager/environment injection for deployment.
- Encrypt persisted tokens at rest using a key stored separately from the database.
- Never commit secrets to Git.
- Never place tokens in HTML, JavaScript bundles, URLs, localStorage, sessionStorage, or browser-visible API responses.
- Never log authorization headers, token values, full private payloads, or sensitive account identifiers.
- Provide a clear disconnect and credential-rotation procedure.

### Online deployment
- Use HTTPS.
- Keep the application private behind a secure access layer (for example, a VPN or identity-aware access gateway) where practical.
- Do not expose private dashboards on an unauthenticated public URL.
- Restrict administrative access.
- Keep dependencies patched and security headers enabled.
- Back up only the data that is necessary and permitted; encrypt backups.

### Data isolation
- Separate public and private handlers, services, and cache namespaces.
- Apply authentication and authorization server-side on every private request.
- Never embed personal data in static files or public HTML.
- Avoid third-party analytics on private pages.
- Redact sensitive values from error reports.
- Ensure logs do not contain holdings, balances, transaction details, or tokens.

### Threat-model checks
- Unauthenticated visitor requests `/api/v1/private/portfolio` → 401/403.
- Authenticated user cannot access another user's records.
- Public cache cannot return a private response.
- Browser source and network responses do not reveal Telda tokens.
- Invalid or unexpected MCP tool output cannot crash the app or inject executable content.
- Disconnect invalidates the app's stored credentials/session as appropriate.

---

## 11. UX and visual direction

### Design goals
- Financial terminal clarity without unnecessary visual clutter.
- Responsive desktop-first layout that remains usable on mobile.
- Dense tables where useful, with readable typography and clear spacing.
- Consistent color semantics:
  - Positive: green
  - Negative: red
  - Neutral: muted/gray
  - Unavailable: clearly distinct from neutral
- Do not rely on color alone; include signed numeric changes and accessible labels.
- Use EGP formatting for Egyptian-pound values.
- Use Arabic company names where supported, while retaining official symbols and clear search behavior.

### Common UI states

Every data-driven page should handle:
- Loading
- Loaded
- Empty
- Provider disconnected
- Provider error
- Rate limited
- Stale data
- Partial data
- Market closed
- No historical data for selected period

Show a compact “Last updated” label and data-source label on market and personal pages.

### Privacy UX

- Mark private pages clearly.
- Show Telda connection status.
- Explain which data categories are accessible based on the actual permission screen.
- Never imply a permission was granted unless the connection flow confirms it.
- Do not display private information in public preview cards, page titles, or metadata.

---

## 12. Configuration and environment

Use a documented `.env.example` with placeholders only. Never include real credentials.

Possible configuration categories:

```dotenv
APP_ENV=development
APP_ADDR=127.0.0.1:8080
APP_BASE_URL=http://127.0.0.1:8080
APP_SESSION_SECRET=replace-with-a-long-random-secret
DATABASE_URL=./data/app.db

# Telda configuration must be completed only after the real
# authentication and MCP connection requirements are verified.
TELDA_MCP_URL=https://mcp.telda.app/mcp
TELDA_CLIENT_ID=
TELDA_CLIENT_SECRET=
TELDA_TOKEN_ENCRYPTION_KEY=

# Configure only after selecting and validating a market-data provider.
MARKET_DATA_PROVIDER=
MARKET_DATA_API_KEY=

# Configure only after selecting and validating a news provider.
NEWS_PROVIDER=
NEWS_API_KEY=
```

Do not assume Telda uses OAuth client credentials or that these exact environment variables are sufficient. They are placeholders for configuration design only; implement only the authentication mechanism Telda actually documents.

---

## 13. Testing and quality requirements

### Unit tests
- Market-data normalization
- Financial decimal formatting/calculation
- Market breadth calculation
- Heatmap tile sizing fallback
- Sector grouping
- Authentication and authorization middleware
- Cache key separation
- Provider error mapping

### Integration tests
- Provider adapter against documented/test fixtures
- Private endpoint authentication
- Pagination and filtering
- Stale-data behavior
- Telda disconnected behavior
- Malformed provider payload handling

### Security tests
- Private endpoint access without login
- CSRF protection
- Session expiry/logout
- No token in frontend assets or API responses
- No personal data in public endpoints or caches
- No sensitive payloads in logs
- Access-control tests for every private route

### Acceptance criteria
- Public market pages function without Telda connection.
- Private pages remain inaccessible without authentication.
- No fake account data is displayed.
- Telda features are enabled only after tool/schema/scope verification.
- The UI identifies source and freshness of data.
- Heatmap tile size semantics are accurate and disclosed.
- Unsupported historical dates are not fabricated.
- The first release cannot place trades or move money.
- The app can run locally using documented steps.
- Private online deployment is protected by HTTPS and an appropriate access-control layer.

---

## 14. Implementation phases

### Phase 0 — Integration discovery and risk review
1. Obtain the actual Telda MCP connection instructions.
2. Inspect the real tool manifest.
3. Inspect tool input/output schemas.
4. Inspect the authorization/permission screen.
5. Record exact scopes and whether each capability is read-only or write-capable.
6. Review rate limits, data freshness, caching, and redistribution terms.
7. Complete `docs/TELDA-INTEGRATION.md`.
8. Decide which market and personal features Telda can actually support.

**Exit condition:** no guessed Telda API or permission remains in the implementation plan.

### Phase 1 — Secure application foundation
1. Create Go server and static frontend.
2. Add configuration and structured logging with redaction.
3. Add authentication/session handling.
4. Add public/private route separation.
5. Add storage and migration strategy.
6. Add health endpoint and automated tests.
7. Establish local development workflow.

### Phase 2 — Public market experience
1. Select and validate a legitimate EGX market-data source.
2. Implement provider interface and normalization.
3. Build market overview.
4. Build stock directory and detail pages.
5. Build historical charts where supported.
6. Build sector overview.
7. Build heatmap and market breadth.
8. Add source, freshness, and stale-data indicators.

### Phase 3 — Telda read-only integration
1. Implement only verified Telda tools.
2. Implement secure connection lifecycle.
3. Add backend-only token storage.
4. Add private portfolio and holdings.
5. Add personal transactions if supported.
6. Add Telda watchlist if supported; otherwise create a clearly labelled app-owned watchlist.
7. Add permission and connection status UI.
8. Test disconnection, expiry, errors, and private-data isolation.

### Phase 4 — News
1. Select a legitimate news source.
2. Implement source attribution and retrieval timestamps.
3. Add market and company news pages.
4. Add symbol/sector filtering.
5. Add links to original articles.

### Phase 5 — Private online deployment
1. Configure HTTPS.
2. Put private access behind an appropriate access-control layer.
3. Configure secrets outside the repository.
4. Configure backups and retention.
5. Run security acceptance tests.
6. Verify public routes cannot expose private data.
7. Document deployment, updates, recovery, and disconnect procedures.

### Phase 6 — Optional enhancements
Only after the secure read-only release is stable:
- Price alerts, if a reliable source and notification mechanism are available.
- Portfolio performance history, if snapshots and valuation rules are reliable.
- Dividend/corporate-action calendar from a documented source.
- Export to CSV.
- Multiple portfolios/accounts, if supported and explicitly requested.
- Additional providers and comparison views.

Trading or money movement remains out of scope unless separately specified, verified, and explicitly approved.

---

## 15. Documentation deliverables

Maintain these project documents:

- `APP.md` — this full product and engineering specification.
- `README.md` — setup, run, test, and build instructions.
- `docs/TELDA-INTEGRATION.md` — actual verified MCP tools, schemas, permissions, connection flow, and limitations.
- `docs/SECURITY.md` — threat model, secrets, authentication, data isolation, deployment, and incident response.
- `docs/DATA-SOURCES.md` — providers, licensing/terms, freshness, coverage, and field mapping.
- `.env.example` — placeholders only.

---

## 16. Open decisions

These decisions must be resolved during implementation, not guessed:

1. Which exact Telda MCP tools are exposed after authorization?
2. What exact permissions/scopes does Telda request?
3. Does Telda provide public EGX quotes, historical prices, sector data, heatmap inputs, and news?
4. Are quotes real-time, delayed, or end-of-day?
5. What market-data fields can legally be cached and displayed?
6. Does Telda provide portfolio, cash balance, holdings, watchlist, and transaction history?
7. Is the Telda watchlist read-only or writable?
8. What is the supported authentication and token-refresh lifecycle?
9. Which separate EGX market-data and news providers are acceptable for missing features?
10. Should the hosted version be accessible only through a VPN/identity gateway, or is another private-access model required?

---

## 17. Definition of done

The application is ready for its first production release when:

- The public market experience works independently of Telda.
- Market data has a documented source, freshness policy, and licensing/usage review.
- All private pages require backend-enforced authentication.
- Telda integration is based on inspected tools and exact permissions—not assumptions.
- Only approved read-only personal capabilities are implemented.
- Credentials remain server-side and are protected at rest.
- No personal account data can leak through public routes, caches, logs, analytics, or frontend assets.
- Portfolio, watchlist, and transaction screens accurately represent source capabilities and missing data.
- The heatmap's color and tile-size meanings are documented and correct.
- Local setup, tests, deployment, recovery, and disconnect procedures are documented.

**Guiding rule:** build the public EGX experience with a legitimate market-data provider, and add Telda personal-account functionality only after its real MCP capabilities and authorization scopes have been verified.
