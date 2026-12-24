const $ = id => document.getElementById(id);
const nav = $('nav'), menu = $('menu');
let page = new AbortController(); // page.signal ends the listeners of the open page

menu.onclick = () => menu.setAttribute('aria-expanded', nav.classList.toggle('open'));
nav.addEventListener('click', e => { if (e.target.closest('.sections')) { nav.classList.remove('open'); menu.setAttribute('aria-expanded', 'false'); } });

document.addEventListener('keydown', e => {
  if (e.key !== '/' || e.ctrlKey || e.metaKey || e.altKey || e.target.closest('input,textarea,select')) return;
  e.preventDefault();
  nav.classList.add('open');
  menu.setAttribute('aria-expanded', 'true');
  $('search').focus();
});

// setup: connects the menu, tabs and buttons of the page that is open
const setup = () => {
  const search = $('search'), links = [...nav.querySelectorAll('.mod')];
  search.oninput = () => {
    const words = search.value.toLowerCase().split(/\s+/);
    for (const a of links) a.hidden = !words.every(w => a.dataset.find.toLowerCase().includes(w));
    $('no-match').hidden = links.some(a => !a.hidden);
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
setup();

// Links between our pages change only the menu and the content.
const root = new URL(document.querySelector('.brand a').href).pathname;
const trim = path => path.replace(/\/$/, '');
const ours = url => url.origin === location.origin && url.pathname.startsWith(root) && /^(draw\/?|modules\/[^/]+\/?)?$/.test(url.pathname.slice(root.length));
let shown = trim(location.pathname), loading = null;

const scrollToPlace = y => {
  let target = null;
  try { target = location.hash && $(decodeURIComponent(location.hash.slice(1))); } catch {}
  if (y !== undefined) scrollTo(0, y); else if (target) target.scrollIntoView(); else scrollTo(0, 0);
};
const open = async (url, push, y) => {
  loading?.abort();
  const { signal } = loading = new AbortController();
  let res, next;
  try {
    res = await fetch(url.pathname + url.search, { signal, headers: { Accept: 'text/html' } });
    next = new DOMParser().parseFromString(await res.text(), 'text/html');
  } catch {
    if (!signal.aborted) location.assign(url);
    return;
  }
  if (signal.aborted) return;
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
  if (trim(location.pathname) === shown) { loading?.abort(); scrollToPlace(y); } else open(new URL(location.href), false, y);
});
history.scrollRestoration = 'manual';
let timer;
addEventListener('scroll', () => {
  const path = location.href;
  clearTimeout(timer);
  timer = setTimeout(() => { if (location.href === path && trim(location.pathname) === shown) history.replaceState({ y: scrollY }, ''); }, 120);
}, { passive: true });
if (history.state?.y !== undefined) scrollTo(0, history.state.y);
