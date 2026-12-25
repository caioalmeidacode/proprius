"use strict";

const qs = new URLSearchParams(location.search);
const TOKEN = qs.get("t") || sessionStorage.getItem("proprius_t") || "";
sessionStorage.setItem("proprius_t", TOKEN);
if (qs.has("t")) history.replaceState(null, "", "/");

async function api(method, path, body) {
  const opt = { method, headers: { "X-Proprius": TOKEN } };
  if (body !== undefined) { opt.headers["Content-Type"] = "application/json"; opt.body = JSON.stringify(body); }
  const r = await fetch(path, opt);
  let data = null;
  try { data = await r.json(); } catch { }
  if (!r.ok) throw new Error((data && data.error) || `Error ${r.status}`);
  return data;
}

const $ = (s, el = document) => el.querySelector(s);
const $$ = (s, el = document) => [...el.querySelectorAll(s)];
const esc = s => String(s ?? "").replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

const S = { inv: null, live: null, pc: null, overlay: { active: false }, route: "", hist: {} };
const HIST = 90;
let BINDS = [];

function dialog(title, body, foot, bind) {
  const el = document.createElement("div");
  el.className = "overlay";
  el.innerHTML = `<div class="modal" role="dialog"><div class="modal-head"><h2>${title}</h2></div><div class="modal-body">${body}</div><div class="modal-foot">${foot}</div></div>`;
  const close = () => { el.remove(); document.removeEventListener("keydown", onKey, true); };
  const onKey = e => { e.stopPropagation(); if (e.key === "Escape") close(); };
  document.addEventListener("keydown", onKey, true);
  el.onmousedown = e => { if (e.target === el) close(); };
  document.body.appendChild(el);
  $$("[data-close]", el).forEach(b => b.onclick = close);
  bind(el, close);
}

function renameDialog() {
  const cur = S.pc?.pending || S.pc?.current || S.inv?.system?.computer || "";
  dialog(`Rename this computer`, `<p>The name other machines and Nemesis see. Up to 15 plain letters, digits and hyphens. Windows applies it at the next restart.</p>
    <input class="input" id="pc-name" aria-label="Computer name" maxlength="15" spellcheck="false" value="${esc(cur)}">
    <div class="dlg-err" id="pc-err"></div>`, `<button class="btn" data-close>Cancel</button><button class="btn primary" id="pc-save">Rename</button>`, (el, close) => {
    const input = $("#pc-name", el), err = $("#pc-err", el), save = $("#pc-save", el);
    input.focus(); input.select();
    const go = async () => {
      save.disabled = true; err.textContent = "";
      try {
        S.pc = await api("POST", "/api/computer/name", { name: input.value });
        close(); render();
        toast(S.pc.pending ? `The computer becomes ${S.pc.pending} at the next restart.` : "The name did not change.");
      } catch (e) { err.textContent = e.message; save.disabled = false; }
    };
    save.onclick = go;
    input.onkeyup = e => { if (e.key === "Enter") go(); };
  });
}

function restartDialog() {
  dialog(`Restart now?`, `<p>Windows restarts in 5 seconds to apply the name ${esc(S.pc?.pending || "")}. Save what is open first.</p>`, `<button class="btn" data-close>Not now</button><button class="btn primary" id="pc-restart">Restart</button>`, (el, close) => {
    $("#pc-restart", el).onclick = () => api("POST", "/api/computer/restart").then(() => { close(); toast("Restarting in 5 seconds…"); }).catch(e => toast(e.message, "error"));
  });
}

function toast(text, kind = "info", ms = 4200) {
  const el = document.createElement("div");
  el.className = "toast " + kind;
  el.textContent = text;
  $("#toasts").appendChild(el);
  setTimeout(() => el.remove(), ms);
}

const nfCache = {};
function nf(v, d = 0) {
  const k = d;
  nfCache[k] ||= new Intl.NumberFormat("en-US", { minimumFractionDigits: d, maximumFractionDigits: d });
  return nfCache[k].format(v);
}
function bytes(b, d = 1) {
  if (b == null) return "—";
  const u = ["B", "KB", "MB", "GB", "TB"];
  let i = 0;
  while (b >= 1024 && i < u.length - 1) { b /= 1024; i++; }
  return `${nf(b, i === 0 ? 0 : b >= 100 ? 0 : d)} ${u[i]}`;
}
function sizeDec(b) {
  if (!b) return "—";
  const u = ["B", "KB", "MB", "GB", "TB"];
  let i = 0;
  while (b >= 1000 && i < u.length - 1) { b /= 1000; i++; }
  return `${nf(b, b >= 100 ? 0 : 1)} ${u[i]}`;
}
function rate(bps) {
  if (bps == null) return "—";
  if (bps < 1024) return `${nf(bps)} B/s`;
  return bytes(bps) + "/s";
}
function mhz(m) {
  if (!m) return "—";
  return m >= 1000 ? `${nf(m / 1000, 2)} GHz` : `${nf(m)} MHz`;
}
function temp(c) { return c == null ? "—" : `${nf(c, c < 100 ? 1 : 0)} °C`; }
function pct(v, d = 0) { return v == null ? "—" : `${nf(v, d)}%`; }
function dur(s) {
  if (s == null || s < 0) return "—";
  const d = Math.floor(s / 86400), h = Math.floor(s % 86400 / 3600), m = Math.floor(s % 3600 / 60);
  if (d) return `${d} d ${h} h`;
  if (h) return `${h} h ${m} min`;
  return `${m} min`;
}
function split(text) {
  const m = String(text).match(/^(.*?)(\s+)(\S+)$/);
  return m && /^[\d.,—<>-]/.test(m[1]) ? `${esc(m[1])}<small>${esc(m[3])}</small>` : esc(text);
}

function push(key, v) {
  if (v == null || Number.isNaN(v)) return;
  const h = S.hist[key] ||= [];
  h.push(v);
  if (h.length > HIST) h.shift();
}

function safe(fn, empty = "—") {
  try { const v = fn(S.live, S.inv); return v == null || v === "" ? empty : v; } catch { return empty; }
}
function bindText(fn, raw, empty = "—") {
  const i = BINDS.push({ fn, kind: raw ? "html" : "text", empty }) - 1;
  return `<span data-b="${i}">${raw ? safe(fn, empty) : esc(safe(fn, empty))}</span>`;
}
function bindTV(fn) {
  const i = BINDS.push({ fn, kind: "tv" }) - 1;
  return `<div class="tv" data-b="${i}">${split(safe(fn))}</div>`;
}
function num(fn) {
  try { const v = fn(S.live, S.inv); return Math.max(0, Math.min(1, +v || 0)).toFixed(3); } catch { return 0; }
}
function spark(key, max) { return `<canvas data-spark="${esc(key)}" data-max="${max ?? ""}"></canvas>`; }

