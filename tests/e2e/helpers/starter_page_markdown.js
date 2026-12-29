// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0
//
// Runs renderMarkdown of the page of a new project (the part between
// "markdown:start" and "markdown:end") with a small page of its own, and
// checks what it makes. Usage: node starter_page_markdown.js PAGE
const fs = require('fs');

const page = fs.readFileSync(process.argv[2], 'utf8');
const source = page.split('// markdown:start')[1].split('// markdown:end')[0];

// The only calls that renderMarkdown may use. innerHTML and the like are not
// here, so a use of them fails the test.
class Node {
  constructor(name) { this.name = name; this.children = []; this.attributes = {}; this.nodeType = 1; this.text = ''; }
  appendChild(child) { this.children.push(child); return child; }
  setAttribute(key, value) { this.attributes[key] = String(value); }
  set textContent(value) { this.children = [{ nodeType: 3, text: String(value) }]; }
  get lastChild() { return this.children[this.children.length - 1]; }
}
const made = [];
const document = {
  baseURI: 'http://127.0.0.1:16395/',
  createElement(name) { const node = new Node(name); made.push(node); return node; },
  createTextNode(text) { return { nodeType: 3, text: String(text) }; },
};
const escapeText = (text) => text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
function html(node) {
  if (node.nodeType === 3) return escapeText(node.text);
  const attributes = Object.entries(node.attributes).map(([key, value]) => ` ${key}="${value.replace(/"/g, '&quot;')}"`).join('');
  const inner = node.children.map(html).join('');
  return ['hr', 'br', 'input'].includes(node.name) ? `<${node.name}${attributes}>` : `<${node.name}${attributes}>${inner}</${node.name}>`;
}
const renderMarkdown = new Function('document', `${source}; return renderMarkdown;`)(document);
function render(text) {
  made.length = 0;
  const box = new Node('div');
  renderMarkdown(text, box);
  return box.children.map(html).join('');
}

let failed = 0;
function check(name, text, want) {
  const got = render(text);
  if (got === want) return;
  failed++;
  console.log(`FAIL ${name}\n  want: ${want}\n  got:  ${got}`);
}
const link = (address, label) => `<a href="${address}" target="_blank" rel="noopener noreferrer">${label}</a>`;

check('heading and paragraph', '# Sales\n\nAll **good** and *well*,\nwith `code` and ~~old~~.',
  '<h1>Sales</h1><p>All <strong>good</strong> and <em>well</em>,<br>with <code>code</code> and <del>old</del>.</p>');
check('plain text keeps its lines', 'Hello!\nHow can I help?', '<p>Hello!<br>How can I help?</p>');
check('names and sums are not italic', 'snake_case_name and 5 * 3 * 2 and \\*stars\\*', '<p>snake_case_name and 5 * 3 * 2 and *stars*</p>');
check('table', '| Model | Price |\n|---|--:|\n| City \\| Town | **499** |\n| Road | 899 | more |\n| Hill |',
  '<table><thead><tr><th>Model</th><th>Price</th></tr></thead><tbody><tr><td>City | Town</td><td><strong>499</strong></td></tr>' +
  '<tr><td>Road</td><td>899</td></tr><tr><td>Hill</td><td></td></tr></tbody></table>');
check('lists', '1. First\n2. Second\n   - in *one*\n   - in two\n\n   More.\n3. Third\n\n- [x] done\n- [ ] open',
  '<ol><li>First</li><li><p>Second</p><ul><li>in <em>one</em></li><li>in two</li></ul><p>More.</p></li><li>Third</li></ol>' +
  '<ul><li><input type="checkbox" disabled="" checked=""> done</li><li><input type="checkbox" disabled=""> open</li></ul>');
