"use strict";

const qs = new URLSearchParams(location.search);
const TOKEN = qs.get("t") || sessionStorage.getItem("pr_t") || "";
sessionStorage.setItem("pr_t", TOKEN);
if (qs.has("t")) history.replaceState(null, "", "/");

async function api(method, path, body) {
  const opt = { method, headers: { "X-Proprius": TOKEN } };
  if (body !== undefined) { opt.headers["Content-Type"] = "application/json"; opt.body = JSON.stringify(body); }
  const r = await fetch(path, opt);
  let data = null;
  try { data = await r.json(); } catch { }
  if (!r.ok) throw new Error((data && data.error) || `Erro ${r.status}`);
  return data;
}

const $ = (s, el = document) => el.querySelector(s);
const $$ = (s, el = document) => [...el.querySelectorAll(s)];
const esc = s => String(s ?? "").replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

const S = { inv: null, live: null, pc: null, overlay: { active: false }, route: localStorage.getItem("pr_route") || "overview", hist: {} };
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
  dialog(`<h3>Renomear este computador</h3>
    <div class="dlg-sub">É o nome que aparece na rede, no Nemesis e nas outras máquinas. Até 15 caracteres: letras sem acento, números e hífen. O Windows aplica o nome novo ao reiniciar.</div>
    <input class="input" id="pc-name" maxlength="15" spellcheck="false" value="${esc(cur)}">
    <div class="dlg-err" id="pc-err"></div>
    <div class="dlg-acts"><button class="btn ghost" data-close>Cancelar</button><button class="btn primary" id="pc-save">${svg("check")}Renomear</button></div>`, (el, close) => {
    const input = $("#pc-name", el), err = $("#pc-err", el), save = $("#pc-save", el);
    input.focus(); input.select();
    const go = async () => {
      save.disabled = true; err.textContent = "";
      try {
        S.pc = await api("POST", "/api/computer/name", { name: input.value });
        close(); render();
        toast(S.pc.pending ? `Pronto. O computador vira ${S.pc.pending} ao reiniciar.` : "O nome não mudou.");
      } catch (e) { err.textContent = e.message; save.disabled = false; }
    };
    save.onclick = go;
    input.onkeydown = e => { if (e.key === "Enter") go(); };
  });
}

function restartDialog() {
  dialog(`<h3>Reiniciar agora?</h3>
    <div class="dlg-sub">O Windows reinicia em 5 segundos para aplicar o nome ${esc(S.pc?.pending || "")}. Salve o que estiver aberto antes.</div>
    <div class="dlg-acts"><button class="btn ghost" data-close>Agora não</button><button class="btn primary" id="pc-restart">${svg("refresh")}Reiniciar</button></div>`, (el, close) => {
    $("#pc-restart", el).onclick = () => api("POST", "/api/computer/restart").then(() => { close(); toast("Reiniciando em 5 segundos…"); }).catch(e => toast(e.message, "error"));
  });
}

function toast(text, kind = "info", ms = 4200) {
  const el = document.createElement("div");
  el.className = "toast " + kind;
  el.innerHTML = `${svg(kind === "error" ? "alert" : "check")}<div>${esc(text)}</div>`;
  $("#toasts").appendChild(el);
  setTimeout(() => { el.classList.add("out"); setTimeout(() => el.remove(), 260); }, ms);
}

