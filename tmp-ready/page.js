// Use the page that the packages share: each action, each example.
const { chromium } = require('playwright');
(async () => {
  const [url, out] = process.argv.slice(2);
  const b = await chromium.launch({ executablePath: process.env.CHROME || '/usr/bin/google-chrome' });
  const p = await b.newPage({ viewport: { width: 1300, height: 900 } });
  p.on('console', m => m.type() === 'error' && console.log('CONSOLE', m.text()));
  p.on('pageerror', e => console.log('PAGEERROR', e.message));
  await p.goto(url + '/#token=dev-token', { waitUntil: 'networkidle' });
  console.log('TITLE', await p.title());
  const ids = await p.$$eval('#nav button', x => x.map(n => n.dataset.id));
  let i = 0;
  for (const id of ids) {
    await p.click(`#nav button[data-id="${id}"]`);
    await p.waitForTimeout(800);
    const n = await p.locator('.examples button').count();
    for (let k = 0; k < Math.max(1, Math.min(3, n)); k++) {
      if (n) await p.locator('.examples button').nth(k).click();
      const t0 = Date.now();
      await p.evaluate(() => { document.getElementById('live').textContent = ''; });
      await p.locator('#runBtn').click({ timeout: 5000 }).catch(e => console.log('NO RUN', e.message));
      await p.waitForFunction(() => /ready|required|failed/.test(document.getElementById('live').textContent), null, { timeout: 1200000 }).catch(() => console.log('TIMEOUT'));
      const sent = await p.locator('#req').innerText();
      const res = await p.locator('#result').innerText();
      console.log(`\n== ${id} [${k}] ${((Date.now() - t0) / 1000).toFixed(0)} s | ${await p.locator('#live').textContent()} | ${await p.locator('#resStatus').textContent()}\n-- sent: ${sent.slice(-500)}\n-- shown: ${res.slice(0, 2500)}`);
      await p.screenshot({ path: `${out}/${String(i++).padStart(2, '0')}-${id}-${k}.png`, fullPage: true });
    }
  }
  await b.close();
})().catch(e => { console.error('PAGE FAILED', e.message); process.exit(1); });
