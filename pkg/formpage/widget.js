// Made by: kdeps add widget. A chat button for any website. Put this line on a
// page, with the address of your agent, before </body>:
//   <script src="https://agent.example.com/chat.js" defer></script>
// Change what you like in the settings: the words, the color, the questions.
// When your workflow changes, run the command again: it writes only "route".
(() => {
  const settings = /* kdeps-widget:start */{{settings}}/* kdeps-widget:end */;
  const words = settings.words;
  const route = settings.route;

  const script = document.currentScript;
  const warn = (text) => console.warn(`kdeps chat: ${text}`);
  if (window.kdepsChat) return;
  window.kdepsChat = true;

  // The agent is at the address that this file came from, or at "server".
  const source = script && script.src ? script.src.split(/[?#]/)[0] : '';
  const server = (settings.server || (source.endsWith(settings.file) ? source.slice(0, -settings.file.length) : source && new URL(source).origin)).replace(/\/+$/, '');
  if (!server) return warn('set "server" in this file to the address of your agent');

  // One file can serve more pages: data-title="Shop" on the script tag.
  const own = (script && script.dataset) || {};
  const color = [own.color, settings.color].find((c) => /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.test(c || '')) || '#0b7285';
  const side = (own.side || settings.side) === 'left' ? 'left' : 'right';
  const title = own.title || settings.title;
  const greeting = own.greeting || settings.greeting;

  // make adds an element to parent. Text goes in as text, never as HTML.
  function make(parent, name, attributes = {}, text) {
    const element = document.createElement(name);
    for (const [key, value] of Object.entries(attributes)) {
      if (value !== undefined && value !== null && value !== false) element.setAttribute(key, value === true ? '' : value);
    }
    if (text !== undefined) element.textContent = text;
    parent.appendChild(element);
    return element;
  }

  {{markdown}}

  // --- The conversation --------------------------------------------------

  // It stays in this tab of the browser, also on the next page of the site.
  const storeKey = `kdeps-chat ${server}${route.path}`;
  const newID = () => [...crypto.getRandomValues(new Uint8Array(16))].map((b) => b.toString(16).padStart(2, '0')).join('');
  let talk = { id: newID(), open: false, log: [] };
  try { talk = { ...talk, ...JSON.parse(sessionStorage.getItem(storeKey) || '{}') }; } catch { /* the browser keeps nothing */ }
  function keep() {
    talk.log = talk.log.slice(-60);
    try { sessionStorage.setItem(storeKey, JSON.stringify(talk)); } catch { /* the browser keeps nothing */ }
  }

  // --- The request -------------------------------------------------------

  const isObject = (value) => value !== null && typeof value === 'object' && !Array.isArray(value);
  const answerNames = ['answer', 'message', 'reply', 'text', 'summary', 'result'];

  // answerText is the text of an answer: {"data": {"answer": "Hi"}} is "Hi".
  function answerText(body) {
    let data = isObject(body) && 'data' in body ? body.data : body;
    if (isObject(data)) {
      const names = Object.keys(data);
      const name = names.length === 1 ? names[0] : answerNames.find((n) => typeof data[n] === 'string');
      if (name) data = data[name];
    }
    if (data === null || data === undefined) return '';
    return typeof data === 'object' ? `\`\`\`\n${JSON.stringify(data, null, 2)}\n\`\`\`` : String(data);
  }

  // failure is an error with the words for a visitor. The cause is for the
  // owner of the site, in the console.
  function failure(status, body, wait) {
    const wrong = body?.error?.details?.errors?.map((e) => e.message).filter(Boolean).join(' ');
    warn(`${route.method} ${route.path} answered ${status}: ${body?.error?.message || 'no reason'}`);
    if (status === 401) warn('set public: true for this route in workflow.yaml, or run kdeps add widget again');
    if (status === 429 || status === 503) return new Error(wait ? `${words.busy} ${words.busyWait.replace('{seconds}', wait)}` : words.busy);
    return new Error((status === 400 || status === 422) && (wrong || body?.error?.message) || words.failed);
  }

  async function checked(response) {
    if (response.ok) return response;
    throw failure(response.status, await response.json().catch(() => null), response.headers.get('Retry-After'));
  }

  // finish waits for a run of a route with background: true.
  async function finish(started, headers, signal) {
    const address = new URL((await started.json()).status, `${server}/`).href;
    const stop = () => fetch(`${address}/cancel`, { method: 'POST', headers });
    signal.addEventListener('abort', stop, { once: true });
    for (;;) {
      const run = await (await checked(await fetch(`${address}?wait=5s`, { headers, signal }))).json();
      if (!['queued', 'running', 'waiting'].includes(run.state)) break;
    }
    signal.removeEventListener('abort', stop);
    return checked(await fetch(`${address}/result`, { headers, signal }));
  }

  // readStream reads the words while the model writes them. The last event has
  // the full answer.
  async function readStream(response, onText) {
    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    let rest = '';
    let text = '';
    for (;;) {
      const { done, value } = await reader.read();
      if (done) throw new TypeError('the answer stopped');
      rest += decoder.decode(value, { stream: true });
      const parts = rest.split('\n\n');
      rest = parts.pop();
      for (const part of parts) {
        const event = /^event: ?(.*)$/m.exec(part)?.[1];
        const data = JSON.parse(/^data: ?(.*)$/m.exec(part)?.[1] || 'null');
        if (event === 'text') onText(text += data.text || '');
        else if (event === 'restart') onText(text = '');
        else if (event === 'done') return { text: answerText(data) || text, rate: data?.meta?.feedback };
        else if (event === 'error') throw failure(500, data);
      }
    }
  }

  // ask sends one question, and gives the answer: its text, or a file, and the
  // address where a visitor can rate it (feedback: true in the workflow).
  async function ask(question, signal, onText) {
    const headers = { 'X-Session-Id': talk.id };
    let address = server + route.path;
    const options = { method: route.method, headers: { ...headers, Accept: 'text/event-stream, application/json' }, signal };
    if (['POST', 'PUT', 'PATCH'].includes(route.method)) {
      options.headers['Content-Type'] = 'application/json';
      options.body = JSON.stringify({ [route.field]: question });
    } else address += `?${new URLSearchParams({ [route.field]: question })}`;

    let response = await checked(await fetch(address, options));
    const rate = response.headers.get('Kdeps-Feedback');
    if (response.status === 202 && route.background) response = await finish(response, headers, signal);
    const type = response.headers.get('Content-Type') || '';
    if (type.startsWith('text/event-stream')) return readStream(response, onText);
    if (type.includes('json')) return { text: answerText(await response.json()), rate };
    if (type.startsWith('text/plain') || type.startsWith('text/markdown')) return { text: await response.text(), rate };
    return { file: await response.blob(), rate };
  }

  // --- The button and the window -------------------------------------------

  const style = `
    :host { all: initial; }
    * { box-sizing: border-box; }
    [hidden] { display: none !important; }
    .all { --accent: ${color}; --on: {on}; --bg: #fff; --soft: #f0f2f5; --text: #1b2430; --muted: #5c6773; --line: #cfd6de; --bad: #b42318;
      position: fixed; z-index: 2147483000; bottom: 20px; ${side}: 20px; color: var(--text); font: 16px/1.5 system-ui, sans-serif; text-align: start; }
    @media (prefers-color-scheme: dark) { .all { --bg: #19212a; --soft: #26313c; --text: #e6ebf0; --muted: #9aa7b4; --line: #35414e; --bad: #ff9c92; } }
    button { font: inherit; cursor: pointer; }
    :focus-visible { outline: 3px solid var(--accent); outline-offset: 2px; }
    .launch { display: grid; place-items: center; width: 60px; height: 60px; margin-${side === 'left' ? 'right' : 'left'}: auto; padding: 0; border: 2px solid var(--on); border-radius: 50%; background: var(--accent); color: var(--on); box-shadow: 0 4px 16px rgb(0 0 0 / .25); }
    .window { display: flex; flex-direction: column; width: 380px; height: min(600px, 100vh - 40px); border: 1px solid var(--line); border-radius: 14px; background: var(--bg); box-shadow: 0 8px 32px rgb(0 0 0 / .25); overflow: hidden; }
    header { display: flex; align-items: center; gap: 4px; padding: 10px 10px 10px 16px; background: var(--accent); color: var(--on); }
    h2 { flex: 1; margin: 0; font-size: 17px; line-height: 1.3; overflow-wrap: anywhere; }
    header button { padding: 6px 10px; border: 0; border-radius: 8px; background: none; color: inherit; font-size: 14px; }
    header button:hover { background: rgb(128 128 128 / .3); }
    header button:focus-visible { outline-color: var(--on); }
    .log { flex: 1; padding: 16px; overflow-y: auto; overscroll-behavior: contain; }
    .said { width: fit-content; max-width: 88%; margin: 0 0 12px; padding: 9px 13px; border-radius: 12px; background: var(--soft); overflow-wrap: anywhere; }
    .you { margin-inline-start: auto; background: var(--accent); color: var(--on); white-space: pre-wrap; }
    .error { border: 1px solid var(--bad); background: none; color: var(--bad); }
    .wait { color: var(--muted); }
    .said > :first-child { margin-top: 0; }
    .said > :last-child { margin-bottom: 0; }
    .said :is(p, ul, ol, pre, table, blockquote, h1, h2, h3, h4, h5, h6) { margin: 8px 0; }
    .said :is(h1, h2, h3, h4, h5, h6) { font-size: 16px; }
    .said :is(ul, ol) { padding-inline-start: 22px; }
    .said code { font: 14px/1.5 ui-monospace, monospace; }
    .said :is(pre, table) { display: block; overflow-x: auto; }
    .said table { border-collapse: collapse; }
    .said :is(th, td) { padding: 4px 8px; border: 1px solid var(--line); text-align: start; }
    .said blockquote { padding-inline-start: 12px; border-inline-start: 3px solid var(--line); }
    .said a { color: inherit; }
    .said img { max-width: 100%; }
    .choices, .rate { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin: 0 0 12px; }
    .rate { margin-top: -6px; color: var(--muted); font-size: 14px; }
    .choices button, .rate button { padding: 6px 12px; border: 1px solid var(--line); border-radius: 16px; background: var(--bg); color: var(--text); text-align: start; }
    .rate button { padding: 2px 10px; }
    form { display: flex; align-items: end; gap: 8px; padding: 10px; border-top: 1px solid var(--line); }
    textarea { flex: 1; min-width: 0; height: 44px; max-height: 120px; padding: 9px 12px; border: 1px solid var(--muted); border-radius: 10px; background: var(--bg); color: inherit; font: inherit; resize: none; }
    form button { height: 44px; padding: 0 16px; border: 0; border-radius: 10px; background: var(--accent); color: var(--on); font-weight: 600; }
    @media (max-width: 480px) { .opened { inset: 0; } .window { width: 100%; height: 100%; border: 0; border-radius: 0; } }
    @media print { .all { display: none; } }`;

  // onColor is black or white: the one that people can read on the color.
  function onColor(hex) {
    const long = hex.length === 4 ? hex.replace(/[0-9a-f]/gi, '$&$&') : hex;
    const [r, g, b] = [1, 3, 5].map((i) => parseInt(long.slice(i, i + 2), 16) / 255).map((c) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4));
    return 0.2126 * r + 0.7152 * g + 0.0722 * b > 0.179 ? '#000' : '#fff';
  }

  function start() {
    const host = make(document.body, 'div', { id: 'kdeps-chat' });
    const root = host.attachShadow({ mode: 'open' });
    // A style sheet made here also works on a site whose rules refuse <style>.
    const sheet = new CSSStyleSheet();
    sheet.replaceSync(style.replace('{on}', onColor(color)));
    root.adoptedStyleSheets = [sheet];

    const all = make(root, 'div', { class: 'all' });
    const launch = make(all, 'button', { class: 'launch', type: 'button', 'aria-label': words.open, title: words.open });
    const svg = launch.appendChild(document.createElementNS('http://www.w3.org/2000/svg', 'svg'));
    for (const [key, value] of Object.entries({ viewBox: '0 0 24 24', width: 28, height: 28, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linejoin': 'round', 'aria-hidden': 'true' })) svg.setAttribute(key, value);
    svg.appendChild(document.createElementNS('http://www.w3.org/2000/svg', 'path')).setAttribute('d', 'M4 4h16v12H10l-5 4v-4H4z');

    const box = make(all, 'section', { class: 'window', role: 'dialog', 'aria-label': title, hidden: true });
    const head = make(box, 'header');
    make(head, 'h2', {}, title);
    const fresh = make(head, 'button', { type: 'button' }, words.restart);
    const close = make(head, 'button', { type: 'button', 'aria-label': words.close, title: words.close }, '✕');
    const log = make(box, 'div', { class: 'log', role: 'log', tabindex: '0', 'aria-label': title });
    const form = make(box, 'form');
    const input = make(form, 'textarea', { rows: 1, 'aria-label': words.placeholder, placeholder: words.placeholder, maxlength: route.maxLength, enterkeyhint: 'send' });
    const send = make(form, 'button', {}, words.send);
    let running = null;

    const down = () => { log.scrollTop = log.scrollHeight; };

    // bubble shows one message. Only the answers are Markdown.
    function bubble(who, text) {
      const element = make(log, 'div', { class: `said ${who}`, dir: 'auto' });
      if (who === 'agent') showAnswer(element, text); else element.textContent = text;
      down();
      return element;
    }
    function showAnswer(element, text) {
      element.replaceChildren();
      if (/^data:image\/[a-z0-9.+-]+[;,]/i.test(text)) make(element, 'img', { src: text, alt: '' });
      else renderMarkdown(text, element);
    }

    function showFile(element, blob) {
      element.replaceChildren();
      const url = URL.createObjectURL(blob);
      if (blob.type.startsWith('image/')) make(element, 'img', { src: url, alt: '' });
      const ending = (blob.type.split(/[/;]/)[1] || 'bin').replace(/[^a-z0-9].*$/, '');
      make(make(element, 'p'), 'a', { href: url, download: `answer.${ending}` }, words.download);
    }

    function showRating(address) {
      const row = make(log, 'div', { class: 'rate', role: 'group', 'aria-label': words.rate });
      make(row, 'span', { title: words.rateNote }, words.rate);
      for (const [text, good] of [[words.yes, true], [words.no, false]]) {
        make(row, 'button', { type: 'button', title: words.rateNote }, text).addEventListener('click', async () => {
          const sent = await fetch(new URL(address, `${server}/`), {
            method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ good }),
          }).then((r) => r.ok, () => false);
          row.replaceChildren();
          log.focus({ preventScroll: true }); // the button that had it is gone
          make(row, 'span', { role: 'status' }, sent ? words.thanks : words.failed);
        });
      }
    }

    function showAll() {
      log.replaceChildren();
      if (greeting) bubble('agent', greeting);
      if (!talk.log.length && settings.questions?.length) {
        const row = make(log, 'div', { class: 'choices' });
        for (const question of settings.questions) {
          make(row, 'button', { type: 'button', dir: 'auto' }, question).addEventListener('click', () => say(question));
        }
      }
      for (const { who, text } of talk.log) bubble(who, text);
    }

    async function say(question) {
      if (running) return;
      if (log.querySelector('.choices')) {
        log.querySelector('.choices').remove();
        if (!root.activeElement) log.focus({ preventScroll: true });
      }
      bubble('you', question);
      talk.log.push({ who: 'you', text: question });
      keep();
      const element = make(log, 'div', { class: 'said wait', dir: 'auto' }, words.working);
      log.setAttribute('aria-busy', 'true'); // a screen reader reads the answer when it is complete
      down();
      const control = running = new AbortController();
      send.textContent = words.stop;
      let drawn = 0;
      const draw = (text) => {
        cancelAnimationFrame(drawn);
        drawn = requestAnimationFrame(() => {
          const atEnd = log.scrollHeight - log.scrollTop - log.clientHeight < 60;
          element.className = 'said agent';
          showAnswer(element, text);
          if (atEnd) down();
        });
      };
      try {
        const { text, file, rate } = await ask(question, control.signal, draw);
        cancelAnimationFrame(drawn);
        element.className = 'said agent';
        if (file) showFile(element, file);
        else {
          showAnswer(element, text || words.noText);
          talk.log.push({ who: 'agent', text: text || words.noText });
        }
        if (rate) showRating(rate);
      } catch (error) {
        cancelAnimationFrame(drawn);
        const stopped = control.signal.aborted;
        // fetch throws a TypeError when the browser gets no answer, or hides it.
        if (!stopped && error instanceof TypeError) {
          warn(`no answer from ${server}. Does the agent run? If so, let this site use it: kdeps add widget --site ${location.origin}`);
        }
        element.className = stopped ? 'said wait' : 'said error';
        element.textContent = stopped ? words.stopped : (error instanceof TypeError || error instanceof SyntaxError ? words.failed : error.message);
      }
      if (running === control) {
        running = null;
        send.textContent = words.send;
      }
      log.removeAttribute('aria-busy');
      keep();
      down();
    }

    function show(open, focus = true) {
      box.hidden = !open;
      launch.hidden = open;
      all.classList.toggle('opened', open);
      talk.open = open;
      keep();
      if (open) down();
      if (focus) (open ? input : launch).focus();
    }

    launch.addEventListener('click', () => show(true));
    close.addEventListener('click', () => show(false));
    fresh.addEventListener('click', () => {
      running?.abort();
      talk.id = newID();
      talk.log = [];
      keep();
      showAll();
      input.focus();
    });
    box.addEventListener('keydown', (event) => { if (event.key === 'Escape') show(false); });
    form.addEventListener('submit', (event) => {
      event.preventDefault();
      if (running) return running.abort();
      const question = input.value.trim();
      if (!question) return input.focus();
      input.value = '';
      say(question);
    });
    input.addEventListener('keydown', (event) => {
      event.stopPropagation(); // the shortcuts of the site
      if (event.key === 'Escape') show(false);
      if (event.key !== 'Enter' || event.shiftKey || event.isComposing) return;
      event.preventDefault();
      if (!running) form.requestSubmit();
    });
    // A link or a button of the site can open the chat: <a href="#kdeps-chat">
    document.addEventListener('click', (event) => {
      if (!event.target.closest?.('a[href$="#kdeps-chat"]')) return;
      event.preventDefault();
      show(true);
    });

    showAll();
    show(talk.open, false);
  }

  if (document.body) start(); else document.addEventListener('DOMContentLoaded', start);
})();