function updateBinds() {
  $$("[data-b]").forEach(el => {
    const b = BINDS[+el.dataset.b];
    if (!b) return;
    if (b.kind === "bar") { el.style.setProperty("--v", num(b.fn)); return; }
    const v = safe(b.fn, b.empty ?? "—");
    const html = b.kind === "tv" ? split(v) : b.kind === "html" ? v : esc(v);
    if (el.__last !== html) { el.__last = html; el.innerHTML = html; }
  });
}

function drawSparks() {
  $$("canvas[data-spark]").forEach(cv => {
    const data = S.hist[cv.dataset.spark] || [];
    const dpr = devicePixelRatio || 1;
    const w = cv.clientWidth, h = cv.clientHeight;
    if (!w || !h) return;
    if (cv.width !== Math.round(w * dpr)) { cv.width = Math.round(w * dpr); cv.height = Math.round(h * dpr); }
    const ctx = cv.getContext("2d");
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, w, h);
    if (data.length < 2) return;
    const max = +cv.dataset.max || Math.max(...data, 1) * 1.15;
    const step = w / (HIST - 1);
    const x0 = w - (data.length - 1) * step;
    const y = v => h - 2 - (Math.min(v, max) / max) * (h - 6);
    ctx.beginPath();
    data.forEach((v, i) => i ? ctx.lineTo(x0 + i * step, y(v)) : ctx.moveTo(x0, y(v)));
    const g = ctx.createLinearGradient(0, 0, 0, h);
    g.addColorStop(0, "rgba(255,255,255,.16)");
    g.addColorStop(1, "rgba(255,255,255,0)");
    ctx.lineTo(w, h); ctx.lineTo(x0, h); ctx.closePath();
    ctx.fillStyle = g; ctx.fill();
    ctx.beginPath();
    data.forEach((v, i) => i ? ctx.lineTo(x0 + i * step, y(v)) : ctx.moveTo(x0, y(v)));
    ctx.strokeStyle = "rgba(255,255,255,.85)";
    ctx.lineWidth = 1.3;
    ctx.stroke();
  });
}

const gpuLive = id => (S.live?.gpus || []).find(g => g.id === id);
const diskLive = n => (S.live?.disks || []).find(d => d.number === n);
const netLive = name => (S.live?.nets || []).find(x => x.name === name);
const diskKind = d => !d ? "ssd" : /usb/i.test(d.bus) ? "usb" : /hdd/i.test(d.media) || d.spindle > 0 ? "hdd" : "ssd";
const netKind = n => n && n.wireless ? "wifi" : "ethernet";
const boardName = b => [b.manufacturer, b.product].filter(Boolean).join(" ") || "Motherboard";

function hwLevel(key) {
  const l = S.live;
  if (!l) return { level: 0.1 };
  const [k, ref] = key.split("|");
  switch (k) {
    case "cpu": case "system": case "board": return { level: l.cpu.usage / 100 };
    case "ram": return { level: l.memory.load / 100 };
    case "gpu": {
      const g = gpuLive(ref);
      if (!g) return { level: 0 };
      const lv = g.usage / 100;
      return g.fanRPM ? { level: lv, speed: Math.max(0.12, Math.min(3, 900 / g.fanRPM)) } : { level: lv };
    }
    case "disk": { const d = diskLive(+ref); return { level: d ? d.active / 100 : 0 }; }
    case "net": { const n = netLive(ref); return { level: n ? Math.log10(n.rx + n.tx + 1) / 8 : 0 }; }
    case "battery": return l.battery ? { level: 0.35, fill: l.battery.percent / 100, charging: l.battery.charging || (l.battery.ac && l.battery.percent < 100), keep: true } : { level: 0.2, fill: 0.5, keep: true };
    case "sensor": { const t = l.cpu.temp ?? 40; return { level: t / 100, fill: Math.min(1, t / 100), keep: true }; }
    case "monitor": return { level: 0.3, keep: true };
    case "audio": return { level: 0.45, keep: true };
  }
  return { level: 0.2 };
}

function updateIcons() {
  $$("[data-hw-bind]").forEach(el => {
    const o = hwLevel(el.dataset.hwBind);
    const svgEl = el.querySelector(".hw");
    if (svgEl) HW.set(svgEl, o.level, o);
    el.style.setProperty("--glow", (o.level || 0).toFixed(2));
  });
}

const PARTS = {
  cpu: () => ({ label: "Processor", kind: "cpu", bind: "cpu" }),
  gpu: i => ({ label: S.inv.gpus[i].integrated && S.inv.gpus.length > 1 ? "Integrated" : "Graphics card", kind: "gpu", bind: "gpu|" + S.inv.gpus[i].id }),
  memory: () => ({ label: "Memory", kind: "ram", bind: "ram" }),
  storage: () => ({ label: "Storage", kind: diskKind(S.inv.disks[0]), bind: "disk|" + (S.inv.disks[0]?.number ?? "") }),
  network: () => ({ label: "Network", kind: netKind(S.inv.networks[0]), bind: "net|" + (S.inv.networks[0]?.name ?? "") }),
  board: () => ({ label: "Motherboard", kind: "board", bind: "board" }),
  displays: () => ({ label: "Displays", kind: "monitor", bind: "monitor" }),
  sensors: () => ({ label: "Sensors", kind: "sensor", bind: "sensor" }),
  audio: () => ({ label: "Sound", kind: "audio", bind: "audio" }),
  battery: () => ({ label: "Battery", kind: "battery", bind: "battery" }),
};
const meta = route => { const [page, arg] = route.split(":"); return PARTS[page](+arg); };
const art = m => `<span class="art" data-hw-bind="${esc(m.bind)}">${HW.svg(m.kind)}</span>`;

function syncOverlay() {
  const b = $("#overlay");
  if (!b) return;
  b.setAttribute("aria-checked", String(S.overlay.active));
  const note = $("#overlay-note"), blocked = S.overlay.blocked;
  note.hidden = !blocked;
  if (blocked) note.textContent = `Not visible in ${blocked.name}`;
}

