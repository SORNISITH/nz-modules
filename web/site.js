const $ = id => document.getElementById(id);
const nav = $('nav'), menu = $('menu');
let page = new AbortController(); // page.signal ends the listeners of the open page

menu.onclick = () => menu.setAttribute('aria-expanded', nav.classList.toggle('open'));
nav.addEventListener('click', e => { if (e.target.closest('.sections')) { nav.classList.remove('open'); menu.setAttribute('aria-expanded', 'false'); } });

// Search opens with /, Ctrl+K, Alt+X, or Enter when nothing is selected.
document.addEventListener('keydown', e => {
  if (e.isComposing) return;
  const plain = !e.ctrlKey && !e.metaKey && !e.altKey;
  const command = (e.ctrlKey || e.metaKey) && !e.altKey && e.key.toLowerCase() === 'k' || e.altKey && !e.ctrlKey && e.code === 'KeyX';
  const slash = plain && e.key === '/' && !e.target.closest('input,textarea,select');
  const enter = plain && e.key === 'Enter' && e.target.matches('body,main');
  if (!command && !slash && !enter) return;
  e.preventDefault();
  nav.classList.add('open');
  menu.setAttribute('aria-expanded', 'true');
  $('search').focus();
  $('search').select();
});

// setup: connects the menu, tabs and buttons of the page that is open
const setup = () => {
  const search = $('search'), links = [...nav.querySelectorAll('.mod')], titles = [...nav.querySelectorAll('.navtitle')];
  search.oninput = () => {
    const words = search.value.toLowerCase().split(/\s+/);
    for (const a of links) a.hidden = !words.every(w => a.dataset.find.toLowerCase().includes(w));
    for (const [i, title] of titles.entries()) title.hidden = !links.some(a => !a.hidden && title.compareDocumentPosition(a) & 4 && !(titles[i + 1]?.compareDocumentPosition(a) & 4));
    $('no-match').hidden = links.some(a => !a.hidden);
    preload(links.find(a => a.href && !a.hidden));
  };
  search.onkeydown = e => {
    if (e.key === 'Escape') { search.value = ''; search.oninput(); search.blur(); }
    if (e.key === 'Enter') links.find(a => a.href && !a.hidden)?.click();
  };

  const tabs = [...document.querySelectorAll('.tabs button')];
  for (const tab of tabs) tab.onclick = () => {
    for (const t of tabs) {
      t.setAttribute('aria-pressed', t === tab);
      $(t.dataset.graph).hidden = t !== tab;
    }
  };

  // the code of the first steps gets a copy button
  for (const pre of document.querySelectorAll('.folds details:nth-of-type(-n+2) pre')) {
    const button = Object.assign(document.createElement('button'), { type: 'button', className: 'btn copypre', textContent: 'Copy', ariaLabel: 'Copy the code' });
    const code = pre.textContent;
    button.onclick = async () => {
      try { await navigator.clipboard.writeText(code); button.textContent = 'Copied'; } catch { button.textContent = 'Copy failed'; }
      setTimeout(() => { button.textContent = 'Copy'; }, 1400);
    };
    pre.prepend(button);
  }
  // a link to a closed part opens it
  const reveal = () => {
    const part = location.hash.length > 1 && $(decodeURIComponent(location.hash.slice(1))), fold = part && (part.matches('details') ? part : part.id === 'board' && part.querySelector('details'));
    if (fold && !fold.open) { fold.open = true; part.scrollIntoView(); }
  };
  addEventListener('hashchange', reveal, { signal: page.signal });
  reveal();

  for (const button of document.querySelectorAll('.copy')) {
    const { title, ariaLabel } = button;
    button.onclick = async () => {
      let text = 'Copied';
      try { await navigator.clipboard.writeText(button.dataset.copy); button.classList.add('copied'); } catch { text = 'Copy failed'; }
      button.title = button.ariaLabel = text;
      setTimeout(() => { button.classList.remove('copied'); button.title = title; button.ariaLabel = ariaLabel; }, 1400);
    };
  }

  const run = $('run-tests');
  if (run) run.onclick = async () => {
    const summary = $('test-summary'), cells = [...document.querySelectorAll('.result')];
    run.disabled = true;
    summary.textContent = 'running…';
    cells.forEach(cell => { cell.textContent = '—'; cell.title = ''; });
    try {
      const res = await fetch('/api/modules/' + encodeURIComponent($('test-endpoints').dataset.module) + '/tests');
      if (res.status === 401 || res.status === 403) throw new Error('sign in as admin to run the tests');
      if (!res.ok) throw new Error('tests did not run (' + res.status + ')');
      const data = await res.json();
      (data.results || []).forEach((result, i) => {
        if (!cells[i]) return;
        const badge = document.createElement('span');
        badge.className = 'badge ' + (result.passed ? 'ok' : 'bad');
        badge.textContent = result.passed ? 'pass' : 'fail';
        cells[i].replaceChildren(badge, ' ' + (result.detail || ''));
        cells[i].title = result.detail || '';
      });
      summary.textContent = (data.passed || 0) + ' of ' + (data.total || 0) + ' passed';
    } catch (error) {
      summary.textContent = error.message;
    }
    run.disabled = false;
  };
};

