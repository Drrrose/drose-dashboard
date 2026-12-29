# Full Product Goal — EGX Market Dashboard

## Product summary

Create a simple, fast, public website for monitoring Egyptian Exchange (EGX) listed stocks. It should feel like a market terminal but remain straightforward: users open the site, see stock prices denominated in EGP, search companies, inspect daily winners and losers, and understand market performance by sector through a red/green treemap heatmap.

The supplied reference image is a sector-grouped stock heatmap. Reproduce its core information design rather than its exact branding: grouped sector blocks, stock ticker labels, green/red daily performance, and tile sizes that communicate relative company size.

## Main user journeys

### 1. Check the market
- Open the market overview.
- See advancing, declining, unchanged, and total stock counts.
- Search for a company or ticker.
- Read its latest price in EGP and daily percentage change.
- Filter the directory by sector.

### 2. Understand winners and losers
- Open the heatmap.
- Select a trading date.
- See each stock grouped under its sector.
- Green tiles indicate positive daily change; red tiles indicate negative daily change; neutral tiles indicate no change.
- Larger market capitalization should generally create a larger tile.
- Stronger percentage moves should use more intense colour.
- Show a sector summary with counts of advancing and declining stocks.
- Include a clear legend and data timestamp.

### 3. Inspect a stock (future feature)
- Clicking a tile or stock opens a stock detail view.
- Display current/selected-day price, daily change, and a historical price chart.
- Historical chart intervals should be provider-supported and labelled accurately.

## Data requirements

- Market: Egyptian Exchange (EGX).
- Currency: EGP.
- Universe: EGX-listed instruments supported by the chosen provider.
- Fields: symbol, company name, sector, price, daily absolute change, daily percentage change, market capitalization, volume, quote timestamp.
- Historical mode: date-specific official daily values for each stock, where licensed and available.
- Classification: advancing if daily percentage change is positive, declining if negative, unchanged if zero.
- Freshness: distinguish real-time, delayed, and end-of-day data.

## Sector taxonomy

Use the provider's official sector taxonomy when available. The initial UI can support:
- Banks
- Financial Services
- Real Estate
- Industrials
- Basic Materials
- Consumer Goods
- Healthcare
- Telecommunications
- Other

Do not silently assign a company to a sector if the provider does not supply or verify the classification. Use "Other / Unclassified" until mapped.

## Heatmap behaviour

- Group tiles by sector.
- Use market capitalization for tile area.
- Use daily percentage change for tile colour.
- Green = positive; red = negative; grey = unchanged or unavailable.
- Colour intensity scales with absolute percentage movement, with a cap so extreme outliers do not make other tiles unreadable.
- Display ticker, daily percentage change, and EGP price when space permits.
- Hover/focus tooltip shows company name, ticker, EGP price, daily absolute and percentage change, market cap, and quote time.
- Clicking a tile opens the stock detail view.
- Include market-wide and sector-level advancer/decliner counts.
- If a stock has missing data, show it as unavailable rather than inventing a zero return.

## Privacy and Telda security requirements

This is a public market-information website, not a personal finance portal.

**The owner's personal Telda account must not be used as the website's market-data credential.** Public visitors must never be able to access the owner's Telda information.

Prohibited data:
- Personal cash balance.
- Account profile or identifiers.
- Holdings and portfolio.
- Orders and transactions.
- Personal watchlists.
- Personal alerts.
- Any account-scoped or user-specific data.

Allowed data, subject to Telda's explicit API/MCP permissions and redistribution terms:
- Public EGX quotes.
- Public historical market prices.
- Public company information.
- Public sector classifications.
- Public market news.

Required controls before a Telda integration is enabled:
1. Inspect the actual MCP server tool list and schemas.
2. Confirm which methods are market-wide and which are account-scoped.
3. Confirm whether Telda provides market-only scopes or a dedicated non-personal service credential.
4. Obtain written confirmation that public display/redistribution is permitted.
5. Implement a strict backend allowlist for verified market-only methods.
6. Map only approved public market fields into the application's own data model.
7. Never expose MCP directly to browser clients.
8. Never store personal account tokens in the application.
9. Never log credentials or account payloads.
10. Add tests that reject account-related tools and fields.

If market and personal data cannot be reliably separated, do not use Telda MCP for this public site. Use another licensed market-data source instead.

## Non-goals for initial version

- Trading or placing orders.
- Connecting visitors' Telda accounts.
- Collecting personal financial data.
- Portfolio management.
- Social features.
- Paid subscriptions.
- Complex technical indicators.

## Initial implementation status

- Go HTTP server: implemented.
- Static frontend: implemented.
- Market overview UI: implemented with sample data.
- Search and sector filter: implemented.
- Sector heatmap: implemented with sample data.
- Daily breadth by sector: implemented with sample data.
- Date controls: UI and API query parameters exist; demo provider returns a fixed sample snapshot.
- Real EGX quote feed: not connected.
- Telda MCP: not connected; must remain disconnected until market-only permissions and redistribution rights are verified.
- Individual stock history charts: planned, not yet implemented.
