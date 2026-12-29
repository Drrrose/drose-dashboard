const $ = (id) => document.getElementById(id);

const state = {
  stocks: [],
  sectors: [],
  summary: null,
  indices: [],
  heatmap: null,
  watchlist: [],
  watchlistSet: new Set(),
  meta: null,
  sort: "market_cap",
  order: "desc",
  activeSymbol: null,
  activeRange: "1M",
  currentPage: "overview",
  // Heatmap treemap filters (all client-side over the fetched snapshot)
  tmSearch: "",
  tmDir: "all",
  tmMinMove: 0,
  tmSizeMode: "cap",
  tmScale: 3,
};

const money = (n) => new Intl.NumberFormat("en-EG", { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(n);
const compact = (n) => {
  if (n == null || Number.isNaN(n)) return "—";
  if (n >= 1e9) return (n / 1e9).toFixed(1) + "B";
  if (n >= 1e6) return (n / 1e6).toFixed(1) + "M";
  return Math.round(n).toLocaleString("en-EG");
};
const signedPct = (n) => `${n > 0 ? "+" : ""}${n.toFixed(2)}%`;
const signedVal = (n) => `${n > 0 ? "+" : ""}${money(n)}`;
const safe = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const formatTime = (iso) => {
  if (!iso) return "—";
  const d = new Date(iso);
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString("en-EG", { hour12: false });
};
const arrow = (n) => (n > 0 ? "▲" : n < 0 ? "▼" : "●");
const dirClass = (n) => (n > 0 ? "pos" : n < 0 ? "neg" : "neu");
const pnlClass = (n) => (n > 0 ? "positive" : n < 0 ? "negative" : "");
const pillPct = (pct, status) =>
  status === "unavailable" || pct == null
    ? `<span class="pill neu">N/A</span>`
    : `<span class="pill ${dirClass(pct)}">${arrow(pct)} ${signedPct(pct)}</span>`;
// Colour bucket from |pct| relative to the selected ±scale (state.tmScale):
// ratio 0→flat, then 5 steps to the saturated extreme. Tile colours come from
// CSS classes (never inline styles) so shading respects the 'self' CSP.
const heatClass = (pct, status) => {
  if (status === "unavailable") return "unavail";
  if (!pct) return "flat";
  const scale = state.tmScale > 0 ? state.tmScale : 3;
  const ratio = Math.min(Math.abs(pct) / scale, 1);
  const bucket = ratio <= 0.02 ? 1 : ratio <= 0.2 ? 1 : ratio <= 0.4 ? 2 : ratio <= 0.6 ? 3 : ratio <= 0.8 ? 4 : 5;
  return pct > 0 ? `g${bucket}` : `r${bucket}`;
};
// Format a backend decimal-string money value for display; non-numeric values pass through.
const fmtMoneyStr = (v) => {
  if (v == null || v === "") return null;
  const s = String(v).trim();
  if (/^-?\d+(\.\d+)?$/.test(s)) return new Intl.NumberFormat("en-EG", { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(Number(s));
  return s;
};
const parseNum = (v) => {
  if (v == null || v === "") return null;
  const n = Number(String(v).replace(/,/g, ""));
  return Number.isNaN(n) ? null : n;
};
let toastTimer = null;
function showToast(msg) {
  const el = $("toast");
  if (!el) return;
  el.textContent = msg;
  el.classList.add("show");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => el.classList.remove("show"), 2400);
}
// Theme: saved choice wins, otherwise follow the OS scheme. CSS keys off [data-theme].
function initTheme() {
  let saved = null;
  try { saved = localStorage.getItem("egx-theme"); } catch (_) { /* storage unavailable */ }
  const initial = saved || (window.matchMedia("(prefers-color-scheme: light)").matches ? "light" : "dark");
  document.documentElement.dataset.theme = initial;
  $("theme-toggle")?.addEventListener("click", () => {
    const next = document.documentElement.dataset.theme === "light" ? "dark" : "light";
    document.documentElement.dataset.theme = next;
    try { localStorage.setItem("egx-theme", next); } catch (_) { /* storage unavailable */ }
    showToast(next === "light" ? "Light theme on" : "Dark theme on");
  });
}

const sessionLabels = {
  open_indicative: "EGX OPEN (INDICATIVE)",
  closed_weekend: "CLOSED · WEEKEND",
  closed_after_hours: "CLOSED · AFTER HOURS",
};

async function apiGet(url) {
  const res = await fetch(url, { headers: { Accept: "application/json" } });
  const json = await res.json().catch(() => null);
  return { ok: res.ok, status: res.status, body: json };
}

function dateQuery(id) {
  const el = $(id);
  const date = el ? el.value : "";
  return date ? `date=${encodeURIComponent(date)}` : "";
}

function combineQuery(...parts) {
  const valid = parts.filter(Boolean);
  return valid.length ? `?${valid.join("&")}` : "";
}

async function loadMarket() {
  const dq = dateQuery("market-date");
  // Heatmap sector/search/direction filtering is client-side (instant);
  // the snapshot itself is fetched unfiltered by sector.
  const hq = combineQuery(dq);

  const refreshBtn = $("refresh-btn");
  refreshBtn?.classList.add("is-loading");
  if (refreshBtn) refreshBtn.disabled = true;
  try {
    const [sumRes, idxRes, stockRes, secRes, heatRes, wlRes] = await Promise.all([
      apiGet(`/api/v1/market/summary${combineQuery(dq)}`),
      apiGet(`/api/v1/market/indices${combineQuery(dq)}`),
      apiGet(`/api/v1/stocks${combineQuery(dq)}`),
      apiGet(`/api/v1/sectors${combineQuery(dq)}`),
      apiGet(`/api/v1/heatmap${hq}`),
      apiGet(`/api/v1/private/watchlist`),
    ]);

    if (!sumRes.ok || !stockRes.ok || !secRes.ok) {
      throw new Error("Market API error");
    }

    state.summary = sumRes.body.data;
    state.meta = sumRes.body.meta;
    state.indices = idxRes.ok ? idxRes.body.data : [];
    state.stocks = stockRes.body.data || [];
    state.sectors = secRes.body.data || [];
    state.heatmap = heatRes.ok ? heatRes.body.data : null;
    if (wlRes.ok) {
      state.watchlist = wlRes.body.data || [];
      state.watchlistSet = new Set(state.watchlist.map((w) => w.symbol));
    }

    renderHeader();
    renderIndices();
    renderSummary();
    renderTicker();
    renderFilters();
    renderStocks();
    renderHeatmap();
    renderBreadth();
    renderSectorsPage();
    renderWatchlist();
  } catch (err) {
    $("stocks-body").innerHTML = `<tr><td colspan="8" class="empty">Unable to load market data. Is the Go server running on 127.0.0.1:8080?</td></tr>`;
    $("treemap").innerHTML = `<div class="tm-empty">Unable to load heatmap data.</div>`;
    showToast("Could not load market data — is the server running?");
  } finally {
    refreshBtn?.classList.remove("is-loading");
    if (refreshBtn) refreshBtn.disabled = false;
  }
}

function renderTicker() {
  const track = $("ticker-track");
  if (!track) return;
  if (!state.stocks.length) {
    track.innerHTML = `<span class="ticker-item">No snapshot available</span>`;
    return;
  }
  const group = `<div class="ticker-group">` + state.stocks.map((s) => `
    <span class="ticker-item"><strong>${safe(s.symbol)}</strong><span>${money(s.price_egp)}</span><span class="${pnlClass(s.change_pct)}">${arrow(s.change_pct)} ${signedPct(s.change_pct)}</span></span>`).join("") + `</div>`;
  track.innerHTML = group + group;
}

function renderHeader() {
  const freshness = (state.meta?.freshness || "demo").toUpperCase();
  $("market-status").textContent = freshness === "DEMO" ? "DEMO DATA" : freshness;
  $("status-dot").classList.toggle("ok", freshness === "REAL_TIME");
  $("session-badge").textContent = sessionLabels[state.summary?.session_status] || "SESSION UNKNOWN";
  $("last-updated").textContent = `Updated ${formatTime(state.meta?.fetched_at)} · Source: ${state.meta?.provider || "demo"}`;
  if (state.meta?.notice) {
    $("data-notice").innerHTML = `<strong>${safe(state.meta.provider.toUpperCase())} mode:</strong> ${safe(state.meta.notice)}`;
  }
}

function renderIndices() {
  const items = state.indices.length
    ? state.indices
    : [{ symbol: "EGX30", name: "EGX 30", value: null, status: "unavailable" }];
  $("indices-row").innerHTML = items.map((idx) => {
    const unavail = idx.value == null || idx.status === "unavailable";
    const side = unavail
      ? `<span class="index-value muted">—</span><span class="chip chip-unavail">Unavailable</span>`
      : `<span class="index-value">${money(idx.value)}</span>` +
        (idx.change_pct != null ? pillPct(idx.change_pct) : "") +
        (idx.change != null ? `<span class="index-sub">${signedVal(idx.change)} today</span>` : "");
    return `
    <div class="index-card ${unavail ? "is-unavail" : ""}">
      <div><div class="index-name">${safe(idx.name)}</div><div class="index-symbol">${safe(idx.symbol)}</div></div>
      <div class="index-side">${side}</div>
    </div>`;
  }).join("");
}

function renderSummary() {
  const s = state.summary;
  if (!s) return;
  $("advancers").textContent = s.advancers;
  $("decliners").textContent = s.decliners;
  $("unchanged").textContent = s.unchanged;
  $("total").textContent = s.total;
  $("up-pct").textContent = `${s.up_pct.toFixed(1)}%`;
  $("down-pct").textContent = `${s.down_pct.toFixed(1)}%`;
  $("total-volume").textContent = `Total volume ${compact(s.total_volume)}`;
  $("total-value").textContent = s.total_value_egp != null ? `EGP ${compact(s.total_value_egp)}` : "—";

  const counted = s.advancers + s.decliners + s.unchanged;
  const seg = (id, n) => { const el = $(id); if (el) el.style.width = counted ? `${(n / counted) * 100}%` : "0%"; };
  seg("breadth-seg-up", s.advancers);
  seg("breadth-seg-down", s.decliners);
  seg("breadth-seg-flat", s.unchanged);

  renderMoverList("top-gainers", s.top_gainers || [], "No positive movers in view.");
  renderMoverList("top-losers", s.top_losers || [], "No negative movers in view.");
}

function renderMoverList(id, items, emptyText) {
  if (!items.length) {
    $(id).innerHTML = `<div class="empty">${safe(emptyText)}</div>`;
    return;
  }
  $(id).innerHTML = items.map((s, i) => `
    <button class="mover-row" type="button" data-symbol="${safe(s.symbol)}" aria-label="${safe(s.name)} ${signedPct(s.change_pct)}">
      <span class="mover-left"><span class="mover-rank">${i + 1}</span><strong>${safe(s.symbol)}</strong><span>${safe(s.name)}</span></span>
      <span class="mover-side"><span class="mover-price">EGP ${money(s.price_egp)}</span>${pillPct(s.change_pct)}</span>
    </button>`).join("");
  $(id).querySelectorAll(".mover-row").forEach((btn) => {
    btn.addEventListener("click", () => openStockDetail(btn.dataset.symbol));
  });
}

function renderFilters() {
  const current = $("sector-filter").value;
  const currentHeat = $("heatmap-sector-filter").value;
  const opts = `<option value="">All sectors</option>` + state.sectors.map((s) => `<option value="${safe(s.name)}">${safe(s.name)}</option>`).join("");
  $("sector-filter").innerHTML = opts;
  $("sector-filter").value = current;
  $("heatmap-sector-filter").innerHTML = opts;
  $("heatmap-sector-filter").value = currentHeat;
}

function sortedFilteredStocks() {
  const q = $("search").value.toLowerCase().trim();
  const sector = $("sector-filter").value;
  const filtered = state.stocks.filter((s) => {
    if (sector && s.sector !== sector) return false;
    if (q && !`${s.symbol} ${s.name} ${s.name_ar || ""}`.toLowerCase().includes(q)) return false;
    return true;
  });

  const dir = state.order === "asc" ? 1 : -1;
  filtered.sort((a, b) => {
    switch (state.sort) {
      case "symbol": return a.symbol.localeCompare(b.symbol) * dir;
      case "price": return (a.price_egp - b.price_egp) * dir;
      case "change": return (a.change_egp - b.change_egp) * dir;
      case "change_pct": return (a.change_pct - b.change_pct) * dir;
      case "volume": return (a.volume - b.volume) * dir;
      default: return (a.market_cap_egp - b.market_cap_egp) * dir;
    }
  });
  return filtered;
}

function renderStocks() {
  document.querySelectorAll(".sort-btn").forEach((b) => {
    const isActive = b.dataset.sort === state.sort;
    b.classList.toggle("active", isActive);
    if (!b.dataset.label) b.dataset.label = b.textContent.trim();
    b.innerHTML = `${safe(b.dataset.label)}${isActive ? `<span class="sort-arrow" aria-hidden="true">${state.order === "asc" ? "▲" : "▼"}</span>` : ""}`;
    b.setAttribute("aria-sort", isActive ? (state.order === "asc" ? "ascending" : "descending") : "none");
  });
  const filtered = sortedFilteredStocks();
  $("stocks-body").innerHTML = filtered.map((s) => {
    const saved = state.watchlistSet.has(s.symbol);
    const cls = pnlClass(s.change_pct);
    return `
      <tr class="stock-row" data-symbol="${safe(s.symbol)}" tabindex="0" aria-label="${safe(s.name)}">
        <td>
          <div class="company">
            <span class="ticker">${safe(s.symbol)}</span>
            <span>
              <span class="company-name">${safe(s.name)}</span>
              <span class="company-sub">${safe(s.name_ar || s.symbol)}</span>
            </span>
          </div>
        </td>
        <td><span class="sector-chip">${safe(s.sector)}</span></td>
        <td class="num"><strong>${money(s.price_egp)}</strong></td>
        <td class="num change ${cls}">${arrow(s.change_pct)} ${signedVal(s.change_egp)}</td>
        <td class="num">${pillPct(s.change_pct)}</td>
        <td class="num">${compact(s.volume)}</td>
        <td class="num">${s.has_market_cap ? compact(s.market_cap_egp) : "—"}</td>
        <td class="num"><button class="watch-btn ${saved ? "saved" : ""}" type="button" data-watch="${safe(s.symbol)}" aria-pressed="${saved}" aria-label="${saved ? "Remove from" : "Add to"} watchlist">${saved ? "★" : "☆"}</button></td>
      </tr>`;
  }).join("") || `<tr><td colspan="8" class="empty">No matching stocks. Try a different search or sector.</td></tr>`;

  $("stocks-body").querySelectorAll(".stock-row").forEach((row) => {
    row.addEventListener("click", (e) => {
      if (e.target.closest(".watch-btn")) return;
      openStockDetail(row.dataset.symbol);
    });
    row.addEventListener("keydown", (e) => {
      if ((e.key === "Enter" || e.key === " ") && !e.target.closest(".watch-btn")) {
        e.preventDefault();
        openStockDetail(row.dataset.symbol);
      }
    });
  });
  $("stocks-body").querySelectorAll(".watch-btn").forEach((btn) => {
    btn.addEventListener("click", (e) => {
      e.stopPropagation();
      toggleWatchlist(btn.dataset.watch);
    });
  });
  $("result-count").textContent = `${filtered.length} of ${state.stocks.length} stocks`;
}

// Squarified treemap layout: pack items (area ∝ value) into a rect with
// near-square tiles. Returns [{id,x,y,w,h}] in the input coordinate space.
function squarify(items, x, y, w, h) {
  const out = [];
  if (w <= 0 || h <= 0) return out;
  let total = 0;
  items.forEach((i) => { total += Math.max(Number(i.value) || 0, 0); });
  if (total <= 0) return out;
  const k = (w * h) / total;
  const nodes = items
    .map((i) => ({ id: i.id, area: Math.max(Number(i.value) || 0, 0) * k }))
    .filter((n) => n.area > 0)
    .sort((a, b) => b.area - a.area);
  let cx = x, cy = y, cw = w, ch = h, row = [];
  const rowArea = (r) => r.reduce((a, n) => a + n.area, 0);
  const worst = (r, side) => {
    if (!r.length || side <= 0) return Infinity;
    const s = rowArea(r);
    let mx = 0, mn = Infinity;
    r.forEach((n) => { mx = Math.max(mx, n.area); mn = Math.min(mn, n.area); });
    return Math.max((side * side * mx) / (s * s), (s * s) / (side * side * mn));
  };
  const flush = () => {
    if (!row.length || cw <= 0 || ch <= 0) { row = []; return; }
    const s = rowArea(row);
    if (cw >= ch) {
      const rw = s / ch;
      let yy = cy;
      row.forEach((n) => { const rh = n.area / rw; out.push({ id: n.id, x: cx, y: yy, w: rw, h: rh }); yy += rh; });
      cx += rw; cw -= rw;
    } else {
      const rh = s / cw;
      let xx = cx;
      row.forEach((n) => { const rw = n.area / rh; out.push({ id: n.id, x: xx, y: cy, w: rw, h: rh }); xx += rw; });
      cy += rh; ch -= rh;
    }
    row = [];
  };
  for (const n of nodes) {
    if (cw <= 0 || ch <= 0) break;
    const side = Math.min(cw, ch);
    if (!row.length || worst(row, side) >= worst(row.concat(n), side)) row.push(n);
    else { flush(); row.push(n); }
  }
  flush();
  return out;
}

const tmTier = (w, h) =>
  w >= 190 && h >= 84 ? "t-xl" : w >= 120 && h >= 56 ? "t-lg" : w >= 72 && h >= 40 ? "t-md" : w >= 40 && h >= 26 ? "t-sm" : "t-xs";

// Two-level treemap (Finviz-style): sectors are packed by total weight, tiles
// inside each sector block by their own weight. Layout runs in real pixels
// when the map is visible, else in a 1000×620 space mapped to percentages.
function renderHeatmap() {
  const wrap = $("treemap");
  const hm = state.heatmap;
  if (!hm || !hm.sectors?.length) {
    wrap.innerHTML = `<div class="tm-empty">No heatmap data available.</div>`;
    $("heatmap-table-body").innerHTML = "";
    return;
  }

  // ---- Client-side filtering (sector, search, direction, min move) ----
  const sectorSel = $("heatmap-sector-filter")?.value || "";
  const q = state.tmSearch || "";
  const passTile = (t) => {
    if (q && !`${t.symbol} ${t.name} ${t.name_ar || ""}`.toLowerCase().includes(q)) return false;
    if (state.tmDir === "gainers" && !(t.change_pct > 0)) return false;
    if (state.tmDir === "losers" && !(t.change_pct < 0)) return false;
    if (state.tmDir === "flat" && t.change_pct !== 0) return false;
    if (state.tmMinMove > 0 && Math.abs(t.change_pct || 0) < state.tmMinMove) return false;
    return true;
  };
  const sectors = hm.sectors
    .filter((s) => !sectorSel || s.name === sectorSel)
    .map((s) => ({ name: s.name, sector: s.sector, tiles: (s.tiles || []).filter(passTile) }))
    .filter((s) => s.tiles.length > 0);

  // ---- Tile weighting: market cap when requested + available, else equal ----
  const wantCap = state.tmSizeMode === "cap";
  const anyMissingCap = sectors.some((s) => s.tiles.some((t) => !(t.has_market_cap && t.market_cap_egp > 0)));
  const useCap = wantCap && !anyMissingCap;
  const weight = (t) => (useCap ? t.market_cap_egp : 1);
  const tileCount = sectors.reduce((a, s) => a + s.tiles.length, 0);

  $("sizing-disclosure").textContent = useCap
    ? `Tile area ∝ market cap · Colour = daily change, scale ±${state.tmScale}% · Click a tile for details.`
    : wantCap
      ? `Market cap unavailable for some tiles — equal sizing applied · Colour scale ±${state.tmScale}%.`
      : `Equal-sized tiles · Colour = daily change, scale ±${state.tmScale}% · Click a tile for details.`;
  $("heatmap-meta-note").textContent = `${state.meta?.provider === "demo" ? "Illustrative sample data · not live quotes" : "Source: " + (state.meta?.provider || "")} · ${tileCount} tiles`;
  const legMin = $("tm-leg-min"), legMax = $("tm-leg-max");
  if (legMin) legMin.textContent = `−${state.tmScale}%`;
  if (legMax) legMax.textContent = `+${state.tmScale}%`;

  if (!sectors.length) {
    wrap.innerHTML = `<div class="tm-empty">No tiles match these filters.<br><span class="small">Try widening the sector, direction, or minimum-move filters — or Reset filters.</span></div>`;
    $("heatmap-table-body").innerHTML = "";
    return;
  }

  // ---- Layout space: pixels when visible, normalised otherwise ----
  const wPx = wrap.clientWidth, hPx = wrap.clientHeight;
  const usePx = wPx > 80 && hPx > 80;
  const TW = usePx ? wPx : 1000;
  const TH = usePx ? hPx : 620;
  const GAP = usePx ? 2 : 2.5;
  const HDR = usePx ? 22 : 26;
  const setRect = (el, x, y, w, h) => {
    if (usePx) {
      el.style.left = `${x}px`; el.style.top = `${y}px`;
      el.style.width = `${w}px`; el.style.height = `${h}px`;
    } else {
      el.style.left = `${(x / TW) * 100}%`; el.style.top = `${(y / TH) * 100}%`;
      el.style.width = `${(w / TW) * 100}%`; el.style.height = `${(h / TH) * 100}%`;
    }
  };

  const secRects = squarify(
    sectors.map((s, i) => ({ id: i, value: s.tiles.reduce((a, t) => a + weight(t), 0) })),
    0, 0, TW, TH
  );
  const rectById = new Map(secRects.map((r) => [r.id, r]));
  const tileMap = new Map();
  wrap.innerHTML = "";

  sectors.forEach((sec, si) => {
    const r = rectById.get(si);
    if (!r || r.w < 24 || r.h < 24) return;
    const adv = sec.tiles.filter((t) => t.change_pct > 0).length;
    const dec = sec.tiles.filter((t) => t.change_pct < 0).length;
    const block = document.createElement("section");
    block.className = "tm-sector";
    setRect(block, r.x + GAP / 2, r.y + GAP / 2, r.w - GAP, r.h - GAP);
    block.setAttribute("aria-label", `${sec.name}: ${sec.tiles.length} stocks`);
    const head = document.createElement("div");
    head.className = "tm-sector-head";
    head.innerHTML = `<span>${safe(sec.name)}</span><span class="tm-sector-counts"><span class="up-c">▲${adv}</span> <span class="down-c">▼${dec}</span></span>`;
    block.appendChild(head);
    wrap.appendChild(block);

    const innerX = r.x + GAP / 2, innerY = r.y + GAP / 2 + HDR;
    const innerW = r.w - GAP, innerH = r.h - GAP - HDR;
    if (innerW <= 4 || innerH <= 4) return;
    const tileRects = squarify(sec.tiles.map((t, j) => ({ id: j, value: weight(t) })), innerX, innerY, innerW, innerH);
    const tileRectById = new Map(tileRects.map((tr) => [tr.id, tr]));
    sec.tiles.forEach((t, j) => {
      const tr = tileRectById.get(j);
      if (!tr) return;
      tileMap.set(t.symbol, t);
      const inset = usePx ? 1 : 1.4;
      const tw = Math.max(tr.w - inset * 2, 2), th = Math.max(tr.h - inset * 2, 2);
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = `tm-tile ${heatClass(t.change_pct, t.data_status)} ${tmTier(tw, th)}`;
      btn.dataset.symbol = t.symbol;
      const isUnavail = t.data_status === "unavail" || t.data_status === "unavailable";
      btn.setAttribute("aria-label", `${t.name} (${t.symbol}) ${isUnavail ? "unavailable" : signedPct(t.change_pct)}`);
      btn.innerHTML = `<strong>${safe(t.symbol)}</strong><span class="tile-pct">${isUnavail ? "N/A" : signedPct(t.change_pct)}</span>`;
      setRect(btn, tr.x + inset, tr.y + inset, tw, th);
      btn.addEventListener("click", () => openStockDetail(t.symbol));
      btn.addEventListener("mouseenter", (e) => showTooltip(t, e.clientX, e.clientY));
      btn.addEventListener("mousemove", (e) => moveTooltip(e.clientX, e.clientY));
      btn.addEventListener("mouseleave", hideTooltip);
      btn.addEventListener("focus", () => { const b = btn.getBoundingClientRect(); showTooltip(t, b.right, b.top); });
      btn.addEventListener("blur", hideTooltip);
      wrap.appendChild(btn);
    });
  });

  // Accessible table alternative (reflects the current filters)
  const rows = [];
  sectors.forEach((sec) => sec.tiles.forEach((t) => rows.push(t)));
  $("heatmap-table-body").innerHTML = rows.map((t) => `
    <tr>
      <td><strong>${safe(t.symbol)}</strong></td>
      <td>${safe(t.name)}</td>
      <td>${safe(t.sector)}</td>
      <td class="num">${t.data_status === "unavailable" ? "—" : money(t.price_egp)}</td>
      <td class="num">${t.data_status === "unavailable" ? "Unavailable" : pillPct(t.change_pct)}</td>
      <td class="num">${t.has_market_cap ? compact(t.market_cap_egp) : "—"}</td>
    </tr>`).join("") || `<tr><td colspan="6" class="empty">No tiles match the current filters.</td></tr>`;
}

function showTooltip(t, x, y) {
  const tt = $("tile-tooltip");
  tt.innerHTML = `
    <strong>${safe(t.symbol)} · ${safe(t.sector)}</strong>
    <div>${safe(t.name)}</div>
    <div class="tt-row"><span>Price</span><b>${t.data_status === "unavailable" ? "Unavailable" : "EGP " + money(t.price_egp)}</b></div>
    <div class="tt-row"><span>Daily move</span><b>${t.data_status === "unavailable" ? "—" : `${signedVal(t.change_egp)} (${signedPct(t.change_pct)})`}</b></div>
    <div class="tt-row"><span>Market cap</span><b>${t.has_market_cap ? "EGP " + compact(t.market_cap_egp) : "Unavailable"}</b></div>
    <div class="tt-row"><span>Updated</span><b>${safe(formatTime(t.updated_at))}</b></div>`;
  tt.classList.remove("hidden");
  moveTooltip(x, y);
}

function moveTooltip(x, y) {
  const tt = $("tile-tooltip");
  const offset = 14;
  const maxX = window.innerWidth - tt.offsetWidth - 12;
  const maxY = window.innerHeight - tt.offsetHeight - 12;
  tt.style.left = `${Math.max(8, Math.min(x + offset, maxX))}px`;
  tt.style.top = `${Math.max(8, Math.min(y + offset, maxY))}px`;
}

function hideTooltip() {
  $("tile-tooltip").classList.add("hidden");
}

function renderBreadth() {
  $("sector-breadth").innerHTML = state.sectors.map((s) => {
    const up = s.total ? (s.advancers / s.total) * 100 : 0;
    const down = s.total ? (s.decliners / s.total) * 100 : 0;
    return `
      <div class="breadth-row">
        <strong>${safe(s.name)}</strong>
        <div class="breadth-bar"><span class="breadth-up" data-w="${up}"></span><span class="breadth-down" data-w="${down}"></span></div>
        <span class="breadth-count">${s.advancers} ▲ / ${s.decliners} ▼ / ${s.unchanged} ●</span>
      </div>`;
  }).join("") || `<div class="empty">No sector breadth available.</div>`;
  applyBarWidths($("sector-breadth"));
}

// Bar widths are applied via the CSSOM (el.style) instead of inline style
// attributes, which the strict 'self' CSP would otherwise block.
function applyBarWidths(root) {
  if (!root) return;
  root.querySelectorAll("[data-w]").forEach((el) => {
    el.style.width = `${el.dataset.w}%`;
  });
}

function renderSectorsPage() {
  const grid = $("sectors-grid");
  if (!state.sectors.length) {
    grid.innerHTML = `<div class="panel empty-panel"><div class="empty">No sector data available.</div></div>`;
    return;
  }
  grid.innerHTML = state.sectors.map((s) => {
    const avg = s.unweighted_avg_change_pct;
    const up = s.total ? (s.advancers / s.total) * 100 : 0;
    const down = s.total ? (s.decliners / s.total) * 100 : 0;
    const moverBtn = (m, label) => m ? `
      <button class="sector-mover" type="button" data-open="${safe(m.symbol)}">
        <span><span class="sm-label">${label}</span><span class="sm-sym">${safe(m.symbol)}</span></span>
        ${pillPct(m.change_pct)}
      </button>` : "";
    // "Best/weakest performer" (not gainer/loser): in a one-stock or uniformly
    // up/down sector the extreme constituent may still be negative/positive.
    return `
    <article class="panel sector-big-card">
      <div class="sector-big-head">
        <div><p class="eyebrow">SECTOR</p><h2>${safe(s.name)}</h2></div>
        ${avg != null ? pillPct(avg) : `<span class="pill neu">—</span>`}
      </div>
      <div class="breadth-bar" role="img" aria-label="${s.advancers} advancing, ${s.decliners} declining, ${s.unchanged} unchanged">
        <span class="breadth-up" data-w="${up}"></span><span class="breadth-down" data-w="${down}"></span>
      </div>
      <div class="sector-meta">
        <span><b>${s.total}</b> stock${s.total === 1 ? "" : "s"}</span>
        <span><b>${s.advancers}▲ / ${s.decliners}▼ / ${s.unchanged}●</b></span>
        <span>Market cap <b>EGP ${compact(s.market_cap_egp)}</b></span>
      </div>
      ${moverBtn(s.top_gainer, "Best performer")}
      ${moverBtn(s.top_loser, "Weakest performer")}
    </article>`;
  }).join("");
  applyBarWidths(grid);
  grid.querySelectorAll("[data-open]").forEach((btn) => {
    btn.addEventListener("click", () => openStockDetail(btn.dataset.open));
  });
}

async function loadNews() {
  const sym = $("news-symbol").value.trim().toUpperCase();
  const res = await apiGet(`/api/v1/news${sym ? `?symbol=${encodeURIComponent(sym)}` : ""}`);
  if (!res.ok) {
    $("news-content").innerHTML = `<div class="panel empty-panel"><div class="empty">News feed temporarily unavailable. <button class="ghost-btn" type="button" data-retry-news>Retry</button></div></div>`;
    $("news-content").querySelector("[data-retry-news]")?.addEventListener("click", loadNews);
    return;
  }
  const items = res.body.data || [];
  if (!items.length) {
    $("news-content").innerHTML = `
      <div class="panel empty-panel">
        <div class="state-box">
          <span class="state-pill">NEWS UNCONFIGURED</span>
          <h2>No news provider connected yet</h2>
          <p class="muted">${safe(res.body.meta?.notice || "Configure a news source (NewsAPI, GNews, RSS, or verified Telda news tool) in .env.")}</p>
        </div>
      </div>`;
    return;
  }
  $("news-content").innerHTML = items.map((a) => {
    const title = typeof a.title === "string" ? a.title : (a.title?.en || a.title?.ar || "Untitled headline");
    const url = /^https?:\/\//i.test(a.url || "") ? a.url : "#";
    const symbols = (a.symbols || []).map((sym) => `<span class="ticker">${safe(sym)}</span>`).join("");
    return `
    <article class="news-card">
      <div class="news-meta">
        <span class="chip">${safe(a.source || "Unknown source")}</span>
        <span>Published ${safe(formatTime(a.published_at))}</span>
        ${symbols}
      </div>
      <h3><a href="${safe(url)}" target="_blank" rel="noopener noreferrer">${safe(title)} ↗</a></h3>
      ${a.summary ? `<p class="muted">${safe(a.summary)}</p>` : ""}
    </article>`;
  }).join("");
}

async function loadPrivateViews() {
  const [portRes, holdRes, txRes, connRes] = await Promise.all([
    apiGet("/api/v1/private/portfolio"),
    apiGet("/api/v1/private/holdings"),
    apiGet("/api/v1/private/transactions"),
    apiGet("/api/v1/private/connections/telda"),
  ]);

  const portEl = $("portfolio-content");
  portEl.className = "panel";
  if (!portRes.ok) {
    portEl.innerHTML = renderDisconnectedState("TELDA NOT CONNECTED", portRes.body?.error?.message || "Connect Telda MCP after Phase 0 discovery to display your real portfolio.");
  } else {
    portEl.innerHTML = renderPortfolio(portRes.body.data, holdRes.ok ? holdRes.body.data : null, portRes.body.meta);
  }

  const txEl = $("transactions-content");
  txEl.className = "panel";
  if (!txRes.ok) {
    txEl.innerHTML = renderDisconnectedState("TELDA NOT CONNECTED", txRes.body?.error?.message || "Connect Telda MCP after Phase 0 discovery to view read-only transactions.");
  } else {
    txEl.innerHTML = renderTransactions(txRes.body.data, txRes.body.meta);
  }

  if (connRes.ok) {
    const c = connRes.body.data;
    const hashQuery = window.location.hash.includes("?") ? new URLSearchParams(window.location.hash.split("?")[1]) : new URLSearchParams();
    const oauthErr = hashQuery.get("telda_error");
    const oauthOk = hashQuery.get("telda") === "connected";
    const banner = oauthErr
      ? `<div class="notice"><strong>OAuth error:</strong> ${safe(oauthErr)}</div>`
      : oauthOk
        ? `<div class="notice notice-ok"><strong>Connected:</strong> Telda MCP in read-only mode (trading:read).</div>`
        : "";
    $("connections-content").innerHTML = `
      ${banner}
      <div class="state-box">
        <span class="state-pill ${c.connected ? "ok" : ""}">${c.connected ? "CONNECTED · READ-ONLY" : "DISCONNECTED · READY FOR CIMD"}</span>
        <h2>Telda MCP Integration</h2>
        <p class="muted">${safe(c.message)}</p>
      </div>
      <div class="kv-grid">
        <div class="kv-item"><span>Endpoint</span><strong>${safe(c.endpoint)}</strong></div>
        <div class="kv-item"><span>Issuer</span><strong>${safe(c.issuer || "https://auth.telda.app")}</strong></div>
        <div class="kv-item"><span>Required scope</span><strong>${safe(c.required_scope || "trading:read")} (write scope rejected)</strong></div>
        <div class="kv-item"><span>Granted scopes</span><strong>${safe((c.granted_scopes || []).join(", ") || "None granted yet")}</strong></div>
        <div class="kv-item"><span>Client auth mode</span><strong>${safe(c.client_auth_mode || "pkce_s256_cimd")}</strong></div>
        <div class="kv-item"><span>Discovery status</span><strong>${safe(c.discovery_status)}</strong></div>
        <div class="kv-item"><span>Allowlisted read-only tools</span><strong>${c.allowlisted_read_tools?.length || 0} verified (15 writes blocked)</strong></div>
      </div>
      <div class="detail-actions conn-actions">
        <div class="filters">
          <button id="telda-connect-btn" class="primary-btn" type="button">Connect Telda (read-only)</button>
          <button id="telda-disconnect-btn" class="ghost-btn" type="button">Disconnect</button>
        </div>
        <span id="telda-action-msg" class="muted small"></span>
      </div>`;
    $("telda-connect-btn")?.addEventListener("click", async () => {
      const msg = $("telda-action-msg");
      const res = await fetch("/api/v1/private/connections/telda/start", { method: "POST" });
      const json = await res.json().catch(() => null);
      if (!res.ok) {
        msg.textContent = json?.error?.message || "Unable to start Telda OAuth flow.";
        return;
      }
      if (json?.data?.authorize_url) {
        window.location.href = json.data.authorize_url;
      }
    });
    $("telda-disconnect-btn")?.addEventListener("click", async () => {
      const res = await fetch("/api/v1/private/connections/telda/disconnect", { method: "POST" });
      if (res.ok) {
        window.location.hash = "#connections";
        loadPrivateViews();
      }
    });
  }
}

// Generic key/value rendering for unexpected-but-valid provider shapes:
// shows top-level scalar fields only, never fabricated values.
function renderKvFallback(data, title) {
  if (!data || typeof data !== "object") return `<div class="state-box"><h2>${safe(title)}</h2><p class="muted">No data returned.</p></div>`;
  const entries = Object.entries(data).filter(([, v]) => v == null || ["string", "number", "boolean"].includes(typeof v));
  if (!entries.length) return `<div class="state-box"><h2>${safe(title)}</h2><p class="muted">The provider returned data in an unrecognised shape.</p></div>`;
  return `<div class="panel-section"><h2>${safe(title)}</h2><div class="kv-grid">${entries.map(([k, v]) => `
    <div class="kv-item"><span>${safe(k.replaceAll("_", " "))}</span><strong>${safe(v === null ? "—" : String(v))}</strong></div>`).join("")}</div></div>`;
}

function renderPortfolio(p, holdingsData, meta) {
  if (!p || typeof p !== "object" || Array.isArray(p)) return renderKvFallback(p, "Portfolio");
  const cards = [
    ["Total value", p.total_value_egp],
    ["Cash balance", p.cash_balance_egp],
    ["Invested value", p.invested_value_egp],
  ].map(([label, v]) => {
    const formatted = fmtMoneyStr(v);
    return formatted == null
      ? `<div class="private-stat"><span>${label}</span><strong class="muted">—</strong><small class="muted">Not provided by Telda</small></div>`
      : `<div class="private-stat"><span>${label}</span><strong>EGP ${safe(formatted)}</strong></div>`;
  }).join("");

  const holdings = (Array.isArray(holdingsData) && holdingsData.length ? holdingsData : null)
    || (Array.isArray(p.holdings) ? p.holdings : []);
  const plCell = (v) => {
    const n = parseNum(v);
    const formatted = fmtMoneyStr(v);
    if (formatted == null) return "—";
    return `<span class="${n == null ? "" : pnlClass(n)}">${n != null && n !== 0 ? `${arrow(n)} ` : ""}${safe(formatted)}</span>`;
  };
  const holdingsHtml = holdings.length ? `
    <div class="panel-section">
      <h2>Holdings <span class="chip">${holdings.length} positions</span></h2>
      <div class="table-wrap"><table>
        <thead><tr><th>Symbol</th><th>Company</th><th class="num">Quantity</th><th class="num">Avg cost (EGP)</th><th class="num">Price (EGP)</th><th class="num">Market value (EGP)</th><th class="num">Unrealized P/L (EGP)</th></tr></thead>
        <tbody>${holdings.map((h) => `<tr>
          <td><strong>${safe(h.symbol || "—")}</strong></td>
          <td>${safe(h.name || "—")}</td>
          <td class="num">${safe(h.quantity ?? "—")}</td>
          <td class="num">${safe(fmtMoneyStr(h.avg_cost_egp) ?? "—")}</td>
          <td class="num">${safe(fmtMoneyStr(h.price_egp) ?? "—")}</td>
          <td class="num">${safe(fmtMoneyStr(h.market_value_egp) ?? "—")}</td>
          <td class="num change">${plCell(h.unrealized_pl_egp)}</td>
        </tr>`).join("")}</tbody>
      </table></div>
    </div>` : `<div class="panel-section"><p class="muted">No holdings were returned by Telda for this account.</p></div>`;

  const note = p.prices_note || meta?.notice;
  return `
    ${note ? `<div class="notice notice-info panel-notice"><strong>Telda:</strong> ${safe(note)}</div>` : ""}
    <div class="private-stats">${cards}</div>
    ${holdingsHtml}`;
}

function renderTransactions(tx, meta) {
  const rows = Array.isArray(tx) ? tx : (Array.isArray(tx?.transactions) ? tx.transactions : null);
  if (!rows) return renderKvFallback(tx, "Transactions");
  if (!rows.length) {
    return `<div class="state-box"><span class="state-pill ok">CONNECTED</span><h2>No transactions returned</h2><p class="muted">Telda returned an empty transaction history for this account. Nothing has been fabricated.</p></div>`;
  }
  const statusCell = (s) => {
    if (!s) return "—";
    const cls = /fail|cancel|reject/i.test(s) ? "status-bad" : /complete|filled|success|settled/i.test(s) ? "status-good" : "status-neutral";
    return `<span class="${cls}"><strong>${safe(s)}</strong></span>`;
  };
  return `<div class="panel-section">
    <h2>Transactions <span class="chip">${rows.length} shown</span></h2>
    <div class="table-wrap"><table>
      <thead><tr><th>Date</th><th>Symbol</th><th>Type</th><th class="num">Quantity</th><th class="num">Unit price (EGP)</th><th class="num">Net amount (EGP)</th><th>Status</th></tr></thead>
      <tbody>${rows.map((t) => `<tr>
        <td>${safe(t.date ? formatTime(t.date) : "—")}</td>
        <td><strong>${safe(t.symbol || "—")}</strong></td>
        <td>${safe(t.type || "—")}</td>
        <td class="num">${safe(t.quantity ?? "—")}</td>
        <td class="num">${safe(fmtMoneyStr(t.unit_price_egp) ?? "—")}</td>
        <td class="num">${safe(fmtMoneyStr(t.net_amount_egp) ?? "—")}</td>
        <td>${statusCell(t.status)}</td>
      </tr>`).join("")}</tbody>
    </table></div>
    ${meta?.notice ? `<p class="muted small">${safe(meta.notice)}</p>` : ""}
  </div>`;
}

function renderDisconnectedState(pill, msg) {
  return `
    <div class="state-box">
      <span class="state-pill">${safe(pill)}</span>
      <h2>No personal account data shown</h2>
      <p class="muted">${safe(msg)}</p>
      <button class="primary-btn" type="button" data-goto="connections">Open Connections</button>
      <p class="muted small">Inspect the Telda MCP discovery checklist and read-only status there.</p>
    </div>`;
}

function renderWatchlist() {
  const bySymbol = new Map(state.stocks.map((s) => [s.symbol, s]));
  const countEl = $("watchlist-count");
  if (countEl) countEl.textContent = `${state.watchlist.length} saved`;
  $("watchlist-body").innerHTML = state.watchlist.map((item) => {
    const s = bySymbol.get(item.symbol);
    return `
      <tr>
        <td><span class="ticker">${safe(item.symbol)}</span></td>
        <td>${s ? `<strong>${safe(s.name)}</strong><span class="company-sub">${safe(s.name_ar || "")}</span>` : `<span class="muted">Outside current snapshot</span>`}</td>
        <td class="num">${s ? `<strong>${money(s.price_egp)}</strong>` : "—"}</td>
        <td class="num">${s ? pillPct(s.change_pct) : "—"}</td>
        <td>${safe(item.note || "—")}</td>
        <td class="muted">${safe(formatTime(item.added_at))}</td>
        <td class="num"><button class="danger-btn" type="button" data-remove="${safe(item.symbol)}">Remove</button></td>
      </tr>`;
  }).join("") || `<tr><td colspan="7" class="empty">No symbols saved yet. Use the form above or click ☆ on any stock in the directory.</td></tr>`;

  $("watchlist-body").querySelectorAll("[data-remove]").forEach((btn) => {
    btn.addEventListener("click", () => removeWatchlistSymbol(btn.dataset.remove));
  });
}

async function toggleWatchlist(symbol) {
  if (state.watchlistSet.has(symbol)) {
    await removeWatchlistSymbol(symbol);
  } else {
    await addWatchlistSymbol(symbol, "");
  }
}

async function addWatchlistSymbol(symbol, note) {
  const res = await fetch("/api/v1/private/watchlist", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ symbol, note }),
  });
  const json = await res.json().catch(() => null);
  const fb = $("watchlist-feedback");
  if (!res.ok) {
    fb.textContent = json?.error?.message || "Failed to add symbol.";
    fb.className = "inline-feedback err";
    return false;
  }
  fb.textContent = `Added ${json.data.symbol} to local app watchlist.`;
  fb.className = "inline-feedback";
  showToast(`★ ${json.data.symbol} added to your watchlist`);
  await refreshWatchlist();
  return true;
}

