// Takes screenshot.png of each published example: it runs the example, then
// runs the commands of "## Try it" in its README, or uses its web page (after
// those commands, when it has both). What a picture shows is the real output.
//
// usage: node tools/example-screenshots/capture.mjs [NAME...]
// With no NAME it takes the pictures that are missing.
// Needs kdeps on PATH, playwright, and the network (models, web pages).
import { execFile, spawn } from 'node:child_process';
import { existsSync, mkdtempSync, readdirSync, readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { homedir, tmpdir } from 'node:os';
import path from 'node:path';
import { promisify } from 'node:util';

const { chromium } = createRequire(import.meta.url)('playwright');
const examples = path.resolve(import.meta.dirname, '../../examples');
const READY_MS = 180_000;
// Not the sync version: kdeps and its model server write to pipes that this
// process must keep reading, or they stop.
const run = promisify(execFile);
const REPLY_MS = 360_000; // the first reply also downloads the model

const published = () =>
  [...readFileSync(path.resolve(examples, '../pkg/registry/publish/examples.go'), 'utf8').matchAll(/^\s+"([a-z0-9-]+)",$/gm)].map((m) => m[1]);

// section is the text under a heading of a README.
const section = (readme, heading) => readme.split(/^## /m).find((s) => s.startsWith(heading + '\n')) ?? '';

// commands are the commands of the first shell block of text: a blank line
// parts two of them.
const commands = (text) => (/```bash\n([\s\S]*?)\n```/.exec(text)?.[1] ?? '').split(/\n\n+/).filter(Boolean);

const escape = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;');

// modelLogs is the end of the log of each model server.
function modelLogs() {
  const dir = path.join(homedir(), '.kdeps/models');
  const logs = existsSync(dir) ? readdirSync(dir).filter((f) => f.endsWith('.server.log')) : [];
  return logs.map((f) => `-- ${f}\n${readFileSync(path.join(dir, f), 'utf8').split('\n').slice(-80).join('\n')}`).join('\n');
}

function start(dir) {
  // In an empty folder: this checkout has a docs/ folder, and ask-documents reads docs/.
  const cwd = mkdtempSync(path.join(tmpdir(), 'example-'));
  const child = spawn('kdeps', ['run', dir, '--dev'], { cwd, stdio: ['ignore', 'pipe', 'pipe'], detached: true });
  let log = '';
  const ready = new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error('not ready:\n' + log)), READY_MS);
    const read = (chunk) => {
      log += chunk;
      if (/^Server ready!/m.test(log)) {
        clearTimeout(timer);
        setTimeout(resolve, 1000);
      }
    };
    child.stdout.on('data', read);
    child.stderr.on('data', read);
    child.on('exit', (code) => reject(new Error(`kdeps stopped (${code}):\n${log}`)));
  });
  const stop = () =>
    new Promise((resolve) => {
      child.removeAllListeners('exit');
      child.on('exit', resolve);
      process.kill(-child.pid, 'SIGTERM');
    });
  return { ready, stop, log: () => log };
}

async function terminal(browser, title, cmds, cwd, file) {
  const parts = [];
  for (const cmd of cmds) {
    const { stdout: out } = await run('bash', ['-c', cmd], { cwd, timeout: REPLY_MS });
    console.log(`$ ${cmd}\n${out}`);
    if (/"success":\s*false/.test(out)) throw new Error('the request failed: ' + out);
    if (/N\/A has/.test(out)) throw new Error('GitHub gave no star count');
    parts.push(`<b>$</b> <i>${escape(cmd)}</i>\n${escape(out.trim())}`.trimEnd());
  }
  const page = await browser.newPage({ viewport: { width: 960, height: 200 }, deviceScaleFactor: 2 });
  await page.setContent(`<style>
    body{margin:0;background:#0b0f14;color:#c9d1d9;font:15px/1.5 "DejaVu Sans Mono",monospace}
    header{padding:10px 18px;background:#161b22;color:#8b949e}
    pre{margin:0;padding:18px;font:inherit;white-space:pre-wrap;overflow-wrap:anywhere}
    b{color:#22d3ee} i{color:#fff;font-style:normal}
  </style><header>${escape(title)}</header><pre>${parts.join('\n\n')}</pre>`);
  await page.screenshot({ path: file, fullPage: true });
  await page.close();
}

async function webPage(browser, url, file) {
  const page = await browser.newPage({ viewport: { width: 1200, height: 750 }, deviceScaleFactor: 2 });
  await page.goto(url);
  if (await page.locator('#result').count()) await sendForm(page);
  else await sendChat(page);
  await page.screenshot({ path: file });
  await page.close();
}

// sendForm sends each form of a page, in order, as the page opens: its fields
// hold an example. The button of a form is disabled until its answer is there.
// The page sets data-state of #result to done, or to error.
async function sendForm(page) {
  for (const button of await page.$$('form button')) {
    await button.click();
    await button.waitForElementState('enabled', { timeout: REPLY_MS });
  }
  const result = page.locator('#result:not([data-state="busy"])');
  await result.waitFor({ timeout: REPLY_MS });
  const text = await result.innerText();
  console.log(text);
  if ((await result.getAttribute('data-state')) !== 'done') throw new Error('the page shows an error: ' + text);
  // A player shows the length of its sound once the sound is loaded.
  await page.waitForFunction(() => [...document.querySelectorAll('audio')].every((a) => a.duration > 0));
  await page.waitForTimeout(2000);
}

async function sendChat(page) {
  await page.fill('#message-input', 'Give me three ideas for a rainy Sunday.');
  await page.press('#message-input', 'Enter');
  const reply = page.locator('#messages .message.assistant').last();
  await reply.waitFor({ timeout: REPLY_MS });
  // The dots leave when the first words come; the reply is complete when it stops growing.
  await page.locator('#loading-message').waitFor({ state: 'detached', timeout: REPLY_MS });
  let text = '';
  for (let now = await reply.innerText(); now !== text || !now.trim(); now = await reply.innerText()) {
    text = now;
    await page.waitForTimeout(5000);
  }
  console.log(text);
}

async function capture(browser, name) {
  const dir = path.join(examples, name);
  const readme = readFileSync(path.join(dir, 'README.md'), 'utf8');
  const file = path.join(dir, 'screenshot.png');
  const title = /^# (.+)$/m.exec(readme)[1];
  const tryIt = commands(section(readme, 'Try it'));
  const url = /^Then open (http:\/\/localhost:\d+)/m.exec(section(readme, 'Run'))?.[1];
  if (!tryIt.length && !url) {
    await terminal(browser, title, commands(section(readme, 'Test')), path.dirname(examples), file);
    return;
  }
  const server = start(dir);
  try {
    await server.ready;
    if (url) {
      for (const cmd of tryIt) await run('bash', ['-c', cmd]);
      await webPage(browser, url, file);
    } else await terminal(browser, title, tryIt, mkdtempSync(path.join(tmpdir(), 'example-')), file);
  } catch (err) {
    err.message += '\n' + server.log() + '\n' + modelLogs();
    throw err;
  } finally {
    await server.stop();
  }
}

const names = process.argv.length > 2 ? process.argv.slice(2) : published().filter((name) => !existsSync(path.join(examples, name, 'screenshot.png')));
const browser = await chromium.launch(process.env.CHROME ? { executablePath: process.env.CHROME } : {});
let failed = 0;
for (const name of names) {
  console.log(`== ${name}`);
  try {
    await capture(browser, name);
  } catch (err) {
    failed++;
    console.error(`${name}: ${err.message}`);
  }
}
await browser.close();
process.exit(failed ? 1 : 0);
