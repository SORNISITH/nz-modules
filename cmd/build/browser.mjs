import { spawn } from 'node:child_process';
import fs from 'node:fs';

const [base, profile] = process.argv.slice(-2);
const chrome = spawn('chromium', ['--headless=new', '--disable-gpu', '--no-first-run', '--remote-debugging-port=0', '--user-data-dir=' + profile, 'about:blank'], { stdio: 'ignore' });
const gone = new Promise(done => chrome.on('exit', done));
let failed = false;
const stop = async () => { chrome.kill(); await gone; process.exit(failed ? 1 : 0); };
const check = (name, ok) => { if (!ok) { failed = true; console.log('FAIL', name); } };
setTimeout(() => { check('finished in 50 seconds', false); stop(); }, 50000);

// until: waits until fn gives a value
const until = async fn => {
  for (let i = 0; i < 100; i++) {
    try { const value = await fn(); if (value) return value; } catch {}
    await new Promise(done => setTimeout(done, 100));
  }
};

try {
  const port = await until(() => fs.readFileSync(profile + '/DevToolsActivePort', 'utf8').split('\n')[0]);
  const tab = await until(async () => (await (await fetch(`http://127.0.0.1:${port}/json`)).json()).find(t => t.type === 'page'));
  const socket = new WebSocket(tab.webSocketDebuggerUrl);
  await new Promise(done => { socket.onopen = done; });
  const waiting = {}, asked = [];
  let id = 0, answer = true;
  const send = (method, params = {}) => new Promise(done => { waiting[++id] = done; socket.send(JSON.stringify({ id, method, params })); });
  socket.onmessage = event => {
    const m = JSON.parse(event.data);
    if (m.id) waiting[m.id](m.result);
    if (m.method === 'Runtime.exceptionThrown') check('script error: ' + m.params.exceptionDetails.exception?.description, false);
    if (m.method === 'Page.javascriptDialogOpening') { asked.push(m.params.message); send('Page.handleJavaScriptDialog', { accept: answer }); }
  };
  const js = async expression => (await send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true })).result.value;
  const open = async path => {
    await send('Page.navigate', { url: 'about:blank' });
    await send('Page.navigate', { url: base + path });
    await until(() => js(`location.href.startsWith('${base}') && document.readyState === 'complete' && !!document.querySelector('h1')`));
  };
  const press = async (key, code, modifiers = 0) => {
    const event = { key, code, modifiers, windowsVirtualKeyCode: key === 'Enter' ? 13 : key.toUpperCase().charCodeAt(0) };
    await send('Input.dispatchKeyEvent', { type: 'rawKeyDown', ...event });
    await send('Input.dispatchKeyEvent', { type: 'keyUp', ...event });
  };
  const drawing = () => js(`document.getElementById('draw-file')?.textContent`);
  await send('Page.enable');
  await send('Runtime.enable');

  // Menu: pages change without a reload.
  await open('/');
  await js('window.mark = 1');
  await js(`document.querySelector('.nav a[href$="/modules/auth-api"]').click()`);
  check('a menu link opens the page', await until(() => js(`document.querySelector('h1').textContent === 'auth-api'`)));
  check('without a reload', await js('window.mark === 1'));

  // Search keys.
  for (const [key, code, modifiers] of [['/', 'Slash', 0], ['k', 'KeyK', 2], ['x', 'KeyX', 1], ['Enter', 'Enter', 0]]) {
    await js('document.activeElement.blur()');
    await press(key, code, modifiers);
    check(code + ' opens the search', await js(`document.activeElement.id === 'search' && document.activeElement.value === ''`));
  }
  await send('Input.insertText', { text: 'error' });
  check('the search hides empty groups', await js(`[...document.querySelectorAll('.navtitle')].filter(t => t.offsetHeight).length === 1`));
  await press('Enter', 'Enter');
  check('type and Enter opens the page', await until(() => js(`document.querySelector('h1').textContent === 'error-ui'`)));

  // Editor: keeps the visitor's own drawing.
  await open('/draw/');
  await js(`document.querySelector('[data-add=part]').click()`);
  const own = await until(async () => { const text = await drawing(); return text.includes('My part') && text; });
  check('a click adds a box', own);
  await open('/draw/');
  check('the drawing is kept after a reload', await drawing() === own);
  answer = false;
  await open('/draw/#auth-api');
  check('it asks before replacing', asked.length === 1);
  check('no keeps the drawing', await drawing() === own);
  answer = true;
  await open('/draw/#auth-api');
  check('yes replaces it', asked.length === 2 && (await drawing()).includes('Config.Database'));
  await open('/draw/#auth-perm');
  check('an unchanged copy is replaced without a question', asked.length === 2 && (await drawing()).includes('Config.OnForbidden'));
} catch (error) {
  check(error.stack, false);
}
await stop();
