"use strict";

const $ = (id) => document.getElementById(id);
const $$ = (sel) => [...document.querySelectorAll(sel)];

const ICONS = {
  "scan-line": "M3 7V5a2 2 0 0 1 2-2h2M17 3h2a2 2 0 0 1 2 2v2M21 17v2a2 2 0 0 1-2 2h-2M7 21H5a2 2 0 0 1-2-2v-2M7 12h10",
  printer: "M6 9V2h12v7M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2M6 14h12v8H6z",
  moon: "M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z",
  sun: "M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8zM12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41",
  settings: "M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z",
  "rotate-ccw": "M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8M3 3v5h5",
  "rotate-cw": "M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8M21 3v5h-5",
  "trash-2": "M3 6h18M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2M10 11v6M14 11v6",
  plus: "M5 12h14M12 5v14",
  download: "M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4M7 10l5 5 5-5M12 15V3",
  "folder-open": "M6 14l1.5-2.9A2 2 0 0 1 9.24 10H20a2 2 0 0 1 1.94 2.5l-1.54 6a2 2 0 0 1-1.95 1.5H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h3.9a2 2 0 0 1 1.69.9l.81 1.2a2 2 0 0 0 1.67.9H18a2 2 0 0 1 2 2v2",
  "file-plus": "M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zM14 2v6h6M12 18v-6M9 15h6",
  "file-text": "M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zM14 2v6h6M16 13H8M16 17H8M10 9H8",
  palette: "M12 22a10 10 0 1 1 10-10c0 2.5-2 3-3.5 3H16a2 2 0 0 0-1.5 3.3A2 2 0 0 1 12 22zM7.5 10.5h.01M10.5 7.5h.01M15.5 7.5h.01",
  image: "M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2zM9 11a2 2 0 1 0 0-4 2 2 0 0 0 0 4zM21 15l-3.09-3.09a2 2 0 0 0-2.82 0L6 21",
  x: "M18 6 6 18M6 6l12 12",
  check: "M20 6 9 17l-5-5",
  "chevron-left": "m15 18-6-6 6-6",
  "chevron-down": "m6 9 6 6 6-6",
  "chevron-right": "m9 18 6-6-6-6",
  "triangle-alert": "m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3M12 9v4M12 17h.01",
  "circle-check": "M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0zM9 12l2 2 4-4",
  "circle-pause": "M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0zM10 15V9M14 15V9",
  info: "M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0zM12 16v-4M12 8h.01",
};

function icon(name, size = 16) {
  return `<svg class="ic" width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${ICONS[name] || ""}"/></svg>`;
}
function hydrateIcons(root = document) {
  for (const el of root.querySelectorAll("i[data-icon]")) el.outerHTML = icon(el.dataset.icon);
}

const PAPER_LINES = `<line x1="118" y1="22" x2="146" y2="22" class="l1"/><line x1="116" y1="31" x2="164" y2="31"/><line x1="115" y1="37" x2="165" y2="37"/><line x1="115" y1="43" x2="166" y2="43"/><line x1="114" y1="49" x2="150" y2="49"/><line x1="114" y1="56" x2="162" y2="56"/>`;
const PAPER = `<polygon points="100,66 180,66 172,12 108,12"/>`;
const FEEDER_SVG = `
<svg viewBox="0 0 280 160" role="img" class="fi">
  <g data-show="glass"><polygon points="30,74 250,74 238,24 42,24" class="body"/><rect x="34" y="70" width="212" height="5" rx="2" class="glass"/><rect x="40" y="64" width="96" height="7" rx="1" class="sheet-down"/><polygon points="34,58 48,58 34,70" class="corner"/></g>
  <rect x="24" y="74" width="232" height="74" rx="10" class="base"/>
  <rect x="40" y="122" width="124" height="8" rx="4" class="slot"/>
  <rect x="188" y="92" width="48" height="20" rx="3" class="screen"/>
  <circle cx="212" cy="130" r="4.5" class="led"/>
  <g data-hide="glass"><polygon points="70,74 210,74 196,58 84,58" class="body"/></g>
  <g data-show="ready" class="paper">${PAPER}${PAPER_LINES}</g>
  <g data-show="misfeed" class="paper warn"><g transform="translate(0,-10)">${PAPER}${PAPER_LINES}</g><path d="M206 22 V50 M199 43 L206 50 L213 43" class="arrow warn"/></g>
  <g data-show="empty saved done"><polygon points="100,66 180,66 172,12 108,12" class="ghost"/></g>
  <g data-show="empty"><path d="M140 18 V48 M130 38 L140 48 L150 38" class="arrow"/></g>
  <g data-show="scanning" class="paper acc"><polygon points="100,66 180,66 176,40 104,40"/><line x1="116" y1="48" x2="150" y2="48"/><line x1="114" y1="54" x2="164" y2="54"/><line x1="114" y1="60" x2="160" y2="60"/><rect x="48" y="120" width="104" height="10" rx="1" class="out acc"/></g>
  <g data-show="error" class="paper err"><g transform="rotate(-11 140 40)">${PAPER}${PAPER_LINES}</g></g>
  <g data-show="done saved"><rect x="44" y="116" width="116" height="16" rx="1.5" class="out"/><line x1="56" y1="124" x2="120" y2="124" class="outline"/></g>
</svg>
`;

const ILL = {
  led: { ready: "success", done: "success", saved: "success", glass: "success", empty: "success", scanning: "accent", error: "danger", off: "danger", misfeed: "warning", sleep: "warning" },
  alt: {
    ready: "Kartki leżą w podajniku drukiem do góry",
    empty: "Podajnik jest pusty. Włóż kartki drukiem do góry",
    misfeed: "Kartki wsunięte za płytko",
    glass: "Pokrywa otwarta, kartka na szybie drukiem w dół",
    scanning: "Kartka wchodzi do drukarki",
    error: "Kartka przekrzywiona w podajniku",
    done: "Zeskanowane kartki w odbiorniku",
  },
};

