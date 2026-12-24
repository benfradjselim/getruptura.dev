{
const $ = id => document.getElementById(id), S = RupturaSim, C = S.create();
const el = (t, x, c) => { const e = document.createElement(t); if (x != null) e.textContent = x; if (c) e.className = c; return e };
const Y = '#f0b400', R = '#ff6a4d', P = '#f4f5f2';
const hm = t => { const m = Math.floor(14 * 60 + t); return String(Math.floor(m / 60) % 24).padStart(2, '0') + ':' + String(m % 60).padStart(2, '0') };
const calm = matchMedia('(prefers-reduced-motion:reduce)').matches;
let sel = 'inventory', hands = false, playing = !calm, seen = true, nextAuto = 0;
const status = s => s.state === 'killed' || s.state === 'down' ? 'd' : s.fc ? 'r' : 'o';

// ---- 3D view of the cluster (isometric, plain canvas)
const cv = $('cv'), g = cv.getContext('2d'); let W = 0, H = 0, U = 20, OX = 0, OY = 0;
const pos = s => { const k = C.sv.filter(o => o.node === s.node).indexOf(s); return { x: s.node * 5.5 + (k % 2) * 2.15 + .55, y: Math.floor(k / 2) * 2.15 + .55 } };
C.sv.forEach(s => s.p = pos(s));
const pr = (x, y, z = 0) => [OX + (x - y) * .866 * U, OY + (x + y) * .5 * U - z * U];
const poly = (a, f, st) => { g.beginPath(); a.forEach((q, i) => i ? g.lineTo(...q) : g.moveTo(...q)); g.closePath(); if (f) { g.fillStyle = f; g.fill() } if (st) { g.strokeStyle = st; g.stroke() } };
function box(x, y, z, w, d, h, top, left, right, st) {
  poly([pr(x, y + d, z), pr(x + w, y + d, z), pr(x + w, y + d, z + h), pr(x, y + d, z + h)], left, st);
  poly([pr(x + w, y, z), pr(x + w, y + d, z), pr(x + w, y + d, z + h), pr(x + w, y, z + h)], right, st);
  poly([pr(x, y, z + h), pr(x + w, y, z + h), pr(x + w, y + d, z + h), pr(x, y + d, z + h)], top, st);
}
function size() {
  const r = cv.getBoundingClientRect(), d = Math.min(2, devicePixelRatio || 1); if (!r.width) return;
  W = r.width; H = r.height; cv.width = W * d; cv.height = H * d; g.setTransform(d, 0, 0, d, 0, 0);
  U = Math.min((W - 24) / (22 * .866), (H - (W < 600 ? 70 : 84)) / 13.4); OX = W / 2 - (15.8 - 6.9) / 2 * .866 * U; { const hud = W < 600 ? 58 : 66, room = H - hud - 13.9 * U; OY = hud + Math.max(0, room) * .25 + 2.3 * U }
}
function draw(now) {
  if (!W) return; g.clearRect(0, 0, W, H); g.lineJoin = 'round';
  for (let n = 0; n < 3; n++) { g.lineWidth = 1; box(n * 5.5, 0, -.35, 4.8, 6.9, .35, '#1b2831', '#121b22', '#0d151b', '#31424e');
    const q = pr(n * 5.5 + .2, 6.9, -.95); if (W > 560) { g.fillStyle = '#a3b1bb'; g.font = '500 14px "Schibsted Grotesk",sans-serif'; g.textAlign = 'left'; g.fillText('node ' + (n + 1), q[0] - 6, q[1] + 12) } }
  // calls between services, with moving requests
  S.CALLS.forEach(([a, b], i) => {
    const A = C.get(a), B = C.get(b), hot = status(B) !== 'o', bad = status(B) === 'd';
    const p = pr(A.p.x + .8, A.p.y + .8, 0), q = pr(B.p.x + .8, B.p.y + .8, 0), m = [(p[0] + q[0]) / 2, (p[1] + q[1]) / 2 - U * .5];
    g.beginPath(); g.moveTo(...p); g.quadraticCurveTo(...m, ...q); g.lineWidth = hot ? 2.5 : 1.2; g.strokeStyle = bad ? R : hot ? Y : '#46606f'; g.stroke();
    if (!bad) for (let k = 0; k < 2; k++) { const t = ((now / 2600 + i * .37 + k * .5) % 1), u = 1 - t; g.fillStyle = hot ? Y : '#9fc0d0'; g.beginPath(); g.arc(u * u * p[0] + 2 * u * t * m[0] + t * t * q[0], u * u * p[1] + 2 * u * t * m[1] + t * t * q[1], hot ? 3 : 2, 0, 7); g.fill() }
  });
  const Z = 2.25; [...C.sv].sort((a, b) => a.p.x + a.p.y - b.p.x - b.p.y).forEach(s => {
    const { x, y } = s.p, st = status(s), h = Math.max(.02, Math.min(1, s.m / 100)) * Z, c = st === 'd' ? ['#ff8d76', '#d9482c', '#a93017'] : st === 'r' ? ['#ffd65c', '#f0b400', '#b98a00'] : ['#7d95a3', '#4c626f', '#374955'];
    if (st !== 'o') { const q = pr(x + .8, y + .8, 0), gr = g.createRadialGradient(...q, 0, ...q, U * 2.6); gr.addColorStop(0, st === 'd' ? '#ff6a4d66' : '#f0b40066'); gr.addColorStop(1, '#0000'); g.fillStyle = gr; g.fillRect(q[0] - U * 2.6, q[1] - U * 2.6, U * 5.2, U * 5.2) }
    g.lineWidth = 1; box(x, y, 0, 1.6, 1.6, h, ...c);
    g.lineWidth = s.name === sel ? 2.2 : 1; const sg = s.name === sel ? P : st === 'o' ? '#6f8794aa' : c[0];
    box(x, y, 0, 1.6, 1.6, Z, st === 'o' ? '#ffffff0a' : '#ffffff14', '#ffffff08', '#ffffff05', sg);
  });
  // labels last, in clear space above the block
  C.sv.forEach(s => { const st = status(s), called = C.sv.some(o => status(o) !== 'o' && C.callers(o.name).includes(s.name));
    if (W < 620 && st === 'o' && s.name !== sel) return;
    const q = pr(s.p.x + .8, s.p.y + .8, Z), fs = W < 620 ? 13 : 14; g.font = `${st === 'o' && s.name !== sel ? 500 : 700} ${fs}px "Schibsted Grotesk",sans-serif`; g.textAlign = 'center';
    const tx = s.name + (st === 'r' ? `  ${Math.round(s.fc.eta)} min` : ''), w = g.measureText(tx).width + 12;
    if (st !== 'o' || s.name === sel) { g.fillStyle = st === 'd' ? R : st === 'r' ? Y : P; g.fillRect(q[0] - w / 2, q[1] - fs - 5, w, fs + 8); g.fillStyle = '#0c1217' } else { g.lineWidth = 4; g.strokeStyle = '#0f171d'; g.strokeText(tx, q[0], q[1]); g.fillStyle = called ? Y : '#e3eaee' }
    g.fillText(tx, q[0], q[1]) });
}
cv.addEventListener('click', e => { const r = cv.getBoundingClientRect(), mx = e.clientX - r.left, my = e.clientY - r.top; let b, bd = 1e9; C.sv.forEach(s => { const q = pr(s.p.x + .8, s.p.y + .8, 1.1), d = Math.hypot(q[0] - mx, (q[1] - my) * .8); if (d < bd) { bd = d; b = s } }); if (bd < U * 2.2) { sel = b.name; hands = true; panel() } });

// ---- selected service
const pick = $('pick'); C.sv.forEach(s => pick.append(new Option(s.name, s.name)));
pick.onchange = () => { sel = pick.value; hands = true; panel() };
function sentence(s) {
  const by = C.callers(s.name), who = by.length ? ` ${by.join(' and ')} ${by.length > 1 ? 'depend' : 'depends'} on it.` : '';
  if (s.state === 'killed') return 'Killed: out of memory.' + who;
  if (s.state === 'down') return s.why + '. No warning was possible.' + who;
  if (s.fc) return `Memory kill in ${Math.round(s.fc.eta)} min, between ${hm(C.t + s.fc.lo)} and ${hm(C.t + s.fc.hi + .99)}.` + who;
  if (s.mode === 'saw') return 'Its memory jumps up and down. That is normal, so no alert.';
  if (s.mode === 'leak') return 'Something started. Ruptura is still measuring.';
  return 'Nothing to report.';
}
function chart(s) {
  const c = $('chart'), w = c.clientWidth, h = 176, B = 24, T = 24, now = w * .5, px = t => now + t / 15 * (w * .5), py = m => T + (1 - m / 100) * (h - T - B); if (!w) return;
  const hs = s.hist, line = hs.map((m, i) => px((i - hs.length + 1) * S.STEP).toFixed(1) + ',' + py(Math.min(100, m)).toFixed(1)).join(' '), col = s.fc ? Y : P; let f = '';
  if (s.fc && hs.length) { const y0 = py(hs.at(-1)), at = e => { const k = Math.min(1, 15 / e); return `${px(e * k)},${y0 + (py(100) - y0) * k}` }, { lo, hi, eta } = s.fc, L = Math.max(.3, lo), H2 = Math.max(.5, hi);
    f = `<path d="M${now},${y0} L${at(L)} L${at(H2)}Z" fill="${Y}" opacity=".32"/><path d="M${now},${y0} L${at(Math.max(.4, eta))}" stroke="${Y}" stroke-width="2.5" stroke-dasharray="5 4"/>` }
  c.innerHTML = `<g fill="none"><path d="M0,${py(100)}H${w}" stroke="${R}" stroke-width="1.5"/><path d="M0,${py(0)}H${w}M${now},${T}V${h - B}" stroke="#4a5b67"/>${f}<polyline points="${line}" stroke="${col}" stroke-width="2.5"/></g><g fill="#a3b1bb" font-size="14" font-family="inherit"><text x="0" y="16">Memory limit</text><text x="0" y="${h - 5}">15 min ago</text><text x="${now}" y="${h - 5}" text-anchor="middle">now</text><text x="${w}" y="${h - 5}" text-anchor="end">in 15 min</text></g>`;
}
function panel() { const s = C.get(sel); pick.value = sel; const t = sentence(s), y = $('say'); if (y.textContent !== t) y.textContent = t; y.className = 'say ' + status(s); chart(s) }

// ---- feed, counters, report
let sig = '';
function feed() {
  const k = C.log.length + '|' + (C.log[0] ? C.log[0].t + C.log[0].name + C.log[0].kind : ''); if (k === sig) return; sig = k;
  $('feed').replaceChildren(...C.log.slice(0, 14).map(l => { const li = el('li', null, l.kind); li.append(el('span', hm(l.t)), el('span', `${l.name}: ${l.text}`)); return li }));
}
function report() {
  const risk = C.sv.filter(s => s.fc).sort((a, b) => a.fc.eta - b.fc.eta), bad = C.sv.filter(s => status(s) === 'd'), f = document.createDocumentFragment(), add = (t, x) => f.append(el(t, x)), L = a => { const u = el('ul'); a.forEach(x => u.append(el('li', x))); f.append(u) };
  add('h3', 'Reliability report'); add('p', `Scope: demo cluster, 15 services. Updated ${hm(C.t)}. Simulated data.`);
  f.append(el('p', bad.length ? `${bad.length} service${bad.length > 1 ? 's are' : ' is'} down${risk.length ? `, ${risk.length} more at risk` : ''}.` : risk.length ? `Nothing is down. ${risk.length} service${risk.length > 1 ? 's' : ''} will fail soon.` : 'Nothing is down, nothing is close to failing.', 'big'));
  add('h4', 'Do first'); const d = bad[0], r = risk[0];
  add('p', d ? (d.mode === 'image' ? `Correct the image name of ${d.name}.` : d.mode === 'crash' ? `Read the last log lines of ${d.name}, then roll back its last change.` : `Find the leak in ${d.name}. It will be killed again after each restart.`) : r ? `Raise the memory limit of ${r.name}, or restart it before ${hm(C.t + r.fc.lo)}. Then find the leak.` : 'Nothing urgent.');
  add('h4', 'Incidents'); const inc = C.log.filter(l => l.kind === 'kill' || l.kind === 'down').slice(0, 4); inc.length ? L(inc.map(l => `${hm(l.t)}  ${l.name}: ${l.text}`)) : add('p', 'None so far.');
  add('h4', 'Upcoming risks'); risk.length ? L(risk.map(s => `${s.name}: memory limit between ${hm(C.t + s.fc.lo)} and ${hm(C.t + s.fc.hi + .99)}. Can hit ${C.callers(s.name).join(', ') || 'no known caller'}.`)) : add('p', 'None in the next hour.');
  add('h4', 'Forecast reliability'); const sc = el('div', null, 'sc'); [['On time', C.score.predicted], ['Late', C.score.late], ['Missed', C.score.missed], ['False alerts', C.score.falseAlarm]].forEach(([a, b]) => { const p = el('p'); p.append(el('b', b), a); sc.append(p) }); f.append(sc);
  add('h4', 'Not checked'); add('p', 'Disks, network and control plane: outside this simulation.'); $('paper').replaceChildren(f);
}
function sum() { const r = C.sv.filter(s => s.fc).length, d = C.sv.filter(s => status(s) === 'd').length; $('clock').textContent = hm(C.t); $('sum').textContent = `${15 - d} of 15 services running` + (r ? `, ${r} at risk` : '') }

// ---- clock: the demo plays alone until the visitor takes over
const scenes = [['inventory', 'leak'], ['orders', 'saw'], ['sessions', 'leak'], ['reviews', 'image'], ['payments', 'leak']]; let sc = 0;
function auto() {
  if (hands || C.t < nextAuto) return; const [n, m] = scenes[sc++ % scenes.length]; C.sv.forEach(s => { if (s.mode !== 'ok') C.fix(s.name) });
  C.act(n, m); sel = n; nextAuto = C.t + (m === 'leak' ? 20 : 8);
}
let ticks = 0; function tick() { auto(); C.step(); panel(); feed(); sum(); if (ticks++ % 4 === 0) report() }
document.querySelectorAll('[data-a]').forEach(b => b.onclick = () => { hands = true; const a = b.dataset.a; a === 'fix' ? C.fix(sel) : C.act(sel, a); if (!playing) toggle(); panel(); feed(); sum(); report() });
const label = () => $('play').textContent = playing ? 'Pause' : 'Play'; function toggle() { playing = !playing; label() } $('play').onclick = toggle; label();
for (let i = 0; i < 40; i++) C.step(); for (let i = 0; i < 34; i++) tick();
size(); tick();
const io = new IntersectionObserver(e => { seen = e[0].isIntersecting }); io.observe(cv);
const ro = new ResizeObserver(() => { size(); draw(0); panel() }); ro.observe(cv);
let last = 0; (function loop(n) { if (!document.hidden) { if (playing && n - last > 250) { last = n; tick() } if (seen) draw(playing ? n : 0) } requestAnimationFrame(loop) })(0);

// ---- benchmark bars
const CMP = [['Memory leaks warned before the kill', 65 / 73, '65 of 73', 38 / 73, '38 of 73'], ['Median warning time', 1, '15.4 min', 7 / 15.4, '7.0 min'], ['Spike every 45 minutes, warned', 1, '14 of 14', 0, '0 of 14'], ['False alarms in 12 hours', 0, '0', 0, '0, or 67 if tuned fast']];
const bar = (n, v, t, r) => `<div class="bar"><span>${n}</span><div class="${r ? 'r' : ''}"><i data-w="${v * 54}"></i><b>${t}</b></div></div>`;
$('cmp').innerHTML = CMP.map(c => `<div><h3>${c[0]}</h3>${bar('Ruptura', c[1], c[2], 1)}${bar('Prometheus', c[3], c[4])}</div>`).join('');
$('cmp').querySelectorAll('[data-w]').forEach(i => { i.style.width = i.dataset.w + '%' });

// ---- cluster tabs of the install example: the copy button follows the visible one
const tabs = [...document.querySelectorAll('[data-tab]')];
const pickTab = t => { tabs.forEach(o => { const on = o === t; o.setAttribute('aria-selected', on); o.tabIndex = on ? 0 : -1; $(o.dataset.tab).hidden = !on }); $('copy-watch').dataset.p = t.dataset.tab };
tabs.forEach((t, i) => { t.onclick = () => pickTab(t); t.onkeydown = e => { const d = { ArrowRight: 1, ArrowLeft: -1 }[e.key]; if (!d) return; const n = tabs[(i + d + tabs.length) % tabs.length]; pickTab(n); n.focus() } });

// ---- copy buttons
document.querySelectorAll('[data-p],[data-c]').forEach(b => b.onclick = async () => { const o = b.textContent; try { await navigator.clipboard.writeText(b.dataset.c || $(b.dataset.p).textContent); b.textContent = 'Copied' } catch { b.textContent = 'Select and copy' } setTimeout(() => b.textContent = o, 1600) });

// ---- live results: a filtered copy the server writes to live/results.json. Hidden when absent or older than 10 minutes.
async function live() {
  try {
    const r = await fetch('/live/results.json', { cache: 'no-store' }); if (!r.ok) throw 0; const d = await r.json(), age = (Date.now() - Date.parse(d.generatedAt)) / 1000; if (!(age < 600)) throw 0;
    const mi = s => Math.round(s / 60), a = (d.failures || []).slice(0, 8);
    $('lr').replaceChildren(...(a.length ? a.map(x => { const p = x.kind === 'predicted', li = el('li', null, p ? 'predicted' : 'detected'), m = el('div'), e = el('div'); m.append(el('h3', x.target), el('p', p ? `Expected in ${mi(x.etaEarlySeconds)} to ${mi(x.etaLateSeconds)} min` : 'Happening now', 'dim')); e.append(el('p', (x.evidence || []).join('. ')), el('p', x.recommendedAction, 'dim')); li.append(el('b', p ? mi(x.etaSeconds) + ' min' : 'now'), m, e); return li }) : [el('li', 'Nothing is failing right now. The next leak starts soon.')]));
    $('lt').textContent = `Updated ${Math.max(0, Math.round(age))} s ago`; $('live').hidden = false;
  } catch { $('live').hidden = true }
}
live(); setInterval(() => document.hidden || live(), 60000);
}
