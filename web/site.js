const $ = id => document.getElementById(id);
const nav = $('nav'), menu = $('menu'), search = $('search'), links = [...nav.querySelectorAll('.mod')];

menu.onclick = () => menu.setAttribute('aria-expanded', nav.classList.toggle('open'));
nav.addEventListener('click', e => { if (e.target.closest('.sections')) { nav.classList.remove('open'); menu.setAttribute('aria-expanded', 'false'); } });

search.oninput = () => {
  const words = search.value.toLowerCase().split(/\s+/);
  for (const a of links) a.hidden = !words.every(w => a.dataset.find.toLowerCase().includes(w));
  $('no-match').hidden = links.some(a => !a.hidden);
};
search.onkeydown = e => {
  if (e.key === 'Escape') { search.value = ''; search.oninput(); search.blur(); }
  if (e.key === 'Enter') links.find(a => a.href && !a.hidden)?.click();
};
document.addEventListener('keydown', e => {
  if (e.key !== '/' || e.ctrlKey || e.metaKey || e.altKey || e.target.closest('input,textarea,select')) return;
  e.preventDefault();
  nav.classList.add('open');
  menu.setAttribute('aria-expanded', 'true');
  search.focus();
});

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