function renderIllustration(kind) {
  for (const box of $$("[data-feeder-ill]")) {
    if (!box.firstElementChild) box.innerHTML = FEEDER_SVG;
    const svg = box.querySelector("svg");
    if (svg.dataset.kind === kind) continue;
    svg.dataset.kind = kind;
    svg.setAttribute("aria-label", ILL.alt[kind] || "Drukarka");
    svg.classList.toggle("dim", ["search", "off", "sleep"].includes(kind));
    svg.style.setProperty("--led", `var(--${ILL.led[kind] || "faint"})`);
    for (const g of svg.querySelectorAll("[data-show]")) g.style.display = g.dataset.show.split(" ").includes(kind) ? "" : "none";
    for (const g of svg.querySelectorAll("[data-hide]")) g.style.display = g.dataset.hide.split(" ").includes(kind) ? "none" : "";
  }
}

const QUALITY = {
  doc: { label: "Dokument", colorMode: "Grayscale8", resolution: 300 },
  color: { label: "Kolor", colorMode: "RGB24", resolution: 300 },
  photo: { label: "Zdjęcie", colorMode: "RGB24", resolution: 600 },
};
const SOURCES = [["Auto", "Automatycznie"], ["Feeder", "Podajnik"], ["Platen", "Szyba"]];
const WAKE_GRACE_MS = 30000;

const store = {
  get(k, d) { try { return localStorage.getItem("skan." + k) ?? d; } catch { return d; } },
  set(k, v) { try { localStorage.setItem("skan." + k, v); } catch {} },
};

const state = {
  scanners: [],
  discovering: true,
  caps: null,
  capsError: false,
  feeder: null,
  feederFailSince: 0,
  pages: [],
  hidden: new Set(),
  rot: {},
  blank: {},
  scan: { running: false, pages: 0 },
  scanning: false,
  scanBase: 0,
  newIds: new Set(),
  lastScan: null,
  saved: null,
  outputDir: "",
  quality: store.get("quality", "doc"),
  source: store.get("source", "Auto"),
};

const visiblePages = () => state.pages.filter((p) => !state.hidden.has(p.id));

