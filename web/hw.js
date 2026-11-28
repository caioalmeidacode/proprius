const HW = (() => {
  const S = 'fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round"';

  function pins() {
    let d = "";
    for (let i = 0; i < 6; i++) {
      const p = 19 + i * 5.2;
      d += `M${p} 8v6M${p} 50v6M8 ${p}h6M50 ${p}h6`;
    }
    return d;
  }

  function fan(cx, cy, r) {
    const blades = [0, 72, 144, 216, 288].map(a =>
      `<path d="M${cx} ${cy} q${r * 0.55} ${-r * 0.2} ${r * 0.9} ${r * 0.1}" transform="rotate(${a} ${cx} ${cy})"/>`).join("");
    return `<circle cx="${cx}" cy="${cy}" r="${r}" class="ring"/><g class="spin" style="transform-origin:${cx}px ${cy}px">${blades}<circle cx="${cx}" cy="${cy}" r="1.8" class="hub"/></g>`;
  }

  const shapes = {
    cpu: () => `
      <path d="${pins()}" class="dim"/>
      <rect x="14" y="14" width="36" height="36" rx="4.5"/>
      <rect x="22.5" y="22.5" width="19" height="19" rx="2" class="die"/>
      <path d="M22.5 28h-8.5M22.5 36h-8.5M41.5 28h8.5M41.5 36h8.5M28 22.5v-8.5M36 22.5v-8.5M28 41.5v8.5M36 41.5v8.5" class="trace"/>
      <path d="M27 27h10v10H27z" class="core"/>`,
    gpu: () => `
      <path d="M6 14v34M6 18h3M6 44h3" class="dim"/>
      <rect x="9" y="14" width="49" height="30" rx="4"/>
      ${fan(23.5, 29, 9.5)}${fan(44, 29, 9.5)}
      <path d="M17 44v5h22v-5M43 44v5h7v-5" class="gold"/>
      <path d="M12 17.5h43" class="trace"/>`,
    ram: () => `
      <rect x="5" y="19" width="54" height="22" rx="2.5"/>
      ${[0, 1, 2, 3].map(i => `<rect x="${10 + i * 12}" y="23" width="8" height="10" rx="1" class="chip" style="animation-delay:calc(var(--spd) * ${i * 0.18}s)"/>`).join("")}
      <path d="M8 41v4M12 41v4M16 41v4M20 41v4M24 41v4M28 41v4M36 41v4M40 41v4M44 41v4M48 41v4M52 41v4M56 41v4" class="gold"/>
      <path d="M31 41v3a1 1 0 0 0 2 0v-3" class="dim"/>`,
    board: () => `
      <rect x="9" y="9" width="46" height="46" rx="3.5"/>
      <rect x="15" y="15" width="16" height="16" rx="2" class="die"/>
      <path d="M38 14v20M42 14v20M46 14v20M50 14v20" class="dim"/>
      <path d="M15 40h26M15 46h26" class="dim"/>
      <path d="M31 23h5M23 31v6h-8M31 28h3v12M23 15v-3" class="trace"/>
      <circle cx="47" cy="47" r="3.5"/>`,
    ssd: () => `
      <rect x="4" y="23" width="56" height="18" rx="2.5"/>
      <defs><clipPath id="ssdc"><rect x="4" y="23" width="56" height="18" rx="2.5"/></clipPath></defs>
      <rect x="9" y="27" width="9" height="10" rx="1" class="die"/>
      <rect x="22" y="27" width="11" height="10" rx="1" class="chip"/>
      <rect x="37" y="27" width="11" height="10" rx="1" class="chip" style="animation-delay:calc(var(--spd) * .3s)"/>
      <path d="M53 26v12" class="gold"/>
      <circle cx="57" cy="32" r="1.5" class="dim"/>
      <g clip-path="url(#ssdc)"><rect x="-14" y="21" width="10" height="22" class="sweep"/></g>`,
    hdd: () => `
      <rect x="10" y="6" width="44" height="52" rx="4"/>
      <circle cx="32" cy="27" r="15" class="dim"/>
      <g class="spin" style="transform-origin:32px 27px"><circle cx="32" cy="27" r="15" class="platter"/><path d="M32 13a14 14 0 0 1 10 4" class="trace-static"/></g>
      <circle cx="32" cy="27" r="3"/>
      <g class="arm" style="transform-origin:47px 49px"><path d="M47 49L36 31"/><circle cx="47" cy="49" r="3"/></g>`,
    usb: () => `
      <rect x="18" y="4" width="28" height="40" rx="4"/>
      <path d="M24 44v14h16V44" class="dim"/><path d="M28 50h2M34 50h2" class="gold"/>
      <circle cx="32" cy="16" r="2.4" class="led"/>
      <path d="M24 30h16M24 35h10" class="trace"/>`,
    wifi: () => `
      <path d="M10 26a32 32 0 0 1 44 0" class="wave w3"/>
      <path d="M17 33a22 22 0 0 1 30 0" class="wave w2"/>
      <path d="M24 40a12 12 0 0 1 16 0" class="wave w1"/>
      <circle cx="32" cy="47" r="3" class="led"/>`,
    ethernet: () => `
      <path d="M14 18h36v26h-8v6H22v-6h-8z"/>
      <path d="M22 24v8M27 24v8M32 24v8M37 24v8M42 24v8" class="gold"/>
      <circle cx="19" cy="39" r="2" class="led"/><circle cx="45" cy="39" r="2" class="led led2"/>`,
    monitor: () => `
      <rect x="6" y="9" width="52" height="34" rx="3"/>
      <defs><clipPath id="monc"><rect x="9" y="12" width="46" height="28" rx="1"/></clipPath></defs>
      <g clip-path="url(#monc)"><rect x="9" y="12" width="46" height="5" class="scan"/></g>
      <path d="M14 33l8-8 6 5 9-11 13 14" class="trace"/>
      <path d="M32 43v8M22 53h20" class="dim"/>`,
    battery: () => `
      <rect x="6" y="18" width="46" height="28" rx="5"/>
      <path d="M52 27h4v10h-4" class="dim"/>
      <rect x="10" y="22" width="38" height="20" rx="2.5" class="fill"/>
      <path d="M31 24l-6 9h6l-2 8 7-10h-6z" class="bolt"/>`,
    audio: () => `
      <path d="M8 25h8l11-9v32l-11-9H8z"/>
      ${[0, 1, 2, 3, 4].map(i => `<path d="M${35 + i * 5.5} 22v20" class="eq" style="animation-delay:calc(var(--spd) * ${[0, .35, .15, .5, .25][i]}s)"/>`).join("")}`,
    desktop: () => `
      <rect x="18" y="5" width="28" height="54" rx="3.5"/>
      <path d="M24 13h16M24 18h16M24 23h16" class="dim"/>
      <circle cx="32" cy="34" r="4.5" class="ring"/>
      <circle cx="32" cy="34" r="1.6" class="led"/>
      <path d="M25 46h14M25 51h14" class="trace"/>`,
    laptop: () => `
      <rect x="12" y="12" width="40" height="27" rx="2.5"/>
      <defs><clipPath id="lapc"><rect x="14" y="14" width="36" height="23"/></clipPath></defs>
      <g clip-path="url(#lapc)"><rect x="14" y="14" width="36" height="4" class="scan"/></g>
      <path d="M6 44h52l-4 6H10z"/>
      <path d="M28 47h8" class="dim"/>`,
    sensor: () => `
      <path d="M28 10a4 4 0 0 1 8 0v28a9 9 0 1 1-8 0z"/>
      <circle cx="32" cy="46" r="5.5" class="mercury"/>
      <rect x="30" y="14" width="4" height="30" rx="2" class="mercury-col"/>
      <path d="M42 16h6M42 23h4M42 30h6M42 37h4" class="dim"/>`,
  };

  function svg(kind, extra = "") {
    const body = (shapes[kind] || shapes.board)();
    return `<svg class="hw hw-${kind} ${extra}" viewBox="0 0 64 64" ${S}>${body}</svg>`;
  }

  function set(el, level, opts = {}) {
    const l = Math.max(0, Math.min(1, level || 0));
    el.style.setProperty("--lvl", l.toFixed(3));
    el.style.setProperty("--spd", (opts.speed ?? 3.2 - l * 2.75).toFixed(3));
    if (opts.fill !== undefined) el.style.setProperty("--fill", Math.max(0.04, Math.min(1, opts.fill)).toFixed(3));
    el.classList.toggle("charging", !!opts.charging);
    el.classList.toggle("idle", l < 0.02 && !opts.keep);
  }

  return { svg, set };
})();