// Links between our pages change only the menu and the content.
const root = new URL(document.querySelector('.brand a').href).pathname;
const trim = path => path.replace(/\/$/, '');
const ours = url => url.origin === location.origin && url.pathname.startsWith(root) && /^((draw|make|faq)\/?|modules\/[^/]+\/?)?$/.test(url.pathname.slice(root.length));
let shown = trim(location.pathname), ticket = 0;

// load: gets a page once; the public site keeps it until a reload, the local app for one minute
const isStatic = 'static' in document.documentElement.dataset, pages = new Map();
const load = (url, priority = 'high') => {
  const key = trim(url.pathname) + (isStatic ? '/' : '') + url.search || '/', old = pages.get(key);
  if (old && (isStatic || Date.now() - old.time < 60000)) return old.page;
  const page = fetch(key, { priority, headers: { Accept: 'text/html' } }).then(async res => ({ url: res.url, ok: res.ok, html: await res.text() }));
  pages.set(key, { time: Date.now(), page });
  page.then(p => p.ok || pages.delete(key), () => pages.delete(key));
  return page;
};
const preload = (link, priority) => {
  const url = link && new URL(link.getAttribute('href'), location.href);
  if (url && !link.getAttribute('target') && ours(url) && trim(url.pathname) !== shown) return load(url, priority).catch(() => {});
};
for (const type of ['pointerover', 'pointerdown', 'focusin']) document.addEventListener(type, e => { preload(e.target.closest('a[href]')); }, { passive: true });
// After the page is shown, the first 20 pages of the menu load in the background, 4 at a time.
const loadMenu = () => {
  if (navigator.connection?.saveData) return;
  const links = [...nav.querySelectorAll(':scope > a[href]')].slice(0, 20);
  const next = async () => { while (links.length) await preload(links.shift(), 'low'); };
  for (let i = 0; i < 4; i++) next();
};
if (document.readyState === 'complete') setTimeout(loadMenu); else addEventListener('load', () => setTimeout(loadMenu));

const scrollToPlace = y => {
  let target = null;
  try { target = location.hash && $(decodeURIComponent(location.hash.slice(1))); } catch {}
  if (y !== undefined) scrollTo(0, y); else if (target) target.scrollIntoView(); else scrollTo(0, 0);
};
// waiting: shows the loading text when a page is not here after a moment
let slow;
const waiting = on => {
  clearTimeout(slow);
  if (on) slow = setTimeout(() => { $('loading').textContent = 'Loading Repo ...'; }, 150); else $('loading').textContent = '';
};
const open = async (url, push, y) => {
  const mine = ++ticket;
  waiting(true);
  let res;
  try { res = await load(url); } catch { if (mine === ticket) location.assign(url); return; }
  if (mine !== ticket) return;
  waiting(false);
  const next = new DOMParser().parseFromString(res.html, 'text/html');
  const main = next.querySelector('main'), menuItems = next.getElementById('nav');
  if (!main || !menuItems) return location.assign(url);
  const at = new URL(res.url);
  at.hash = url.hash;
  if (push) history.pushState(null, '', at);
  shown = trim(location.pathname);
  page.abort();
  page = new AbortController();
  const top = nav.scrollTop;
  nav.replaceChildren(...menuItems.childNodes);
  nav.classList.remove('open');
  menu.setAttribute('aria-expanded', 'false');
  nav.scrollTop = top;
  document.querySelector('main').replaceWith(main);
  document.title = next.title;
  setup();
  const script = next.querySelector('script[data-page]');
  if (script) {
    const run = document.createElement('script');
    run.textContent = script.textContent;
    document.body.append(run);
    run.remove();
  }
  nav.querySelector('.active')?.scrollIntoView({ block: 'nearest' });
  main.tabIndex = -1;
  main.focus({ preventScroll: true });
  scrollToPlace(y);
};

document.addEventListener('click', e => {
  const link = e.target.closest('a[href]');
  if (!link || e.defaultPrevented || e.button || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey || link.getAttribute('target') || link.hasAttribute('download')) return;
  const url = new URL(link.getAttribute('href'), location.href);
  if (!ours(url) || (url.hash && trim(url.pathname) === shown)) return;
  e.preventDefault();
  open(url, trim(url.pathname) !== shown);
});
addEventListener('popstate', e => {
  const y = e.state?.y;
  if (trim(location.pathname) === shown) { ticket++; waiting(false); scrollToPlace(y); } else open(new URL(location.href), false, y);
});
history.scrollRestoration = 'manual';
setup();
let timer;
addEventListener('scroll', () => {
  const path = location.href;
  clearTimeout(timer);
  timer = setTimeout(() => { if (location.href === path && trim(location.pathname) === shown) history.replaceState({ y: scrollY }, ''); }, 120);
}, { passive: true });
if (history.state?.y !== undefined) scrollTo(0, history.state.y);

// the list of the walking bug closes with a click outside or Escape
for (const bug of document.querySelectorAll('.bug')) {
  document.addEventListener('click', e => { if (!bug.contains(e.target)) bug.open = false; });
  bug.addEventListener('keydown', e => { if (e.key === 'Escape') bug.open = false; });
}
