// node check.js ENGINE DIST OUT : the same look at the built site in chromium, webkit or firefox.
const pw = require('playwright'); const http = require('http'), fs = require('fs'), path = require('path');
const [engine, dist, out] = process.argv.slice(2); fs.mkdirSync(out, { recursive: true });
const types = { html:'text/html; charset=utf-8', js:'text/javascript', css:'text/css', webp:'image/webp', png:'image/png', svg:'image/svg+xml', woff2:'font/woff2', mp4:'video/mp4', webm:'video/webm', json:'application/json' };
// Small server: clean URLs and byte ranges (Safari plays no video without them).
const server = http.createServer((q, r) => { let p = path.join(dist, decodeURIComponent(q.url.split('?')[0])); if (p.endsWith('/')) p += 'index.html'; if (!fs.existsSync(p) || fs.statSync(p).isDirectory()) p += '.html'; if (!fs.existsSync(p)) { r.writeHead(404); return r.end(); }
  const b = fs.readFileSync(p), h = { 'content-type': types[p.split('.').pop()] || 'application/octet-stream', 'accept-ranges': 'bytes' }; const m = /bytes=(\d+)-(\d*)/.exec(q.headers.range || '');
  if (m) { const s = +m[1], e = m[2] ? Math.min(+m[2], b.length - 1) : b.length - 1; r.writeHead(206, { ...h, 'content-range': `bytes ${s}-${e}/${b.length}`, 'content-length': e - s + 1 }); return r.end(b.subarray(s, e + 1)); } r.writeHead(200, h); r.end(b); });