async function removeWatchlistSymbol(symbol) {
  const res = await fetch(`/api/v1/private/watchlist/${encodeURIComponent(symbol)}`, { method: "DELETE" });
  if (res.ok) {
    showToast(`${symbol} removed from your watchlist`);
    await refreshWatchlist();
  }
}

async function refreshWatchlist() {
  const res = await apiGet("/api/v1/private/watchlist");
  if (res.ok) {
    state.watchlist = res.body.data || [];
    state.watchlistSet = new Set(state.watchlist.map((w) => w.symbol));
    renderWatchlist();
    renderStocks();
    updateDetailWatchButton();
  }
}

async function openStockDetail(symbol) {
  state.activeSymbol = symbol;
  const s = state.stocks.find((x) => x.symbol === symbol);
  if (!s) return;

  $("detail-sector").textContent = `${s.sector.toUpperCase()} · ${s.symbol}`;
  $("detail-title").textContent = s.name;
  $("detail-arabic").textContent = s.name_ar || "";
  $("detail-hero").innerHTML = `
    <div class="detail-hero">
      <div class="detail-hero-left">
        <span class="detail-price">EGP ${money(s.price_egp)}</span>
        <span class="pill lg ${dirClass(s.change_pct)}">${arrow(s.change_pct)} ${signedVal(s.change_egp)} (${signedPct(s.change_pct)})</span>
      </div>
      <span class="muted small">${s.prev_close_egp != null ? `Prev close EGP ${money(s.prev_close_egp)}` : "Prev close unavailable"} · ${safe(s.data_status || "—")}</span>
    </div>`;
  $("detail-stats").innerHTML = `
    <div class="kv-item"><span>Prev close (EGP)</span><strong>${s.prev_close_egp != null ? money(s.prev_close_egp) : "—"}</strong></div>
    <div class="kv-item"><span>Volume</span><strong>${compact(s.volume)}</strong></div>
    <div class="kv-item"><span>Market cap (EGP)</span><strong>${s.has_market_cap ? "EGP " + compact(s.market_cap_egp) : "Unavailable"}</strong></div>
    <div class="kv-item"><span>Traded value (EGP)</span><strong>${s.traded_value_egp != null ? "EGP " + compact(s.traded_value_egp) : "—"}</strong></div>
    <div class="kv-item"><span>Sector</span><strong>${safe(s.sector)}</strong></div>
    <div class="kv-item"><span>Last updated</span><strong>${safe(formatTime(s.updated_at))}</strong></div>`;
  $("detail-provenance").textContent = `Source: ${state.meta?.provider || "demo"} · Updated ${formatTime(s.updated_at)}`;
  updateDetailWatchButton();
  $("detail-backdrop").classList.remove("hidden");
  await loadStockHistory(symbol, state.activeRange);
}

