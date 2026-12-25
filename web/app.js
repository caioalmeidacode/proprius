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

const S = { inv: null, live: null, pc: null, overlay: { active: false }, route: localStorage.getItem("proprius_part") || "board", hist: {} };
const HIST = 90;
let BINDS = [];

function dialog(html, bind) {
  const el = document.createElement("div");
  el.className = "dlg-back";
  el.innerHTML = `<div class="dlg">${html}</div>`;
  const close = () => { el.classList.add("out"); setTimeout(() => el.remove(), 200); document.removeEventListener("keydown", onKey); };
  const onKey = e => { if (e.key === "Escape") close(); };
  document.addEventListener("keydown", onKey);
  el.onmousedown = e => { if (e.target === el) close(); };
  document.body.appendChild(el);
  $$("[data-close]", el).forEach(b => b.onclick = close);
  bind(el, close);
}

function renameDialog() {
  const cur = S.pc?.pending || S.pc?.current || S.inv?.system?.computer || "";
  dialog(`<h3>Rename this computer</h3>
    <p>The name other machines and Nemesis see. Up to 15 plain letters, digits and hyphens. Windows applies it at the next restart.</p>
    <input class="input" id="pc-name" aria-label="Computer name" maxlength="15" spellcheck="false" value="${esc(cur)}">
    <div class="dlg-err" id="pc-err"></div>
    <div class="dlg-acts"><button class="btn" data-close>Cancel</button><button class="btn primary" id="pc-save">Rename</button></div>`, (el, close) => {
    const input = $("#pc-name", el), err = $("#pc-err", el), save = $("#pc-save", el);
    input.focus(); input.select();
    const go = async () => {
      save.disabled = true; err.textContent = "";
      try {
        S.pc = await api("POST", "/api/computer/name", { name: input.value });
        close(); renderPlate();
        toast(S.pc.pending ? `The computer becomes ${S.pc.pending} at the next restart.` : "The name did not change.");
      } catch (e) { err.textContent = e.message; save.disabled = false; }
    };
    save.onclick = go;
    input.onkeydown = e => { if (e.key === "Enter") go(); };
  });
}

function restartDialog() {
  dialog(`<h3>Restart now?</h3>
    <p>Windows restarts in 5 seconds to apply the name ${esc(S.pc?.pending || "")}. Save what is open first.</p>
    <div class="dlg-acts"><button class="btn" data-close>Not now</button><button class="btn primary" id="pc-restart">Restart</button></div>`, (el, close) => {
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
    ctx.strokeStyle = "#fff";
    ctx.lineWidth = 1.2;
    ctx.stroke();
  });
}

const gpuLive = id => (S.live?.gpus || []).find(g => g.id === id);
const diskLive = n => (S.live?.disks || []).find(d => d.number === n);
const netLive = name => (S.live?.nets || []).find(x => x.name === name);
const diskKind = d => /usb/i.test(d.bus) ? "USB" : /hdd/i.test(d.media) || d.spindle > 0 ? "HDD" : "SSD";
const onBoard = d => /nvme/i.test(d.bus);
const mainNet = () => S.inv.networks.find(n => n.status === "Up") || S.inv.networks[0];
const boardName = b => [b.manufacturer, b.product].filter(Boolean).join(" ") || "Motherboard";

function sheets() {
  const inv = S.inv;
  return ["board", "cpu", "memory", ...inv.gpus.map((_, i) => "gpu:" + i), "storage", "network", "displays", "audio", "sensors", ...(inv.battery ? ["battery"] : [])];
}