const BLOCKED = {
  optimizations: ["The Windows fullscreen optimizations are off. Without them the game takes the screen for itself and Windows shows nothing over it.", "Proprius can put them back to the Windows default. If they were turned off for every game, they come back for every game. Then close and open the game."],
  borderless: ["The game is in exclusive fullscreen: it takes the screen for itself and Windows shows nothing over it.", "In the video options of the game, choose borderless window or windowed fullscreen."],
  driver: ["The game uses OpenGL or Vulkan and the driver put it in exclusive fullscreen, where Windows shows nothing over it.", "In the NVIDIA Control Panel, under Manage 3D settings, find the Vulkan/OpenGL present method and choose the one that mentions DXGI Swapchain. Or use a borderless window in the game."],
  none: ["Its window stays above all others and did not let the monitor through.", "If the program has a borderless window, or an option not to stay on top, use that."],
};

function blockedDialog() {
  const b = S.overlay.blocked;
  if (!b) return;
  const [why, how] = BLOCKED[b.fix];
  const fixable = b.fix === "optimizations";
  dialog(`The monitor is not visible in ${esc(b.name)}`, `<p>${why}</p><p>${how}</p><div class="dlg-err" id="fix-err"></div>`, `<button class="btn ${fixable ? "" : "primary"}" data-close>${fixable ? "Not now" : "Close"}</button>${fixable ? `<button class="btn primary" id="fix-go">Turn them back on</button>` : ""}`, (el, close) => {
    const go = $("#fix-go", el);
    if (go) go.onclick = async () => {
      go.disabled = true;
      try { S.overlay = await api("POST", "/api/overlay/fix"); syncOverlay(); close(); toast(`Done. Close and open ${b.name}.`); }
      catch (e) { $("#fix-err", el).textContent = e.message; go.disabled = false; }
    };
  });
}

setInterval(async () => {
  if (!S.overlay.active || document.hidden) return;
  try { S.overlay = await api("GET", "/api/overlay"); syncOverlay(); } catch { }
}, 3000);

async function toggleOverlay() {
  const b = $("#overlay");
  b.disabled = true;
  try {
    S.overlay = await api("POST", "/api/overlay", { active: !S.overlay.active });
    if (S.overlay.warning) toast(S.overlay.warning, "error", 8000);
    else if (S.overlay.active) toast("On, at the top left of the screen. Proprius can stay minimized.", "info", 7000);
  } catch (e) { toast(e.message, "error", 8000); }
  b.disabled = false;
  syncOverlay();
}

function open(route) {
  S.route = route;
  render();
}

const refresh = () => api("POST", "/api/refresh").then(() => toast("Reading the hardware again…")).catch(e => toast(e.message, "error"));

function renderBar() {
  const sys = S.inv?.system;
  const windows = sys ? [sys.os.replace("Microsoft ", ""), sys.displayVersion].filter(Boolean).join(" ") : "";
  if (!$("#logo")) {
    $("#bar").innerHTML = `<div class="mark"><canvas id="logo"></canvas><b>Proprius</b></div><div id="who"></div>
      <div class="bar-end"><button class="btn" id="overlay-note" hidden></button><label id="monitor">On-screen monitor<button class="switch" id="overlay" role="switch" aria-label="On-screen monitor" title="FPS, graphics, processor and memory at the top left of the screen"></button></label>
      <button class="btn" id="refresh">${svg("refresh")}Read again</button></div>`;
    Chip.attach($("#logo"), { line: 1, scale: 2.2 });
    $("#overlay").onclick = toggleOverlay;
    $("#overlay-note").onclick = blockedDialog;
    $("#refresh").onclick = refresh;
  }
  $("#who").innerHTML = `<b>${esc(S.pc?.current || sys?.computer || "…")}</b><span>${S.pc?.pending ? `becomes ${esc(S.pc.pending)} at the next restart` : esc(windows)}</span>
    ${S.pc?.pending ? `<button class="btn sm primary" id="restart">Restart now</button>` : ""}<button class="btn sm icon" id="rename" title="Rename this computer">${svg("edit")}</button>`;
  $("#rename").onclick = renameDialog;
  $("#restart")?.addEventListener("click", restartDialog);
  $("#hints").innerHTML = `<span>Up for ${bindText(l => dur(l.uptime))}, ${bindText(l => nf(l.processes))} processes, ${bindText(l => nf(l.threads))} threads</span>
    ${S.route ? `<div><kbd>←</kbd><kbd>→</kbd>Other part</div><div><kbd>Esc</kbd>Back to all parts</div>` : `<div><kbd>Click</kbd>Everything about a part</div><div><kbd>M</kbd>On-screen monitor</div><div><kbd>R</kbd>Read again</div>`}`;
  syncOverlay();
}

function render() {
  BINDS = [];
  if (S.route && (!S.inv || !routes().includes(S.route))) S.route = "";
  renderBar();
  const sheet = $("#sheet"), at = sheet && sheet.dataset.route === S.route ? sheet.scrollTop : 0;
  $("#main").innerHTML = S.inv ? boardsHTML() + (S.route ? `<section id="sheet" data-route="${S.route}">${sheetHTML()}</section>` : "") : loadingHTML();
  const wait = $(".loading canvas");
  if (wait) Chip.attach(wait, { line: 1.4, scale: 2, speed: 0.8 });
  if (S.route) {
    $("#boards").inert = true;
    $("#sheet").scrollTop = at;
    $("#sheet .close").onclick = () => open("");
  }
  $$(".part").forEach(p => {
    p.onclick = e => { if (!e.target.closest(".btn")) open(p.dataset.part); };
    p.onkeydown = e => { if (e.target === p && (e.key === "Enter" || e.key === " ")) { e.preventDefault(); open(p.dataset.part); } };
  });
  $$(".read-sensor").forEach(b => b.onclick = sensorDialog);
  updateIcons();
  drawSparks();
}

function routes() {
  const inv = S.inv;
  return ["cpu", ...inv.gpus.map((_, i) => "gpu:" + i), "memory", "storage", "network", "board", "displays", "sensors", "audio", ...(inv.battery ? ["battery"] : [])];
}

