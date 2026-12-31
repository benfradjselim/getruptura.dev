// Animated product tour: hero video beats, forecast, call graph, outputs.
{
const $ = id => document.getElementById(id), Y = '#f0b400', R = '#ff6a4d', P = '#f4f5f2', B = '#6fd0e8', F = '"Schibsted Grotesk",sans-serif';
const calm = matchMedia('(prefers-reduced-motion:reduce)').matches, seen = new Map();
const io = new IntersectionObserver(es => es.forEach(e => seen.set(e.target, e.isIntersecting)), { rootMargin: '-8% 0px' }); const watch = e => (io.observe(e), e);
const cl = (x, a = 0, b = 1) => Math.min(b, Math.max(a, x)), ease = x => x * x * (3 - 2 * x);

// ---- hero: the four beats of the film loop
{
  const v = $('bgv'), T = [0, 3.6, 9.9, 18.3], b = $('beat');
  const bs = [...b.querySelectorAll('[data-i]')], vp = $('vp'); bs.forEach((e, i) => e.onclick = () => { seek(T[i] + .6) });
  // The source is set at the first play: some browsers load a video even with preload="none".
  const film = matchMedia('(max-width:700px)').matches ? v.dataset.phone : v.dataset.wide;
  // Some hosts cannot jump inside a video: then load it whole once, and jump in that copy.
  let copy; const seek = async s => { if (!copy && !(v.seekable.length && v.seekable.end(0) > s)) { try { copy = URL.createObjectURL(await (await fetch(film)).blob()); v.src = copy; await new Promise(k => v.addEventListener('loadedmetadata', k, { once: true })) } catch { return } } v.currentTime = s; go() };
  const lab = () => vp.textContent = v.paused ? 'Play' : 'Pause'; v.onplay = v.onpause = lab; const go = () => { v.src ||= film; v.play().catch(lab) };
  vp.onclick = () => v.paused ? go() : v.pause(); lab();
  // Start alone only after the page has loaded, and not on a data saver or a slow link: the buttons still start it.
  const net = navigator.connection, light = net && (net.saveData || /(^|-)2g|3g/.test(net.effectiveType || ''));
  const later = () => setTimeout(() => (window.requestIdleCallback || setTimeout)(() => v.src || go(), { timeout: 2000 }), 0);
  if (!calm && !light) document.readyState === 'complete' ? later() : addEventListener('load', later, { once: true });
  const hv = new IntersectionObserver(e => { if (e[0].isIntersecting) { if (v.dataset.off) { delete v.dataset.off; go() } } else if (!v.paused) { v.dataset.off = 1; v.pause() } }); hv.observe(v);
  const bn = $('bn'); setInterval(() => { const t = v.currentTime, d = v.duration || 23; bs.forEach((e, i) => { const a = T[i], z = i < 3 ? T[i + 1] : d; e.setAttribute('aria-current', t >= a && t < z); if (t >= a && t < z && bn.textContent !== e.textContent) bn.textContent = e.textContent; e.firstChild.style.width = cl((t - a) / (z - a)) * 100 + '%' }) }, 100);
}

// ---- forecast animation, 14 s loop
{
  const c1 = watch($('c1')), c2 = watch($('c2')), D = 14, PH = [0, 3, 6.2, 9.4], TX = ['It samples memory', 'It measures the typical slope', 'It draws a time window', 'The failure lands inside'];
  const no = i => { const v = Math.sin(i * 91.7) * 43758.5; return v - Math.floor(v) - .5 }, N = 15, NOW = .46, EV = .84;
  const leak = u => 24 + 76 * u / EV, saw = u => 34 + 40 * ((u * 5.4) % 1), pts = f => Array.from({ length: N }, (_, i) => { const u = .03 + (NOW - .03) * i / (N - 1); return [u, f(u) + no(i + 1) * 7] });
  const A = pts(leak), S = pts(saw), late = Array.from({ length: 11 }, (_, i) => { const u = NOW + (EV - NOW) * (i + 1) / 11; return [u, i === 10 ? 100 : leak(u) + no(i + 40) * 4] });
  $('st').innerHTML = TX.map((t, i) => `<button type="button" data-i="${i}">${t}</button>`).join(''); const bs = [...$('st').children]; let t0 = 0, t = calm ? 13 : 0, was = 0, hold = calm;
  bs.forEach((b, i) => b.onclick = () => { t = PH[i] + (calm ? 2.9 : 0); draw() });
  const fit = c => { const r = c.getBoundingClientRect(), d = Math.min(2, devicePixelRatio || 1), g = c.getContext('2d'); if (c.width !== Math.round(r.width * d)) { c.width = Math.round(r.width * d); c.height = Math.round(r.height * d) } g.setTransform(d, 0, 0, d, 0, 0); g.clearRect(0, 0, r.width, r.height); return [g, r.width, r.height] };
  const line = (g, a, b, c, d) => { g.beginPath(); g.moveTo(a, b); g.lineTo(c, d); g.stroke() };
  function pane(c, D1, leaky) {
    const [g, w, h] = fit(c); if (!w) return; const L = 18, T = 40, H = h - T - 38, W = w - 36, x = u => L + u * W, y = m => T + (1 - m / 100) * H, s = i => cl((t - PH[i]) / 1.4);
    g.font = `500 15px ${F}`; g.textAlign = 'left'; g.fillStyle = '#a3b1bb'; g.fillText('Memory limit', L, T - 10); g.strokeStyle = R; g.lineWidth = 2; line(g, L, y(100), L + W, y(100)); g.strokeStyle = '#3a4a56'; g.lineWidth = 1; line(g, L, y(0), L + W, y(0));
    const now = t < PH[1] ? .03 + (NOW - .03) * cl(t / 2.6) : t < PH[3] ? NOW : NOW + (EV - NOW) * ease(cl((t - PH[3]) / 2.6)), end = leaky ? now : t < PH[3] ? now : NOW + (.97 - NOW) * ease(cl((t - PH[3]) / 2.6));
    // slopes between pairs of samples
    const sl = s(1) * (1 - .8 * s(2)); if (sl > 0) { g.lineWidth = 1; g.strokeStyle = leaky ? Y : '#9fb4c1'; let k = 0; for (let i = 0; i < N; i++)for (let j = i + 3; j < N; j += 2) { if (k++ / 42 > s(1)) continue; g.globalAlpha = .3 * sl; const a = D1[i], b = D1[j], m = (b[1] - a[1]) / (b[0] - a[0]); line(g, x(a[0]), y(a[1]), x(b[0]), y(b[1])); } g.globalAlpha = 1 }
    if (leaky && s(2) > 0) { // projection
      const e = ease(s(2)), m0 = leak(NOW), at = z => [x(NOW + (z - NOW) * e), y(m0 + (100 - m0) * e)]; g.fillStyle = '#f0b40033'; g.beginPath(); g.moveTo(x(NOW), y(m0)); g.lineTo(...at(.75)); g.lineTo(...at(.95)); g.closePath(); g.fill();
      g.strokeStyle = Y; g.lineWidth = 3; g.setLineDash([8, 7]); line(g, x(NOW), y(m0), ...at(EV)); g.setLineDash([]);
      if (e > .95) { g.fillStyle = Y; g.fillRect(x(.75), y(100) - 5, x(.95) - x(.75), 10); g.fillStyle = '#f0b40018'; g.fillRect(x(.75), y(100), x(.95) - x(.75), H); g.fillStyle = Y; g.font = `700 16px ${F}`; g.textAlign = 'center'; g.fillText('forecast window', Math.min(x(.85), w - 74), y(100) - 14) }
    }
    if (s(1) > .4 && leaky) { g.strokeStyle = Y; g.lineWidth = 4; g.globalAlpha = cl((s(1) - .4) * 2); line(g, x(.03), y(leak(.03)), x(NOW), y(leak(NOW))); g.globalAlpha = 1 }
    if (s(1) > .4 && !leaky) { g.strokeStyle = P; g.lineWidth = 3; g.globalAlpha = cl((s(1) - .4) * 2); line(g, x(.03), y(54), x(NOW), y(55)); g.globalAlpha = 1; g.fillStyle = P; g.font = `700 16px ${F}`; g.textAlign = 'left'; g.fillText('no steady climb', x(.03), y(4)) }
    const more = leaky ? late : Array.from({ length: 16 }, (_, i) => { const u = NOW + (.97 - NOW) * (i + 1) / 16; return [u, saw(u)] });
    [...D1, ...(t >= PH[3] ? more : [])].forEach(([u, m]) => { if (u > end + .002) return; const f = cl((end - u) * 30 + .4); g.fillStyle = leaky ? P : '#9fb4c1'; g.beginPath(); g.arc(x(u), y(m), 5 + (1 - f) * 7, 0, 7); g.globalAlpha = f; g.fill(); g.globalAlpha = 1 });
    g.strokeStyle = '#8fa7b6'; g.lineWidth = 1; g.setLineDash([3, 5]); line(g, x(end), T, x(end), T + H); g.setLineDash([]); g.fillStyle = '#c4d0d8'; g.font = `500 15px ${F}`; g.textAlign = 'center'; g.fillText('now', x(end), h - 14);
    const q = cl((t - PH[3] - 2.6) / .6); if (leaky && q > 0) { g.strokeStyle = R; g.lineWidth = 4 * (1 - q) + 1; g.globalAlpha = 1 - q * .85; g.beginPath(); g.arc(x(EV), y(100), 10 + q * 46, 0, 7); g.stroke(); g.globalAlpha = 1; g.fillStyle = R; g.beginPath(); g.arc(x(EV), y(100), 9, 0, 7); g.fill() }
  }
  function draw() { pane(c1, A, 1); pane(c2, S, 0); const p = PH.findLastIndex(a => t >= a); bs.forEach((b, i) => b.setAttribute('aria-current', i === p)); $('fl').textContent = t < PH[2] + 1.2 ? '' : t < PH[3] + 2.6 ? 'Alert sent' : 'Forecast was right'; $('fr').textContent = t < PH[2] ? '' : 'Silent' }
  const ro = new ResizeObserver(draw); ro.observe(c1); ro.observe(c2);
  // Every other frame, as the demo canvas: the time step keeps the speed.
  let skip = false; (function loop(n) { const d = Math.min(.05, (n - was) / 1000); was = n; if (!hold && (seen.get(c1) || seen.get(c2)) && !document.hidden) { t = (t + d) % D; if ((skip = !skip)) draw() } requestAnimationFrame(loop) })(0);
}

// ---- call graph
{
  const NS = { ingress: [0, .5], frontend: [.2, .5], checkout: [.42, .24], cart: [.42, .76], payments: [.67, .08], inventory: [.67, .42], redis: [.67, .92], orders: [.9, .24], reports: [.9, .66] };
  const ED = [['ingress', 'frontend', 1, 410], ['frontend', 'checkout', 1, 96], ['frontend', 'cart', 1, 240], ['checkout', 'payments', 1, 73, .14], ['checkout', 'inventory', 1, 88], ['cart', 'redis', 1, 480], ['orders', 'payments', 0, 31, .1], ['orders', 'inventory', 0, 52], ['reports', 'inventory', 0, 12], ['cart', 'inventory', 0, 64]];
  const s = $('gs'), NV = { ingress: .5, frontend: .5, checkout: .2, cart: .8, payments: 0, inventory: .5, redis: 1, orders: .12, reports: .88 }; let tr = 1, sel = 'inventory';
  function draw() {
    const w = s.clientWidth, h = s.clientHeight, v = w < 700; if (!w) return; const bw = v ? 98 : 136, bh = v ? 42 : 52, at = n => { const a = NS[n][0], b = v ? NV[n] : NS[n][1]; return v ? [bw / 2 + 8 + b * (w - bw - 16), 40 + a * (h - 80) / .9] : [bw / 2 + 26 + a / .9 * (w - bw - 52), 46 + b * (h - 92)] };
    const es = ED.filter(e => tr || e[2]), hit = new Set(), walk = n => es.forEach(e => { if (e[1] === n && !hit.has(e[0])) { hit.add(e[0]); walk(e[0]) } }); walk(sel); hit.delete(sel); const load = [...hit].filter(n => n !== 'ingress');
    let o = '', lb = '';
    es.forEach(([a, b, dec, rate, err], i) => { const p = at(a), q = at(b), hot = (b === sel || hit.has(b)) && hit.has(a), d = v ? `M${p}C${p[0]},${(p[1] + q[1]) / 2} ${q[0]},${(p[1] + q[1]) / 2} ${q}` : `M${p}C${(p[0] + q[0]) / 2},${p[1]} ${(p[0] + q[0]) / 2},${q[1]} ${q}`, c = hot ? Y : dec ? '#8fa7b6' : B;
      o += `<path id="ge${i}" d="${d}" fill="none" stroke="${c}" stroke-width="${hot ? 3.5 : 2}" ${dec ? '' : 'stroke-dasharray="9 6"'} opacity="${hot ? 1 : .55}"/>`;
      if (tr) { const n = Math.min(7, 1 + Math.round(rate / 60)); if (!calm) for (let k = 0; k < n; k++) o += `<circle r="${err && k === 0 ? 5 : 3.5}" fill="${err && k === 0 ? R : hot ? '#ffe08a' : '#dff4fa'}"><animateMotion dur="${2.6}s" begin="-${(k * 2.6 / n).toFixed(2)}s" repeatCount="indefinite" path="${d}"/></circle>`;
        if (!v || hot || err) { const m = [(p[0] + q[0]) / 2, (p[1] + q[1]) / 2], tx = `${rate}/min` + (err ? `  ${Math.round(err * 100)}% fail` : ''), tw = tx.length * 7.8 + 12; if (!v || (b === sel && !err)) lb += `<rect x="${m[0] - tw / 2}" y="${m[1] - 13}" width="${tw}" height="24" fill="#0f171d"/><text x="${m[0]}" y="${m[1] + 5}" text-anchor="middle" font-size="14" font-family="Sometype Mono,monospace" fill="${err ? R : hot ? Y : '#a9c9d6'}">${tx}</text>` } }
    });
    Object.keys(NS).forEach(n => { const [x, y] = at(n), me = n === sel, on = hit.has(n), un = !tr && !es.some(e => e[0] === n || e[1] === n);
      lb += `<g class="n" data-n="${n}" tabindex="0" role="button" aria-label="${n}" opacity="${un ? .4 : 1}">${me && !calm ? `<rect x="${x - bw / 2}" y="${y - bh / 2}" width="${bw}" height="${bh}" fill="none" stroke="${R}" stroke-width="2" class="pu"/>` : ''}<rect x="${x - bw / 2}" y="${y - bh / 2}" width="${bw}" height="${bh}" fill="${me ? R : on ? Y : '#22303a'}" stroke="${me ? R : on ? Y : '#6b7d89'}"/><text x="${x}" y="${y + 6}" text-anchor="middle" font-weight="700" font-size="${v ? 15 : 18}" fill="${me || on ? '#0c1217' : P}">${n}</text></g>` });
    const keep = document.activeElement?.closest?.('g.n')?.dataset.n; s.innerHTML = o + lb; if (keep) s.querySelector(`[data-n=${keep}]`).focus({ preventScroll: true });
    $('gn').textContent = load.length; $('gt').textContent = load.length ? `${load.length > 1 ? 'services' : 'service'} reached if ${sel} fails: ${load.join(', ')}` : `No known caller if ${sel} fails`;
    $('g0').setAttribute('aria-pressed', !tr); $('g1').setAttribute('aria-pressed', !!tr);
  }
  const pick = e => { const n = e.target.closest('g.n'); if (n) { sel = n.dataset.n; draw() } }; s.addEventListener('click', pick); s.addEventListener('keydown', e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); pick(e) } });
  $('g0').onclick = () => { tr = 0; draw() }; $('g1').onclick = () => { tr = 1; draw() }; const ro = new ResizeObserver(draw); ro.observe(s);
}