function updateDetailWatchButton() {
  if (!state.activeSymbol) return;
  const saved = state.watchlistSet.has(state.activeSymbol);
  $("detail-watch-btn").textContent = saved ? "Remove from watchlist" : "Add to watchlist";
}

async function loadStockHistory(symbol, range) {
  state.activeRange = range;
  document.querySelectorAll(".range-btn").forEach((b) => b.classList.toggle("active", b.dataset.range === range));
  $("history-content").innerHTML = `<div class="empty">Loading history…</div>`;
  const res = await apiGet(`/api/v1/stocks/${encodeURIComponent(symbol)}/prices?range=${encodeURIComponent(range)}`);
  if (!res.ok) {
    $("history-content").innerHTML = chartEmptyState("Historical price data unavailable for this range.");
    return;
  }
  const h = res.body.data;
  if (!h.supported || !h.observations?.length) {
    $("history-content").innerHTML = chartEmptyState(res.body.meta?.notice || "Historical prices are not supported by the active provider.");
    return;
  }
  $("history-content").innerHTML = renderPriceChart(h);
}

function chartEmptyState(msg) {
  return `<div class="chart-empty">
    <span class="ce-icon"><svg width="20" height="20" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M4 20V12m6 8V8m6 12v-6m4 6H2" stroke="currentColor" stroke-width="2" stroke-linecap="round"/></svg></span>
    <strong>No chart data</strong>
    <span class="small">${safe(msg)}</span>
  </div>`;
}