function syncOverlay() {
  const b = $("#overlay");
  if (!b) return;
  b.setAttribute("aria-checked", String(S.overlay.active));
  $("b", b).textContent = S.overlay.active ? "On" : "Off";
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
  dialog(`<h3>The monitor is not visible in ${esc(b.name)}</h3>
    <p>${why}</p><p>${how}</p><div class="dlg-err" id="fix-err"></div>
    <div class="dlg-acts"><button class="btn ${fixable ? "" : "primary"}" data-close>${fixable ? "Not now" : "Close"}</button>${fixable ? `<button class="btn primary" id="fix-go">Turn them back on</button>` : ""}</div>`, (el, close) => {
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

function go(route) {
  S.route = route;
  localStorage.setItem("proprius_part", route);
  render();
  $("#sheet").scrollTop = 0;
}

function renderPlate() {
  const sys = S.inv?.system, plate = $("#plate");
  const windows = sys ? [sys.os.replace("Microsoft ", ""), sys.displayVersion].filter(Boolean).join(" ") : "";
  const cell = (label, value) => `<div><span>${label}</span><b>${value}</b></div>`;
  plate.innerHTML = `
    <div class="mark"><canvas id="logo"></canvas><b>Proprius</b></div>
    <div class="who"><span>${S.pc?.pending ? `Becomes ${esc(S.pc.pending)} at the next restart` : "Computer"}</span><b>${esc(S.pc?.current || sys?.computer || "…")}</b></div>
    ${S.pc?.pending ? `<button class="btn primary" id="restart">Restart now</button>` : ""}
    <button class="btn" id="rename">Rename</button>
    ${cell("System", esc(windows) || "…")}
    ${cell("Up for", bindText(l => dur(l.uptime)))}
    ${cell("Processes", bindText(l => nf(l.processes)))}
    ${cell("Threads", bindText(l => nf(l.threads)))}
    <button id="overlay" role="switch" title="FPS, graphics, processor and memory at the top left of the screen"><span>On-screen monitor</span><b></b></button>
    <button class="btn" id="overlay-note" hidden></button>
    <button class="btn" id="refresh">Read again</button>`;
  Chip.attach($("#logo"), { line: 1, scale: 2.2 });
  $("#overlay").onclick = toggleOverlay;
  $("#overlay-note").onclick = blockedDialog;
  $("#rename").onclick = renameDialog;
  $("#restart")?.addEventListener("click", restartDialog);
  $("#refresh").onclick = () => api("POST", "/api/refresh").then(() => toast("Reading the hardware again…")).catch(e => toast(e.message, "error"));
  syncOverlay();
}

function render() {
  BINDS = [];
  document.body.classList.toggle("loading", !S.inv);
  if (S.inv && !sheets().includes(S.route)) S.route = "board";
  renderPlate();
  $("#drawing").innerHTML = S.inv ? Plan.draw(S.inv, S.route) : "";
  $("#sheet").innerHTML = S.inv ? sheetHTML() : loadingHTML();
  const sensor = $("#cpu-sensor");
  if (sensor) sensor.onclick = sensorDialog;
  drawSparks();
}

function sheetHTML() {
  const [page, arg] = S.route.split(":");
  return ({ cpu: cpuHTML, gpu: () => gpuHTML(+arg), memory: memoryHTML, board: boardHTML, storage: storageHTML, network: networkHTML, displays: displaysHTML, battery: batteryHTML, audio: audioHTML, sensors: sensorsHTML })[page]();
}

function loadingHTML() {
  return `<header><h1>Reading the hardware…</h1><p>A few seconds the first time.</p></header>
    ${strip("Processor", l => pct(l.cpu.usage), "cpu.usage", 100, l => mhz(l.cpu.mhz))}
    ${strip("Memory", l => pct(l.memory.load), "mem.load", 100, l => `${bytes(l.memory.used)} of ${bytes(l.memory.total)}`)}`;
}

function strip(label, value, key, max, sub) {
  return `<div class="strip"><div><b>${esc(label)}</b>${sub ? `<span>${bindText(sub, false, "")}</span>` : ""}</div>${key ? spark(key, max) : "<i></i>"}${bindTV(value)}</div>`;
}

const head = (title, ...facts) => `<header><h1>${esc(title)}</h1><p>${facts.filter(Boolean).map(esc).join(", ")}</p></header>`;
const part = (title, state) => `<h2>${esc(title)}${state ? `<span>${esc(state)}</span>` : ""}</h2>`;

function kv(title, rows) {
  const list = rows.filter(r => r && r[1] != null && r[1] !== "" && !/^(—|x\.x|default string|to be filled.*|none)$/i.test(r[1]));
  if (!list.length) return "";
  return `<table>${title ? `<caption>${esc(title)}</caption>` : ""}${list.map(([l, v, mono]) => `<tr><th>${esc(l)}</th><td class="${mono ? "mono" : ""}">${typeof v === "object" ? v.html : esc(v)}</td></tr>`).join("")}</table>`;
}

const warn = (text, action = "") => `<div class="note"><p>${text}</p>${action}</div>`;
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
    <div class="threads" title="Load of each thread">${Array.from({ length: threads }, (_, k) => {
      const i = BINDS.push({ fn: l => (l.cpu.cores[k] ?? 0) / 100, kind: "bar" }) - 1;
      return `<div data-b="${i}" style="--v:${num(BINDS[i].fn)}"><i></i><span>${k}</span></div>`;
    }).join("")}</div>
    ${kv("Specification", [["Maker", c.vendor], ["Socket", c.socket], ["Cores", cores], ["Threads", String(threads)], ["Packages", c.packages > 1 ? String(c.packages) : null],
      ["Base clock", c.baseMHz ? mhz(c.baseMHz) : null], ["Voltage", c.voltage ? nf(c.voltage / 10, 1) + " V" : null],
      ["Virtualization", c.virtualizer ? `${c.virtualizer}, ${c.virtualizationEnabled || c.hypervisor ? "on" : "off in the firmware"}` : null], ["Hypervisor", c.hypervisor || null]])}
    ${kv("Cache", (c.caches || []).map(x => [`L${x.level} ${x.kind === "Unified" ? "" : x.kind.toLowerCase()}`.trim(),
      `${x.count > 1 ? x.count + " × " : ""}${bytes(x.size, 0)}${x.ways ? `, ${x.ways === 255 ? "fully associative" : x.ways + "-way"}` : ""}${x.line ? `, ${x.line} B line` : ""}`]))}
    ${kv("Identification", [["Family", hex(c.family), true], ["Model", hex(c.model), true], ["Stepping", hex(c.stepping), true], ["Ext. family", hex(c.extFamily), true], ["Ext. model", hex(c.extModel), true], ["Signature", c.signature, true], ["Hybrid", c.hybrid ? "Yes" : "No"]])}
    ${kv("Instruction sets", [[String((c.features || []).length), (c.features || []).join("  "), true]])}`;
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
    <h3>Engines</h3>${bindText(() => {
      const e = L().engines || {};
      const keys = Object.keys(e).sort((a, b) => (a === "3D" ? -1 : b === "3D" ? 1 : a.localeCompare(b)));
      return keys.length ? keys.map(k => level(ENGINES[k] || k, pct(e[k]), Math.min(1, e[k] / 100))).join("") : `<p class="idle">Idle</p>`;
    }, true)}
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
      return `${part(d.model, d.health === "Healthy" ? "" : { Warning: "Needs attention", Unhealthy: "Failing" }[d.health] || d.health)}
        ${strip("Read", () => rate(L().read), key("read"))}
        ${strip("Write", () => rate(L().write), key("write"))}
        ${strip("Active", () => pct(L().active), key("active"), 100)}
        ${strip("Temperature", () => temp(L().temp ?? (d.temperature || null)), null, null, () => d.temperatureMax ? `peak ${temp(d.temperatureMax)}` : "")}
        ${d.volumes.map(v => level(`${v.letter} ${v.label || ""}`, `${bytes(v.free)} free`, v.size ? ((v.size - v.free) / v.size).toFixed(3) : 0)).join("")}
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
      return `${part(n.name, up ? linkSpeed(n.speed) || "Connected" : "Disconnected")}
        ${up ? strip("Download", () => rate(L().rx), `net.${n.name}.rx`) + strip("Upload", () => rate(L().tx), `net.${n.name}.tx`) : ""}
        ${kv("", [["Adapter", n.description], ["Link", n.wireless ? "Wi-Fi" : "Cable"], ["MAC", n.mac, true], ["IPv4", n.ipv4.join(", "), true], ["IPv6", n.ipv6.join(", "), true], ["Gateway", n.gateway, true], ["Driver", [n.provider, n.driver].filter(Boolean).join(" ")]])}`;
    }).join("")}`;
}

function displaysHTML() {
  const ms = S.inv.monitors;
  if (!ms.length) return head("No display found");
  return `${head(`${ms.length} display${ms.length > 1 ? "s" : ""}`)}
    ${ms.map(m => `${part(m.name, m.primary ? "Main" : m.active ? "" : "Inactive")}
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
    ${b.design && b.full ? level("Health", batteryHealth(), (b.full / b.design).toFixed(3)) : ""}
    ${kv("Specification", [["When new", b.design ? nf(b.design / 1000, 1) + " Wh" : null], ["Now", b.full ? nf(b.full / 1000, 1) + " Wh" : null], ["Cycles", b.cycles ? String(b.cycles) : null], ["Chemistry", b.chemistryName], ["Maker", b.manufacturer], ["Serial", b.serial, true], ["Rated voltage", b.voltage ? nf(b.voltage / 1000, 2) + " V" : null]])}`;
}

function audioHTML() {
  const a = S.inv.audio;
  return `${head(`${a.length} sound device${a.length === 1 ? "" : "s"}`)}
    ${kv("", a.map(x => [x.name, [x.manufacturer, x.status === "OK" ? "" : x.status].filter(Boolean).join(", ") || "Working"]))}`;
}

const SCALE = { temp: ["°C", 100], fan: ["RPM", 3000], voltage: ["V", 2], power: ["W", 300], clock: ["MHz", 6000], load: ["%", 100], control: ["%", 100] };

function sensorRows(l) {
  const list = l?.sensors || [];
  if (!list.length) return `<p class="idle">Windows exposes no sensor yet.</p>`;
  const groups = {};
  list.forEach(s => (groups[s.group || "Other"] ||= []).push(s));
  return Object.entries(groups).map(([g, items]) => `<h3>${esc(g)}<span>${esc(items[0].source)}</span></h3>${items.map(s => {
    const [unit, max] = SCALE[s.kind] || ["", 100];
    const v = s.kind === "temp" ? temp(s.value) : s.kind === "fan" ? nf(s.value) + " RPM" : s.kind === "clock" ? mhz(s.value) : `${nf(s.value, s.kind === "voltage" ? 3 : 1)} ${unit}`;
    return level(s.name, v, Math.max(0, Math.min(1, s.value / max)).toFixed(3));
  }).join("")}`).join("");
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
  if (c.sensor === "missing") return warn("Windows does not report the temperature or power of the processor. Proprius can read them from the Ryzen with the PawnIO driver.", `<button class="btn" id="cpu-sensor">Turn on the reading</button>`);
  if (c.sensor === "restart") return warn("PawnIO is installed. Restart the computer for the processor temperature to show up.");
  if (c.sensor === "failed") return warn("PawnIO is installed, but refused to read the processor.");
  return warn("Windows does not report the temperature of the processor. With LibreHardwareMonitor open, Proprius tries to read its sensors.");
}

function sensorDialog() {
  dialog(`<h3>Read the Ryzen sensors</h3>
    <p>The sensor is inside the processor and only a driver reaches it. Proprius will install PawnIO through winget, a signed, open source driver. It is only once, and it can be removed in Installed apps.</p>
    <p>The FACEIT anti-cheat may refuse PawnIO. If you play there, do not install it.</p>
    <div class="dlg-err" id="sensor-err"></div>
    <div class="dlg-acts"><button class="btn" data-close>Cancel</button><button class="btn primary" id="sensor-go">Install</button></div>`, (el, close) => {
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
  if (sensorChanged && S.inv && (S.route === "cpu" || S.route === "sensors")) { render(); return; }
  updateBinds();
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
$("#drawing").addEventListener("click", e => { const p = e.target.closest("[data-part]"); if (p) go(p.dataset.part); });
$("#drawing").addEventListener("keydown", e => {
  const p = e.target.closest("[data-part]");
  if (p && (e.key === "Enter" || e.key === " ")) { e.preventDefault(); go(p.dataset.part); $(`#drawing [data-part="${S.route}"]`)?.focus(); }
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
