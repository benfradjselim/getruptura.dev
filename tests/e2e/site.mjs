// Browser tests of the built site, served by `wrangler pages dev` so that _headers and the function apply.
//   BASE=http://localhost:8788 BROWSER=chromium|firefox|webkit node tests/e2e/site.mjs
import { chromium, firefox, webkit } from 'playwright';
import { readFileSync, readdirSync, mkdirSync, writeFileSync } from 'node:fs';
import assert from 'node:assert/strict';

const BASE = process.env.BASE || 'http://localhost:8788', NAME = process.env.BROWSER || 'chromium';
const OUT = process.env.OUT || 'e2e-out', DIST = process.env.DIST || 'dist';
const DESKTOP = { width: 1440, height: 900 }, PHONE = { width: 390, height: 844 };
mkdirSync(OUT, { recursive: true });
const browser = await { chromium, firefox, webkit }[NAME].launch();
const results = [];

async function check(name, run) {
  try { results.push({ name, ok: true, detail: (await run()) ?? '' }) } catch (error) { results.push({ name, ok: false, detail: String(error.message).slice(0, 1500) }) }
  const last = results.at(-1); console.log(`${last.ok ? 'ok  ' : 'FAIL'} ${NAME} ${name} ${typeof last.detail === 'string' ? last.detail : JSON.stringify(last.detail)}`);
}

// A page that records every error, every CSP refusal and every host it talks to.
async function open(path, options = {}) {
  const context = await browser.newContext({ viewport: DESKTOP, ...options });
  const page = await context.newPage(), log = { errors: [], hosts: new Set(), urls: [] };
  const own = r => { try { return r.frame() === page.mainFrame() } catch { return true } }; // the talk video is a YouTube frame with its own fonts
  await page.addInitScript(() => { window.__csp = []; document.addEventListener('securitypolicyviolation', e => window.__csp.push(`${e.effectiveDirective} ${e.blockedURI} ${e.lineNumber}:${e.columnNumber} ${e.target?.outerHTML?.slice(0, 160)}`)) });
  page.on('pageerror', e => log.errors.push('js: ' + e.message));
  page.on('console', m => m.type() === 'error' && log.errors.push('console: ' + m.text()));
  page.on('request', r => { if (r.url().startsWith('http') && own(r)) { log.hosts.add(new URL(r.url()).host); log.urls.push(r.url()) } });
  await page.goto(BASE + path, { waitUntil: 'load' });
  return { page, log, close: () => context.close(), csp: () => page.evaluate(() => [...new Set(window.__csp)].slice(0, 6)) };
}
// A 404 on the live file is the normal state while the demo is off.
const real = errors => errors.filter(e => !/404 \(Not Found\)|live\/results\.json/.test(e));
const overflow = page => page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
const paths = readdirSync(DIST, { recursive: true }).map(String).filter(p => p.endsWith('index.html')).map(p => '/' + p.replace(/index\.html$/, '')).sort();

await check('every page: no script error, no CSP refusal, no third-party font, no sideways scroll at 390 px', async () => {
  const bad = [];
  for (const path of paths) {
    const { page, log, close, csp } = await open(path, { viewport: PHONE });
    await page.waitForTimeout(150);
    const refused = await csp(), errors = real(log.errors), wide = await overflow(page), fonts = [...log.hosts].filter(h => h.includes('fonts.g'));
    if (refused.length || errors.length || wide > 0 || fonts.length) bad.push({ path, refused, errors, wide, fonts });
    await close();
  }
  assert.deepEqual(bad, []); return `${paths.length} pages`;
});

for (const [label, viewport] of [['desktop', DESKTOP], ['phone', PHONE], ['320 px', { width: 320, height: 640 }]]) {
  await check(`home ${label}: layout, fonts, canvases`, async () => {
    const { page, log, close, csp } = await open('/', { viewport });
    await page.waitForTimeout(1500);
    assert.equal(await overflow(page), 0); assert.deepEqual(await csp(), []); assert.deepEqual(real(log.errors), []);
    assert.equal(await page.evaluate(async () => { await document.fonts.ready; return document.fonts.check('800 40px "Schibsted Grotesk"') && [...document.fonts].some(f => f.status === 'loaded') }), true);
    for (const id of ['cv', 'c1', 'c2']) {
      await page.locator('#' + id).scrollIntoViewIfNeeded(); await page.waitForTimeout(500);
      assert.equal(await page.evaluate(i => { const c = document.getElementById(i); return c.width > 0 && c.getContext('2d').getImageData(0, 0, c.width, c.height).data.some(v => v) }, id), true, id + ' is empty');
    }
    const hosts = [...log.hosts].filter(h => h !== new URL(BASE).host);
    await page.evaluate(() => scrollTo(0, 0)); await page.screenshot({ path: `${OUT}/${NAME}-${label.replace(' ', '')}-top.png` });
    await page.screenshot({ path: `${OUT}/${NAME}-${label.replace(' ', '')}-full.png`, fullPage: true });
    await close(); return `third-party hosts: ${hosts.join(', ') || 'none'}`;
  });
}