function part(route, name, body) {
  const m = meta(route);
  return `<section class="panel part p-${route.split(":")[0]}" data-part="${route}" tabindex="0" role="button" aria-label="${esc(m.label)}"><h2>${art(m)}${m.label}${name ? `<em>${esc(name)}</em>` : ""}</h2><div class="body">${body}</div></section>`;
}
const fig = (label, fn, cls = "") => `<div class="fig ${cls}">${bindTV(fn)}<span>${esc(label)}</span></div>`;
const figs = (...list) => `<div class="figs">${list.filter(Boolean).join("")}</div>`;
const bar = (label, value, fn) => `<div class="level"><span>${label}</span>${bindMeter(fn)}<b>${value}</b></div>`;
const rows = list => `<dl class="rows">${list.filter(x => x && x[1]).map(([k, v]) => `<dt>${esc(k)}</dt><dd>${esc(v)}</dd>`).join("")}</dl>`;
function bindMeter(fn) {
  const i = BINDS.push({ fn, kind: "bar" }) - 1;
  return `<div class="meter" data-b="${i}" style="--v:${num(fn)}"><i></i></div>`;
}
function threadsHTML() {
  const n = S.inv.cpu.threads || (S.live?.cpu.cores.length ?? 0);
  return `<div class="cores" title="Load of each thread">${Array.from({ length: n }, (_, k) => {
    const i = BINDS.push({ fn: l => (l.cpu.cores[k] ?? 0) / 100, kind: "bar" }) - 1;
    return `<div data-b="${i}" style="--v:${num(BINDS[i].fn)}"><i></i><span>${k}</span></div>`;
  }).join("")}</div>`;
}

function boardsHTML() {
  const inv = S.inv, c = inv.cpu, m = inv.memory, b = inv.board, sys = inv.system, t = inv.tpm;
  const lanes = [[], [], []];
  const add = (lane, size, html) => lanes[lane].push([size, html]);
  const missing = S.live?.cpu.sensor === "missing" && S.live.cpu.temp == null;
  add(0, 5, part("cpu", c.name.replace(/\s+(with|CPU|\d+-Core).*$/i, ""), `${figs(fig("usage", l => pct(l.cpu.usage), "lead"), fig("clock", l => mhz(l.cpu.mhz)), missing ? `<div class="fig"><button class="btn sm read-sensor">Turn on</button><span>temperature</span></div>` : fig("temperature", l => temp(l.cpu.temp)), fig("power", l => l.cpu.power != null ? nf(l.cpu.power, 1) + " W" : "—"))}
    ${spark("cpu.usage", 100)}${threadsHTML()}`));
  inv.gpus.forEach((g, i) => {
    const L = () => gpuLive(g.id) || {}, key = `gpu.${g.id}.usage`;
    if (g.integrated && inv.gpus.length > 1) { add(0, 2.2, part("gpu:" + i, "", `<p class="name">${esc(g.name)}</p>${figs(fig("usage", () => pct(L().usage), "lead"))}${spark(key, 100)}${figs(fig("memory", () => bytes(g.vram ? L().vramUsed : L().shared)), L().temp != null && fig("temperature", () => temp(L().temp)))}`)); return; }
    add(0, 5, part("gpu:" + i, g.name.replace(/^(NVIDIA|AMD|Intel(\(R\))?)\s+/i, ""), `${figs(fig("usage", () => pct(L().usage), "lead"), fig("temperature", () => temp(L().temp)), /nvidia/i.test(g.vendor + g.name) && fig("hotspot", () => temp(L().hotspot)), fig("power", () => L().powerW != null ? nf(L().powerW) + " W" : pct(L().powerPct)))}
      ${spark(key, 100)}
      ${figs(fig("core", () => mhz(L().coreMHz), "low"), fig("memory", () => mhz(L().memMHz), "low"), g.integrated ? "" : fig("fan", () => L().fanRPM ? nf(L().fanRPM) + " RPM" : pct(L().fanPct), "low"))}
      ${g.vram ? bar("VRAM", bindText(() => `${bytes(L().vramUsed)} of ${bytes(g.vram, 0)}`), () => L().vramUsed / g.vram) : ""}`));
  });
  add(1, 3.4, part("memory", [m.type, m.speed ? m.speed + " MT/s" : ""].filter(Boolean).join(" "), `${figs(fig(`in use of ${bytes(m.total, 0)}`, l => bytes(l.memory.used), "lead"), fig("load", l => pct(l.memory.load)))}${bindMeter(l => l.memory.load / 100)}
    ${figs(fig("available", l => bytes(l.memory.available), "low"), fig("cached", l => bytes(l.memory.cached), "low"), fig("committed", l => bytes(l.memory.commitUsed), "low"))}
    ${rows(m.modules.map((x, i) => [x.slot || `Module ${i + 1}`, [bytes(x.capacity, 0), x.manufacturer].filter(Boolean).join(", ")]))}`));
  add(1, 5, part("storage", sizeDec(inv.disks.reduce((a, d) => a + d.size, 0)), inv.disks.map(d => {
    const L = () => diskLive(d.number) || {};
    return `<div class="unit"><p class="name">${esc(d.model)}<span>${{ Warning: "needs attention", Unhealthy: "failing" }[d.health] || esc([d.bus, d.media !== "Unspecified" && d.media].filter(Boolean).join(" "))}</span></p>
      ${figs(fig("read", () => rate(L().read), "low"), fig("write", () => rate(L().write), "low"), fig("active", () => pct(L().active), "low"), fig("temperature", () => temp(L().temp ?? (d.temperature || null)), "low"))}
      ${d.volumes.map(v => `<div class="level"><span>${esc(v.letter)} ${esc(v.label || "")}</span><div class="meter" style="--v:${v.size ? ((v.size - v.free) / v.size).toFixed(3) : 0}"><i></i></div><b>${bytes(v.free, 0)} free</b></div>`).join("")}</div>`;
  }).join("") || `<p class="idle">No drive found</p>`));
  add(1, 3.6, part("network", "", inv.networks.map(n => {
    const L = () => netLive(n.name) || {}, up = n.status === "Up";
    return `<div class="unit ${up ? "up" : ""}"><p class="name">${esc(n.name)}<span>${up ? linkSpeed(n.speed) || "connected" : "disconnected"}</span></p>${up ? `${figs(fig("download", () => rate(L().rx)), fig("upload", () => rate(L().tx)))}${spark(`net.${n.name}.rx`)}${rows([["IPv4", n.ipv4.map(x => x.split("/")[0]).join(", ")]])}` : ""}</div>`;
  }).join("") || `<p class="idle">No network adapter</p>`));
  add(2, 3.6, part("board", "", `<p class="name">${esc(boardName(b))}</p>${rows([["BIOS", [b.biosVersion, b.biosDate].filter(Boolean).join(", ")], ["Mode", sys.firmware], ["Secure Boot", sys.secureBoot == null ? "" : sys.secureBoot ? "On" : "Off"], ["TPM", t ? `${t.spec}, ${t.enabled ? "on" : "off"}` : "Not found"]])}`));
  add(2, 3.4, part("displays", "", inv.monitors.map(x => `<div class="unit"><p class="name">${esc(x.name)}<span>${x.primary ? "main" : x.active ? "" : "inactive"}</span></p><p class="idle">${[x.width && `${x.width}×${x.height}`, x.refresh && x.refresh + " Hz", x.diagonal && nf(x.diagonal, 1) + "″"].filter(Boolean).join(", ")}</p></div>`).join("") || `<p class="idle">No display found</p>`));
  add(2, 3.6, part("sensors", "", bindText(l => (l.sensors || []).map(x => `<div class="unit"><p class="name">${esc(x.group === "ACPI" ? x.name : `${x.group.replace(/^(NVIDIA GeForce|NVIDIA|AMD) /, "")} ${x.name.toLowerCase()}`)}<span>${esc(sensorValue(x))}</span></p></div>`).join("") || `<p class="idle">Windows exposes no sensor yet</p>`, true)));
  add(2, 3, part("audio", "", inv.audio.map(x => `<div class="unit"><p class="name">${esc(x.name)}<span>${x.status === "OK" ? "" : esc(x.status || "")}</span></p></div>`).join("") || `<p class="idle">No sound device</p>`));
  if (inv.battery) add(2, 2.6, part("battery", "", `${figs(fig("charge", l => pct(l.battery?.percent), "lead"), fig("state", l => batteryState(l.battery), "low"))}${bindMeter(l => (l.battery?.percent || 0) / 100)}${rows([["Health", batteryHealth()]])}`));
  const notes = [inv.error && esc(inv.error), !inv.admin && "Without administrator rights the disk temperatures, thermal zones and battery data may be missing.", S.live?.cpu.sensor === "restart" && S.live.cpu.temp == null && "PawnIO is installed. Restart the computer for the processor temperature to show up."].filter(Boolean);
  return `<div id="boards">${notes.map(n => warn(n)).join("")}${lanes.map(l => `<div class="lane" style="grid-template-columns:${l.map(([size]) => `minmax(0,${size}fr)`).join(" ")}">${l.map(([, html]) => html).join("")}</div>`).join("")}</div>`;
}