// SVG price chart (plus volume bars when the provider supplies them).
// SVG presentation is via CSS classes so it follows the active theme + CSP.
function renderPriceChart(h) {
  const obs = h.observations.filter((o) => o && Number.isFinite(Number(o.close_egp)));
  if (obs.length < 2) return chartEmptyState("Not enough observations to draw a chart.");
  const closes = obs.map((o) => Number(o.close_egp));
  const vols = obs.map((o) => (o.volume != null && Number.isFinite(Number(o.volume)) ? Number(o.volume) : null));
  const hasVol = vols.some((v) => v != null);
  const first = closes[0];
  const last = closes[closes.length - 1];
  const periodPct = first !== 0 ? ((last - first) / Math.abs(first)) * 100 : 0;
  const up = last >= first;
  const dir = up ? "up" : "down";

  const W = 560, H = 210, padL = 10, padR = 10, padT = 18, padB = 26;
  const min = Math.min(...closes), max = Math.max(...closes);
  const span = (max - min) || Math.abs(max) * 0.02 || 1;
  const lo = min - span * 0.08, hi = max + span * 0.08;
  const x = (i) => padL + (i / (closes.length - 1)) * (W - padL - padR);
  const y = (v) => padT + (1 - (v - lo) / (hi - lo)) * (H - padT - padB);
  const pts = closes.map((v, i) => `${x(i).toFixed(1)},${y(v).toFixed(1)}`);
  const area = `${padL},${H - padB} ${pts.join(" ")} ${x(closes.length - 1).toFixed(1)},${H - padB}`;
  const midY = y((lo + hi) / 2);

  let chart = `<svg viewBox="0 0 ${W} ${H}" role="img" aria-label="Price chart, ${safe(h.symbol || "")} ${safe(h.range || "")}">
    <defs><linearGradient id="priceGrad" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0" class="grad-${dir}-a"/><stop offset="1" class="grad-${dir}-b"/>
    </linearGradient></defs>
    <line class="chart-grid" x1="${padL}" y1="${midY.toFixed(1)}" x2="${W - padR}" y2="${midY.toFixed(1)}"/>
    <polygon points="${area}" fill="url(#priceGrad)"/>
    <polyline class="chart-line ${dir}" points="${pts.join(" ")}"/>
    <circle cx="${x(0).toFixed(1)}" cy="${y(first).toFixed(1)}" r="3" fill="var(--surface)" stroke="var(--line-strong)" stroke-width="1.5"/>
    <circle class="chart-dot-last ${dir}" cx="${x(closes.length - 1).toFixed(1)}" cy="${y(last).toFixed(1)}" r="4"/>
    <text class="chart-label" x="${padL}" y="12">${money(max)}</text>
    <text class="chart-label" x="${padL}" y="${(H - padB - 4).toFixed(1)}">${money(min)}</text>
    <text class="chart-label" x="${W - padR}" y="${Math.max(12, y(last) - 8).toFixed(1)}" text-anchor="end">${money(last)}</text>
    <text class="chart-label" x="${padL}" y="${H - 4}">${safe(obs[0].date || "")}</text>
    <text class="chart-label" x="${W - padR}" y="${H - 4}" text-anchor="end">${safe(obs[obs.length - 1].date || "")}</text>
  </svg>`;

  if (hasVol) {
    const maxVol = Math.max(...vols.filter((v) => v != null), 1);
    const VH = 52, bw = (W - padL - padR) / closes.length;
    const bars = vols.map((v, i) => v == null ? "" : `<rect class="vol-bar" x="${(padL + i * bw + 1).toFixed(1)}" y="${(VH - (v / maxVol) * (VH - 6)).toFixed(1)}" width="${Math.max(1, bw - 2).toFixed(1)}" height="${((v / maxVol) * (VH - 6)).toFixed(1)}" rx="1"/>`).join("");
    chart += `<svg class="vol-chart" viewBox="0 0 ${W} ${VH + 16}" role="img" aria-label="Volume chart">${bars}<text class="chart-label" x="${padL}" y="${VH + 12}">Volume · max ${compact(maxVol)}</text></svg>`;
  }

  return `<div class="chart-stats">
      <span class="chip">${safe(h.range || "")} · ${safe(h.frequency || "observations")}</span>
      <span>${obs.length} observations</span>
      <span>Adjusted: ${safe(h.adjusted || "unknown")}</span>
      ${pillPct(periodPct)}<span class="small">period change, first → last</span>
    </div>
    <div class="chart-box">${chart}</div>`;
}