async function api(method, path, body) {
  const res = await fetch(path, {
    method,
    headers: body ? { "Content-Type": "application/json" } : {},
    body: body ? JSON.stringify(body) : undefined,
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
  return data;
}

function plural(n, one, few, many) {
  if (n === 1) return `${n} ${one}`;
  const d = n % 10, t = n % 100;
  return `${n} ${d >= 2 && d <= 4 && (t < 12 || t > 14) ? few : many}`;
}
const stron = (n) => plural(n, "strona", "strony", "stron");
const stronGen = (n) => plural(n, "stronie", "stronach", "stronach");

function today() {
  const d = new Date(), z = (n) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${z(d.getMonth() + 1)}-${z(d.getDate())}`;
}
const folderName = () => (state.outputDir.split(/[\\/]/).filter(Boolean).pop() || "Skany");

function effectiveSource() {
  if (state.source !== "Auto") return state.source;
  return state.feeder?.loaded ? "Feeder" : "Platen";
}

function currentState() {
  if (!state.scanners.length) return state.discovering ? "connecting" : "none";
  if (state.scanning || state.scan.running) return "scanning";
  if (state.capsError) return "unresponsive";
  if (!state.caps) return "connecting";
  if (state.feederFailSince) return Date.now() - state.feederFailSince < WAKE_GRACE_MS ? "waking" : "unresponsive";
  if (!state.feeder) return "connecting";
  const ls = state.lastScan;
  if (ls?.error) return /pusty/i.test(ls.error) ? "misfeed" : "error";
  if (state.saved && !visiblePages().length && !state.feeder.loaded) return "saved";
  if (state.source === "Platen") return "glass";
  if (state.feeder.loaded) return "ready";
  if (ls && visiblePages().length) return "done";
  if (state.source === "Feeder") return "empty";
  return state.feeder.hasFeeder ? "empty" : "glass";
}

function texts(kind) {
  const n = visiblePages().length;
  const ls = state.lastScan;
  const T = {
    connecting: { ill: "search", badge: ["neutral", "Łączenie"], title: "Szukam skanera…" },
    none: {
      ill: "off", badge: ["danger", "Brak skanera"], title: "Nie widzę skanera",
      body: "Sprawdź, czy drukarka jest włączona.",
      actions: [["Szukaj ponownie", "secondary", () => loadScanners(true)], ["Dodaj po IP", "link", openSettings]],
    },
    waking: { ill: "sleep", badge: ["warning", "Budzenie"], title: "Drukarka się budzi…" },
    unresponsive: {
      ill: "off", badge: ["danger", "Nie odpowiada"], title: "Skaner nie odpowiada",
      body: "Sprawdź, czy drukarka jest włączona.",
      actions: [["Spróbuj ponownie", "secondary", retryScanner]],
    },
    ready: { ill: "ready", badge: ["success", "Gotowy"], title: "Kartki w podajniku" },
    empty: {
      ill: "empty", badge: ["neutral", "Pusty"],
      title: state.source === "Auto" && !n ? "Podajnik pusty, zeskanuję szybę" : "Podajnik pusty",
    },
    misfeed: { ill: "misfeed", badge: ["warning", "Sprawdź kartki"], title: "Nie widzę kartek", body: "Wsuń je głębiej.", tone: "warning" },
    glass: { ill: "glass", badge: ["accent", "Szyba"], title: "Skan z szyby", tone: "accent" },
    scanning: { ill: "scanning", badge: ["accent", "Skanowanie"], title: `Skanuję stronę ${state.scan.pages + 1}…` },
    error: {
      ill: "error", badge: ["danger", "Przerwano"],
      title: ls?.pages ? `Przerwano po ${stronGen(ls.pages)}` : "Nie udało się zeskanować",
      body: ls?.pages ? "" : ls?.error || "", tone: "danger",
    },
    done: { ill: "done", badge: ["success", "Gotowe"], title: `Zeskanowano ${stron(ls?.pages || 0)}` },
    saved: { ill: "saved", badge: ["success", "Zapisano"], title: "Gotowy na kolejny dokument" },
  };
  return T[kind];
}

function setBadge(el, [variant, label]) {
  el.className = "badge " + variant;
  el.textContent = label;
}

function renderStatus() {
  const kind = currentState();
  const t = texts(kind);
  renderIllustration(t.ill);
  setBadge($("badge"), t.badge);
  setBadge($("feederBadge"), t.badge);
  $("fTitle").textContent = t.title;
  $("fBody").textContent = t.body || "";
  $("fBody").hidden = !t.body;

  const acts = $("fActions");
  acts.innerHTML = "";
  for (const [label, variant, fn] of t.actions || []) {
    const b = document.createElement("button");
    b.className = "btn " + variant;
    b.textContent = label;
    b.onclick = fn;
    acts.appendChild(b);
  }

  const line = $("startStatus");
  const tone = t.tone || { success: "success", danger: "danger", warning: "warning" }[t.badge[0]] || "neutral";
  line.className = "statusline " + tone;
  line.innerHTML = icon(tone === "success" ? "circle-check" : tone === "neutral" || tone === "accent" ? "info" : "triangle-alert") +
    `<span></span>`;
  line.lastChild.textContent = t.body ? `${t.title}. ${t.body}` : t.title;

  const n = visiblePages().length;
  const running = kind === "scanning";
  const blocked = ["connecting", "none", "unresponsive"].includes(kind);
  let label = "Skanuj kolejne strony", primary = false;
  if (!n) { label = state.saved ? "Skanuj nowy dokument" : "Skanuj"; primary = true; }
  else if (kind === "error") { label = "Skanuj dalej"; primary = true; }
  for (const b of $$("[data-scan]")) {
    if (b.closest("#start")) { b.disabled = blocked; continue; }
    b.querySelector("span").textContent = label;
    b.classList.toggle("primary", primary);
    b.hidden = running;
    b.disabled = blocked;
  }
  $("stopBtn").hidden = !running;
  $("progress").hidden = !running;
  if (running) {
    $("progThis").textContent = `Ten skan: ${plural(state.scan.pages, "nowa strona", "nowe strony", "nowych stron")}`;
    $("progTotal").textContent = `Razem ${state.scanBase + state.scan.pages}`;
  }
}

let rediscoverTimer;
async function loadScanners(discover = false) {
  if (discover) { state.discovering = true; renderStatus(); }
  try {
    const data = await api(discover ? "POST" : "GET", discover ? "/api/scanners/discover" : "/api/scanners");
    state.scanners = data.scanners || [];
    state.discovering = !!data.discovering;
    renderScanners();
    clearTimeout(rediscoverTimer);
    if (data.discovering) setTimeout(() => loadScanners(false), 1500);
    // Nothing found yet (e.g. macOS Local Network permission still pending): keep looking.
    else if (!state.scanners.length) rediscoverTimer = setTimeout(() => loadScanners(true), 5000);
  } catch (e) {
    state.discovering = false;
    toast(e.message, { error: true });
  }
  renderStatus();
}

function renderScanners() {
  const sel = $("scanner");
  const prev = sel.value || store.get("scanner");
  sel.innerHTML = "";
  for (const s of state.scanners) sel.add(new Option(s.name, s.url));
  if (state.scanners.some((s) => s.url === prev)) sel.value = prev;
  const single = state.scanners.length === 1;
  $("scannerWrap").hidden = single || !state.scanners.length;
  $("scannerName").hidden = !single;
  if (single) $("scannerName").textContent = state.scanners[0].name;
  renderSettingsScanners();
  if (sel.value && (!state.caps || state.caps._url !== sel.value)) loadCaps();
}

async function loadCaps() {
  const url = $("scanner").value;
  if (!url) return;
  store.set("scanner", url);
  state.caps = null;
  state.capsError = false;
  state.feeder = null;
  state.feederFailSince = 0;
  renderStatus();
  try {
    const caps = await api("GET", "/api/caps?url=" + encodeURIComponent(url));
    caps._url = url;
    state.caps = caps;
    applyCaps();
    pollFeeder();
  } catch {
    state.capsError = true;
  }
  renderStatus();
  renderSettingsScanners();
}

function retryScanner() {
  if (!state.caps) return loadCaps();
  state.feederFailSince = 0;
  state.feeder = null;
  renderStatus();
  pollFeeder();
}

function applyCaps() {
  const ids = (state.caps?.sources || []).map((s) => s.id);
  if (state.source !== "Auto" && !ids.includes(state.source)) setSource("Auto");
  for (const sel of $$("select[data-source]")) {
    for (const o of sel.options) o.disabled = o.value !== "Auto" && !ids.includes(o.value);
  }
  const duplex = !!state.caps?.sources.find((s) => s.id === "Feeder")?.duplex;
  for (const el of $$("[data-duplex]")) el.hidden = !duplex;
  if (!duplex) for (const i of $$("[data-duplex-input]")) i.checked = false;
}

let feederTimer;
async function pollFeeder() {
  clearTimeout(feederTimer);
  const url = state.caps?._url;
  if (!url) return;
  let next = 2000;
  if (!state.scanning && !document.hidden) {
    try {
      state.feeder = await api("GET", "/api/feeder?url=" + encodeURIComponent(url));
      if (state.feederFailSince) state.feederFailSince = 0;
      if (state.feeder.loaded && state.lastScan?.error) state.lastScan = null;
    } catch {
      state.feederFailSince ||= Date.now();
      next = 5000;
    }
    renderStatus();
  }
  if (!document.hidden) feederTimer = setTimeout(pollFeeder, next);
}

function setQuality(v) {
  state.quality = QUALITY[v] ? v : "doc";
  store.set("quality", state.quality);
  for (const b of $("qualityCards").querySelectorAll("button")) b.setAttribute("aria-checked", String(b.dataset.v === state.quality));
  $("qualitySelect").value = state.quality;
}

function setSource(v) {
  state.source = SOURCES.some(([id]) => id === v) ? v : "Auto";
  store.set("source", state.source);
  for (const sel of $$("select[data-source]")) sel.value = state.source;
  if (state.lastScan?.error) state.lastScan = null;
  renderStatus();
}

function scanSettings() {
  const want = QUALITY[state.quality];
  const src = state.caps?.sources.find((s) => s.id === effectiveSource()) || state.caps?.sources[0];
  let { colorMode, resolution } = want;
  if (src?.colorModes?.length && !src.colorModes.includes(colorMode)) colorMode = src.colorModes.at(-1);
  if (src?.resolutions?.length && !src.resolutions.includes(resolution)) {
    resolution = src.resolutions.reduce((a, b) => (Math.abs(b - resolution) < Math.abs(a - resolution) ? b : a));
  }
  return { colorMode, resolution };
}

async function startScan() {
  const url = $("scanner").value;
  if (!url) return toast("Najpierw wybierz albo dodaj skaner.", { error: true });
  if (state.scanning) return;
  await flushDeletes();
  try {
    await api("POST", "/api/scan", {
      url,
      source: state.source,
      duplex: !!$$("[data-duplex-input]").find((i) => i.checked),
      compact: state.quality === "doc",
      ...scanSettings(),
    });
  } catch (e) {
    state.lastScan = { pages: 0, error: e.message };
    renderAll();
    return;
  }
  if (state.saved) state.saved = null;
  state.scanning = true;
  state.scanBase = visiblePages().length;
  state.newIds = new Set();
  state.lastScan = null;
  state.scan = { running: true, pages: 0 };
  renderAll();
  poll();
}

async function poll() {
  let data;
  try {
    data = await api("GET", "/api/state");
  } catch (e) {
    toast(e.message, { error: true });
    state.scanning = false;
    return renderAll();
  }
  const before = new Set(state.pages.map((p) => p.id));
  applyServerState(data);
  if (state.scanning) for (const p of state.pages) if (!before.has(p.id)) state.newIds.add(p.id);
  if (data.scan.running) {
    renderAll();
    return setTimeout(poll, 600);
  }
  if (state.scanning) {
    state.scanning = false;
    state.lastScan = { pages: data.scan.pages, error: data.scan.error || "" };
    if (!state.lastScan.error && $("name") && !$("doc").hidden) $("name").focus();
  }
  renderAll();
  pollFeeder();
}

function applyServerState(data) {
  state.pages = data.pages || [];
  state.scan = data.scan || { running: false, pages: 0 };
  if (data.outputDir) state.outputDir = data.outputDir;
  if ("canPickFolder" in data) $("pickFolder").hidden = !data.canPickFolder;
  const ids = new Set(state.pages.map((p) => p.id));
  for (const id of state.hidden) if (!ids.has(id)) state.hidden.delete(id);
}

async function refreshPages() {
  applyServerState(await api("GET", "/api/state"));
  renderAll();
}

let renderedKey = "";
function renderPages() {
  const pages = visiblePages();
  const key = pages.map((p) => `${p.id}:${state.rot[p.id] || 0}:${state.newIds.has(p.id) ? 1 : 0}`).join(",") +
    `|${state.scanning}|${showBlanks()}`;
  $("docCount").textContent = stron(pages.length);
  setBadge($("docCount"), ["neutral", stron(pages.length)]);
  $("saveLabel").textContent = `Zapisz PDF · ${stron(pages.length)}`;
  renderCallout();
  if (key === renderedKey) return;
  renderedKey = key;

  const box = $("pages");
  box.innerHTML = "";
  pages.forEach((p, i) => {
    const el = document.createElement("div");
    el.className = "page";
    el.draggable = true;
    el.tabIndex = 0;
    el.dataset.id = p.id;
    el.setAttribute("aria-label", `Strona ${i + 1}`);
    const blank = showBlanks() && state.blank[p.id];
    el.innerHTML = `
      <div class="thumbwrap">
        <button class="thumb${blank ? " blank" : ""}" data-act="view" aria-label="Powiększ: Strona ${i + 1}">
          <img src="/api/pages/${p.id}/thumb?v=${state.rot[p.id] || 0}" alt="" draggable="false">
        </button>
        ${blank ? `<span class="badge warning pin">${icon("triangle-alert", 12)}Pusta?</span>`
          : state.newIds.has(p.id) ? `<span class="badge accent pin">Nowa</span>` : ""}
      </div>
      <div class="pcap">
        <span class="pnum">${i + 1}</span>
        <button class="btn ghost icon sm" data-act="rot" data-deg="270" title="Obróć w lewo" aria-label="Obróć w lewo">${icon("rotate-ccw")}</button>
        <button class="btn ghost icon sm" data-act="rot" data-deg="90" title="Obróć w prawo" aria-label="Obróć w prawo">${icon("rotate-cw")}</button>
        <button class="btn ghost icon sm del" data-act="del" title="Usuń stronę" aria-label="Usuń stronę">${icon("trash-2")}</button>
      </div>`;
    const img = el.querySelector("img");
    img.addEventListener("load", () => detectBlank(p.id, img), { once: true });
    box.appendChild(el);
  });

  if (state.scanning) {
    const sc = document.createElement("div");
    sc.className = "page";
    sc.innerHTML = `<div class="scanning-card"><span class="spinner"></span><span>Skanuję…</span></div>`;
    box.appendChild(sc);
  } else {
    const add = document.createElement("div");
    add.className = "page";
    add.innerHTML = `<button class="addmore" data-act="scan">${icon("plus", 20)}<b>Skanuj kolejne</b></button>`;
    box.appendChild(add);
  }
}

function detectBlank(id, img) {
  try {
    const c = document.createElement("canvas");
    c.width = 32; c.height = 45;
    const ctx = c.getContext("2d", { willReadFrequently: true });
    ctx.drawImage(img, 0, 0, 32, 45);
    const d = ctx.getImageData(2, 2, 28, 41).data;
    let sum = 0, sq = 0, n = 0;
    for (let i = 0; i < d.length; i += 4) {
      const y = 0.299 * d[i] + 0.587 * d[i + 1] + 0.114 * d[i + 2];
      sum += y; sq += y * y; n++;
    }
    const mean = sum / n, sd = Math.sqrt(sq / n - mean * mean);
    const blank = mean > 200 && sd < 4;
    if (!!state.blank[id] !== blank) {
      state.blank[id] = blank;
      renderedKey = "";
      renderPages();
    }
  } catch {}
}

const showBlanks = () => store.get("blank", "1") === "1";

function renderCallout() {
  const pages = visiblePages();
  const blanks = showBlanks() ? pages.map((p, i) => [p, i + 1]).filter(([p]) => state.blank[p.id]) : [];
  $("callout").hidden = !blanks.length;
  if (!blanks.length) return;
  $("calloutCount").textContent = blanks.length;
  $("calloutList").innerHTML = "";
  for (const [, n] of blanks) {
    const li = document.createElement("li");
    li.innerHTML = `<b></b><span></span>`;
    li.firstChild.textContent = `Strona ${n} wygląda na pustą`;
    li.lastChild.textContent = "Może kartka była odwrócona.";
    $("calloutList").appendChild(li);
  }
}

async function onPagesClick(e) {
  const btn = e.target.closest("[data-act]");
  if (!btn) return;
  if (btn.dataset.act === "scan") return startScan();
  const id = Number(btn.closest(".page").dataset.id);
  if (btn.dataset.act === "view") return openPreview(id);
  if (btn.dataset.act === "del") return deletePages([id]);
  if (btn.dataset.act === "rot") return rotatePage(id, btn.dataset.deg);
}

async function rotatePage(id, deg) {
  try {
    await api("POST", `/api/pages/${id}/rotate?deg=${deg}`);
    state.rot[id] = (state.rot[id] || 0) + 1;
    delete state.blank[id];
    await refreshPages();
    if ($("preview").open) showPreview();
  } catch (err) {
    toast(err.message, { error: true });
  }
}

const pendingDeletes = new Map();
function deletePages(ids, message) {
  const pages = visiblePages();
  if (!message) message = ids.length === 1 ? `Usunięto stronę ${pages.findIndex((p) => p.id === ids[0]) + 1}` : `Wyczyszczono ${stron(ids.length)}`;
  for (const id of ids) {
    state.hidden.add(id);
    pendingDeletes.set(id, setTimeout(() => commitDelete(id), 8000));
  }
  if (!visiblePages().length) state.lastScan = null;
  renderAll();
  toast(message, {
    action: ["Cofnij", () => {
      for (const id of ids) {
        clearTimeout(pendingDeletes.get(id));
        pendingDeletes.delete(id);
        state.hidden.delete(id);
      }
      renderAll();
    }],
    ms: 8000,
  });
}

async function commitDelete(id) {
  pendingDeletes.delete(id);
  try { await api("DELETE", `/api/pages/${id}`); } catch {}
}

async function flushDeletes() {
  const ids = [...pendingDeletes.keys()];
  for (const id of ids) clearTimeout(pendingDeletes.get(id));
  await Promise.all(ids.map(commitDelete));
  if (ids.length) await refreshPages().catch(() => {});
}

async function moveTo(ids) {
  await flushDeletes();
  try {
    await api("POST", "/api/pages/order", { ids });
    renderedKey = "";
    await refreshPages();
  } catch (err) {
    toast(err.message, { error: true });
  }
}

let dragId = null;
function setupDnD() {
  const box = $("pages");
  box.addEventListener("dragstart", (e) => {
    const p = e.target.closest(".page[data-id]");
    if (!p) return;
    dragId = p.dataset.id;
    p.classList.add("dragging");
    e.dataTransfer.effectAllowed = "move";
  });
  box.addEventListener("dragend", (e) => {
    e.target.closest(".page")?.classList.remove("dragging");
    box.querySelectorAll(".over").forEach((x) => x.classList.remove("over"));
  });
  box.addEventListener("dragover", (e) => {
    const p = e.target.closest(".page[data-id]");
    if (!p || p.dataset.id === dragId) return;
    e.preventDefault();
    box.querySelectorAll(".over").forEach((x) => x.classList.remove("over"));
    p.classList.add("over");
  });
  box.addEventListener("drop", (e) => {
    e.preventDefault();
    const target = e.target.closest(".page[data-id]");
    if (!target || !dragId) return;
    const ids = visiblePages().map((p) => String(p.id)).filter((id) => id !== dragId);
    const r = target.getBoundingClientRect();
    ids.splice(ids.indexOf(target.dataset.id) + (e.clientX > r.left + r.width / 2 ? 1 : 0), 0, dragId);
    moveTo(ids.map(Number));
  });
  box.addEventListener("keydown", (e) => {
    const p = e.target.closest?.(".page[data-id]");
    if (!p || !e.altKey || !["ArrowLeft", "ArrowRight"].includes(e.key)) return;
    e.preventDefault();
    const ids = visiblePages().map((x) => x.id);
    const id = Number(p.dataset.id), i = ids.indexOf(id), j = i + (e.key === "ArrowLeft" ? -1 : 1);
    if (j < 0 || j >= ids.length) return;
    [ids[i], ids[j]] = [ids[j], ids[i]];
    moveTo(ids).then(() => document.querySelector(`.page[data-id="${id}"]`)?.focus());
  });
}

let pvId = null;
function openPreview(id) {
  pvId = id;
  showPreview();
  if (!$("preview").open) $("preview").showModal();
}
function showPreview() {
  const pages = visiblePages();
  let i = pages.findIndex((p) => p.id === pvId);
  if (i < 0) {
    if (!pages.length) return $("preview").close();
    i = Math.min(Math.max(0, pages.length - 1), 0);
    pvId = pages[i].id;
  }
  $("pvTitle").textContent = `Strona ${i + 1} z ${pages.length}`;
  $("pvImg").src = `/api/pages/${pvId}/full?v=${state.rot[pvId] || 0}`;
  $("pvImg").alt = `Strona ${i + 1}`;
  $("pvPrev").disabled = i === 0;
  $("pvNext").disabled = i === pages.length - 1;
}
function stepPreview(d) {
  const pages = visiblePages();
  const i = pages.findIndex((p) => p.id === pvId) + d;
  if (i >= 0 && i < pages.length) { pvId = pages[i].id; showPreview(); }
}
function previewDelete() {
  const pages = visiblePages();
  const i = pages.findIndex((p) => p.id === pvId);
  const next = pages[i + 1] || pages[i - 1];
  deletePages([pvId]);
  if (!next) return $("preview").close();
  pvId = next.id;
  showPreview();
}

async function save() {
  const name = $("name").value.trim();
  if (!name) {
    $("nameHint").textContent = "Wpisz nazwę pliku.";
    $("nameHint").classList.add("err");
    $("name").focus();
    return;
  }
  if (!visiblePages().length) return;
  $("saveBtn").disabled = true;
  await flushDeletes();
  try {
    const count = visiblePages().length;
    const r = await api("POST", "/api/save", { name, clear: true });
    const file = r.path.split(/[\\/]/).pop();
    const renamed = /\(\d+\)\.pdf$/.test(file) && !/\(\d+\)$/.test(name);
    state.saved = {
      file, pages: r.pages ?? count,
      note: renamed ? `Plik „${file.replace(/ \(\d+\)\.pdf$/, ".pdf")}” już jest. Zapisano jako „${file}”.` : "",
    };
    state.lastScan = null;
    state.newIds = new Set();
    state.blank = {};
    $("name").value = "";
    await refreshPages();
    $("newDocBtn").focus();
  } catch (e) {
    toast("Nie udało się zapisać PDF. Sprawdź, czy folder Skany istnieje i jest dostępny.", {
      error: true, action: ["Spróbuj ponownie", save], ms: 10000,
    });
  } finally {
    $("saveBtn").disabled = false;
  }
}

function clearAll() {
  const ids = visiblePages().map((p) => p.id);
  if (ids.length) deletePages(ids, `Wyczyszczono ${stron(ids.length)}`);
}

function newDocument() {
  state.saved = null;
  renderAll();
  $$("[data-scan]")[0]?.focus();
}

async function changeFolder(req) {
  try {
    const r = await req;
    if (r.cancelled) return;
    state.outputDir = r.dir;
    $("folderInput").value = r.dir;
    renderAll();
    toast(`Skany będą zapisywane w: ${r.dir}`);
  } catch (e) {
    $("folderInput").value = state.outputDir;
    toast(e.message, { error: true });
  }
}

function saveFolderInput() {
  const dir = $("folderInput").value.trim();
  if (!dir || dir === state.outputDir) return;
  changeFolder(api("PUT", "/api/folder", { dir }));
}

const reveal = () => api("POST", "/api/reveal").catch((e) => toast(e.message, { error: true }));

function renderAll() {
  const n = visiblePages().length;
  const workspace = n > 0 || state.scanning || !!state.saved;
  $("start").hidden = workspace;
  $("workspace").hidden = !workspace;
  $("doc").hidden = !(n > 0 || state.scanning);
  $("saved").hidden = !(state.saved && !n && !state.scanning);
  if (workspace && !$("doc").hidden && !$("name").value) $("name").value = `Skan ${today()}`;
  if (state.saved) {
    $("savedFile").textContent = state.saved.file;
    $("savedMeta").textContent = `${stron(state.saved.pages)} · folder ${folderName()}`;
    $("savedNote").textContent = state.saved.note;
    $("savedNote").hidden = !state.saved.note;
  }
  for (const el of $$("[data-folder]")) el.textContent = folderName();
  renderPages();
  renderStatus();
}

function openSettings(e) {
  e?.preventDefault?.();
  renderSettingsScanners();
  $("themeSelect").value = store.get("theme", "system");
  $("folderInput").value = state.outputDir;
  $("blankToggle").checked = showBlanks();
  $("settings").showModal();
}

function renderSettingsScanners() {
  const box = $("stScanners");
  box.innerHTML = "";
  if (!state.scanners.length) {
    box.innerHTML = `<p class="muted sm">Nie znaleziono żadnego skanera.</p>`;
    return;
  }
  for (const s of state.scanners) {
    const row = document.createElement("div");
    row.className = "st-row";
    let host = s.url;
    try { host = new URL(s.url).hostname; } catch {}
    const isDefault = s.url === $("scanner").value;
    row.innerHTML = `${icon("printer")}<span class="grow"><b></b><span class="muted xs"></span></span>`;
    row.querySelector("b").textContent = s.name;
    row.querySelector(".xs").textContent = host;
    if (isDefault) {
      row.insertAdjacentHTML("beforeend", `<span class="badge success">Domyślny</span>`);
    } else {
      const b = document.createElement("button");
      b.className = "btn sm";
      b.textContent = "Ustaw jako domyślny";
      b.onclick = () => { $("scanner").value = s.url; loadCaps(); };
      row.appendChild(b);
    }
    box.appendChild(row);
  }
}

async function addScanner() {
  const address = $("addAddr").value.trim();
  if (!address) return;
  $("addBtn").disabled = true;
  try {
    const s = await api("POST", "/api/scanners", { address });
    store.set("scanner", s.url);
    $("addAddr").value = "";
    await loadScanners(false);
    $("scanner").value = s.url;
    loadCaps();
    toast("Dodano: " + s.name);
  } catch (e) {
    toast(e.message, { error: true });
  } finally {
    $("addBtn").disabled = false;
  }
}

const prefersDark = matchMedia("(prefers-color-scheme: dark)");
function isDark() {
  const t = document.documentElement.dataset.theme;
  return t ? t === "dark" : prefersDark.matches;
}
function setTheme(t) {
  store.set("theme", t);
  if (t === "system") delete document.documentElement.dataset.theme;
  else document.documentElement.dataset.theme = t;
  renderThemeBtn();
}
function renderThemeBtn() {
  const dark = isDark();
  $("themeBtn").innerHTML = icon(dark ? "sun" : "moon");
  $("themeBtn").title = dark ? "Jasny motyw" : "Ciemny motyw";
}

function toast(msg, { error = false, action = null, ms } = {}) {
  const t = document.createElement("div");
  t.className = "toast" + (error ? " error" : "");
  t.innerHTML = `<span></span>`;
  t.firstChild.textContent = msg;
  const close = () => t.remove();
  if (action) {
    const b = document.createElement("button");
    b.className = "toast-action";
    b.textContent = action[0];
    b.onclick = () => { close(); action[1](); };
    t.appendChild(b);
  }
  $("toasts").appendChild(t);
  setTimeout(close, ms || (error ? 7000 : 4000));
}

function onKey(e) {
  const pv = $("preview").open;
  if (pv) {
    if (e.key === "ArrowLeft") { e.preventDefault(); stepPreview(-1); }
    else if (e.key === "ArrowRight") { e.preventDefault(); stepPreview(1); }
    else if (e.key === "r" || e.key === "R") rotatePage(pvId, 90);
    else if (e.key === "Delete" || e.key === "Backspace") previewDelete();
    return;
  }
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "s") {
    e.preventDefault();
    if (visiblePages().length) save();
    return;
  }
  if (e.key !== "Enter" || $("settings").open) return;
  const tag = e.target.tagName;
  if (e.target.id === "name") { e.preventDefault(); return save(); }
  if (["INPUT", "SELECT", "TEXTAREA", "BUTTON", "A"].includes(tag)) return;
  if (e.target.closest?.(".page")) return;
  e.preventDefault();
  if (!state.scanning) startScan();
}

const selectValue = Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, "value");
let openMenu = null;

function enhanceSelect(sel) {
  const wrap = sel.closest(".select");
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = "cs-btn";
  btn.setAttribute("aria-haspopup", "listbox");
  btn.setAttribute("aria-expanded", "false");
  for (const a of ["aria-labelledby", "aria-label"]) if (sel.hasAttribute(a)) btn.setAttribute(a, sel.getAttribute(a));
  const labelText = btn.hasAttribute("aria-labelledby") || btn.hasAttribute("aria-label")
    ? "" : sel.closest("label")?.querySelector("span")?.textContent || "";
  btn.innerHTML = `<span class="cs-label"></span>${icon("chevron-down", 14)}`;
  sel.hidden = true;
  sel.tabIndex = -1;
  wrap.appendChild(btn);

  const menu = document.createElement("div");
  menu.className = "cs-menu";
  menu.setAttribute("role", "listbox");
  menu.hidden = true;
  (sel.closest("dialog") || document.body).appendChild(menu);
  let active = -1;

  const opts = () => [...sel.options];
  const sync = () => {
    const o = sel.options[sel.selectedIndex];
    btn.querySelector(".cs-label").textContent = o ? o.textContent : "";
    if (labelText) btn.setAttribute("aria-label", `${labelText}: ${o ? o.textContent : ""}`);
    btn.disabled = sel.disabled || !sel.options.length;
  };
  const choose = (i) => {
    const o = sel.options[i];
    if (!o || o.disabled) return;
    const changed = sel.selectedIndex !== i;
    sel.selectedIndex = i;
    sync();
    close();
    btn.focus();
    if (changed) sel.dispatchEvent(new Event("change", { bubbles: true }));
  };
  const paint = () => {
    menu.innerHTML = "";
    opts().forEach((o, i) => {
      const it = document.createElement("div");
      it.className = "cs-opt";
      it.setAttribute("role", "option");
      it.setAttribute("aria-selected", String(i === sel.selectedIndex));
      if (o.disabled) it.setAttribute("aria-disabled", "true");
      if (i === active) it.classList.add("active");
      it.innerHTML = `<span></span>${i === sel.selectedIndex ? icon("check", 14) : ""}`;
      it.firstChild.textContent = o.textContent;
      it.onmousemove = () => { if (active !== i) { active = i; paint(); } };
      it.onclick = () => choose(i);
      menu.appendChild(it);
    });
  };
  const place = () => {
    const r = btn.getBoundingClientRect();
    menu.style.minWidth = r.width + "px";
    menu.style.left = r.left + "px";
    const below = innerHeight - r.bottom;
    const h = Math.min(menu.scrollHeight, 280);
    menu.style.top = (below < h + 12 && r.top > below ? r.top - h - 6 : r.bottom + 6) + "px";
  };
  const open = () => {
    if (btn.disabled) return;
    openMenu?.close();
    active = sel.selectedIndex;
    paint();
    menu.hidden = false;
    place();
    btn.setAttribute("aria-expanded", "true");
    openMenu = { close, menu, btn };
  };
  const close = () => {
    menu.hidden = true;
    btn.setAttribute("aria-expanded", "false");
    if (openMenu?.menu === menu) openMenu = null;
  };
  const move = (d) => {
    const list = opts();
    let i = active;
    for (let k = 0; k < list.length; k++) {
      i = (i + d + list.length) % list.length;
      if (!list[i].disabled) break;
    }
    active = i;
    paint();
  };

  btn.onclick = () => (menu.hidden ? open() : close());
  btn.onkeydown = (e) => {
    if (menu.hidden) {
      if (["ArrowDown", "ArrowUp", "Enter", " "].includes(e.key)) { e.preventDefault(); open(); }
      return;
    }
    if (e.key === "ArrowDown") { e.preventDefault(); move(1); }
    else if (e.key === "ArrowUp") { e.preventDefault(); move(-1); }
    else if (e.key === "Enter" || e.key === " ") { e.preventDefault(); choose(active); }
    else if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); close(); }
    else if (e.key === "Tab") close();
  };

  Object.defineProperty(sel, "value", {
    get() { return selectValue.get.call(this); },
    set(v) { selectValue.set.call(this, v); sync(); },
  });
  new MutationObserver(sync).observe(sel, { childList: true, subtree: true, attributes: true });
  sync();
}

document.addEventListener("mousedown", (e) => {
  if (openMenu && !openMenu.menu.contains(e.target) && !openMenu.btn.contains(e.target)) openMenu.close();
});
addEventListener("resize", () => openMenu?.close());
addEventListener("scroll", () => openMenu?.close(), true);

function init() {
  hydrateIcons();
  for (const sel of $$("select[data-source]")) {
    for (const [v, l] of SOURCES) sel.add(new Option(l, v));
    sel.onchange = () => setSource(sel.value);
  }
  for (const [v, q] of Object.entries(QUALITY)) $("qualitySelect").add(new Option(q.label, v));
  $("qualitySelect").onchange = () => setQuality($("qualitySelect").value);
  $("qualityCards").addEventListener("click", (e) => {
    const b = e.target.closest("button");
    if (b) setQuality(b.dataset.v);
  });
  for (const i of $$("[data-duplex-input]")) {
    i.onchange = () => $$("[data-duplex-input]").forEach((x) => (x.checked = i.checked));
  }
  for (const sel of $$(".select select")) enhanceSelect(sel);
  setQuality(state.quality);
  setSource(state.source);

  $("scanner").onchange = loadCaps;
  for (const b of $$("[data-scan]")) b.onclick = startScan;
  $("stopBtn").onclick = () => api("POST", "/api/scan/cancel").catch(() => {});
  $("saveBtn").onclick = save;
  $("clearBtn").onclick = clearAll;
  $("newDocBtn").onclick = newDocument;
  $("name").oninput = () => {
    $("nameHint").classList.remove("err");
    $("nameHint").textContent = "";
  };
  for (const b of $$("[data-reveal]")) b.onclick = reveal;
  $("pages").addEventListener("click", onPagesClick);
  setupDnD();

  $("pvPrev").onclick = () => stepPreview(-1);
  $("pvNext").onclick = () => stepPreview(1);
  for (const b of $$("[data-pv]")) b.onclick = () => (b.dataset.pv === "del" ? previewDelete() : rotatePage(pvId, b.dataset.pv));
  for (const d of $$("dialog")) {
    d.addEventListener("click", (e) => { if (e.target === d || e.target.closest("[data-close]")) d.close(); });
  }

  $("settingsBtn").onclick = openSettings;
  for (const a of $$("[data-open-settings]")) a.onclick = openSettings;
  $("rediscover").onclick = () => loadScanners(true);
  $("addBtn").onclick = addScanner;
  $("pickFolder").onclick = () => changeFolder(api("POST", "/api/folder/pick"));
  $("folderInput").onkeydown = (e) => { if (e.key === "Enter") { e.preventDefault(); saveFolderInput(); } };
  $("folderInput").onblur = saveFolderInput;
  $("addAddr").onkeydown = (e) => { if (e.key === "Enter") { e.preventDefault(); addScanner(); } };
  $("themeSelect").onchange = () => setTheme($("themeSelect").value);
  $("blankToggle").onchange = () => {
    store.set("blank", $("blankToggle").checked ? "1" : "0");
    renderedKey = "";
    renderAll();
  };
  $("themeBtn").onclick = () => setTheme(isDark() ? "light" : "dark");
  prefersDark.addEventListener("change", renderThemeBtn);
  renderThemeBtn();

  document.addEventListener("keydown", onKey);
  addEventListener("beforeunload", (e) => { if (visiblePages().length) e.preventDefault(); });
  addEventListener("pagehide", () => navigator.sendBeacon("/api/bye"));
  document.addEventListener("visibilitychange", () => { if (!document.hidden) pollFeeder(); });
  setInterval(() => { if (state.feederFailSince) renderStatus(); }, 5000);

  renderAll();
  loadScanners(false);
  refreshPages().then(() => {
    if (state.scan.running) { state.scanning = true; state.scanBase = 0; poll(); }
  }).catch(() => {});
}

init();
