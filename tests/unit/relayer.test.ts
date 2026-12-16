import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import vm from 'node:vm';

// The site ships the relayer library as a prebuilt file (public/relayer.min.js).
// The library has its own test suite; these tests check the file we actually serve:
// that it starts on window, keeps what was queued, and does what the privacy page says
// (no network, no cookies, no storage).

const BUNDLE_PATH = new URL('../../public/relayer.min.js', import.meta.url);
const bundle = readFileSync(BUNDLE_PATH, 'utf8');

type Page = { ctx: vm.Context; run: (code: string) => unknown; calls: string[] };

// A fake page. Anything that talks to the network or stores data is trapped and recorded.
// Objects are created inside the context with `run`, like a real page would.
function page(opts: { layer?: string; name?: string; before?: string } = {}): Page {
  const calls: string[] = [];
  const trap = (name: string) => () => { calls.push(name); throw new Error(`${name} must not be used`); };
  const ctx = vm.createContext({
    console: { warn() {}, error() {}, log() {} },
    structuredClone,
    fetch: trap('fetch'),
    XMLHttpRequest: trap('XMLHttpRequest'),
    WebSocket: trap('WebSocket'),
    EventSource: trap('EventSource'),
    navigator: { sendBeacon: trap('sendBeacon') },
    localStorage: new Proxy({}, { get: (_t, k) => trap(`localStorage.${String(k)}`), set: trap('localStorage.set') }),
    sessionStorage: new Proxy({}, { get: (_t, k) => trap(`sessionStorage.${String(k)}`), set: trap('sessionStorage.set') }),
    document: {
      currentScript: { dataset: opts.layer ? { layer: opts.layer } : {} },
      get cookie() { calls.push('document.cookie.get'); return ''; },
      set cookie(_v: string) { calls.push('document.cookie.set'); },
    },
  });
  (ctx as { window?: unknown }).window = ctx;
  const run = (code: string) => vm.runInContext(code, ctx);
  const name = opts.name ?? opts.layer ?? 'relayer';
  if (opts.before !== undefined) run(`window['${name}'] = ${opts.before};`);
  run(bundle);
  return { ctx, run, calls };
}

test('the bundle exists and is a single script with no imports', () => {
  assert.ok(bundle.length > 1000, 'relayer.min.js is missing or empty');
  assert.doesNotMatch(bundle, /^\s*(import|export)\s/m);
});

test('starts on window.relayer when nothing was queued', () => {
  const { run } = page();
  assert.equal(run('Array.isArray(window.relayer)'), true);
  assert.equal(run('typeof relayer.getState'), 'function');
  assert.equal(run('typeof relayer.on'), 'function');
  assert.equal(run('typeof relayer.off'), 'function');
});

test('keeps and processes items queued before the script loaded', () => {
  const { run } = page({ before: `[{ page: { path: '/a/' } }, { event: 'pageLoad', content: { id: 'x' } }]` });
  assert.equal(run('JSON.stringify(relayer.getState())'), '{"page":{"path":"/a/"},"content":{"id":"x"}}');
  assert.equal(run('relayer.length'), 2);
});

test('a listener added later receives past and new events', () => {
  const { run } = page({ before: `[{ event: 'pageLoad', n: 1 }]` });
  const out = run(`
    const seen = [];
    relayer.on('pageLoad', (e) => seen.push(e.n));
    relayer.push({ event: 'pageLoad', n: 2 });
    JSON.stringify(seen);`);
  assert.equal(out, '[1,2]');
});

test('state merges objects and replaces arrays', () => {
  const { run } = page();
  const out = run(`
    relayer.push({ content: { tags: ['a', 'b'], id: 'x' } });
    relayer.push({ content: { tags: ['c'] } });
    JSON.stringify(relayer.getState('content'));`);
  assert.equal(out, '{"tags":["c"],"id":"x"}');
});

test('bad items are skipped and never throw', () => {
  const { run } = page();
  const out = run(`
    let threw = false;
    try { relayer.push(42, 'x', null, { ok: 1 }); } catch { threw = true; }
    JSON.stringify({ threw, state: relayer.getState() });`);
  assert.equal(out, '{"threw":false,"state":{"ok":1}}');
});

test('data-layer on the script tag chooses the global name', () => {
  const { run } = page({ layer: 'myLayer' });
  assert.equal(run('Array.isArray(window.myLayer) && typeof myLayer.getState === "function"'), true);
  assert.equal(run('window.relayer'), undefined);
});

test('loading the script twice does not process events twice', () => {
  const { run } = page({ before: '[]' });
  run(bundle);
  const out = run(`
    let n = 0;
    relayer.on('a', () => n++);
    relayer.push({ event: 'a' });
    n;`);
  assert.equal(out, 1);
});

test('only the items show when the array is logged', () => {
  const { run } = page();
  assert.equal(run(`relayer.push({ a: 1 }); JSON.stringify(Object.keys(relayer))`), '["0"]');
});

// The privacy page says the relayer sends nothing, sets no cookies and stores nothing.
test('privacy: pushing data and events uses no network, cookies or storage', () => {
  const { run, calls } = page();
  run(`
    relayer.push({ page: { path: '/a/', title: 'A' } }, { event: 'pageLoad', content: { id: 'x', tags: ['a'] } });
    relayer.on('pageLoad', () => {});
    relayer.push((dl) => dl.getState());
    relayer.getState();`);
  assert.deepEqual(calls, []);
});

test('privacy: the file contains no network or storage calls', () => {
  assert.doesNotMatch(bundle, /\b(fetch|XMLHttpRequest|sendBeacon|WebSocket|EventSource|localStorage|sessionStorage|indexedDB)\b/);
  assert.doesNotMatch(bundle, /document\.cookie/);
});
