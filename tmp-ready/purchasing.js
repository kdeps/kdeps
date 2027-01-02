const { chromium } = require('playwright');
(async () => {
  const out = process.argv[2];
  const b = await chromium.launch({ executablePath: '/usr/bin/google-chrome' });
  const p = await b.newPage({ viewport: { width: 1400, height: 1000 } });
  p.on('pageerror', e => console.log('PAGEERROR', e.message));
  await p.goto('http://127.0.0.1:17290/'); await p.click('#example'); await p.waitForTimeout(3000);
  for (const t of ['stock', 'offers', 'orders', 'audit']) { await p.click(`[data-tab="${t}"]`); await p.waitForTimeout(1000); if (t === 'orders') { await p.click('#draft'); await p.waitForTimeout(3000); } await p.screenshot({ path: `${out}/p-${t}.png`, fullPage: true }); console.log(`== ${t}\n` + (await p.locator('body').innerText()).slice(0, 2500)); }
  await b.close();
})().catch(e => { console.error('PAGE FAILED', e.message); process.exit(1); });