function sheetHTML() {
  const [page, arg] = S.route.split(":");
  return ({ cpu: cpuHTML, gpu: () => gpuHTML(+arg), memory: memoryHTML, board: boardHTML, storage: storageHTML, network: networkHTML, displays: displaysHTML, battery: batteryHTML, audio: audioHTML, sensors: sensorsHTML })[page]();
}

function loadingHTML() {
  return `<div class="loading"><canvas></canvas><h2>Reading the hardware…</h2><p>A few seconds the first time.</p></div>`;
}

function strip(label, value, key, max, sub) {
  return `<div class="tile"><span>${esc(label)}</span>${bindTV(value)}<small>${sub ? bindText(sub, false, "") : ""}</small>${key ? spark(key, max) : ""}</div>`;
}

const head = (title, ...facts) => `<header><span class="hero">${art(meta(S.route))}</span><div><h1>${esc(title)}</h1><p>${facts.filter(Boolean).map(f => `<span class="chip">${esc(f)}</span>`).join("")}</p></div><span class="hatch"></span><button class="btn close">${svg("x")}Close</button></header>`;
const heading = (title, state) => `<h2 class="wide">${esc(title)}${state ? `<span class="chip">${esc(state)}</span>` : ""}<span class="hatch"></span></h2>`;

function kv(title, rows) {
  const list = rows.filter(r => r && r[1] != null && r[1] !== "" && !/^(—|x\.x|default string|to be filled.*|none)$/i.test(r[1]));
  if (!list.length) return "";
  return `<div class="panel spec"><h3>${esc(title || "Details")}</h3><dl>${list.map(([l, v, mono]) => `<dt>${esc(l)}</dt><dd class="${mono ? "mono" : ""}">${typeof v === "object" ? v.html : esc(v)}</dd>`).join("")}</dl></div>`;
}

const warn = (text, action = "") => `<div class="note">${svg("info")}<p>${text}</p>${action}</div>`;
const level = (label, value, v) => `<div class="level"><span>${esc(label)}</span><div class="meter" style="--v:${v}"><i></i></div><b>${esc(value)}</b></div>`;

function cpuHTML() {
  const c = S.inv.cpu;
  const cores = c.pCores ? `${c.cores} cores (${c.pCores}P + ${c.eCores}E)` : `${c.cores || "—"} cores`;
  const threads = c.threads || (S.live?.cpu.cores.length ?? 0);
  const hex = v => v == null ? "—" : v.toString(16).toUpperCase();
  return `${head(c.name || "Processor", c.socket, cores, `${threads} threads`)}
    ${sensorNotice()}
    ${strip("Usage", l => pct(l.cpu.usage), "cpu.usage", 100)}
    ${strip("Clock", l => mhz(l.cpu.mhz), "cpu.mhz", null, () => c.baseMHz ? `base ${mhz(c.baseMHz)}` : "")}
    ${strip("Temperature", l => temp(l.cpu.temp), "cpu.temp", null, l => l.cpu.tempSource ? "from " + l.cpu.tempSource : "")}
    ${strip("Power", l => l.cpu.power != null ? nf(l.cpu.power, 1) + " W" : "—", "cpu.power")}
    <div class="panel wide"><h3>Threads</h3>${threadsHTML()}</div>
    ${kv("Specification", [["Maker", c.vendor], ["Socket", c.socket], ["Cores", cores], ["Threads", String(threads)], ["Packages", c.packages > 1 ? String(c.packages) : null],
      ["Base clock", c.baseMHz ? mhz(c.baseMHz) : null], ["Voltage", c.voltage ? nf(c.voltage / 10, 1) + " V" : null],
      ["Virtualization", c.virtualizer ? `${c.virtualizer}, ${c.virtualizationEnabled || c.hypervisor ? "on" : "off in the firmware"}` : null], ["Hypervisor", c.hypervisor || null]])}
    ${kv("Cache", (c.caches || []).map(x => [`L${x.level} ${x.kind === "Unified" ? "" : x.kind.toLowerCase()}`.trim(),
      `${x.count > 1 ? x.count + " × " : ""}${bytes(x.size, 0)}${x.ways ? `, ${x.ways === 255 ? "fully associative" : x.ways + "-way"}` : ""}${x.line ? `, ${x.line} B line` : ""}`]))}
    ${kv("Identification", [["Family", hex(c.family), true], ["Model", hex(c.model), true], ["Stepping", hex(c.stepping), true], ["Ext. family", hex(c.extFamily), true], ["Ext. model", hex(c.extModel), true], ["Signature", c.signature, true], ["Hybrid", c.hybrid ? "Yes" : "No"]])}
    ${(c.features || []).length ? `<div class="panel"><h3>Instruction sets</h3><p class="flags">${c.features.map(f => `<span class="chip">${esc(f)}</span>`).join("")}</p></div>` : ""}`;
}

