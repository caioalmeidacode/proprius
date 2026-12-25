"use strict";

const Plan = (() => {
  const live = (fn, x, y, attrs = "") => `<text x="${x}" y="${y}" ${attrs} data-b="${BINDS.push({ fn, kind: "text" }) - 1}">${esc(safe(fn))}</text>`;
  const lit = (fn, shape) => shape.replace("<rect", `<rect data-b="${BINDS.push({ fn, kind: "bar" }) - 1}" style="--v:${num(fn)}"`).replace('class="', 'class="lit ');
  const rect = (x, y, w, h, cls = "") => `<rect x="${x}" y="${y}" width="${w}" height="${h}" class="${cls}"/>`;
  const line = (d, cls = "") => `<path d="${d}" class="${cls}"/>`;
  const clip = (s, n) => s.length > n ? s.slice(0, n - 1).trimEnd() + "…" : s;
  const joined = (...list) => list.filter(v => v && v !== "—").join("  ") || "—";

  function call(x, y, w, lead, label, fn) {
    return `<g class="call">${rect(x, y - 38, w, 46, "hit")}<text x="${x}" y="${y - 24}" class="name">${esc(label)}</text>${live(fn, x, y - 5, `class="value"`)}${line(`M${x} ${y + 4}H${x + w}`, "under")}${line(lead, "lead")}</g>`;
  }

  function item(part, title, current, body) {
    const on = part === current;
    return `<g class="part ${on ? "on" : ""}" data-part="${part}" role="button" tabindex="0" aria-pressed="${on}" aria-label="${esc(title)}">${body}</g>`;
  }

  function processor(inv) {
    const n = inv.cpu.threads || 8, cols = Math.ceil(Math.sqrt(n)), rows = Math.ceil(n / cols);
    const cw = 72 / cols, ch = 72 / rows;
    let pins = "";
    for (let i = 0; i < 14; i++) pins += `M${308 + i * 8} 134v6M${308 + i * 8} 252v6M298 ${144 + i * 8}h6M420 ${144 + i * 8}h6`;
    const cells = Array.from({ length: n }, (_, i) => lit(l => (l.cpu.cores[i] ?? 0) / 100, rect(326 + (i % cols) * cw + 1.5, 160 + Math.floor(i / cols) * ch + 1.5, cw - 3, ch - 3))).join("");
    return line(pins, "fine") + rect(304, 140, 116, 112, "body") + rect(322, 156, 80, 80, "face") + cells;
  }

  function memory(inv) {
    const m = inv.memory, slots = Math.max(m.slots || 0, m.modules.length, 1);
    const used = new Set(m.modules.map((x, i) => {
      const hit = String(x.slot).match(/([A-H])\s*[-_]?\s*(\d)/i), num = String(x.slot).match(/(\d+)\D*$/);
      if (hit && slots === 4) return (hit[1].toUpperCase().charCodeAt(0) - 65) * 2 + +hit[2] - (/[AB]0|0$/.test(x.slot) ? 0 : 1);
      return num && +num[1] < slots ? +num[1] : i;
    }));
    for (let i = 0; used.size < m.modules.length; i++) used.add(i);
    const gap = Math.min(24, 96 / slots);
    return Array.from({ length: slots }, (_, i) => {
      const x = 466 + i * gap;
      if (!used.has(i)) return rect(x, 100, 11, 190, "empty") + line(`M${x + 5.5} 110V280`, "fine");
      return rect(x, 100, 11, 190, "body") + Array.from({ length: 8 }, (_, k) => lit(l => Math.max(0, Math.min(1, l.memory.load / 100 * 8 - (7 - k))), rect(x + 2.5, 106 + k * 23, 6, 17))).join("");
    }).join("");
  }

  function fan(x, y, r) {
    const blades = Array.from({ length: 9 }, (_, i) => `<path d="M0 -7Q${r * .5} ${-r * .55} ${r * .28} ${-r + 4}" transform="rotate(${i * 40})"/>`).join("");
    return `<g transform="translate(${x} ${y})"><circle r="${r}"/><circle r="7"/><g class="fine">${blades}</g></g>`;
  }

  function card(g, y) {
    return rect(180, y - 10, 7, 112, "body") + rect(187, y, 372, 88, "body") + fan(262, y + 40, 33) + fan(372, y + 40, 33) + fan(482, y + 40, 33)
      + rect(197, y + 78, 352, 5, "face") + lit(() => (gpuLive(g.id)?.usage ?? 0) / 100, rect(197, y + 78, 352, 5, "wide"));
  }

  function stick(d, x, y) {
    return rect(x, y, 150, 26, "body") + [0, 1, 2].map(k => lit(() => (diskLive(d.number)?.active ?? 0) / 100 * 3 - k, rect(x + 26 + k * 38, y + 5, 30, 16)) + rect(x + 26 + k * 38, y + 5, 30, 16, "face")).join("") + line(`M${x + 6} ${y + 4}v18M${x + 11} ${y + 4}v18`, "fine");
  }

  function drive(d, x, y) {
    const inside = diskKind(d) === "HDD" ? `<circle cx="${x + 36}" cy="${y + 22}" r="16"/><circle cx="${x + 36}" cy="${y + 22}" r="4"/>` + line(`M${x + 62} ${y + 36}L${x + 44} ${y + 24}`) : rect(x + 8, y + 9, 56, 26, "face");
    return line(`M610 ${y - 20}h12V${y + 22}H${x}`, "fine") + rect(x, y, 72, 44, "body") + inside + lit(() => (diskLive(d.number)?.active ?? 0) / 100, rect(x + 66, y + 6, 3, 32));
  }

  function draw(inv, current) {
    const parts = [], cards = inv.gpus.map((g, i) => ({ g, i })), dedicated = cards.filter(c => !c.g.integrated), inside = cards.filter(c => c.g.integrated);
    const add = (part, title, body) => parts.push(item(part, title, current, body));
    const sticks = inv.disks.filter(onBoard), drives = inv.disks.filter(d => !onBoard(d));
    const net = inv.networks.length ? mainNet() : null, screen = inv.monitors[0];

    add("board", boardName(inv.board), rect(190, 70, 420, 480, "board")
      + line("M250 84h40v44h-40zM244 140h34v110h-34z", "fine") + line("M250 150h22M250 162h22M250 174h22M250 186h22M250 198h22M250 210h22M250 222h22M250 234h22", "fine")
      + line("M588 110h12v100h-12zM300 78h54v12h-54z", "fine") + rect(500, 478, 58, 50, "fine") + line("M508 486l42 34M508 503l28 17M522 486l28 22", "fine")
      + `<circle cx="452" cy="504" r="13" class="fine"/>` + line("M214 500h180v10h-180zM214 526h90v10h-90z", "fine")
      + [[202, 82], [598, 82], [202, 538], [598, 538]].map(([x, y]) => `<circle cx="${x}" cy="${y}" r="5"/>`).join("")
      + `<g class="call">${rect(190, 556, 420, 50, "hit")}<text x="190" y="575" class="name">Motherboard and system</text><text x="190" y="596" class="value">${esc(clip(boardName(inv.board), 36))}</text></g>`);

    add("cpu", inv.cpu.name || "Processor", processor(inv) + call(304, 42, 190, "M362 46V140", clip(inv.cpu.name || "Processor", 30), l => joined(pct(l.cpu.usage), temp(l.cpu.temp))));
    add("memory", "Memory", memory(inv) + call(650, 120, 170, "M650 124L552 146", `${bytes(inv.memory.total, 0)} ${inv.memory.type || ""}`, l => bytes(l.memory.used) + " in use"));

    dedicated.forEach(({ g, i }, k) => add("gpu:" + i, g.name, card(g, 372 + k * 30) + (k ? "" : call(650, 396, 170, "M650 400H559", clip(g.name.replace(/NVIDIA |AMD /, ""), 24), () => joined(pct(gpuLive(g.id)?.usage), temp(gpuLive(g.id)?.temp))))));
    inside.slice(0, 1).forEach(({ g, i }) => add("gpu:" + i, g.name, rect(322, 240, 22, 8, "face") + lit(() => (gpuLive(g.id)?.usage ?? 0) / 100, rect(322, 240, 22, 8)) + call(20, 290, 140, "M160 294H290L326 248", "Integrated graphics", () => pct(gpuLive(g.id)?.usage))));

    if (inv.disks.length) add("storage", "Storage", (sticks.length ? sticks.slice(0, 2).map((d, i) => stick(d, 300, 296 + i * 34)).join("") : rect(300, 296, 150, 26, "empty")) + drives.slice(0, 2).map((d, i) => drive(d, 650 + i * 88, 490)).join("")
      + call(650, 306, 170, sticks.length ? "M650 310H450" : "M686 310V490", `${inv.disks.length} drive${inv.disks.length > 1 ? "s" : ""}, ${sizeDec(inv.disks.reduce((a, d) => a + d.size, 0))}`, l => rate(l.disks.reduce((a, d) => a + d.read + d.write, 0))));

    add("network", "Network", rect(182, 96, 46, 36, "body") + line("M190 104h30v20h-8v5h-14v-5h-8zM196 104v7M201 104v7M206 104v7M211 104v7", "fine") + (net?.wireless ? line("M182 100h-8V66M182 108h-14V66") : "")
      + call(20, 110, 130, "M150 114H182", net ? (net.wireless ? "Wi-Fi" : "Network") : "No network", () => net ? rate(netLive(net.name)?.rx) : "—"));
    add("audio", "Sound", rect(182, 200, 46, 40, "body") + [[196, 211], [213, 211], [196, 229], [213, 229]].map(([x, y]) => `<circle cx="${x}" cy="${y}" r="5"/>`).join("")
      + call(20, 214, 130, "M150 218H182", "Sound", () => `${inv.audio.length} device${inv.audio.length === 1 ? "" : "s"}`));

    if (screen) {
      const r = screen.width ? Math.min(1.9, Math.max(1.2, screen.width / screen.height)) : 1.78, w = 118, h = Math.round(w / r);
      add("displays", "Displays", line(dedicated.length ? "M180 396H160" : "M182 160H172V392H160") + (inv.monitors.length > 1 ? rect(32, 352, w, h, "fine") : "") + rect(24, 360, w, h, "body") + rect(29, 365, w - 10, h - 10, "face") + line(`M142 392H160M${24 + w / 2} ${360 + h}v12M58 ${372 + h}h50`)
        + call(20, 490, 150, `M83 ${372 + h}V448`, clip(screen.name, 20), () => screen.width ? `${screen.width}×${screen.height}` : "—"));
    }

    add("sensors", "Sensors", line("M570 440a6 6 0 0 1 12 0v32a11 11 0 1 1 -12 0z", "body") + `<circle cx="576" cy="481" r="5.5" class="dot"/>` + line("M576 474v-22")
      + call(650, 464, 170, "M650 468H583", "Sensors", l => `${l.sensors.length} reading${l.sensors.length === 1 ? "" : "s"}`));

    if (inv.battery) add("battery", "Battery", rect(24, 540, 90, 36, "body") + rect(114, 550, 6, 16, "body") + lit(l => (l.battery?.percent ?? 0) / 100, rect(28, 544, 82, 28, "wide")) + line("M120 558h40V530h30") + call(20, 624, 150, "M69 576V584", "Battery", l => joined(pct(l.battery?.percent), batteryState(l.battery))));

    return `<svg viewBox="0 -6 840 640" aria-label="Drawing of the computer">${parts.join("")}</svg>`;
  }

  return { draw };
})();
