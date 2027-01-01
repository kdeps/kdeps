// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0
//
// Checks the script of a page that kdeps add page made: it compiles, and the
// function requestOf makes the right request for a form with a file, with JSON,
// and with values in the address. Usage: node form_page_script.js PAGE
const assert = require('assert');
const fs = require('fs');

const page = fs.readFileSync(process.argv[2], 'utf8');
const script = page.split('<script>')[1].split('</script>')[0];
new Function(script); // a mistake in the syntax throws
const source = script.slice(script.indexOf('function requestOf'), script.indexOf('// --- The answer'));
const localStorage = { getItem: () => 'tok' };
const requestOf = new Function('localStorage', 'tokenKey', `${source}; return requestOf;`)(localStorage, 'k');
const field = (name, kind, more) => ({ name, kind, ...more });

let [address, options] = requestOf({ method: 'POST', path: '/claim', fields: [field('f', 'file'), field('tags', 'list')] },
  [[field('f', 'file'), [new Blob(['x'])]], [field('tags', 'list'), ['a', 'b']]]);
assert.strictEqual(address, '/claim');
assert.strictEqual(options.headers.Authorization, 'Bearer tok');
assert.deepStrictEqual(options.body.getAll('tags'), ['a', 'b']);
assert.ok(options.body.get('f') instanceof Blob);
assert.strictEqual(options.headers['Content-Type'], undefined);

[address, options] = requestOf({ method: 'PUT', path: '/c/:id', public: true, fields: [] },
  [[field('id', 'text', { inPath: true }), 'a b'], [field('n', 'number'), 2]]);
assert.strictEqual(address, '/c/a%20b');
assert.strictEqual(options.headers.Authorization, undefined);
assert.strictEqual(options.body, '{"n":2}');

[address, options] = requestOf({ method: 'GET', path: '/c', fields: [] }, [[field('q', 'text'), 'a&b']]);
assert.strictEqual(address, '/c?q=a%26b');
assert.strictEqual(options.body, undefined);
