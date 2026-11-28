const Chip = (() => {
  const items = new Set();
  let raf = 0;

  function project(p, t, w, h, scale) {
    let [x, y, z] = p;
    const a = t, c = Math.cos(a), s = Math.sin(a);
    [x, z] = [x * c - z * s, x * s + z * c];
    const tilt = -0.62, ct = Math.cos(tilt), st = Math.sin(tilt);
    [y, z] = [y * ct - z * st, y * st + z * ct];
    const k = 1 / (3.4 - z);
    return [w / 2 + x * k * scale, h / 2 + y * k * scale, z];
  }

  function line(ctx, a, b, alpha, width) {
    ctx.strokeStyle = `rgba(255,255,255,${alpha.toFixed(3)})`;
    ctx.lineWidth = width;
    ctx.beginPath(); ctx.moveTo(a[0], a[1]); ctx.lineTo(b[0], b[1]); ctx.stroke();
  }

  function draw(it, time) {
    const { cv, ctx, opts } = it;
    const dpr = window.devicePixelRatio || 1;
    const w = cv.clientWidth, h = cv.clientHeight;
    if (!w || !h) return;
    if (cv.width !== Math.round(w * dpr)) { cv.width = Math.round(w * dpr); cv.height = Math.round(h * dpr); }
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, w, h);
    const t = time * 0.00042 * (opts.speed || 1) + it.phase;
    const scale = Math.min(w, h) * (opts.scale || 2.1);
    const lw = opts.line || 1.1;
    const P = p => project(p, t, w, h, scale);
    const depth = z => 0.3 + 0.7 * Math.max(0, Math.min(1, (z + 0.9) / 1.8));
    const s = 0.62, th = 0.09;
    const top = [[-s, -th, -s], [s, -th, -s], [s, -th, s], [-s, -th, s]].map(P);
    const bot = [[-s, th, -s], [s, th, -s], [s, th, s], [-s, th, s]].map(P);
    ctx.lineCap = "round";
    for (let i = 0; i < 4; i++) {
      const j = (i + 1) % 4;
      line(ctx, bot[i], bot[j], 0.35 * depth(bot[i][2]), lw);
      line(ctx, top[i], bot[i], 0.5 * depth(top[i][2]), lw);
    }
    const n = 5;
    for (let side = 0; side < 4; side++) {
      for (let k = 0; k < n; k++) {
        const u = -s + (2 * s) * (k + 0.5) / n;
        const base = [[u, 0, -s], [s, 0, u], [-u, 0, s], [-s, 0, -u]][side];
        const out = [[u, 0, -s - 0.2], [s + 0.2, 0, u], [-u, 0, s + 0.2], [-s - 0.2, 0, -u]][side];
        const a = P(base), b = P(out);
        line(ctx, a, b, 0.55 * depth(a[2]), lw * 0.9);
      }
    }
    for (let i = 0; i < 4; i++) line(ctx, top[i], top[(i + 1) % 4], 0.95 * depth(top[i][2]), lw * 1.25);
    const d = 0.3;
    const die = [[-d, -th, -d], [d, -th, -d], [d, -th, d], [-d, -th, d]].map(P);
    ctx.fillStyle = "rgba(255,255,255,.08)";
    ctx.beginPath(); die.forEach((p, i) => i ? ctx.lineTo(p[0], p[1]) : ctx.moveTo(p[0], p[1])); ctx.closePath(); ctx.fill();
    for (let i = 0; i < 4; i++) line(ctx, die[i], die[(i + 1) % 4], 0.9, lw);
    const sweep = ((time * 0.0006 * (opts.speed || 1)) % 1.6) - 0.8;
    if (Math.abs(sweep) < s) {
      const a = P([sweep, -th, -s]), b = P([sweep, -th, s]);
      const glow = 1 - Math.abs(sweep) / s;
      line(ctx, a, b, 0.25 + glow * 0.75, lw * 1.6);
    }
  }

  function loop(time) {
    raf = 0;
    for (const it of items) {
      if (!it.cv.isConnected) { items.delete(it); continue; }
      draw(it, time);
    }
    if (items.size && !document.hidden) raf = requestAnimationFrame(loop);
  }

  document.addEventListener("visibilitychange", () => { if (!document.hidden && !raf && items.size) raf = requestAnimationFrame(loop); });

  return {
    attach(cv, opts = {}) {
      const it = { cv, ctx: cv.getContext("2d"), opts, phase: Math.random() * 6 };
      items.add(it);
      if (!raf) raf = requestAnimationFrame(loop);
      return () => items.delete(it);
    },
  };
})();