// ---- outputs
{
  const I = p => `<svg viewBox="0 0 24 24" aria-hidden="true">${p}</svg>`;
  const O = [
    ['OpenShift console', I('<rect x="3" y="4" width="18" height="16"/><path d="M3 9h18M8 9v11"/>'), '<img class="big" loading="lazy" decoding="async" src="/media/openshift-v1.jpg" width="1600" height="1031" alt="Ruptures page inside the OpenShift console: inventory predicted to fail in 16 minutes, two failures detected"><img class="big row" loading="lazy" decoding="async" src="/media/openshift-row-v1.jpg" width="560" height="192" alt="Detail of the same page: inventory, in 16 min, predicted, 12 min to 27 min"><p class="dim ver">Console plugin 1.4.9, captured on our lab on 18 November 2026. Newer versions word some advice differently.</p>'],
    ['Ruptura console', I('<path d="M3 20h18M4 16l5-4 4 2 7-9"/>'), '<img class="big" loading="lazy" decoding="async" src="/media/console-v2.png" width="1600" height="986" alt="Ruptura 8.10.2 console, filtered on the demo workloads of our lab: checkout predicted to fail in 19 minutes, mailer and catalog already failing">'],
    ['Alertmanager', I('<path d="M6 17V11a6 6 0 0 1 12 0v6l2 2H4zM10 21h4"/>'), `<div class="in"><div class="al"><h3>RupturaSaturation</h3><ul><li>severity=warning</li><li>kind=predicted</li><li>level=workload</li><li>namespace=demo-shop</li><li>target=demo-shop/Deployment/inventory</li></ul><p><b>Summary:</b> Find the leak first (heap profile, recent release); a higher limit only buys time</p><p class="dim">Example. It follows the routes, silences and receivers you already have.</p></div></div>`],
    ['REST API', I('<path d="M8 6l-6 6 6 6M16 6l6 6-6 6M13.5 4l-3 16"/>'), `<div class="in"><pre><span class="p">GET</span> /api/v2/failures

{
  <span class="k">"target"</span>: "demo-shop/Deployment/inventory",
  <span class="k">"failureMode"</span>: "saturation",
  <span class="k">"kind"</span>: "predicted",
  <span class="k">"etaSeconds"</span>: 960,
  <span class="k">"etaEarlySeconds"</span>: 720,
  <span class="k">"etaLateSeconds"</span>: 1620,
  <span class="k">"evidence"</span>: ["Memory at 61% of its limit"],
  <span class="k">"recommendedAction"</span>: "Find the leak first
    (heap profile, recent release); a higher limit only buys time",
  <span class="k">"affects"</span>: ["demo-shop/Deployment/checkout",
              "demo-shop/Deployment/frontend"]
}</pre><p class="dim mt18">Example. <a href="https://docs.getruptura.dev/reference/api/">Every endpoint</a></p></div>`],
    ['AI assistant (MCP)', I('<path d="M4 5h16v11H10l-5 4v-4H4zM9 10.5h.01M12 10.5h.01M15 10.5h.01"/>'), `<div class="in ch"><p class="u">What is going to break in demo-shop, and who will feel it?</p><p class="c">list_failures  namespace: demo-shop, kind: predicted<br>impact_of  inventory</p><p class="a">inventory reaches its memory limit in about 16 minutes, between 12 and 27. checkout and frontend call it. Review its memory limit, or restart it before then.</p><p class="dim p0">Example conversation. Every tool is read-only.</p></div>`]];
  const tb = $('tabs'), sc = $('scr'), wi = $('wires'); let cur = 0, auto = !calm; watch(sc);
  tb.innerHTML = O.map((o, i) => `<button type="button" role="tab" id="t${i}" aria-controls="scr">${o[1]}${o[0]}</button>`).join(''); const bs = [...tb.children];
  const wires = () => { const w = wi.clientWidth, h = wi.clientHeight, r = tb.getBoundingClientRect(), two = bs[4].offsetTop > bs[0].offsetTop; const xs = bs.map(b => { const q = b.getBoundingClientRect(); return q.left - r.left + q.width / 2 }); const use = two ? [0, 1, 2] : [0, 1, 2, 3, 4], ln = i => `<path class="${i === cur || (two && cur > 2 && i === cur - 3) ? 'on' : ''}" d="M${w / 2},0C${w / 2},${h * .6} ${xs[i]},${h * .4} ${xs[i]},${h}"/>`; wi.innerHTML = use.map(ln).join('') };
  const show = i => { cur = i; bs.forEach((b, k) => { b.setAttribute('aria-selected', k === i); b.tabIndex = k === i ? 0 : -1 }); sc.innerHTML = `<div>${O[i][2]}</div>`; sc.setAttribute('aria-labelledby', 't' + i); wires() };
  bs.forEach((b, i) => { b.onclick = () => { auto = false; show(i) }; b.onkeydown = e => { const d = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0; if (d) { auto = false; const n = (i + d + 5) % 5; show(n); bs[n].focus() } } });
  sc.addEventListener('pointerdown', () => auto = false); [sc, tb].forEach(e => e.addEventListener('focusin', () => auto = false)); show(0); const ro = new ResizeObserver(wires); ro.observe(wi); setInterval(() => { if (auto && seen.get(sc) && !document.hidden) show((cur + 1) % 5) }, 5000);
}
}
