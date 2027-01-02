// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0
//
// Runs the script of kdeps add widget with no browser: it finds the address of
// the agent from the script tag, asks a running agent, and reads the answer as
// a stream and as JSON. Usage: node widget_script.js SCRIPT AGENT_URL QUESTION
const assert = require('assert');
const fs = require('fs');

const [, , file, agent, question] = process.argv;
const source = fs.readFileSync(file, 'utf8');
new Function(source); // a mistake in the syntax throws
const end = source.indexOf('  // --- The button and the window');
const color = source.slice(source.indexOf('  function onColor'), source.indexOf('  function start()'));
assert.ok(end > 0);
const script = `${source.slice(0, end)}${color} return { ask, answerText, onColor, server, title }; })();`;
const load = (src, dataset = {}) => new Function('document', 'window', 'sessionStorage', `return ${script.slice(script.indexOf('(() =>'))}`)(
  { currentScript: { src, dataset } }, {}, { getItem: () => null, setItem() {} },
);

(async () => {
  const chat = load(`${agent}/chat.js?v=2`, { title: 'Mine' });
  assert.strictEqual(chat.server, agent);
  assert.strictEqual(chat.title, 'Mine');
  assert.strictEqual(load('https://x.example/agent/chat.js').server, 'https://x.example/agent');
  assert.strictEqual(chat.onColor('#fff'), '#000');
  assert.strictEqual(chat.onColor('#0b7285'), '#fff');
  assert.strictEqual(chat.answerText({ data: { model: 'm', answer: 'Hi' } }), 'Hi');
  assert.strictEqual(chat.answerText({ data: 'Hi' }), 'Hi');
  assert.match(chat.answerText({ data: { a: 1, b: 2 } }), /"a": 1/);

  const { text } = await chat.ask(question, undefined, () => {});
  assert.ok(text.includes(question), text);

  // A stream that comes in pieces, with a start that the model takes back.
  const bytes = new TextEncoder().encode('event: text\ndata: {"text":"No"}\n\nevent: restart\ndata: {}\n\n' +
    'event: text\ndata: {"text":"Yé"}\n\nevent: ping\ndata: {"text":""}\n\n' +
    'event: done\ndata: {"data":{"answer":"Yés"},"meta":{"feedback":"/f/1"}}\n\n');
  const real = globalThis.fetch;
  const pieces = () => new ReadableStream({ start(c) { for (let i = 0; i < bytes.length; i += 7) c.enqueue(bytes.slice(i, i + 7)); c.close(); } });
  globalThis.fetch = async (address, options) => {
    assert.match(options.headers['X-Session-Id'], /^[0-9a-f]{32}$/);
    return new Response(pieces(), { headers: { 'Content-Type': 'text/event-stream' } });
  };
  const seen = [];
  assert.deepStrictEqual(await chat.ask('x', undefined, (t) => seen.push(t)), { text: 'Yés', rate: '/f/1' });
  assert.deepStrictEqual(seen, ['No', '', 'Yé']);

  // Words for a visitor, not for the owner.
  console.warn = () => {};
  globalThis.fetch = async () => new Response('{}', { status: 429, headers: { 'Retry-After': '7' } });
  await assert.rejects(chat.ask('x'), /Try again in 7 seconds/);
  globalThis.fetch = async () => new Response('{"error":{"message":"secret"}}', { status: 500 });
  await assert.rejects(chat.ask('x'), /does not work at this moment/);
  globalThis.fetch = real;
})().catch((error) => { console.error(error); process.exit(1); });