const ENGINES = { Copy: "Copy", VideoDecode: "Video decode", VideoEncode: "Video encode", VideoProcessing: "Video processing", LegacyOverlay: "Overlay", Graphics_1: "Graphics 1" };

function gpuHTML(i) {
  const g = S.inv.gpus[i];
  const L = () => gpuLive(g.id) || {}, key = k => `gpu.${g.id}.${k}`;
  const pciDev = (g.pnp.match(/VEN_([0-9A-F]{4})&DEV_([0-9A-F]{4})/i) || []).slice(1).join(":");
  return `${head(g.name, g.integrated ? "Inside the processor" : "", g.vram ? bytes(g.vram, 0) + " of VRAM" : "shared memory")}
    ${strip("Usage", () => pct(L().usage), key("usage"), 100)}
    ${strip("Temperature", () => temp(L().temp), key("temp"), null, () => g.tempMax ? `limit ${temp(g.tempMax)}` : "")}
    ${/nvidia/i.test(g.vendor + " " + g.name) ? strip("Hotspot", () => temp(L().hotspot), key("hotspot"), null, () => L().hotspot != null && L().temp != null ? `${nf(L().hotspot - L().temp)} °C above` : "") : ""}
    ${strip("Core clock", () => mhz(L().coreMHz), key("core"))}
    ${strip("Memory clock", () => mhz(L().memMHz))}
    ${strip("Memory in use", () => bytes(g.vram ? L().vramUsed : L().shared), key("vram"), g.vram || null, () => g.vram ? `of ${bytes(g.vram, 0)}` : "shared")}
    ${g.integrated ? "" : strip("Fan", () => L().fanRPM ? nf(L().fanRPM) + " RPM" : L().fanPct != null ? pct(L().fanPct) : "—", null, null, () => g.maxFanRPM ? `up to ${nf(g.maxFanRPM)} RPM` : "")}
    ${strip("Power", () => L().powerW != null ? nf(L().powerW, 1) + " W" : L().powerPct != null ? pct(L().powerPct, 1) : "—", key("power"), null, () => L().powerMax ? `limit ${nf(L().powerMax)} W` : "")}
    <div class="panel"><h3>Engines</h3>${bindText(() => {
      const e = L().engines || {};
      const keys = Object.keys(e).sort((a, b) => (a === "3D" ? -1 : b === "3D" ? 1 : a.localeCompare(b)));
      return keys.length ? keys.map(k => level(ENGINES[k] || k, pct(e[k]), Math.min(1, e[k] / 100))).join("") : `<p class="idle">Idle</p>`;
    }, true)}</div>
    ${kv("Specification", [["Maker", g.vendor], ["Dedicated VRAM", g.vram ? bytes(g.vram) : null], ["Shared memory", g.sharedMem ? bytes(g.sharedMem) : null], ["Driver", g.driver], ["Driver date", g.driverDate],
      ["Bus", { html: bindText(() => L().pcie) }], ["PCI ID", pciDev, true]])}`;
}

function memoryHTML() {
  const m = S.inv.memory, filled = m.modules.length;
  return `${head(`${bytes(m.total, 0)} ${m.type || ""}`, m.speed ? m.speed + " MT/s" : "", m.channels, m.slots ? `${filled} of ${m.slots} slots` : `${filled} modules`)}
    ${strip("In use", l => bytes(l.memory.used), "mem.used", S.live?.memory.total, l => pct(l.memory.load))}
    ${strip("Available", l => bytes(l.memory.available))}
    ${strip("Cached", l => bytes(l.memory.cached))}
    ${strip("Committed", l => bytes(l.memory.commitUsed), "mem.commit", null, l => `limit ${bytes(l.memory.commitLimit)}`)}
    ${m.modules.map((x, i) => kv(x.slot || `Module ${i + 1}`, [["Capacity", bytes(x.capacity, 0)], ["Type", [x.typeName, x.formName].filter(Boolean).join(" ")], ["Running at", x.configured ? x.configured + " MT/s" : null], ["Rated for", x.speed ? x.speed + " MT/s" : null],
      ["Maker", x.manufacturer], ["Part number", x.part, true], ["Serial", x.serial, true], ["Voltage", x.voltage ? nf(x.voltage / 1000, 2) + " V" : null], ["Width", x.width ? x.width + " bits" : null], ["Bank", x.bank]])).join("")}
    ${kv("Board limits", [["Slots", m.slots ? String(m.slots) : null], ["Largest total", m.maxSize ? bytes(m.maxSize, 0) : null]])}`;
}

function boardHTML() {
  const b = S.inv.board, s = S.inv.system, t = S.inv.tpm;
  const maker = [s.manufacturer, s.model].filter(x => x && !/to be filled|system product/i.test(x)).join(" ");
  return `${head(boardName(b), b.version && !/^x\.x$/i.test(b.version) ? "rev. " + b.version : "", "BIOS " + b.biosVersion, s.firmware)}
    ${S.inv.error ? warn(esc(S.inv.error)) : ""}
    ${!S.inv.admin ? warn("Without administrator rights the disk temperatures, thermal zones and battery data may be missing.") : ""}
    ${kv("System", [["Windows", s.os], ["Version", [s.displayVersion, s.build ? `build ${s.build}${s.ubr ? "." + s.ubr : ""}` : ""].filter(Boolean).join(", ")], ["Architecture", s.arch], ["Installed on", s.installDate], ["Computer", maker], ["User", s.user]])}
    ${kv("Board", [["Maker", b.manufacturer], ["Model", b.product], ["Version", b.version], ["Serial", b.serial, true]])}
    ${kv("BIOS", [["Vendor", b.biosVendor], ["Version", b.biosVersion, true], ["Date", b.biosDate], ["SMBIOS", b.smbios], ["Mode", s.firmware]])}
    ${kv("Security", [["Secure Boot", s.secureBoot == null ? "Unavailable" : s.secureBoot ? "On" : "Off"], ["TPM", t ? `${t.spec}, ${t.enabled ? "on" : "off"}` : "Not found"], ["TPM maker", t?.manufacturer], ["TPM firmware", t?.version]])}`;
}