check('a list that starts at 3', '3) three\n4) four', '<ol start="3"><li>three</li><li>four</li></ol>');
check('quote, code and line', '> said **so**\n> twice\n\n```python\nprint("<b>hi</b>")\n\n# no heading\n```\n\n---',
  '<blockquote><p>said <strong>so</strong><br>twice</p></blockquote><pre><code>print("&lt;b&gt;hi&lt;/b&gt;")\n\n# no heading</code></pre><hr>');
check('code with no end', '```\nopen', '<pre><code>open</code></pre>');
check('links', 'See [the docs](https://kdeps.com/docs "Docs"), https://kdeps.com/a. or [mail](mailto:a@b.co) or [here](/health).',
  `<p>See ${link('https://kdeps.com/docs', 'the docs')}, ${link('https://kdeps.com/a', 'https://kdeps.com/a')}. or ` +
  `${link('mailto:a@b.co', 'mail')} or ${link('http://127.0.0.1:16395/health', 'here')}.</p>`);

// What a model must not be able to do.
check('HTML in the answer is text', '<script>alert(1)</script>\n<img src=x onerror=alert(1)>\n<iframe srcdoc="<script>alert(1)</script>"></iframe>',
  '<p>&lt;script&gt;alert(1)&lt;/script&gt;<br>&lt;img src=x onerror=alert(1)&gt;<br>&lt;iframe srcdoc="&lt;script&gt;alert(1)&lt;/script&gt;"&gt;&lt;/iframe&gt;</p>');
check('a picture is a link, not loaded', '![a cat](https://example.com/cat.png?q=1)', `<p>${link('https://example.com/cat.png?q=1', 'a cat')}</p>`);
check('a link that would run code is text', '[a](javascript:alert) [b](JaVaScRiPt:alert) [c](vbscript:x) [d](data:text/html;base64,PHNjcmlwdD4=) [e](file:///etc/passwd)',
  '<p>a b c d e</p>');
check('an attribute cannot be closed', '[x](https://a.example/"onmouseover="alert(1))', '<p>[x](<a href="https://a.example/" target="_blank" rel="noopener noreferrer">https://a.example/</a>"onmouseover="alert(1))</p>');

// Every element of every case above, and of a text with each mark in it, has
// a name and attributes from these lists only.
const names = new Set(['h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'p', 'br', 'strong', 'em', 'del', 'code', 'pre', 'a', 'ul', 'ol', 'li', 'input',
  'blockquote', 'hr', 'table', 'thead', 'tbody', 'tr', 'th', 'td']);
const attributes = new Set(['href', 'target', 'rel', 'start', 'type', 'disabled', 'checked']);
const hostile = ['<script>', '![x](javascript:alert(1))', '[x](javascript://%0aalert(1))', '<a href="javascript:alert(1)">x</a>', '| a |\n|---|\n| <img src=x> |',
  '- <svg onload=alert(1)>', '> <object data="x">', '# <style>*{}</style>', '1. [x](  javascript:alert(1)  )', '[x](<javascript:alert(1)>)',
  '**<embed src=x>**', '`<link rel=stylesheet href=x>`', '[![x](https://a.example/p.png)](https://a.example)', 'https://a.example/"><script>alert(1)</script>'];
for (const text of hostile) {
  render(text);
  for (const node of made) {
    if (!names.has(node.name)) { failed++; console.log(`FAIL element <${node.name}> from: ${text}`); }
    for (const [key, value] of Object.entries(node.attributes)) {
      if (!attributes.has(key)) { failed++; console.log(`FAIL attribute ${key} from: ${text}`); }
      if (key === 'href' && !/^(https?:|mailto:)/.test(value)) { failed++; console.log(`FAIL href ${value} from: ${text}`); }
    }
  }
}
// A long line of marks still ends soon.
const start = Date.now();
render(`${'**a_`[~'.repeat(5000)}\n${'| '.repeat(5000)}\n${'- '.repeat(3000)}`);
if (Date.now() - start > 5000) { failed++; console.log(`FAIL a long line took ${Date.now() - start} ms`); }

if (failed) process.exit(1);
console.log('ok');
