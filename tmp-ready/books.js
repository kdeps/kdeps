const { chromium } = require('playwright');
(async () => {
  const out = process.argv[2];
  const b = await chromium.launch({ executablePath: '/usr/bin/google-chrome' });
  const p = await b.newPage({ viewport: { width: 1400, height: 1000 } });
  p.on('pageerror', e => console.log('PAGEERROR', e.message));
  p.on('dialog', d => { console.log('DIALOG', d.message()); d.accept('Ana'); });
  const show = async n => { await p.screenshot({ path: `${out}/books-${n}.png`, fullPage: true }); console.log(`== ${n}\n` + (await p.locator('body').innerText()).slice(0, 3500)); };
  await p.goto('http://127.0.0.1:17300/'); await p.click('#example');
  await p.waitForFunction(() => !document.querySelector('#example').disabled, null, { timeout: 600000 }); await p.waitForTimeout(3000); await show('import');
  for (const t of ['review', 'books', 'clients', 'rules', 'ask']) { await p.click(`[data-tab="${t}"]`); await p.waitForTimeout(2000); await show(t); }
  const api = async (path, body) => { const t = Date.now(); const r = await p.evaluate(async ([path, body]) => { const r = await fetch(path, body ? { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) } : {}); return r.status + ' ' + await r.text(); }, [path, body]); console.log(`\n$ ${path} ${JSON.stringify(body || '')} (${Math.round((Date.now() - t) / 1000)} s)\n${r.slice(0, 2500)}`); return JSON.parse(r.slice(4)); };
  await api('/api/v1/clients', { client: 'Harbor Bakery', email: 'mara@harborbakery.example', contact: 'Mara' });
  const q = await api('/api/v1/exceptions');
  const list = q.data.exceptions || q.data.transactions || q.data.lines || [];
  const id = (list[0] || {}).id || (list[0] || {}).transaction;
  await api('/api/v1/decisions', { transaction: id, decision: 'accept' });
  await api('/api/v1/decisions', { transaction: id, decision: 'ask', reviewer: 'Ana', note: 'What did you buy here?' });
  await api('/api/v1/questions', { client: 'Harbor Bakery', month: '2026-10' });
  for (const x of ['Which are the largest expenses of Harbor Bakery in October?', 'What waits for a review?']) await api('/api/v1/ask', { question: x });
  await b.close();
  const H = { Authorization: 'Bearer dev-token', 'Content-Type': 'application/json' }, D = 'http://127.0.0.1:17330/api/v1/';
  const dc = async (m, path, body) => { const r = await fetch(D + path, { method: m, headers: H, body: body && JSON.stringify(body) }); console.log(`\n$ docchase ${path}\n${(await r.text()).slice(0, 2000)}`); };
  await dc('GET', 'checklist'); await dc('POST', 'chase', {});
  await dc('POST', 'replies', { email: 'mara@harborbakery.example', text: 'Here is the receipt for it, it was office supplies.', files: ['receipt.pdf'] });
  const r = await fetch('http://127.0.0.1:17300/api/v1/exceptions'); console.log('\nback in the queue: ' + (await r.text()).slice(0, 1500));
})().catch(e => { console.error('PAGE FAILED', e.message); process.exit(1); });