function storageHTML() {
  const ds = S.inv.disks;
  if (!ds.length) return head("No drive found");
  return `${head(`${ds.length} drive${ds.length > 1 ? "s" : ""}`, sizeDec(ds.reduce((a, d) => a + d.size, 0)) + " in total")}
    ${ds.map(d => {
      const L = () => diskLive(d.number) || {}, key = k => `disk.${d.number}.${k}`;
      return `${heading(d.model, d.health === "Healthy" ? "" : { Warning: "Needs attention", Unhealthy: "Failing" }[d.health] || d.health)}
        ${strip("Read", () => rate(L().read), key("read"))}
        ${strip("Write", () => rate(L().write), key("write"))}
        ${strip("Active", () => pct(L().active), key("active"), 100)}
        ${strip("Temperature", () => temp(L().temp ?? (d.temperature || null)), null, null, () => d.temperatureMax ? `peak ${temp(d.temperatureMax)}` : "")}
        ${d.volumes.length ? `<div class="panel"><h3>Volumes</h3>${d.volumes.map(v => level(`${v.letter} ${v.label || ""}`, `${bytes(v.free)} free`, v.size ? ((v.size - v.free) / v.size).toFixed(3) : 0)).join("")}</div>` : ""}
        ${kv("", [["Capacity", sizeDec(d.size)], ["Type", [d.media !== "Unspecified" && d.media, d.bus].filter(Boolean).join(", ")], ["Health", d.health === "Healthy" ? "Healthy" : null], ["Serial", d.serial, true], ["Firmware", d.firmware, true], ["Powered on", d.powerOnHours ? nf(d.powerOnHours) + " h" : null],
          ["Wear", d.wear ? pct(d.wear) : null], ["Rotation", d.spindle && d.spindle < 100000 ? nf(d.spindle) + " RPM" : null], ["Read errors", d.readErrors ? nf(d.readErrors) : null], ["Write errors", d.writeErrors ? nf(d.writeErrors) : null]])}`;
    }).join("")}`;
}

function linkSpeed(bps) {
  if (!bps) return "";
  return bps >= 1e9 ? `${nf(bps / 1e9, bps % 1e9 ? 1 : 0)} Gbps` : `${nf(bps / 1e6)} Mbps`;
}

function networkHTML() {
  const ns = S.inv.networks;
  if (!ns.length) return head("No network adapter");
  return `${head(`${ns.length} network adapter${ns.length > 1 ? "s" : ""}`)}
    ${ns.map(n => {
      const L = () => netLive(n.name) || {}, up = n.status === "Up";
      return `${heading(n.name, up ? linkSpeed(n.speed) || "Connected" : "Disconnected")}
        ${up ? strip("Download", () => rate(L().rx), `net.${n.name}.rx`) + strip("Upload", () => rate(L().tx), `net.${n.name}.tx`) : ""}
        ${kv("", [["Adapter", n.description], ["Link", n.wireless ? "Wi-Fi" : "Cable"], ["MAC", n.mac, true], ["IPv4", n.ipv4.join(", "), true], ["IPv6", n.ipv6.join(", "), true], ["Gateway", n.gateway, true], ["Driver", [n.provider, n.driver].filter(Boolean).join(" ")]])}`;
    }).join("")}`;
}

function displaysHTML() {
  const ms = S.inv.monitors;
  if (!ms.length) return head("No display found");
  return `${head(`${ms.length} display${ms.length > 1 ? "s" : ""}`)}
    ${ms.map(m => `${heading(m.name, m.primary ? "Main" : m.active ? "" : "Inactive")}
      ${kv("", [["Resolution", m.width ? `${m.width} × ${m.height}` : null], ["Refresh rate", m.refresh ? m.refresh + " Hz" : null], ["Size", m.diagonal ? `${nf(m.diagonal, 1)}″, ${m.widthCm} × ${m.heightCm} cm` : null], ["Color depth", m.bits ? m.bits + " bits" : null],
        ["Connected to", m.adapter], ["Maker", m.manufacturer, true], ["Product", m.product, true], ["Serial", m.serial, true], ["Made in", m.year ? String(m.year) : null]])}`).join("")}`;
}

function batteryState(b) {
  if (!b) return "—";
  if (b.charging) return "Charging";
  if (b.ac) return b.percent >= 99 ? "Full" : "Plugged in";
  return "On battery";
}
function batteryHealth() {
  const b = S.inv.battery;
  return b && b.design && b.full ? pct(Math.min(100, b.full / b.design * 100)) : "—";
}

function batteryHTML() {
  const b = S.inv.battery;
  return `${head(b.name || "Battery", b.chemistryName, b.cycles ? b.cycles + " cycles" : "")}
    ${strip("Charge", l => pct(l.battery?.percent), "battery.percent", 100, l => batteryState(l.battery))}
    ${strip("Power", l => l.battery?.rateW ? nf(l.battery.rateW, 1) + " W" : "—", "battery.rate", null, l => l.battery?.charging ? "coming in" : "going out")}
    ${strip("Time left", l => l.battery?.timeLeft > 0 ? dur(l.battery.timeLeft) : "—")}
    ${strip("Voltage", l => l.battery?.voltage ? nf(l.battery.voltage, 2) + " V" : "—")}
    ${b.design && b.full ? `<div class="panel"><h3>Health</h3>${level("Of the original capacity", batteryHealth(), (b.full / b.design).toFixed(3))}</div>` : ""}
    ${kv("Specification", [["When new", b.design ? nf(b.design / 1000, 1) + " Wh" : null], ["Now", b.full ? nf(b.full / 1000, 1) + " Wh" : null], ["Cycles", b.cycles ? String(b.cycles) : null], ["Chemistry", b.chemistryName], ["Maker", b.manufacturer], ["Serial", b.serial, true], ["Rated voltage", b.voltage ? nf(b.voltage / 1000, 2) + " V" : null]])}`;
}

function audioHTML() {
  const a = S.inv.audio;
  return `${head(`${a.length} sound device${a.length === 1 ? "" : "s"}`)}
    ${kv("", a.map(x => [x.name, [x.manufacturer, x.status === "OK" ? "" : x.status].filter(Boolean).join(", ") || "Working"]))}`;
}

