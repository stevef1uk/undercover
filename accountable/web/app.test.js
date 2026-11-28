'use strict';

// Structural tests for app.js. Run with: node --test accountable/web/
const test = require('node:test');
const assert = require('node:assert');
const fs = require('fs');
const path = require('path');
const vm = require('vm');

const dir = __dirname;
const appSrc = fs.readFileSync(path.join(dir, 'app.js'), 'utf8');
const html = fs.readFileSync(path.join(dir, 'index.html'), 'utf8');

function htmlIds() {
  const ids = new Set();
  const re = /\sid="([^"]+)"/g;
  let m;
  while ((m = re.exec(html)) !== null) ids.add(m[1]);
  return ids;
}

test('app.js parses as valid JavaScript', () => {
  assert.doesNotThrow(() => new vm.Script(appSrc, { filename: 'app.js' }));
});

test('app.js uses strict mode inside an IIFE', () => {
  assert.match(appSrc, /'use strict'/);
  assert.match(appSrc, /\(function \(\) \{/);
});

test('every $("id") lookup in app.js exists in index.html', () => {
  const ids = htmlIds();
  const re = /\$\('([^']+)'\)/g;
  const missing = new Set();
  let m;
  while ((m = re.exec(appSrc)) !== null) {
    if (!ids.has(m[1])) missing.add(m[1]);
  }
  assert.deepStrictEqual([...missing], [], 'ids not in index.html: ' + [...missing].join(', '));
});

test('app.js wires login, sign-out and theme toggle', () => {
  assert.match(appSrc, /login-form/);
  assert.match(appSrc, /signout-button/);
  assert.match(appSrc, /theme-toggle/);
});
