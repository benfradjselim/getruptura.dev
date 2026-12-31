// Ruptura live demo: a small simulated cluster and a real forecast on noisy samples.
// 1 sample = 15 simulated seconds. Nothing here talks to a server.
(function (root) {
  const SV = [
    ['frontend', 0, 38], ['cart', 0, 44], ['search', 0, 52], ['sessions', 0, 34], ['ads', 0, 29],
    ['checkout', 1, 41], ['payments', 1, 47], ['inventory', 1, 33], ['shipping', 1, 36], ['invoices', 1, 50],
    ['catalog', 2, 42], ['orders', 2, 46], ['mailer', 2, 27], ['reviews', 2, 39], ['batch', 2, 45]];
  const CALLS = [['frontend', 'cart'], ['frontend', 'search'], ['frontend', 'catalog'], ['frontend', 'checkout'], ['checkout', 'payments'],
    ['checkout', 'inventory'], ['checkout', 'shipping'], ['cart', 'sessions'], ['catalog', 'reviews'], ['orders', 'inventory'],
    ['checkout', 'orders'], ['orders', 'mailer'], ['payments', 'invoices'], ['search', 'catalog'], ['batch', 'orders'], ['frontend', 'ads']];
  const WIN = 20, STEP = .25; // samples used by the forecast, minutes per sample
  const q = (a, p) => a[Math.min(a.length - 1, Math.max(0, Math.round(p * (a.length - 1))))];
  // Median of pairwise slopes, plus how consistently the series rises.
  function forecast(s) {
    if (s.length < WIN) return null;
    const w = s.slice(-WIN), sl = []; let up = 0, n = 0;
    for (let i = 0; i < WIN; i++) for (let j = i + 1; j < WIN; j++) { sl.push((w[j] - w[i]) / ((j - i) * STEP)); up += Math.sign(w[j] - w[i]); n++ }
    sl.sort((a, b) => a - b);
    const m = q(sl, .5), last = (w[WIN - 1] + w[WIN - 2] + w[WIN - 3]) / 3 + m * STEP;
    if (up / n < .8 || m < 2) return null;
    const eta = (100 - last) / m, k = Math.max(1, eta * .15);
    return eta > 60 ? null : { eta: Math.max(0, eta), lo: Math.max(0, eta - k), hi: eta + k };
  }
  function create(rand) {
    rand = rand || Math.random;
    const c = { t: 0, log: [], score: { predicted: 0, late: 0, missed: 0, falseAlarm: 0 },
      sv: SV.map(([name, node, base], i) => ({ name, node, base, i, m: base, hist: [], mode: 'ok', state: 'ok', fc: null, first: null, ph: rand() * 9, kills: 0 })) };
    c.get = n => c.sv.find(s => s.name === n);
    c.callers = n => CALLS.filter(e => e[1] === n).map(e => e[0]);
    const say = (kind, s, text) => { c.log.unshift({ t: c.t, kind, name: s.name, text }); c.log.length = Math.min(c.log.length, 30) };
    const clear = s => { s.fc = null; s.first = null };
    c.act = (n, mode) => {
      const s = c.get(n); s.mode = mode; s.at = c.t; s.hist = []; clear(s); s.state = 'ok'; s.lm = s.m = Math.min(s.m, 45);
      if (mode === 'leak') s.rate = 3.4 + rand() * 1.8;
      if (mode === 'image') { s.state = 'down'; s.why = 'Its image cannot be found'; s.m = 0; say('down', s, 'cannot start: its image is not found') }
      if (mode === 'crash') { s.state = 'down'; s.why = 'It crashes at every start'; s.m = 4; s.kills = 1; say('down', s, 'crashes at every start') }
    };
    c.fix = n => { const s = c.get(n); if (s.mode === 'ok' && s.state === 'ok') return; s.mode = 'ok'; s.state = 'ok'; s.hist = []; s.kills = 0; s.m = s.base; clear(s); say('ok', s, 'repaired') };
    c.reset = () => c.sv.forEach(s => { s.mode = 'ok'; s.state = 'ok'; s.hist = []; s.kills = 0; s.m = s.base; clear(s) });
    c.step = () => {
      c.t += STEP;
      for (const s of c.sv) {
        const no = (rand() - .5) * 2.4, age = c.t - (s.at || 0);
        if (s.state === 'killed') { if (c.t - s.kt > 2.5) { s.state = 'ok'; s.at = c.t; s.m = s.lm = 32; s.hist = []; } else continue }
        if (s.mode === 'image' || s.mode === 'crash') { if (s.mode === 'crash') { s.m = 4 + 14 * ((age * .8) % 1); if (Math.floor(age * .8) > s.kills) s.kills++ } continue }
        if (s.mode === 'leak') { s.lm += s.rate * STEP; s.m = s.lm + no }
        else if (s.mode === 'saw') s.m = 40 + 46 * ((age / 3) % 1) + no;
        else s.m = s.base + 3 * Math.sin(c.t / 3 + s.ph) + no;
        s.hist.push(s.m); if (s.hist.length > 60) s.hist.shift();
        const f = forecast(s.hist); s.fc = f;
        if (f && !s.first) { s.first = { t: c.t, lo: c.t + f.lo, hi: c.t + f.hi }; say('risk', s, `memory reaches its limit in ${Math.round(f.eta)} min, window ${Math.floor(f.lo)} to ${Math.ceil(f.hi)}`) }
        if (s.mode === 'leak' && s.lm >= 100) {
          s.state = 'killed'; s.kt = c.t; s.m = 0; s.kills++;
          if (s.first) { const late = c.t > s.first.hi; c.score[late ? 'late' : 'predicted']++; s.lead = c.t - s.first.t; say('kill', s, `killed, ${Math.round(s.lead)} min after the forecast${late ? ', later than announced' : ''}`) }
          else { c.score.missed++; say('kill', s, 'killed without a forecast') }
          clear(s);
        }
        if (s.first && !f && c.t > s.first.hi + 2) { c.score.falseAlarm++; clear(s) }
      }
    };
    return c;
  }
  root.RupturaSim = { create, forecast, CALLS, STEP };
})(typeof window === 'undefined' ? globalThis : window);