const walk = d => fs.readdirSync(d, { withFileTypes: true }).flatMap(f => f.isDirectory() ? walk(path.join(d, f.name)) : f.name.endsWith('.html') && fs.statSync(path.join(d, f.name)).size > 3000 ? [path.join(d, f.name)] : []);
(async () => {
  await new Promise(r => server.listen(0, r)); const base = 'http://localhost:' + server.address().port;
  const b = await pw[engine].launch(); console.log(engine, b.version());
  const phone = engine === 'firefox' ? { viewport: { width: 390, height: 844 }, hasTouch: true } : { ...pw.devices['iPhone 15'], viewport: { width: 390, height: 844 }, defaultBrowserType: undefined };
  const desk = { viewport: { width: 1280, height: 900 } };
  const open = async (o, theme, u) => { const c = await b.newContext(o); await c.addInitScript(t => { localStorage.setItem('vitepress-theme-appearance', t); }, theme); const p = await c.newPage(); p.setDefaultTimeout(8000); p.on('pageerror', e => console.log('PAGEERROR', u, String(e).slice(0, 150))); await p.goto(base + u); await p.waitForTimeout(600); const g = p.getByText('Got it'); if (await g.count()) await g.first().click().catch(() => {}); return p; };
  const t = async (n, f) => { try { console.log(n, '=>', JSON.stringify(await f())); } catch (e) { console.log(n, 'FAILED', String(e).split('\n')[0].slice(0, 200)); } };
  const shot = (p, n) => p.screenshot({ path: path.join(out, `${n}.png`) });
  // 1. every page: wider than the screen, or a table that scrolls
  const pages = walk(dist).map(p => '/' + path.relative(dist, p).replace(/index\.html$/, '').replace(/\.html$/, ''));
  for (const [n, o] of [['phone', phone], ['desktop', desk]]) { const list = [...pages]; let wide = [], tables = 0, done = 0; const c = await b.newContext(o);
    await Promise.all([...Array(5)].map(async () => { const p = await c.newPage(); let u; while ((u = list.shift())) { try { await p.goto(base + u, { waitUntil: 'domcontentloaded' }); await p.waitForTimeout(120); const r = await p.evaluate(() => [document.documentElement.scrollWidth - innerWidth, [...document.querySelectorAll('.vp-doc table')].filter(t => t.scrollWidth > t.parentElement.clientWidth + 2).length]); if (r[0] > 2) wide.push(u + ':' + r[0]); tables += r[1]; done++; } catch (e) { console.log('ERR', u, String(e).slice(0, 80)); } } }));
    console.log(n, 'pages', done, 'wide', JSON.stringify(wide), 'scrolling tables', tables); await c.close(); }
  // 2. use it
  const P = await open(phone, 'light', '/workflow/quickstart');
  await t('copy button on a phone', () => P.locator('.vp-doc button.copy:visible').first().evaluate(e => [getComputedStyle(e).opacity, Math.round(e.getBoundingClientRect().width)]));
  await t('line numbers on a phone', () => P.locator('.line-numbers-wrapper:visible').count());
  await t('tap a code tab', async () => { const g = P.locator('.vp-code-group').first(); await g.scrollIntoViewIfNeeded(); await g.locator('label').last().click(); await P.waitForTimeout(200); await shot(P, 'phone-tabs'); return (await g.locator('div[class*=language-]:visible').innerText()).slice(0, 60); });
  await t('tap copy', async () => { await P.locator('.vp-doc button.copy:visible').first().click(); await P.waitForTimeout(150); return P.locator('.vp-doc button.copied').count(); });
  await t('menu', async () => { await P.locator('.VPLocalNav .menu').click(); await P.waitForTimeout(500); await shot(P, 'phone-side'); await P.keyboard.press('Escape'); await P.mouse.click(380, 600); return 'ok'; });
  const N = await open(phone, 'dark', '/workflow/quickstart');
  await t('hamburger', async () => { await N.locator('.VPNavBarHamburger').click(); await N.waitForTimeout(500); await shot(N, 'phone-nav'); return 'ok'; });
  const S = await open(phone, 'light', '/workflow/quickstart');
  await t('search', async () => { await S.locator('.VPNavBarSearch button').first().click(); await S.waitForSelector('.VPLocalSearchBox input'); await S.waitForTimeout(300); const hint = await S.locator('.VPLocalSearchBox .results').evaluate(e => getComputedStyle(e, '::before').content); const fs_ = await S.locator('.VPLocalSearchBox input').evaluate(e => getComputedStyle(e).fontSize); await S.keyboard.type('telegram bot'); await S.waitForSelector('.VPLocalSearchBox .result'); await S.waitForTimeout(700); await shot(S, 'phone-search'); return [hint, 'font', fs_, await S.locator('.VPLocalSearchBox .result').count()]; });
  for (const th of ['light', 'dark']) for (const [k, o] of [['phone', phone], ['desk', desk]]) { const H = await open(o, th, '/');
    await shot(H, `${k}-home-${th}`);
    if (th === 'light') await t(`${k} recording plays`, async () => { const v = H.locator('video').first(); await v.scrollIntoViewIfNeeded(); await H.waitForTimeout(2500); await shot(H, `${k}-cast`); return v.evaluate(v => [v.paused, v.currentTime > 0, v.currentSrc.split('/').pop(), v.error && v.error.message]); });
    const C = H.locator('.table-wrap').first(); await t(`${k} compare ${th}`, async () => { await C.scrollIntoViewIfNeeded(); await H.waitForTimeout(900); await shot(H, `${k}-compare-${th}`); return 'ok'; });
    await H.goto(base + '/reference/key-list'); await H.waitForTimeout(400); await H.locator('.vp-doc table').first().evaluate(e => scrollTo(0, e.getBoundingClientRect().top + scrollY - 130)); await shot(H, `${k}-table-${th}`);
    await H.goto(base + '/workflow/quickstart'); await H.waitForTimeout(400); await H.locator('.vp-code-group').nth(1).evaluate(e => scrollTo(0, e.getBoundingClientRect().top + scrollY - 300)); await H.waitForTimeout(300); await shot(H, `${k}-code-${th}`); }
  const D = await open(desk, 'light', '/workflow/quickstart');
  await t('mega menu, Escape', async () => { const m = D.locator('.mega-nav button').nth(1); await m.click(); await D.waitForTimeout(300); await shot(D, 'desk-mega'); const a = await m.getAttribute('aria-expanded'); await D.keyboard.press('Escape'); await D.waitForTimeout(200); return [a, await m.getAttribute('aria-expanded'), await m.evaluate(e => document.activeElement === e)]; });
  await t('outline at 1280', () => D.locator('.VPDocAsideOutline').isVisible());
  await t('copy in search', () => S.locator('.VPLocalSearchBox button.copy:visible').count());
  await t('Control+K search', async () => { await D.keyboard.press(process.platform === 'darwin' ? 'Meta+k' : 'Control+k'); await D.waitForSelector('.VPLocalSearchBox input', { timeout: 4000 }); return 'ok'; });
  // One small picture of all screenshots, in the log: artifacts cannot be read everywhere.
  const names = fs.readdirSync(out).filter(f => f.endsWith('.png'));
  for (const k of ['phone', 'desk']) { const pg = await b.newPage({ viewport: { width: 1500, height: 800 } });
    await pg.setContent('<body style="margin:0;background:red;display:flex;flex-wrap:wrap;gap:6px">' + names.filter(f => f.startsWith(k)).map(f => `<img width="${k === 'phone' ? 290 : 740}" src="data:image/png;base64,${fs.readFileSync(path.join(out, f)).toString('base64')}">`).join('')); await pg.waitForTimeout(800);
    const j = await pg.screenshot({ fullPage: true, type: 'jpeg', quality: 55 }); console.log('SHEET', k, names.filter(f => f.startsWith(k)).join(' ')); for (const l of j.toString('base64').match(/.{1,4000}/g)) console.log('B64' + k + ':' + l); await pg.close(); }
  await b.close(); server.close();
})().catch(e => { console.log('CRASH', e); process.exit(1); });
