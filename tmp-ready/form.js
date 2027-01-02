// Use the page of an example: each form as it opens, then with other input.
const { chromium } = require('playwright');
(async () => {
  const [url, out, ...more] = process.argv.slice(2);
  const b = await chromium.launch({ executablePath: process.env.CHROME || '/usr/bin/google-chrome' });
  const p = await b.newPage({ viewport: { width: 1200, height: 900 } });
  p.on('console', m => m.type() === 'error' && console.log('CONSOLE', m.text()));
  p.on('pageerror', e => console.log('PAGEERROR', e.message));
  await p.goto(url);
  const secs = t0 => ((Date.now() - t0) / 1000).toFixed(0);
  if (await p.locator('#message-input').count()) {
    let n = 0;
    for (const q of ['Give me three ideas for a rainy Sunday.', 'Tell me more about the second one.', 'What was my first question?']) {
      const t0 = Date.now();
      await p.fill('#message-input', q);
      await p.press('#message-input', 'Enter');
      await p.waitForTimeout(2000);
      await p.locator('#loading-message').waitFor({ state: 'detached', timeout: 900000 });
      const last = p.locator('#messages .message.assistant').last();
      let t = '';
      for (let now = await last.innerText(); now !== t || !now.trim(); now = await last.innerText()) {
        t = now;
        await p.waitForTimeout(5000);
      }
      console.log(`Q: ${q}\nA (${secs(t0)} s): ${t}\n`);
      await p.screenshot({ path: `${out}/chat-${n++}.png` });
    }
  } else {
    const round = async tag => {
      for (const btn of await p.$$('form button')) {
        const t0 = Date.now();
        await btn.click();
        await p.waitForTimeout(300);
        await btn.waitForElementState('enabled', { timeout: 1200000 });
        console.log(`-- ${tag}: ${secs(t0)} s`);
      }
      const r = p.locator('#result');
      console.log(`state=${await r.getAttribute('data-state')}\n${await r.innerText()}\n`);
      await p.screenshot({ path: `${out}/form-${tag}.png`, fullPage: true });
    };
    await round('first');
    let k = 0;
    for (const m of more) {
      const at = m.indexOf('=');
      await p.fill(m.slice(0, at), m.slice(at + 1));
      console.log('FILL', m);
      await round('more' + k++);
    }
  }
  await b.close();
})().catch(e => { console.error('PAGE FAILED', e.message); process.exit(1); });
