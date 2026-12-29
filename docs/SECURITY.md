# Security & Privacy Model

> Context: **Personal, read-only ("watch only")** EGX market & Telda dashboard  
> Primary deployment: **Localhost (`127.0.0.1:8080`)** for the owner only  
> Updated: **2026-12-20**

---

## 1. Two Separate Security Boundaries

Even when the dashboard is **read-only (no trading / no placing orders)**, two distinct layers apply:

1. **Telda authentication (always required by Telda):**
   - Telda will not expose personal portfolio, cash balance, holdings, or transaction data without explicit owner approval inside the Telda app.
   - This integration must remain **read-only** (no order placement, money movement, or account settings modification).
2. **Dashboard authentication (depends on where it runs):**
   - **Local-only (`127.0.0.1:8080`):** Running without a `/login` screen is acceptable because only local processes on your machine can reach it. Bind strictly to `127.0.0.1`, **not** `:8080` / `0.0.0.0`.
   - **LAN or online hosting:** **Read-only is not public.** Without authentication, anyone who can reach the URL can see your cash balance, holdings, and transactions. Do **not** expose personal Telda endpoints on an unauthenticated network/URL — require either a private tunnel/VPN (e.g., Tailscale, Cloudflare Access) or dashboard login (HTTP-only SameSite cookies + CSRF + rate limiting).

---

## 2. Secrets & Local `.env` Handling

- `.env` holds real local secrets/configuration and **is ignored by Git** (`.gitignore` ignores `.env` and `.env.*`, while allowing `.env.example`).
- `.env.example` contains **placeholders only** and is safe to commit.
- Never hardcode or commit API keys, OAuth client secrets, session secrets, encryption keys, or Telda tokens.
- Never expose credentials or tokens in:
  - HTML, JS, CSS, or frontend bundle files
  - Browser `localStorage` / `sessionStorage` / cookies
  - URL query strings
  - API responses
  - Logs or error messages
- If Telda tokens are persisted to SQLite/disk, encrypt them at rest using `TELDA_TOKEN_ENCRYPTION_KEY` stored outside the database.
- Verify before committing that `git status` does not include `.env`.

---

## 3. Backend & Network Controls

- Keep all HTTP security headers enabled (`X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `Permissions-Policy`, strict `Content-Security-Policy`).
  - *Note:* `web/styles.css` currently imports Google Fonts while CSP sets `style-src 'self'`; either self-host the font files or explicitly allow `fonts.googleapis.com` / `fonts.gstatic.com`.
- Send `Cache-Control: no-store` on all responses containing personal account data (portfolio, holdings, cash balance, transactions, Telda connection status).
- Keep public market caches and private account caches strictly separated.
- Bind locally to `APP_ADDR=127.0.0.1:8080` (current `main.go` defaults to `:8080`, which listens on all interfaces — change default to `127.0.0.1:8080` when adding personal data).
- Never create a generic MCP proxy endpoint (`/api/mcp/call`). Allowlist only verified read-only tool calls in `internal/providers/telda/`.
- Use timeouts and validate/sanitize all external provider payloads before rendering. Avoid injecting unescaped HTML (`safe()` helper / proper DOM text APIs).

---

## 4. Logging & Redaction Policy

**Never log:**
- `Authorization` headers or bearer tokens
- `TELDA_CLIENT_SECRET`, `TELDA_TOKEN_ENCRYPTION_KEY`, `APP_SESSION_SECRET`, API keys
- Full MCP request/response bodies for personal endpoints
- Cash balances, holdings, transaction details, or account identifiers

**Safe to log:**
- Method, route path (without sensitive query params), status code, duration
- Provider name, error category, HTTP status from upstream (redacted)

---

## 5. Threat Checks Before Connecting Real Telda Data

- [ ] Server binds to `127.0.0.1` (not `0.0.0.0`) unless placed behind HTTPS + login or VPN/access gateway.
- [ ] `git check-ignore .env` confirms `.env` is ignored.
- [ ] No Telda token or secret appears anywhere under `web/` or in any `/api/*` JSON response.
- [ ] No order-placement or write tools are enabled or allowlisted.
- [ ] Personal routes return `Cache-Control: no-store`.
- [ ] Logs contain zero secrets or personal financial payloads.
- [ ] Disconnect/revoke cleanly removes stored Telda tokens.
- [ ] If Telda is disconnected or fails, private views show a clear disconnected/error state (never demo data).