const PAGES = ["overview", "heatmap", "sectors", "news", "portfolio", "watchlist", "transactions", "connections"];
const pageFromHash = () => {
  const page = window.location.hash.split("?")[0].slice(1);
  return PAGES.includes(page) ? page : null;
};

function scrollTopInstant() {
  // Page tabs always open at the top. (#heatmap is a pure route with no
  // matching element id, so the browser never anchor-jumps on deep links.)
  document.documentElement.style.scrollBehavior = "auto";
  window.scrollTo(0, 0);
  requestAnimationFrame(() => { document.documentElement.style.scrollBehavior = ""; });
}

function switchPage(page, opts = {}) {
  if (!PAGES.includes(page)) page = "overview";
  state.currentPage = page;
  scrollTopInstant();
  document.querySelectorAll(".nav-btn").forEach((b) => b.classList.toggle("active", b.dataset.page === page));
  document.querySelectorAll(".page").forEach((p) => p.classList.toggle("active", p.id === `${page}-page`));
  // The heatmap goes full-bleed (edge-to-edge treemap, reference style);
  // re-layout in real pixels once the page is measurable.
  $("app-main")?.classList.toggle("wide", page === "heatmap");
  if (page === "heatmap") requestAnimationFrame(() => renderHeatmap());
  // Keep the URL shareable without firing hashchange (replaceState) and
  // without dropping Telda OAuth result params on #connections?telda=…
  if (!opts.fromHash && window.location.hash.split("?")[0] !== `#${page}`) {
    history.replaceState(null, "", `#${page}`);
  }
  if (page === "news") loadNews();
  if (page === "portfolio" || page === "transactions" || page === "connections") loadPrivateViews();
  if (page === "watchlist") refreshWatchlist();
}