const SCALE = { temp: ["°C", 100], fan: ["RPM", 3000], voltage: ["V", 2], power: ["W", 300], clock: ["MHz", 6000], load: ["%", 100], control: ["%", 100] };

function sensorValue(s) {
  const [unit] = SCALE[s.kind] || [""];
  return s.kind === "temp" ? temp(s.value) : s.kind === "fan" ? nf(s.value) + " RPM" : s.kind === "clock" ? mhz(s.value) : `${nf(s.value, s.kind === "voltage" ? 3 : 1)} ${unit}`;
}

function sensorRows(l) {
  const list = l?.sensors || [];
  if (!list.length) return `<p class="idle">Windows exposes no sensor yet.</p>`;
  const groups = {};
  list.forEach(s => (groups[s.group || "Other"] ||= []).push(s));
  return Object.entries(groups).map(([g, items]) => `<div class="panel"><h3>${esc(g)}<em>${esc(items[0].source)}</em></h3>${items.map(s => level(s.name, sensorValue(s), Math.max(0, Math.min(1, s.value / (SCALE[s.kind] || ["", 100])[1])).toFixed(3))).join("")}</div>`).join("");
}

function sensorsHTML() {
  return `${head("Sensors")}
    ${sensorNotice()}
    ${S.live?.sensorSource ? "" : warn("For the fans and voltages of the motherboard, keep LibreHardwareMonitor open: Proprius reads its sensors by itself.")}
    ${bindText(l => sensorRows(l), true)}`;
}

function sensorNotice() {
  const c = S.live?.cpu;
  if (!c || c.temp != null) return "";
  if (c.sensor === "missing") return warn("Windows does not report the temperature or power of the processor. Proprius can read them from the Ryzen with the PawnIO driver.", `<button class="btn read-sensor">Turn on the reading</button>`);
  if (c.sensor === "restart") return warn("PawnIO is installed. Restart the computer for the processor temperature to show up.");
  if (c.sensor === "failed") return warn("PawnIO is installed, but refused to read the processor.");
  return warn("Windows does not report the temperature of the processor. With LibreHardwareMonitor open, Proprius tries to read its sensors.");
}

function sensorDialog() {
  dialog(`Read the Ryzen sensors`, `<p>The sensor is inside the processor and only a driver reaches it. Proprius will install PawnIO through winget, a signed, open source driver. It is only once, and it can be removed in Installed apps.</p>
    <p>The FACEIT anti-cheat may refuse PawnIO. If you play there, do not install it.</p>
    <div class="dlg-err" id="sensor-err"></div>`, `<button class="btn" data-close>Cancel</button><button class="btn primary" id="sensor-go">Install</button>`, (el, close) => {
    const b = $("#sensor-go", el), err = $("#sensor-err", el);
    b.onclick = async () => {
      b.disabled = true; b.textContent = "Installing…"; err.textContent = "";
      try {
        const r = await api("POST", "/api/cpu-sensor");
        close();
        toast(r.restart ? "Installed. Restart the computer for the temperature to show up." : "Done. The temperature shows up in a few seconds.", "info", 7000);
      } catch (e) { err.textContent = e.message; b.disabled = false; b.textContent = "Try again"; }
    };
  });
}

function onLive(l) {
  const sensorChanged = S.live?.cpu.sensor !== l.cpu.sensor;
  S.live = l;
  push("cpu.usage", l.cpu.usage);
  push("cpu.mhz", l.cpu.mhz);
  if (l.cpu.temp != null) push("cpu.temp", l.cpu.temp);
  if (l.cpu.power != null) push("cpu.power", l.cpu.power);
  push("mem.load", l.memory.load);
  push("mem.used", l.memory.used);
  push("mem.commit", l.memory.commitUsed);
  for (const g of l.gpus) {
    push(`gpu.${g.id}.usage`, g.usage);
    if (g.temp != null) push(`gpu.${g.id}.temp`, g.temp);
    if (g.hotspot != null) push(`gpu.${g.id}.hotspot`, g.hotspot);
    if (g.coreMHz != null) push(`gpu.${g.id}.core`, g.coreMHz);
    push(`gpu.${g.id}.vram`, g.vramUsed || g.shared);
    if (g.powerW != null || g.powerPct != null) push(`gpu.${g.id}.power`, g.powerW ?? g.powerPct);
  }
  push("disk.all", l.disks.reduce((a, d) => a + d.read + d.write, 0));
  for (const d of l.disks) {
    push(`disk.${d.number}.read`, d.read);
    push(`disk.${d.number}.write`, d.write);
    push(`disk.${d.number}.active`, d.active);
  }
  for (const n of l.nets) { push(`net.${n.name}.rx`, n.rx); push(`net.${n.name}.tx`, n.tx); }
  if (l.battery) { push("battery.percent", l.battery.percent); if (l.battery.rateW) push("battery.rate", l.battery.rateW); }
  if (sensorChanged && S.inv) { render(); return; }
  updateBinds();
  updateIcons();
  drawSparks();
}

function connect() {
  const es = new EventSource("/api/events?t=" + encodeURIComponent(TOKEN));
  es.onmessage = e => {
    const ev = JSON.parse(e.data);
    if (ev.type === "inventory") { S.inv = ev.data; render(); }
    else if (ev.type === "live") onLive(ev.data);
  };
}

window.addEventListener("resize", () => drawSparks());
document.addEventListener("keydown", e => {
  if (e.ctrlKey || e.altKey || e.metaKey || e.repeat || !S.inv || e.target.closest("input")) return;
  const list = routes(), step = { ArrowRight: 1, ArrowLeft: -1 }[e.key];
  if (S.route && e.key === "Escape") { const from = S.route; open(""); $(`[data-part="${from}"]`)?.focus(); }
  else if (S.route && step) open(list[(list.indexOf(S.route) + step + list.length) % list.length]);
  else if (e.key.toLowerCase() === "m") toggleOverlay();
  else if (e.key.toLowerCase() === "r") refresh();
});

(async () => {
  try {
    const inv = await api("GET", "/api/inventory");
    if (inv.ready) S.inv = inv;
  } catch (e) { toast(e.message, "error", 8000); }
  try { S.pc = await api("GET", "/api/computer"); } catch { }
  try { S.overlay = await api("GET", "/api/overlay"); } catch { }
  render();
  connect();
})();