const nfCache = {};
function nf(v, d = 0) {
  const k = d;
  nfCache[k] ||= new Intl.NumberFormat("pt-BR", { minimumFractionDigits: d, maximumFractionDigits: d });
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
function bindMeter(fn, cls = "") {
  const i = BINDS.push({ fn, kind: "bar" }) - 1;
  return `<div class="meter ${cls}" data-b="${i}" style="--v:${num(fn)}"><i></i></div>`;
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
const sysKind = () => S.inv?.system?.laptop ? "laptop" : "desktop";
const diskKind = d => !d ? "ssd" : /usb/i.test(d.bus) ? "usb" : /hdd/i.test(d.media) || d.spindle > 0 ? "hdd" : "ssd";
const netKind = n => n && n.wireless ? "wifi" : "ethernet";

function art(kind, bindKey, cls = "art") {
  return `<div class="${cls}" data-hw-bind="${esc(bindKey)}">${HW.svg(kind)}</div>`;
}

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

function routes() {
  const inv = S.inv;
  const r = [{ id: "overview", label: "Visão geral", kind: sysKind(), bind: "system" }];
  if (!inv) return r;
  r.push({ id: "cpu", label: "Processador", kind: "cpu", bind: "cpu", val: () => pct(S.live?.cpu.usage) });
  inv.gpus.forEach((g, i) => r.push({ id: "gpu:" + i, label: inv.gpus.length > 1 ? (g.integrated ? "Vídeo integrado" : "Placa de vídeo") : "Placa de vídeo", kind: "gpu", bind: "gpu|" + g.id, val: () => pct(gpuLive(g.id)?.usage) }));
  r.push({ id: "memory", label: "Memória", kind: "ram", bind: "ram", val: () => pct(S.live?.memory.load) });
  r.push({ id: "board", label: "Placa-mãe", kind: "board", bind: "board" });
  r.push({ id: "storage", label: "Armazenamento", kind: diskKind(inv.disks[0]), bind: inv.disks[0] ? "disk|" + inv.disks[0].number : "disk", cnt: inv.disks.length });
  r.push({ id: "network", label: "Rede", kind: netKind(inv.networks[0]), bind: inv.networks[0] ? "net|" + inv.networks[0].name : "net", cnt: inv.networks.length });
  r.push({ id: "displays", label: "Monitores", kind: "monitor", bind: "monitor", cnt: inv.monitors.length });
  if (inv.battery) r.push({ id: "battery", label: "Bateria", kind: "battery", bind: "battery", val: () => pct(S.live?.battery?.percent) });
  r.push({ id: "audio", label: "Áudio", kind: "audio", bind: "audio", cnt: inv.audio.length });
  r.push({ id: "sensors", label: "Sensores", kind: "sensor", bind: "sensor", val: () => temp(S.live?.cpu.temp) });
  return r;
}

function renderSidebar() {
  const sb = $("#sidebar");
  if (!$(".brand", sb)) {
    sb.innerHTML = `
      <div class="brand"><canvas id="logo"></canvas><div class="word">Proprius</div></div>
      <button class="overlay-toggle" id="overlay" role="switch" title="Mostra FPS, vídeo, processador e memória no canto da tela">${svg("overlay")}<span>Monitor na tela</span><i></i></button>
      <button class="overlay-note" id="overlay-note" hidden>${svg("info")}<span></span></button>
      <div class="nav-label">Peças</div>
      <nav class="nav" id="nav"></nav>
      <div class="side-bottom" id="sb-stats"></div>`;
    Chip.attach($("#logo"), { line: 1, scale: 2.2 });
    $("#overlay").onclick = toggleOverlay;
    $("#overlay-note").onclick = blockedDialog;
    syncOverlay();
  }
  $("#nav").innerHTML = routes().map(r => `<button class="nav-item ${S.route === r.id ? "active" : ""}" data-go="${r.id}">
      <span data-hw-bind="${esc(r.bind)}" style="display:contents">${HW.svg(r.kind)}</span><span>${esc(r.label)}</span>
      ${r.val ? `<span class="nv">${bindText(r.val)}</span>` : r.cnt > 1 ? `<span class="cnt">${r.cnt}</span>` : ""}</button>`).join("");
  $$("#nav [data-go]").forEach(b => b.onclick = () => go(b.dataset.go));
  $("#sb-stats").innerHTML = `
    <div class="row"><span>Ligado há</span>${bindText(l => dur(l.uptime)).replace("<span", "<b").replace("</span>", "</b>")}</div>
    <div class="row"><span>Processos</span>${bindText(l => nf(l.processes)).replace("<span", "<b").replace("</span>", "</b>")}</div>
    <div class="row"><span>Threads</span>${bindText(l => nf(l.threads)).replace("<span", "<b").replace("</span>", "</b>")}</div>`;
}

function syncOverlay() {
  const b = $("#overlay");
  if (!b) return;
  b.setAttribute("aria-checked", String(S.overlay.active));
  const note = $("#overlay-note"), blocked = S.overlay.blocked;
  note.hidden = !blocked;
  if (blocked) $("span", note).textContent = `Não apareceu em ${blocked.name}`;
}

const BLOCKED = {
  optimizations: ["As otimizações de tela cheia do Windows estão desligadas. Sem elas, o jogo toma a tela só para si e o Windows não mostra nada por cima.", "O Proprius pode voltar ao padrão do Windows, com elas ligadas. Se foram desligadas para todos os jogos, voltam em todos. Depois feche e abra o jogo."],
  borderless: ["O jogo está em tela cheia exclusiva: ele toma a tela só para si e o Windows não mostra nada por cima.", "Nas opções de vídeo do jogo, troque para janela sem bordas ou tela cheia em janela."],
  driver: ["O jogo usa OpenGL ou Vulkan e o driver o colocou em tela cheia exclusiva, onde o Windows não mostra nada por cima.", "No Painel de Controle da NVIDIA, em Gerenciar as configurações 3D, procure a opção de apresentação Vulkan/OpenGL e escolha a que cita DXGI Swapchain. Ou use janela sem bordas no jogo."],
  none: ["A janela dele fica acima de todas as outras e não deixou o monitor passar na frente.", "Se o programa tiver janela sem bordas ou a opção de não ficar sempre no topo, use essa."],
};

function blockedDialog() {
  const b = S.overlay.blocked;
  if (!b) return;
  const [why, how] = BLOCKED[b.fix];
  const fixable = b.fix === "optimizations";
  dialog(`<h3>O monitor não apareceu em ${esc(b.name)}</h3>
    <div class="dlg-sub">${why}</div><div class="dlg-sub">${how}</div><div class="dlg-err" id="fix-err"></div>
    <div class="dlg-acts"><button class="btn ${fixable ? "ghost" : "primary"}" data-close>${fixable ? "Agora não" : "Entendi"}</button>${fixable ? `<button class="btn primary" id="fix-go">${svg("check")}Religar</button>` : ""}</div>`, (el, close) => {
    const go = $("#fix-go", el);
    if (go) go.onclick = async () => {
      go.disabled = true;
      try { S.overlay = await api("POST", "/api/overlay/fix"); syncOverlay(); close(); toast(`Pronto. Feche e abra ${b.name}.`); }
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
    else if (S.overlay.active) toast("Ativo no canto da tela. Pode minimizar o Proprius.", "info", 7000);
  } catch (e) { toast(e.message, "error", 8000); }
  b.disabled = false;
  syncOverlay();
}

function go(route) {
  S.route = route;
  localStorage.setItem("pr_route", route);
  render();
}

function render() {
  BINDS = [];
  renderSidebar();
  const main = $("#main");
  let html;
  if (!S.inv) html = loadingHTML();
  else {
    const known = routes().some(r => r.id === S.route);
    if (!known) S.route = "overview";
    const [page, arg] = S.route.split(":");
    html = ({ overview: overviewHTML, cpu: cpuHTML, gpu: () => gpuHTML(+arg), memory: memoryHTML, board: boardHTML, storage: storageHTML, network: networkHTML, displays: displaysHTML, battery: batteryHTML, audio: audioHTML, sensors: sensorsHTML })[page]();
  }
  main.innerHTML = `<div class="view enter">${html}</div>`;
  const lc = $(".loading canvas", main);
  if (lc) Chip.attach(lc, { line: 1.4, scale: 2, speed: 0.8 });
  $$(".card[data-go]", main).forEach(c => {
    c.onclick = () => go(c.dataset.go);
    c.onmousemove = e => { const r = c.getBoundingClientRect(); c.style.setProperty("--mx", e.clientX - r.left + "px"); c.style.setProperty("--my", e.clientY - r.top + "px"); };
  });
  const refresh = $("#refresh", main);
  if (refresh) refresh.onclick = () => api("POST", "/api/refresh").then(() => toast("Lendo o hardware de novo…")).catch(e => toast(e.message, "error"));
  const rename = $("#rename", main);
  if (rename) rename.onclick = renameDialog;
  const sensor = $("#cpu-sensor", main);
  if (sensor) sensor.onclick = sensorDialog;
  const restart = $("#restart", main);
  if (restart) restart.onclick = restartDialog;
  updateIcons();
  drawSparks();
}

function loadingHTML() {
  return `<div class="loading"><canvas></canvas><h3>Lendo o hardware…</h3><p>Processador, memória, placas, discos e sensores. Leva alguns segundos na primeira vez.</p></div>
    <div class="tiles">
      ${tile("Processador", l => pct(l.cpu.usage), "cpu.usage", 100, l => mhz(l.cpu.mhz))}
      ${tile("Memória", l => pct(l.memory.load), "mem.load", 100, l => `${bytes(l.memory.used)} de ${bytes(l.memory.total)}`)}
    </div>`;
}

function tile(label, value, sparkKey, max, sub, i = 0) {
  return `<div class="tile" style="--i:${i}"><div class="tl"><span>${esc(label)}</span></div>${bindTV(value)}${sub ? `<div class="ts">${bindText(sub, false, "")}</div>` : ""}${sparkKey ? spark(sparkKey, max) : `<div style="height:14px"></div>`}</div>`;
}

function hero(kind, bind, kicker, title, chips, acts = "") {
  return `<div class="hero">${art(kind, bind)}<div style="min-width:0"><div class="k">${esc(kicker)}</div><h1>${esc(title)}</h1>
    <div class="chips">${chips.filter(Boolean).map(c => `<span class="chip">${c}</span>`).join("")}</div></div>${acts ? `<div class="acts">${acts}</div>` : ""}</div>`;
}

function kv(rows) {
  const list = rows.filter(r => r && r[1] != null && r[1] !== "" && r[1] !== "—");
  if (!list.length) return `<div class="empty-note">Sem dados.</div>`;
  return `<div class="kv">${list.map(([l, v, mono]) => `<div class="l">${esc(l)}</div><div class="v ${mono ? "mono" : ""}">${typeof v === "object" ? v.html : esc(v)}</div>`).join("")}</div>`;
}

function warn(text, action = "") { return `<div class="warn-line">${svg("info")}<div>${text}</div>${action}</div>`; }

function card(route, kind, bind, kicker, name, figs, sparkKey, max, i) {
  return `<button class="card" data-go="${route}" style="--i:${i}">
    <div class="top">${art(kind, bind)}<div style="min-width:0"><div class="k">${esc(kicker)}</div><div class="nm">${esc(name)}</div></div></div>
    <div class="figs">${figs.map(([label, fn]) => `<div class="fig"><b>${bindText(fn)}</b><span>${esc(label)}</span></div>`).join("")}</div>
    ${sparkKey ? spark(sparkKey, max) : `<div style="height:16px"></div>`}
  </button>`;
}

function overviewHTML() {
  const inv = S.inv, sys = inv.system;
  const winVer = [sys.os.replace("Microsoft ", ""), sys.displayVersion].filter(Boolean).join(" ");
  const cards = [];
  let i = 0;
  cards.push(card("cpu", "cpu", "cpu", "Processador", inv.cpu.name, [["uso", l => pct(l.cpu.usage)], ["clock", l => mhz(l.cpu.mhz)], ["temperatura", l => temp(l.cpu.temp)]], "cpu.usage", 100, i++));
  inv.gpus.forEach((g, gi) => cards.push(card("gpu:" + gi, "gpu", "gpu|" + g.id, g.integrated ? "Vídeo integrado" : "Placa de vídeo", g.name,
    [["uso", () => pct(gpuLive(g.id)?.usage)], ["temperatura", () => temp(gpuLive(g.id)?.temp)], ["VRAM", () => g.vram ? bytes(gpuLive(g.id)?.vramUsed) : bytes(gpuLive(g.id)?.shared)]], "gpu." + g.id + ".usage", 100, i++)));
  const memName = [bytes(inv.memory.total, 0), inv.memory.type, inv.memory.speed ? inv.memory.speed + " MT/s" : ""].filter(Boolean).join(" · ");
  cards.push(card("memory", "ram", "ram", "Memória", memName, [["em uso", l => bytes(l.memory.used)], ["carga", l => pct(l.memory.load)], ["módulos", () => String(inv.memory.modules.length)]], "mem.load", 100, i++));
  cards.push(card("board", "board", "board", "Placa-mãe", [inv.board.manufacturer, inv.board.product].filter(Boolean).join(" ") || "—", [["BIOS", () => inv.board.biosVersion], ["data", () => inv.board.biosDate]], null, null, i++));
  const d0 = inv.disks[0];
  const totalDisk = inv.disks.reduce((a, d) => a + d.size, 0);
  cards.push(card("storage", diskKind(d0), d0 ? "disk|" + d0.number : "disk", "Armazenamento", d0 ? d0.model + (inv.disks.length > 1 ? ` + ${inv.disks.length - 1}` : "") : "Nenhum disco",
    [["total", () => sizeDec(totalDisk)], ["leitura", l => rate(l.disks.reduce((a, d) => a + d.read, 0))], ["escrita", l => rate(l.disks.reduce((a, d) => a + d.write, 0))]], "disk.all", null, i++));
  const n0 = inv.networks.find(n => n.status === "Up") || inv.networks[0];
  cards.push(card("network", netKind(n0), n0 ? "net|" + n0.name : "net", "Rede", n0 ? n0.description : "Nenhum adaptador",
    [["download", () => rate(n0 && netLive(n0.name)?.rx)], ["upload", () => rate(n0 && netLive(n0.name)?.tx)]], n0 ? "net." + n0.name + ".rx" : null, null, i++));
  const m0 = inv.monitors[0];
  cards.push(card("displays", "monitor", "monitor", "Monitores", m0 ? m0.name + (inv.monitors.length > 1 ? ` + ${inv.monitors.length - 1}` : "") : "—",
    [["resolução", () => m0 && m0.width ? `${m0.width}×${m0.height}` : "—"], ["taxa", () => m0 && m0.refresh ? m0.refresh + " Hz" : "—"], ["tamanho", () => m0 && m0.diagonal ? nf(m0.diagonal, 1) + "″" : "—"]], null, null, i++));
  if (inv.battery) cards.push(card("battery", "battery", "battery", "Bateria", inv.battery.name || "Bateria", [["carga", l => pct(l.battery?.percent)], ["estado", l => batteryState(l.battery)], ["saúde", () => batteryHealth()]], "battery.percent", 100, i++));
  cards.push(card("audio", "audio", "audio", "Áudio", inv.audio[0]?.name || "Nenhum dispositivo", [["dispositivos", () => String(inv.audio.length)]], null, null, i++));
  cards.push(card("sensors", "sensor", "sensor", "Sensores", "Temperaturas, ventoinhas e energia", [["CPU", l => temp(l.cpu.temp)], ["sensores", l => String(l.sensors.length)]], "cpu.temp", null, i++));
  return `
    ${hero(sysKind(), "system", "Este computador", S.pc?.current || sys.computer || "Computador", [S.pc?.pending ? `Vira <b>${esc(S.pc.pending)}</b> ao reiniciar` : "", esc(winVer), esc([sys.manufacturer, sys.model].filter(x => x && !/to be filled|system product/i.test(x)).join(" ")), `Ligado há ${bindText(l => dur(l.uptime))}`],
      `${S.pc?.pending ? `<button class="btn primary" id="restart">${svg("refresh")}Reiniciar agora</button>` : ""}<button class="btn" id="rename">${svg("edit")}Renomear</button><button class="btn" id="refresh">${svg("refresh")}Ler de novo</button>`)}
    ${inv.error ? warn(esc(inv.error)) : ""}
    ${!inv.admin ? warn("Sem permissão de administrador: temperatura dos discos, zonas ACPI e dados da bateria podem não aparecer.") : ""}
    <div class="cards">${cards.join("")}</div>`;
}

function cpuHTML() {
  const c = S.inv.cpu;
  const coresLabel = c.pCores ? `${c.cores} núcleos (${c.pCores}P + ${c.eCores}E)` : `${c.cores || "—"} núcleos`;
  const cacheRows = (c.caches || []).map(x => [`L${x.level} ${x.kind === "Unificado" ? "" : x.kind.toLowerCase()}`.trim(),
    `${x.count > 1 ? x.count + " × " : ""}${bytes(x.size, 0)}${x.ways ? ` · ${x.ways === 255 ? "totalmente associativo" : x.ways + "-way"}` : ""}${x.line ? ` · linha ${x.line} B` : ""}`]);
  const hex = v => v == null ? "—" : v.toString(16).toUpperCase();
  const threads = c.threads || (S.live?.cpu.cores.length ?? 0);
  return `
    ${hero("cpu", "cpu", "Processador", c.name || "Processador", [esc(c.vendor), esc(c.socket), esc(coresLabel), `${threads} threads`])}
    ${sensorNotice()}
    <div class="tiles">
      ${tile("Uso", l => pct(l.cpu.usage), "cpu.usage", 100, null, 0)}
      ${tile("Clock", l => mhz(l.cpu.mhz), "cpu.mhz", null, () => c.baseMHz ? `base ${mhz(c.baseMHz)}` : "", 1)}
      ${tile("Temperatura", l => temp(l.cpu.temp), "cpu.temp", null, l => l.cpu.tempSource ? "fonte: " + l.cpu.tempSource : "sem sensor exposto", 2)}
      ${tile("Energia", l => l.cpu.power != null ? nf(l.cpu.power, 1) + " W" : "—", "cpu.power", null, () => "pacote", 3)}
    </div>
    <div class="panel" style="--i:0"><h3>Threads <span class="sub">${threads} processadores lógicos</span></h3>
      <div class="cores">${Array.from({ length: threads }, (_, k) => {
        const i = BINDS.push({ fn: l => (l.cpu.cores[k] ?? 0) / 100, kind: "bar" }) - 1;
        return `<div class="core-b" data-b="${i}" style="--v:${num(BINDS[i].fn)}"><i></i><span>${k}</span><em>${bindText(l => nf(l.cpu.cores[k] ?? 0))}</em></div>`;
      }).join("")}</div></div>
    <div class="cols">
      <div class="panel" style="--i:1"><h3>Especificações</h3>${kv([
        ["Nome", c.name], ["Fabricante", c.vendor], ["Soquete", c.socket], ["Núcleos", coresLabel], ["Threads", String(threads)],
        ["Pacotes", c.packages > 1 ? String(c.packages) : null], ["Clock base", c.baseMHz ? mhz(c.baseMHz) : null],
        ["Tensão", c.voltage ? nf(c.voltage / 10, 1) + " V" : null],
        ["Virtualização", c.virtualizer ? `${c.virtualizer} · ${c.virtualizationEnabled || c.hypervisor ? "ativa" : "desativada no firmware"}` : null],
        ["Hypervisor", c.hypervisor || null],
      ])}</div>
      <div class="panel" style="--i:2"><h3>Identificação</h3>${kv([
        ["Família", hex(c.family), true], ["Modelo", hex(c.model), true], ["Stepping", hex(c.stepping), true],
        ["Ext. família", hex(c.extFamily), true], ["Ext. modelo", hex(c.extModel), true], ["Assinatura", c.signature, true],
        ["Arquitetura híbrida", c.hybrid ? "Sim" : "Não"],
      ])}</div>
    </div>
    <div class="cols" style="margin-top:14px">
      <div class="panel" style="--i:3"><h3>Caches</h3>${kv(cacheRows)}</div>
      <div class="panel" style="--i:4"><h3>Instruções <span class="sub">${(c.features || []).length}</span></h3><div class="flags">${(c.features || []).map(f => `<span class="chip">${esc(f)}</span>`).join("")}</div></div>
    </div>`;
}

const ENGINES = { "3D": "3D", Copy: "Cópia", VideoDecode: "Decodificação de vídeo", VideoEncode: "Codificação de vídeo", Compute: "Computação", VideoProcessing: "Processamento de vídeo", Security: "Segurança", Overlay: "Sobreposição", LegacyOverlay: "Sobreposição", Crypto: "Criptografia", Graphics_1: "Gráficos 1" };

function gpuHTML(i) {
  const g = S.inv.gpus[i];
  if (!g) return overviewHTML();
  const L = () => gpuLive(g.id) || {};
  const pciDev = (g.pnp.match(/VEN_([0-9A-F]{4})&DEV_([0-9A-F]{4})/i) || []).slice(1).join(":");
  return `
    ${hero("gpu", "gpu|" + g.id, g.integrated ? "Vídeo integrado" : "Placa de vídeo", g.name, [esc(g.vendor), g.vram ? bytes(g.vram, 0) + " VRAM" : "memória compartilhada", g.driver ? "driver " + esc(g.driver) : ""])}
    <div class="tiles">
      ${tile("Uso", () => pct(L().usage), "gpu." + g.id + ".usage", 100, null, 0)}
      ${tile("Temperatura", () => temp(L().temp), "gpu." + g.id + ".temp", null, () => g.tempMax ? `limite ${temp(g.tempMax)}` : "", 1)}
      ${/nvidia/i.test(g.vendor + " " + g.name) ? tile("Hotspot", () => temp(L().hotspot), "gpu." + g.id + ".hotspot", null, () => L().hotspot != null && L().temp != null ? `${nf(L().hotspot - L().temp)} °C acima da média` : "ponto mais quente do chip", 1) : ""}
      ${tile("Clock do núcleo", () => mhz(L().coreMHz), "gpu." + g.id + ".core", null, null, 2)}
      ${tile("Clock da memória", () => mhz(L().memMHz), null, null, null, 3)}
      ${tile("Memória em uso", () => bytes(g.vram ? L().vramUsed : L().shared), "gpu." + g.id + ".vram", g.vram || null, () => g.vram ? `de ${bytes(g.vram, 0)}` : "compartilhada", 4)}
      ${tile("Ventoinha", () => L().fanRPM ? nf(L().fanRPM) + " RPM" : L().fanPct != null ? pct(L().fanPct) : "—", null, null, () => g.maxFanRPM ? `máx. ${nf(g.maxFanRPM)} RPM` : "", 5)}
      ${tile("Energia", () => L().powerW != null ? nf(L().powerW, 1) + " W" : L().powerPct != null ? pct(L().powerPct, 1) : "—", "gpu." + g.id + ".power", null, () => L().powerMax ? `limite ${nf(L().powerMax)} W` : "", 6)}
    </div>
    <div class="cols">
      <div class="panel" style="--i:0"><h3>Motores</h3>${bindText(() => {
        const e = L().engines || {};
        const keys = Object.keys(e).sort((a, b) => (a === "3D" ? -1 : b === "3D" ? 1 : a.localeCompare(b)));
        if (!keys.length) return `<div class="empty-note">Sem atividade registrada.</div>`;
        return keys.map(k => `<div class="mrow"><span class="ml">${esc(ENGINES[k] || k)}</span><div class="meter thin" style="--v:${Math.min(1, e[k] / 100)}"><i></i></div><span class="mv">${pct(e[k])}</span></div>`).join("");
      }, true)}</div>
      <div class="panel" style="--i:1"><h3>Especificações</h3>${kv([
        ["Nome", g.name], ["Fabricante", g.vendor], ["Tipo", g.integrated ? "Integrada" : "Dedicada"],
        ["VRAM dedicada", g.vram ? bytes(g.vram) : null], ["Memória compartilhada", g.sharedMem ? bytes(g.sharedMem) : null],
        ["Driver", g.driver, true], ["Data do driver", g.driverDate], ["Barramento", { html: bindText(() => L().pcie) }],
        ["PCI ID", pciDev, true], ["Temperatura máxima", g.tempMax ? temp(g.tempMax) : null],
      ])}</div>
    </div>`;
}

function memoryHTML() {
  const m = S.inv.memory;
  const filled = m.modules.length;
  return `
    ${hero("ram", "ram", "Memória", `${bytes(m.total, 0)}${m.type ? " " + m.type : ""}`, [m.speed ? m.speed + " MT/s" : "", m.channels, m.slots ? `${filled} de ${m.slots} slots` : `${filled} módulos`])}
    <div class="tiles">
      ${tile("Em uso", l => bytes(l.memory.used), "mem.used", null, l => pct(l.memory.load) + " da memória", 0)}
      ${tile("Disponível", l => bytes(l.memory.available), null, null, null, 1)}
      ${tile("Em cache", l => bytes(l.memory.cached), null, null, null, 2)}
      ${tile("Confirmada", l => bytes(l.memory.commitUsed), "mem.commit", null, l => `limite ${bytes(l.memory.commitLimit)}`, 3)}
    </div>
    <div class="panel" style="--i:0"><h3>Ocupação <span class="sub">${bindText(l => `${bytes(l.memory.used)} de ${bytes(l.memory.total)}`)}</span></h3>${bindMeter(l => l.memory.load / 100)}</div>
    <div class="cards" style="margin-bottom:14px">${m.modules.map((x, i) => `
      <div class="item" style="--i:${i}"><div class="item-head">${art("ram", "ram")}<div><div class="nm">${esc(x.slot || "Módulo " + (i + 1))}</div>
        <div class="chips"><span class="chip">${bytes(x.capacity, 0)}</span>${x.typeName ? `<span class="chip">${esc(x.typeName)}</span>` : ""}${x.configured ? `<span class="chip">${x.configured} MT/s</span>` : ""}</div></div></div>
        ${kv([["Fabricante", x.manufacturer], ["Part number", x.part, true], ["Serial", x.serial, true], ["Velocidade nominal", x.speed ? x.speed + " MT/s" : null],
          ["Tensão", x.voltage ? nf(x.voltage / 1000, 2) + " V" : null], ["Formato", x.formName], ["Largura", x.width ? x.width + " bits" : null], ["Banco", x.bank]])}
      </div>`).join("")}</div>
    <div class="panel" style="--i:1"><h3>Resumo</h3>${kv([["Total instalado", bytes(m.total)], ["Tipo", m.type], ["Velocidade", m.speed ? m.speed + " MT/s" : null], ["Canais", m.channels], ["Slots", m.slots ? `${filled} ocupados de ${m.slots}` : null], ["Capacidade máxima", m.maxSize ? bytes(m.maxSize, 0) : null]])}</div>`;
}

function boardHTML() {
  const b = S.inv.board, s = S.inv.system, t = S.inv.tpm;
  return `
    ${hero("board", "board", "Placa-mãe", [b.manufacturer, b.product].filter(Boolean).join(" ") || "Placa-mãe", [b.version ? "rev. " + esc(b.version) : "", "BIOS " + esc(b.biosVersion), esc(s.firmware)])}
    <div class="cols">
      <div class="panel" style="--i:0"><h3>Placa</h3>${kv([["Fabricante", b.manufacturer], ["Modelo", b.product], ["Versão", b.version], ["Serial", b.serial, true]])}</div>
      <div class="panel" style="--i:1"><h3>BIOS</h3>${kv([["Fornecedor", b.biosVendor], ["Versão", b.biosVersion, true], ["Data", b.biosDate], ["SMBIOS", b.smbios], ["Modo", s.firmware]])}</div>
      <div class="panel" style="--i:2"><h3>Segurança</h3>${kv([["Secure Boot", s.secureBoot == null ? "Indisponível" : s.secureBoot ? "Ativo" : "Desativado"],
        ["TPM", t ? `${t.spec} · ${t.enabled ? "ativo" : "desativado"}` : "Não encontrado"], ["Fabricante do TPM", t?.manufacturer], ["Firmware do TPM", t?.version, true]])}</div>
      <div class="panel" style="--i:3"><h3>Sistema</h3>${kv([["Computador", s.computer], ["Sistema", s.os], ["Versão", [s.displayVersion, s.build ? `build ${s.build}${s.ubr ? "." + s.ubr : ""}` : ""].filter(Boolean).join(" · ")],
        ["Arquitetura", s.arch], ["Instalado em", s.installDate], ["Fabricante do PC", s.manufacturer], ["Modelo do PC", s.model], ["Usuário", s.user]])}</div>
    </div>`;
}

function storageHTML() {
  const ds = S.inv.disks;
  if (!ds.length) return hero("ssd", "disk", "Armazenamento", "Nenhum disco encontrado", []);
  const total = ds.reduce((a, d) => a + d.size, 0);
  return `
    ${hero(diskKind(ds[0]), "disk|" + ds[0].number, "Armazenamento", `${ds.length} disco${ds.length > 1 ? "s" : ""} · ${sizeDec(total)}`, [])}
    <div class="items">${ds.map((d, i) => {
      const L = () => diskLive(d.number) || {};
      const health = { Healthy: "Saudável", Warning: "Atenção", Unhealthy: "Com falhas" }[d.health] || d.health;
      return `<div class="item" style="--i:${i}">
        <div class="item-head">${art(diskKind(d), "disk|" + d.number)}<div style="min-width:0"><div class="nm">${esc(d.model)}</div>
          <div class="chips"><span class="chip">${sizeDec(d.size)}</span>${d.bus ? `<span class="chip">${esc(d.bus)}</span>` : ""}${d.media && d.media !== "Unspecified" ? `<span class="chip">${esc(d.media)}</span>` : ""}${health ? `<span class="chip ${d.health === "Healthy" ? "" : "solid"}">${esc(health)}</span>` : ""}<span class="chip">Disco ${d.number}</span></div></div></div>
        <div class="tiles">
          ${tile("Leitura", () => rate(L().read), "disk." + d.number + ".read", null, null, 0)}
          ${tile("Escrita", () => rate(L().write), "disk." + d.number + ".write", null, null, 1)}
          ${tile("Atividade", () => pct(L().active), "disk." + d.number + ".active", 100, null, 2)}
          ${tile("Temperatura", () => temp(L().temp ?? (d.temperature || null)), null, null, () => d.temperatureMax ? `máx. ${temp(d.temperatureMax)}` : "", 3)}
        </div>
        <div class="cols">
          <div>${kv([["Serial", d.serial, true], ["Firmware", d.firmware, true], ["Horas ligado", d.powerOnHours ? nf(d.powerOnHours) + " h" : null],
            ["Desgaste", d.wear ? pct(d.wear) : null], ["Rotação", d.spindle && d.spindle < 100000 ? nf(d.spindle) + " RPM" : null],
            ["Erros de leitura", d.readErrors ? nf(d.readErrors) : null], ["Erros de escrita", d.writeErrors ? nf(d.writeErrors) : null]])}</div>
          <div>${d.volumes.length ? d.volumes.map(v => `<div class="vol"><div class="letter">${esc(v.letter)}</div><div><div class="vt"><span>${esc(v.label || "Volume")} · ${esc(v.fs)}</span><span>${bytes(v.size - v.free)} de ${bytes(v.size)}</span></div><div class="meter thin" style="--v:${v.size ? ((v.size - v.free) / v.size).toFixed(3) : 0}"><i></i></div></div><span class="mono muted" style="font-size:11.5px">${bytes(v.free)} livres</span></div>`).join("") : `<div class="empty-note">Sem volumes com letra.</div>`}</div>
        </div>
      </div>`;
    }).join("")}</div>`;
}

function linkSpeed(bps) {
  if (!bps) return "";
  return bps >= 1e9 ? `${nf(bps / 1e9, bps % 1e9 ? 1 : 0)} Gbps` : `${nf(bps / 1e6)} Mbps`;
}

function networkHTML() {
  const ns = S.inv.networks;
  if (!ns.length) return hero("ethernet", "net", "Rede", "Nenhum adaptador físico", []);
  return `
    ${hero(netKind(ns[0]), "net|" + ns[0].name, "Rede", `${ns.length} adaptador${ns.length > 1 ? "es" : ""}`, [])}
    <div class="items">${ns.map((n, i) => {
      const L = () => netLive(n.name) || {};
      const up = n.status === "Up";
      return `<div class="item" style="--i:${i}">
        <div class="item-head">${art(netKind(n), "net|" + n.name)}<div style="min-width:0"><div class="nm">${esc(n.name)}</div>
          <div class="chips"><span class="chip ${up ? "solid" : ""}">${up ? "Conectado" : "Desconectado"}</span>${up && n.speed ? `<span class="chip">${linkSpeed(n.speed)}</span>` : ""}<span class="chip">${n.wireless ? "Wi-Fi" : "Cabo"}</span></div></div></div>
        ${up ? `<div class="tiles">
          ${tile("Download", () => rate(L().rx), "net." + n.name + ".rx", null, null, 0)}
          ${tile("Upload", () => rate(L().tx), "net." + n.name + ".tx", null, null, 1)}
        </div>` : ""}
        ${kv([["Adaptador", n.description], ["MAC", n.mac, true], ["IPv4", n.ipv4.join(", "), true], ["IPv6", n.ipv6.join(", "), true], ["Gateway", n.gateway, true],
          ["Driver", [n.provider, n.driver].filter(Boolean).join(" · ")], ["Mídia", n.media]])}
      </div>`;
    }).join("")}</div>`;
}

function displaysHTML() {
  const ms = S.inv.monitors;
  if (!ms.length) return hero("monitor", "monitor", "Monitores", "Nenhum monitor encontrado", []);
  return `
    ${hero("monitor", "monitor", "Monitores", `${ms.length} monitor${ms.length > 1 ? "es" : ""}`, [])}
    <div class="items">${ms.map((m, i) => `<div class="item" style="--i:${i}">
      <div class="item-head">${art("monitor", "monitor")}<div style="min-width:0"><div class="nm">${esc(m.name)}</div>
        <div class="chips">${m.width ? `<span class="chip">${m.width}×${m.height}</span>` : ""}${m.refresh ? `<span class="chip">${m.refresh} Hz</span>` : ""}${m.diagonal ? `<span class="chip">${nf(m.diagonal, 1)}″</span>` : ""}${m.primary ? `<span class="chip solid">Principal</span>` : ""}${!m.active ? `<span class="chip">Inativo</span>` : ""}</div></div></div>
      ${kv([["Fabricante", m.manufacturer, true], ["Produto", m.product, true], ["Serial", m.serial, true], ["Ano de fabricação", m.year ? String(m.year) : null],
        ["Tamanho físico", m.widthCm ? `${m.widthCm} × ${m.heightCm} cm` : null], ["Resolução", m.width ? `${m.width} × ${m.height}` : null],
        ["Atualização", m.refresh ? m.refresh + " Hz" : null], ["Profundidade de cor", m.bits ? m.bits + " bits" : null], ["Adaptador", m.adapter]])}
    </div>`).join("")}</div>`;
}

function batteryState(b) {
  if (!b) return "—";
  if (b.charging) return "Carregando";
  if (b.ac) return b.percent >= 99 ? "Carregada" : "Na tomada";
  return "Na bateria";
}
function batteryHealth() {
  const b = S.inv.battery;
  return b && b.design && b.full ? pct(Math.min(100, b.full / b.design * 100)) : "—";
}

function batteryHTML() {
  const b = S.inv.battery;
  return `
    ${hero("battery", "battery", "Bateria", b.name || "Bateria", [esc(b.chemistryName), b.cycles ? b.cycles + " ciclos" : "", "saúde " + batteryHealth()])}
    <div class="tiles">
      ${tile("Carga", l => pct(l.battery?.percent), "battery.percent", 100, l => batteryState(l.battery), 0)}
      ${tile("Potência", l => l.battery?.rateW ? nf(l.battery.rateW, 1) + " W" : "—", "battery.rate", null, l => l.battery?.charging ? "entrando" : "saindo", 1)}
      ${tile("Tempo restante", l => l.battery?.timeLeft > 0 ? dur(l.battery.timeLeft) : "—", null, null, null, 2)}
      ${tile("Tensão", l => l.battery?.voltage ? nf(l.battery.voltage, 2) + " V" : "—", null, null, null, 3)}
    </div>
    <div class="panel" style="--i:0"><h3>Saúde <span class="sub">${b.full && b.design ? `${nf(b.full / 1000, 1)} de ${nf(b.design / 1000, 1)} Wh` : ""}</span></h3>${bindMeter(() => b.design ? b.full / b.design : 0)}</div>
    <div class="panel" style="--i:1"><h3>Especificações</h3>${kv([["Capacidade de fábrica", b.design ? nf(b.design / 1000, 1) + " Wh" : null], ["Capacidade atual", b.full ? nf(b.full / 1000, 1) + " Wh" : null],
      ["Desgaste", b.design && b.full ? pct(Math.max(0, 100 - b.full / b.design * 100), 1) : null], ["Ciclos", b.cycles ? String(b.cycles) : null], ["Química", b.chemistryName],
      ["Fabricante", b.manufacturer], ["Serial", b.serial, true], ["Tensão nominal", b.voltage ? nf(b.voltage / 1000, 2) + " V" : null]])}</div>`;
}

function audioHTML() {
  const a = S.inv.audio;
  return `
    ${hero("audio", "audio", "Áudio", `${a.length} dispositivo${a.length === 1 ? "" : "s"}`, [])}
    <div class="items">${a.map((x, i) => `<div class="item" style="--i:${i}"><div class="item-head" style="margin-bottom:0">${art("audio", "audio")}<div><div class="nm">${esc(x.name)}</div>
      <div class="chips">${x.manufacturer ? `<span class="chip">${esc(x.manufacturer)}</span>` : ""}<span class="chip ${x.status === "OK" ? "" : "solid"}">${x.status === "OK" ? "Funcionando" : esc(x.status || "—")}</span></div></div></div></div>`).join("")}</div>`;
}

const KIND = { temp: ["temp", "°C", 100], fan: ["fan", "RPM", 3000], voltage: ["bolt", "V", 2], power: ["bolt", "W", 300], clock: ["clock", "MHz", 6000], load: ["gauge", "%", 100], control: ["gauge", "%", 100] };

function sensorRows(l) {
  const list = l?.sensors || [];
  if (!list.length) return `<div class="empty-note">Nenhum sensor exposto pelo Windows ainda.</div>`;
  const groups = {};
  list.forEach(s => (groups[s.group || "Outros"] ||= []).push(s));
  return Object.entries(groups).map(([g, items]) => `<div class="panel sensor-group"><h3>${esc(g)}<span class="sub">${esc(items[0].source)}</span></h3>${items.map(s => {
    const [ic, unit, max] = KIND[s.kind] || ["gauge", "", 100];
    const v = s.kind === "temp" ? temp(s.value) : s.kind === "fan" ? nf(s.value) + " RPM" : s.kind === "clock" ? mhz(s.value) : `${nf(s.value, s.kind === "voltage" ? 3 : 1)} ${unit}`;
    return `<div class="srow">${svg(ic)}<span>${esc(s.name)}</span><div class="meter thin" style="--v:${Math.max(0, Math.min(1, s.value / max)).toFixed(3)}"><i></i></div><span class="sv">${esc(v)}</span></div>`;
  }).join("")}</div>`).join("");
}

function sensorsHTML() {
  return `
    ${hero("sensor", "sensor", "Sensores", "Temperaturas e energia", [`${bindText(l => String(l.sensors.length))} sensores`, bindText(l => l.sensorSource ? "via " + l.sensorSource : "ACPI, SMART e GPU")])}
    ${sensorNotice()}
    ${S.live?.sensorSource ? "" : warn("Para ventoinhas e tensões da placa-mãe, deixe o <b>LibreHardwareMonitor</b> aberto: o Proprius lê os sensores dele automaticamente, sem configurar nada.")}
    <div class="tiles">
      ${tile("CPU", l => temp(l.cpu.temp), "cpu.temp", null, l => l.cpu.tempSource || "", 0)}
      ${S.inv.gpus.map((g, i) => tile(g.integrated ? "GPU integrada" : "GPU", () => temp(gpuLive(g.id)?.temp), "gpu." + g.id + ".temp", null, null, i + 1)).join("")}
    </div>
    ${bindText(l => sensorRows(l), true)}`;
}

function sensorNotice() {
  const c = S.live?.cpu;
  if (!c || c.temp != null) return "";
  if (c.sensor === "missing") return warn(`O Windows não informa a temperatura nem a energia do processador. O Proprius pode ler direto do Ryzen com o driver <b>PawnIO</b>.`, `<button class="btn sm primary" id="cpu-sensor">${svg("temp")}Ativar leitura</button>`);
  if (c.sensor === "restart") return warn("O <b>PawnIO</b> está instalado. Reinicie o computador para a temperatura do processador aparecer.");
  if (c.sensor === "failed") return warn("O <b>PawnIO</b> está instalado, mas recusou a leitura do processador.");
  return warn("O Windows não informa a temperatura do processador. Com o <b>LibreHardwareMonitor</b> aberto, o Proprius tenta ler os sensores dele.");
}

function sensorDialog() {
  dialog(`<h3>Ler os sensores do Ryzen</h3>
    <div class="dlg-sub">O sensor fica dentro do processador e só um driver chega até ele. O Proprius vai instalar o PawnIO pelo winget, um driver assinado e de código aberto. É uma vez só, e dá para remover em Aplicativos instalados.</div>
    <div class="dlg-sub">O anti-cheat da FACEIT pode recusar o PawnIO. Se você joga por lá, não instale.</div>
    <div class="dlg-err" id="sensor-err"></div>
    <div class="dlg-acts"><button class="btn ghost" data-close>Cancelar</button><button class="btn primary" id="sensor-go">${svg("check")}Instalar</button></div>`, (el, close) => {
    const b = $("#sensor-go", el), err = $("#sensor-err", el);
    b.onclick = async () => {
      b.disabled = true; b.textContent = "Instalando…"; err.textContent = "";
      try {
        const r = await api("POST", "/api/cpu-sensor");
        close();
        toast(r.restart ? "Instalado. Reinicie o computador para a temperatura aparecer." : "Pronto. A temperatura aparece em alguns segundos.", "info", 7000);
      } catch (e) { err.textContent = e.message; b.disabled = false; b.innerHTML = `${svg("check")}Tentar de novo`; }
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