// Event wiring
document.querySelectorAll(".nav-btn").forEach((btn) => btn.addEventListener("click", () => switchPage(btn.dataset.page)));
document.querySelectorAll("[data-go]").forEach((el) => el.addEventListener("click", (e) => {
  e.preventDefault();
  switchPage(el.dataset.go);
}));
document.querySelectorAll(".sort-btn").forEach((btn) => btn.addEventListener("click", () => {
  const key = btn.dataset.sort;
  if (state.sort === key) {
    state.order = state.order === "desc" ? "asc" : "desc";
  } else {
    state.sort = key;
    state.order = key === "symbol" ? "asc" : "desc";
  }
  renderStocks();
}));

$("search").addEventListener("input", renderStocks);
$("sector-filter").addEventListener("change", renderStocks);
$("market-date").addEventListener("change", loadMarket);
$("heatmap-date").addEventListener("change", () => {
  $("market-date").value = $("heatmap-date").value;
  loadMarket();
});
$("heatmap-sector-filter").addEventListener("change", renderHeatmap);
// Treemap filter toolbar (all client-side)
$("tm-search")?.addEventListener("input", (e) => { state.tmSearch = e.target.value.trim().toLowerCase(); renderHeatmap(); });
$("tm-dir")?.addEventListener("change", (e) => { state.tmDir = e.target.value; renderHeatmap(); });
$("tm-minmove")?.addEventListener("input", (e) => {
  state.tmMinMove = Number(e.target.value);
  $("tm-minmove-val").textContent = state.tmMinMove > 0 ? `≥ ${state.tmMinMove}%` : "Any";
  renderHeatmap();
});
document.querySelectorAll("#tm-size button").forEach((btn) => btn.addEventListener("click", () => {
  document.querySelectorAll("#tm-size button").forEach((b) => b.classList.toggle("active", b === btn));
  state.tmSizeMode = btn.dataset.size;
  renderHeatmap();
}));
document.querySelectorAll("#tm-scale button").forEach((btn) => btn.addEventListener("click", () => {
  document.querySelectorAll("#tm-scale button").forEach((b) => b.classList.toggle("active", b === btn));
  state.tmScale = Number(btn.dataset.scale);
  renderHeatmap();
}));
$("tm-reset")?.addEventListener("click", () => {
  state.tmSearch = ""; state.tmDir = "all"; state.tmMinMove = 0; state.tmSizeMode = "cap"; state.tmScale = 3;
  $("tm-search").value = ""; $("tm-dir").value = "all"; $("tm-minmove").value = "0"; $("tm-minmove-val").textContent = "Any";
  $("heatmap-sector-filter").value = "";
  document.querySelectorAll("#tm-size button").forEach((b) => b.classList.toggle("active", b.dataset.size === "cap"));
  document.querySelectorAll("#tm-scale button").forEach((b) => b.classList.toggle("active", b.dataset.scale === "3"));
  renderHeatmap();
  showToast("Heatmap filters reset");
});
let resizeTimer = null;
window.addEventListener("resize", () => {
  if (state.currentPage !== "heatmap") return;
  clearTimeout(resizeTimer);
  resizeTimer = setTimeout(renderHeatmap, 160);
});
$("refresh-btn").addEventListener("click", loadMarket);
$("toggle-heatmap-table").addEventListener("click", () => {
  const wrap = $("heatmap-table-wrap");
  const showing = wrap.classList.toggle("hidden");
  $("toggle-heatmap-table").textContent = showing ? "Table view" : "Hide table";
});
$("news-refresh").addEventListener("click", loadNews);
$("watchlist-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const ok = await addWatchlistSymbol($("watchlist-symbol").value, $("watchlist-note").value);
  if (ok) {
    $("watchlist-symbol").value = "";
    $("watchlist-note").value = "";
  }
});
$("detail-close").addEventListener("click", () => $("detail-backdrop").classList.add("hidden"));
$("detail-backdrop").addEventListener("click", (e) => {
  if (e.target === $("detail-backdrop")) $("detail-backdrop").classList.add("hidden");
});
$("detail-watch-btn").addEventListener("click", () => {
  if (state.activeSymbol) toggleWatchlist(state.activeSymbol);
});
document.querySelectorAll(".range-btn").forEach((btn) => btn.addEventListener("click", () => {
  if (state.activeSymbol) loadStockHistory(state.activeSymbol, btn.dataset.range);
}));
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape") {
    $("detail-backdrop").classList.add("hidden");
    hideTooltip();
    return;
  }
  const tag = document.activeElement?.tagName || "";
  if (e.key === "/" && !["INPUT", "TEXTAREA", "SELECT"].includes(tag)) {
    e.preventDefault();
    switchPage("overview");
    $("search")?.focus();
  }
});
// Delegated navigation for buttons rendered into private empty states.
document.addEventListener("click", (e) => {
  const target = e.target.closest("[data-goto]");
  if (target) switchPage(target.dataset.goto);
});
window.addEventListener("hashchange", () => {
  const page = pageFromHash();
  if (page) switchPage(page, { fromHash: true });
});

if ("scrollRestoration" in history) history.scrollRestoration = "manual";
initTheme();
loadMarket();
{
  const initial = pageFromHash();
  if (initial && initial !== "overview") switchPage(initial, { fromHash: true });
}