await check('phone: the menu opens, leads to a section and closes', async () => {
  const { page, close } = await open('/', { viewport: PHONE });
  const button = page.locator('.menu-btn'), link = page.locator('#nav a[href="#graph"]');
  assert.equal(await link.isVisible(), false); await button.click(); assert.equal(await link.isVisible(), true); assert.equal(await button.getAttribute('aria-expanded'), 'true');
  await page.screenshot({ path: `${OUT}/${NAME}-phone-menu.png` }); await link.click(); assert.equal(await link.isVisible(), false); assert.match(page.url(), /#graph$/); await close();
});

await check('demo: a leak is forecast, then repaired', async () => {
  const { page, close } = await open('/');
  await page.selectOption('#pick', 'cart'); await page.click('[data-a=leak]');
  await page.waitForFunction(() => /^Memory kill in/.test(document.getElementById('say').textContent), null, { timeout: 20000 });
  const said = await page.textContent('#say'); await page.click('[data-a=fix]'); assert.match(await page.textContent('#feed li'), /cart: repaired/); await close(); return said;
});

await check('deferred scripts: demo, forecast, graph, tabs and film answer a click made at once', async () => {
  const context = await browser.newContext({ viewport: DESKTOP }); const page = await context.newPage(), errors = [];
  page.on('pageerror', e => errors.push(e.message));
  await page.goto(BASE + '/', { waitUntil: 'domcontentloaded' });
  await page.selectOption('#pick', 'cart'); await page.click('[data-a=leak]');
  await page.waitForFunction(() => /Ruptura is still measuring|Memory kill in/.test(document.getElementById('say').textContent), null, { timeout: 5000 });
  await page.click('#st [data-i="2"]'); assert.equal(await page.getAttribute('#st [data-i="2"]', 'aria-current'), 'true');
  await page.click('g[data-n=payments]'); assert.match(await page.textContent('#gt'), /if payments fails/);
  await page.click('#t1'); assert.equal(await page.getAttribute('#t1', 'aria-selected'), 'true');
  await page.click('#beat [data-i="2"]'); await page.waitForFunction(() => document.getElementById('bgv').currentSrc !== '', null, { timeout: 5000 });
  assert.deepEqual(errors, []); await context.close();
});

await check('phone hero: film on top, Break a cluster now without scrolling, chapters on one line', async () => {
  const out = [];
  for (const viewport of [{ width: 390, height: 844 }, { width: 360, height: 740 }]) {
    const { page, close } = await open('/', { viewport });
    const g = await page.evaluate(() => { const r = s => document.querySelector(s).getBoundingClientRect(); const bars = [...document.querySelectorAll('#beat button')].map(b => Math.round(b.getBoundingClientRect().top + b.getBoundingClientRect().height / 2));
      return { film: r('#bgv'), h1: r('.bg h1'), cta: r('.cta .btn.y'), vh: innerHeight, bars, after: getComputedStyle(document.querySelector('.bg'), '::after').display } });
    assert.ok(g.film.bottom <= g.h1.top + 1, `film ${g.film.bottom} over the title ${g.h1.top}`); assert.equal(g.after, 'none', 'a veil is still drawn');
    assert.ok(Math.abs(g.film.height - g.vh * .38) < 4, `film ${g.film.height} px for ${g.vh}`);
    assert.ok(g.cta.bottom <= g.vh, `Break a cluster now ends at ${Math.round(g.cta.bottom)} for ${g.vh}`);
    assert.ok(Math.max(...g.bars) - Math.min(...g.bars) <= 8, `chapters on several lines: ${g.bars}`);
    out.push(`${viewport.width}x${viewport.height}: button ends at ${Math.round(g.cta.bottom)}`); await close();
  }
  return out.join(', ');
});

await check('phone: every screenshot of the outputs fits its frame', async () => {
  const out = [];
  for (const width of [360, 390]) {
    const { page, close } = await open('/', { viewport: { width, height: 844 } });
    for (const tab of ['#t0', '#t1']) {
      await page.click(tab); await page.locator('#scr img').first().waitFor();
      const w = await page.evaluate(() => ({ frame: document.getElementById('scr').clientWidth, imgs: [...document.querySelectorAll('#scr img')].filter(i => i.checkVisibility()).map(i => Math.round(i.getBoundingClientRect().width)) }));
      assert.ok(w.imgs.length && w.imgs.every(x => x <= w.frame), `${tab} at ${width}: images ${w.imgs} in a frame of ${w.frame}`); out.push(`${width} ${tab} ${w.imgs.join('+')}/${w.frame}`);
    }
    await close();
  }
  return out.join(', ');
});

await check('install: each copy button copies its own command', async () => {
  const { page, close } = await open('/');
  await page.evaluate(() => { window.__copied = []; Object.defineProperty(navigator, 'clipboard', { value: { writeText: async t => { window.__copied.push(t) } }, configurable: true }) });
  await page.click('[data-p=cmd1]'); await page.click('[data-p=cmd2]'); await page.click('[data-c]');
  const [one, two, three] = await page.evaluate(() => window.__copied); assert.match(one, /^kubectl apply -f https:\/\/raw/); assert.match(two, /^apiVersion: v1\n[\s\S]*url: http:\/\/prometheus-server/); assert.equal(three, 'contact@getruptura.dev'); await close();
});

await check('install: the OpenShift tab shows and copies its own example', async () => {
  const { page, close } = await open('/');
  await page.evaluate(() => { window.__copied = []; Object.defineProperty(navigator, 'clipboard', { value: { writeText: async t => { window.__copied.push(t) } }, configurable: true }) });
  await page.click('#tab-ocp'); assert.equal(await page.isVisible('#cmd2'), false); assert.equal(await page.isVisible('#cmd3'), true);
  await page.click('#copy-watch'); await page.focus('#tab-ocp'); await page.keyboard.press('ArrowLeft'); assert.equal(await page.isVisible('#cmd2'), true);
  const [copied] = await page.evaluate(() => window.__copied); assert.match(copied, /url: https:\/\/thanos-querier\.openshift-monitoring\.svc:9091/); assert.match(copied, /namespace: ruptura\n/); await close();
});

await check('keyboard only: every control reached in order, focus visible, no trap', async () => {
  const { page, close } = await open('/', { reducedMotion: 'reduce' });
  const expected = await page.evaluate(() => [...document.querySelectorAll('a[href],button,select,summary,[tabindex="0"],video[controls]')].filter(e => e.checkVisibility() && e.tabIndex >= 0 && e.id !== 'bgv').length);
  // WebKit on Linux skips links with Tab, as Safari does by default; Alt+Tab reaches them.
  const key = NAME === 'webkit' ? 'Alt+Tab' : 'Tab', seen = new Set(), hidden = [];
  for (let i = 0; i < expected + 40; i++) {
    await page.keyboard.press(key);
    const at = await page.evaluate(() => { const e = document.activeElement; if (!e || e === document.body) return null; window.__n ??= new Map(); if (!window.__n.has(e)) window.__n.set(e, window.__n.size);
      const s = getComputedStyle(e), r = e.getBoundingClientRect(); return { n: window.__n.get(e), what: `${e.tagName} ${e.id || e.textContent.trim().slice(0, 30)}`, outline: s.outlineStyle !== 'none' && parseFloat(s.outlineWidth) > 0, box: r.width > 0 && r.height > 0, video: e.tagName === 'VIDEO' } });
    if (!at) { if (seen.size) break; continue }
    seen.add(at.n); if ((!at.outline && !at.video) || !at.box) hidden.push(at.what);
  }
  assert.deepEqual([...new Set(hidden)], []); assert.ok(seen.size >= expected, `${seen.size} reached of ${expected}`); await close(); return `${seen.size} controls`;
});

await check('keyboard: menu with Enter and Escape, tabs with arrows, graph node with Enter', async () => {
  const phone = await open('/', { viewport: PHONE }); await phone.page.focus('.menu-btn'); await phone.page.keyboard.press('Enter'); assert.equal(await phone.page.locator('#nav').isVisible(), true);
  await phone.page.keyboard.press('Escape'); assert.equal(await phone.page.locator('#nav').isVisible(), false); await phone.close();
  const { page, close } = await open('/'); await page.focus('#t0'); await page.keyboard.press('ArrowRight'); assert.equal(await page.getAttribute('#t1', 'aria-selected'), 'true');
  await page.waitForTimeout(5600); assert.equal(await page.getAttribute('#t1', 'aria-selected'), 'true', 'the tab moved while it had the focus');
  await page.focus('g[data-n=payments]'); await page.keyboard.press('Enter'); assert.match(await page.textContent('#gt'), /if payments fails/); await close();
});

await check('reduced motion: nothing moves, no video is loaded', async () => {
  const { page, log, close } = await open('/', { reducedMotion: 'reduce' }); await page.waitForTimeout(1500);
  assert.equal(await page.evaluate(() => document.getElementById('bgv').paused), true); assert.deepEqual(log.urls.filter(u => /hero.*mp4$/.test(u)), []);
  assert.equal(await page.textContent('#play'), 'Play'); assert.equal(await page.locator('#gs animate, #gs animateMotion').count(), 0);
  const shot = async () => { await page.locator('#demo').scrollIntoViewIfNeeded(); const a = await page.textContent('#clock'); await page.waitForTimeout(1200); return a === await page.textContent('#clock') }; assert.equal(await shot(), true); await close();
});

await check('hero video plays, and pauses from its button', async () => {
  const { page, close } = await open('/'); await page.waitForTimeout(2500);
  const state = await page.evaluate(() => { const v = document.getElementById('bgv'); return { time: v.currentTime, error: v.error?.message, src: v.currentSrc, h264: v.canPlayType('video/mp4; codecs="avc1.42E01E"') } });
  if (!state.h264) { await close(); return 'SKIPPED: this test browser has no H.264 decoder' }
  assert.ok(state.time > 0, JSON.stringify(state)); await page.click('#vp'); assert.equal(await page.evaluate(() => document.getElementById('bgv').paused), true); await close(); return `${state.time.toFixed(1)} s after 2.5 s`;
});

await check('live section: shown with fresh data, hidden with old data', async () => {
  const now = new Date().toISOString(), failure = { target: 'ruptura-demo-public/Deployment/leaky', kind: 'predicted', etaSeconds: 600, etaEarlySeconds: 480, etaLateSeconds: 900, evidence: ['Memory at 61% of its limit'], recommendedAction: 'Review the memory limit' };
  for (const [generatedAt, visible] of [[now, true], ['2026-01-01T00:00:00Z', false]]) {
    const context = await browser.newContext({ viewport: DESKTOP }), page = await context.newPage();
    await page.route('**/live/results.json', r => r.fulfill({ json: { generatedAt, failures: [failure] } })); await page.goto(BASE + '/'); await page.waitForTimeout(700);
    assert.equal(await page.locator('#live').isVisible(), visible); if (visible) assert.match(await page.textContent('#lr'), /10 min.*Expected in 8 to 15 min/s); await context.close();
  }
});

if (NAME === 'chromium') {
  await check('headers', async () => {
    const get = path => fetch(BASE + path, { redirect: 'manual' }), home = (await get('/')).headers, csp = home.get('content-security-policy');
    assert.match(csp, /media-src 'self' blob:/); assert.match(csp, /frame-ancestors 'none'/); assert.doesNotMatch(csp, /unsafe/);
    assert.match(home.get('strict-transport-security'), /max-age=31536000/); assert.equal(home.get('x-content-type-options'), 'nosniff');
    for (const path of ['/media/hero-v2.mp4', '/fonts/schibsted-grotesk-latin-v1.woff2']) assert.equal((await get(path)).headers.get('cache-control'), 'public, max-age=31536000, immutable', path);
    assert.equal((await get('/live-demo.mp4')).headers.get('cache-control'), 'public, max-age=604800'); assert.equal((await get('/video/ruptura-benchmark.mp4')).status, 404);
    const part = await fetch(BASE + '/media/hero-v2.mp4', { headers: { Range: 'bytes=0-1' } }); assert.equal(part.status, 206); assert.equal((await part.arrayBuffer()).byteLength, 2); assert.equal(part.headers.get('x-content-type-options'), 'nosniff');
    const missing = await get('/no-such-page'); assert.equal(missing.status, 404); assert.match(await missing.text(), /does not exist/);
    return csp;
  });
  await check('live function: serves the bucket copy with its own headers', async () => {
    const r = await fetch(BASE + '/live/results.json'); assert.equal(r.status, process.env.LIVE_SEEDED ? 200 : 404); assert.equal(r.headers.get('x-content-type-options'), 'nosniff'); assert.match(r.headers.get('content-security-policy'), /default-src 'none'/);
    if (process.env.LIVE_SEEDED) assert.deepEqual(Object.keys(await r.json()).sort(), ['failures', 'generatedAt']); return `status ${r.status}`;
  });
  await check('old addresses: every address of the sitemap answers', async () => {
    const urls = [...readFileSync(`${DIST}/sitemap.xml`, 'utf8').matchAll(/<loc>https:\/\/getruptura\.dev([^<]*)<\/loc>/g)].map(m => m[1]), bad = [];
    for (const u of [...urls, '/blog', '/results', '/failures', '/rules', '/incidents', '/en/incidents', '/summit', '/incidents/merci/', '/rules/predictive-rules.yaml', '/og.png', '/robots.txt']) { const r = await fetch(BASE + u); if (r.status !== 200) bad.push([u, r.status]) }
    assert.deepEqual(bad, []); return `${urls.length} from the sitemap and 11 others`;
  });
  // Weight and title display time: median of 5 cold loads per profile.
  const PROFILES = { 'desktop, cable 10 Mbit/s 40 ms': [DESKTOP, 10e6, 40, 1], 'phone, 4G 9 Mbit/s 85 ms, CPU /4': [PHONE, 9e6, 85, 4], 'phone, slow 4G 1.6 Mbit/s 150 ms, CPU /4': [PHONE, 1.6e6, 150, 4] };
  const measures = {}, median = a => [...a].sort((x, y) => x - y)[a.length >> 1];
  for (const [profile, [viewport, bits, rtt, cpu]] of Object.entries(PROFILES)) await check('measure ' + profile, async () => {
    const runs = [];
    for (let i = 0; i < 5; i++) {
      const context = await browser.newContext({ viewport }), page = await context.newPage(), cdp = await context.newCDPSession(page), kinds = {}, types = new Map();
      await cdp.send('Network.enable'); await cdp.send('Network.setCacheDisabled', { cacheDisabled: true }); await cdp.send('Network.emulateNetworkConditions', { offline: false, latency: rtt, downloadThroughput: bits / 8, uploadThroughput: bits / 16 }); await cdp.send('Emulation.setCPUThrottlingRate', { rate: cpu });
      cdp.on('Network.responseReceived', e => types.set(e.requestId, e.type)); let loaded = false;
      cdp.on('Network.dataReceived', e => { const t = types.get(e.requestId) || 'Other'; kinds[t] = (kinds[t] || 0) + (e.encodedDataLength || 0) });
      await page.addInitScript(() => { window.__m = {}; new MutationObserver((_, o) => { const h = document.querySelector('h1'); if (h) { h.setAttribute('elementtiming', 'title'); o.disconnect() } }).observe(document, { childList: true, subtree: true });
        new PerformanceObserver(l => l.getEntries().forEach(e => { if (e.identifier === 'title') window.__m.title = e.renderTime })).observe({ type: 'element', buffered: true });
        new PerformanceObserver(l => l.getEntries().forEach(e => { window.__m.lcp = e.startTime; window.__m.lcpEl = e.element?.tagName })).observe({ type: 'largest-contentful-paint', buffered: true });
        window.__m.cls = 0; new PerformanceObserver(l => l.getEntries().forEach(e => { if (!e.hadRecentInput) window.__m.cls += e.value })).observe({ type: 'layout-shift', buffered: true }) });
      await page.goto(BASE + '/', { waitUntil: 'load' }); await page.waitForTimeout(4000);
      runs.push({ ...(await page.evaluate(() => ({ ...window.__m, fcp: performance.getEntriesByName('first-contentful-paint')[0]?.startTime }))), kinds }); await context.close();
    }
    const n = k => Math.round(median(runs.map(r => r[k] ?? NaN))), kb = Object.fromEntries(Object.entries(runs[2].kinds).map(([k, v]) => [k, Math.round(v / 1024)]));
    return measures[profile] = { titleMs: n('title'), fcpMs: n('fcp'), lcpMs: n('lcp'), lcpElement: runs[2].lcpEl, cls: +median(runs.map(r => r.cls)).toFixed(3), kbFirstSeconds: kb };
  });
  writeFileSync(`${OUT}/measures.json`, JSON.stringify(measures, null, 2));
}
await browser.close();
writeFileSync(`${OUT}/${NAME}.json`, JSON.stringify(results, null, 2));
const failed = results.filter(r => !r.ok).length; console.log(`${NAME}: ${results.length - failed} of ${results.length} passed`); process.exit(failed ? 1 : 0);
