{
  // Same sizes and line shapes as graphs.go.
  const W = 145, H = 74, X = col => 10 + col * 185, Y = row => 50 + row * 106;
  const KEY = 'nz-draw', REPO = 'https://github.com/SORNISITH/nz-modules/';
  const entries = JSON.parse($('entries').textContent), svg = $('canvas');
  const EMPTY = '{"module":"github.com/YOUR-NAME/my-module","version":"v0.1.0"}';
  let d, pick = {}, drag = null, typing = null, edit = null;
  const past = [], { signal } = page;

  const el = (tag, attrs, ...children) => {
    const node = document.createElementNS('http://www.w3.org/2000/svg', tag);
    for (const k in attrs) node.setAttribute(k, attrs[k]);
    node.append(...children);
    return node;
  };
  const length = text => [...text].length;
  const say = text => { $('draw-status').textContent = text; };
  const fileName = () => d.module.replace(/\/v[0-9]+$/, '').split('/').pop().toLowerCase().replace(/[^a-z0-9-]+/g, '-').replace(/^-+/, '') || 'my-module';
  const covers = (a, b) => a !== b && a.row === b.row && Math.abs(a.col - b.col) < 0.9;

  // file: the text of modules/<name>.json
  const file = () => {
    const inside = d.boxes.filter(b => b.kind === 'part' || b.kind === 'custom');
    const cols = (inside.length ? inside : d.boxes).map(b => b.col);
    const s = JSON.stringify;
    return `{
  "module": ${s(d.module)},
  "version": ${s(d.version)},
  "architecture": {
    "note": ${s(d.note)},
    "frame": ${s(fileName().slice(0, 30))},
    "from": ${cols.length ? Math.min(...cols) : 0},
    "to": ${cols.length ? Math.max(...cols) : 0},
    "boxes": [${d.boxes.map(b => '\n      ' + s(b)).join(',')}
    ],
    "lines": ${s(d.lines)}
  }
}
`;
  };

  // read: checks a file and returns its drawing
  const read = text => {
    const e = JSON.parse(text), a = e.architecture || {}, str = v => String(v ?? '');
    const next = {
      module: str(e.module), version: str(e.version), note: str(a.note),
      boxes: (a.boxes || []).map(b => ({ col: +(b.col ?? 0), row: +(b.row ?? 0), kind: str(b.kind), title: str(b.title), text: str(b.text) })),
      lines: (a.lines || []).map(l => [+l[0], +l[1]]),
    };
    const n = next.boxes.length;
    if (n > 18 || next.lines.length > 30) throw new Error('too many boxes or lines');
    if (!next.boxes.every(b => b.col >= 0 && b.col <= 5 && [0, 1, 2].includes(b.row))) throw new Error('a box is outside the grid');
    if (next.boxes.some(a => next.boxes.some(b => covers(a, b)))) throw new Error('two boxes cover each other');
    if (!next.lines.every(([a, b]) => a !== b && next.boxes[a] && next.boxes[b])) throw new Error('a line has no box');
    return next;
  };

  // todo: what is missing before the file can be sent
  const todo = () => {
    if (!/^github\.com\/[A-Za-z0-9-]+\/[A-Za-z0-9._-]+(\/v[0-9]+)?$/.test(d.module) || d.module.includes('/YOUR-NAME/')) return 'Write your module path, like github.com/you/my-module.';
    if (!/^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$/.test(d.version)) return 'The version must look like v0.1.0.';
    if (length(d.note) > 200) return 'The note is too long: at most 200 letters.';
    if (!d.boxes.length) return 'Drag a box onto the grid.';
    for (const [i, b] of d.boxes.entries()) {
      if (!b.title || length(b.title) > 16 || length(b.text) > 20) return `Box "${b.title}": the title needs 1 to 16 letters, the text at most 20.`;
      if (!/^[a-z0-9][a-z0-9-]*$/.test(b.kind)) return `Box "${b.title}": pick what it is.`;
      if (!d.lines.some(l => l.includes(i))) return `Box "${b.title}" has no line yet.`;
    }
    return '';
  };

  const path = (a, b) => {
    const ay = Y(a.row) + H / 2, by = Y(b.row) + H / 2, mid = X(a.col) + W / 2;
    if (a.col === b.col) return a.row < b.row ? `M${mid} ${Y(a.row) + H}V${Y(b.row) - 2}` : `M${mid} ${Y(a.row)}V${Y(b.row) + H + 2}`;
    const left = a.col > b.col, start = X(a.col) + (left ? 0 : W), end = X(b.col) + (left ? W + 2 : -2);
    if (a.row === b.row) return `M${start} ${ay}H${end}`;
    return `M${start} ${ay}H${(X(a.col) + X(b.col) + W) / 2}V${by}H${end}`;
  };

  const render = () => {
    const text = file(), problem = todo(), name = fileName(), hadFocus = svg.contains(document.activeElement);
    const frame = JSON.parse(text).architecture;
    const boxes = d.boxes.map((b, i) => {
      const kind = ['out', 'part', 'custom'].includes(b.kind) ? b.kind : 'ready', x = X(b.col), y = Y(b.row), mid = x + W / 2;
      return el('g', { class: `box ${kind}${pick.box === i ? ' on' : ''}`, 'data-box': i, tabindex: 0, role: 'button', 'aria-pressed': pick.box === i, 'aria-label': `${b.title}, ${b.text}, column ${b.col + 1}, row ${b.row + 1}` },
        el('rect', { class: 'body', x, y, width: W, height: H }), el('rect', { class: 'bar', x, y, width: W, height: 4 }),
        el('text', { class: 't', x: mid, y, dy: 35 }, b.title), el('text', { x: mid, y, dy: 55 }, b.text),
        el('circle', { class: 'dot', 'data-from': i, cx: x + W, cy: y + H / 2, r: 7 }));
    });
    const cells = [0, 1, 2].flatMap(row => [0, 1, 2, 3, 4, 5].map(col => el('rect', { class: 'cell', x: X(col), y: Y(row), width: W, height: H })));
    const paths = d.lines.map(([a, b]) => path(d.boxes[a], d.boxes[b]));
    svg.replaceChildren(
      el('defs', {}, el('marker', { id: 'tip-draw', viewBox: '0 0 8 8', refX: 7, refY: 4, markerWidth: 7, markerHeight: 7, orient: 'auto' }, el('path', { d: 'M0 0 8 4 0 8Z' }))),
      ...(d.boxes.length ? [el('rect', { class: 'frame', x: X(frame.from) - 9, y: 8, width: (frame.to - frame.from) * 185 + W + 18, height: 350 }), el('text', { class: 'frametitle', x: X(frame.from) - 9, y: 30, dx: 12 }, frame.frame)] : []),
      el('g', {}, ...cells),
      el('g', { class: 'wire', 'marker-end': 'url(#tip-draw)' }, ...paths.map((p, i) => el('path', { d: p, class: pick.line === i ? 'on' : '' }))),
      el('g', { class: 'hits' }, ...paths.map((p, i) => el('path', { d: p, 'data-line': i }))),
      ...boxes, el('rect', { class: 'target', id: 'target', width: W, height: H, visibility: 'hidden' }), el('path', { class: 'pull', id: 'pull' }));
    if (hadFocus && pick.box !== undefined) svg.querySelector(`[data-box="${pick.box}"]`)?.focus();

    const b = d.boxes[pick.box];
    for (const id of ['box-kind', 'box-line']) $(id).disabled = !b;
    $('box-delete').disabled = !b && pick.line === undefined;
    if (b && ![...$('box-kind').options].some(o => o.value === b.kind)) $('box-kind').add(new Option(b.kind, b.kind));
    const set = (id, value) => { if ($(id).value !== value) $(id).value = value; };
    set('box-kind', b?.kind ?? 'part');
    set('draw-module', d.module); set('draw-version', d.version); set('draw-note', d.note);
    $('box-line').replaceChildren(new Option('choose a box', ''), ...d.boxes.flatMap((other, i) => i === pick.box || !b ? [] :
      [new Option((d.lines.some(l => l[0] === pick.box && l[1] === i) ? 'remove line to ' : 'to ') + other.title, i)]));

    $('draw-undo').disabled = !past.length;
    $('draw-file').textContent = text;
    $('draw-name').textContent = `modules/${name}.json`;
    say(problem || 'Ready. Saved in this browser.');
    const send = $('draw-send');
    let link = REPO + (Object.hasOwn(entries, name) ? `edit/main/modules/${name}.json` : 'new/main?' + new URLSearchParams({ filename: `modules/${name}.json`, value: text }));
    if (link.length > 7000) link = REPO + 'new/main?' + new URLSearchParams({ filename: `modules/${name}.json` });
    if (problem) send.removeAttribute('href'); else send.href = link;
    send.setAttribute('aria-disabled', !!problem);
    try { localStorage.setItem(KEY, text); } catch { if (!problem) say('Ready. This browser cannot save it: download the file.'); }
  };

  const change = (edit, input = null) => {
    if (!input || typing !== input) past.push(file());
    if (past.length > 100) past.shift();
    typing = input;
    edit();
    render();
  };
  const load = text => {
    let next;
    try { next = read(text); } catch (error) { say('This file does not work: ' + error.message); return; }
    change(() => { d = next; pick = {}; });
  };
  const undo = () => { if (past.length) { d = read(past.pop()); pick = {}; typing = null; render(); } };

  // place: moves a box; a box that is already there changes places with it
  const place = (box, col, row) => {
    const others = d.boxes.filter(b => b !== box && covers(b, { col, row }));
    const old = [box.col, box.row];
    if (others.length > 1 || (old[0] === col && old[1] === row)) return render();
    const before = others[0] && [others[0].col, others[0].row];
    const move = () => { [box.col, box.row] = [col, row]; if (others[0]) [others[0].col, others[0].row] = old; };
    move();
    const bad = d.boxes.some(a => d.boxes.some(b => covers(a, b)));
    [box.col, box.row] = old;
    if (others[0]) [others[0].col, others[0].row] = before;
    if (bad) render(); else change(move);
  };
  const add = (kind, col, row) => {
    if (d.boxes.some(b => covers(b, { col, row }))) return say('There is already a box here.');
    const title = { out: 'Outside', part: 'My part', custom: 'My setting' }[kind] ?? 'Module';
    change(() => { d.boxes.push({ col, row, kind, title, text: kind === 'custom' ? 'Config.Name' : title === 'Module' ? kind : 'what it does' }); pick = { box: d.boxes.length - 1 }; });
  };
  const toggleLine = (a, b) => {
    const i = d.lines.findIndex(l => l[0] === a && l[1] === b);
    if (i < 0 && d.lines.length >= 30) return say('30 lines is the most.');
    change(() => { if (i < 0) d.lines.push([a, b]); else d.lines.splice(i, 1); });
  };
  const remove = () => {
    if (pick.line !== undefined) return change(() => { d.lines.splice(pick.line, 1); pick = {}; });
    if (pick.box === undefined) return;
    const i = pick.box;
    change(() => {
      d.boxes.splice(i, 1);
      d.lines = d.lines.filter(l => !l.includes(i)).map(l => l.map(n => n > i ? n - 1 : n));
      pick = {};
    });
  };

  // openEdit: puts two inputs over a box
  const openEdit = (box, second) => {
    const b = d.boxes[box], holder = el('foreignObject', { class: 'edit', x: X(b.col), y: Y(b.row) + 4, width: W, height: H - 4 });
    const input = (key, label, maxLength) => Object.assign(document.createElement('input'), { value: b[key], ariaLabel: label, maxLength, autocomplete: 'off' });
    edit = { box, title: input('title', 'Title', 16), text: input('text', 'Text', 20) };
    holder.append(edit.title, edit.text);
    svg.querySelector(`[data-box="${box}"]`).classList.add('editing');
    svg.append(holder);
    const first = second ? edit.text : edit.title;
    first.focus({ preventScroll: true });
    first.select();
  };
  const closeEdit = (keep = true) => {
    if (!edit) return;
    const { box, title, text } = edit, b = d.boxes[box];
    edit = null;
    if (keep && (title.value !== b.title || text.value !== b.text)) change(() => { b.title = title.value; b.text = text.value; });
    else render();
  };
  svg.addEventListener('focusout', e => { if (edit && !e.relatedTarget?.closest('.edit')) closeEdit(); });

  const point = e => new DOMPoint(e.clientX, e.clientY).matrixTransform(svg.getScreenCTM().inverse());
  const cellAt = p => {
    const col = Math.round((p.x - 10 - W / 2) / 185), row = Math.round((p.y - 50 - H / 2) / 106);
    return p.x >= 0 && p.x <= 1090 && p.y >= 0 && p.y <= 366 && col >= 0 && col <= 5 && row >= 0 && row <= 2 ? { col, row } : null;
  };
  svg.addEventListener('pointerdown', e => {
    if (e.button || e.target.closest('.edit')) return;
    closeEdit();
    const from = e.target.closest('[data-from]'), box = e.target.closest('[data-box]'), line = e.target.closest('[data-line]');
    const again = box && !from && pick.box === +box.dataset.box;
    pick = box ? { box: +box.dataset.box } : line ? { line: +line.dataset.line } : {};
    typing = null;
    render();
    if (!box) return;
    e.preventDefault();
    svg.querySelector(`[data-box="${pick.box}"]`).focus({ preventScroll: true });
    drag = { id: e.pointerId, start: point(e), box: pick.box, line: !!from, again };
  });
  for (const button of document.querySelectorAll('[data-add]')) {
    button.addEventListener('pointerdown', e => { if (!e.button) { button.releasePointerCapture?.(e.pointerId); drag = { id: e.pointerId, add: button.dataset.add, start: point(e) }; } });
    button.onclick = () => {
      for (const row of [1, 0, 2]) for (let col = 0; col < 6; col++) if (!d.boxes.some(b => covers(b, { col, row }))) return add(button.dataset.add, col, row);
      say('The grid is full.');
    };
  }
  document.addEventListener('pointermove', e => {
    if (!drag || e.pointerId !== drag.id) return;
    const p = point(e), cell = cellAt(p), target = $('target');
    if (Math.hypot(p.x - drag.start.x, p.y - drag.start.y) > 5) drag.moved = true;
    if (!drag.moved) return;
    if (drag.line) {
      const b = d.boxes[drag.box];
      $('pull').setAttribute('d', `M${X(b.col) + W} ${Y(b.row) + H / 2}L${p.x} ${p.y}`);
      return;
    }
    if (drag.box !== undefined) svg.querySelector(`[data-box="${drag.box}"]`).setAttribute('transform', `translate(${p.x - drag.start.x} ${p.y - drag.start.y})`);
    target.setAttribute('visibility', cell ? 'visible' : 'hidden');
    if (cell) { target.setAttribute('x', X(cell.col)); target.setAttribute('y', Y(cell.row)); }
  }, { signal });
  document.addEventListener('pointerup', e => {
    if (!drag || e.pointerId !== drag.id) return;
    const { box, add: kind, line, moved, again } = drag, p = point(e), cell = cellAt(p);
    drag = null;
    if (!moved) { if (again) openEdit(box, p.y > Y(d.boxes[box].row) + 42); return; }
    if (line) {
      const to = d.boxes.findIndex(b => p.x >= X(b.col) && p.x <= X(b.col) + W && p.y >= Y(b.row) && p.y <= Y(b.row) + H);
      if (to >= 0 && to !== box && !d.lines.some(l => l[0] === box && l[1] === to)) toggleLine(box, to); else render();
    } else if (!cell) render();
    else if (kind) { $('target').setAttribute('visibility', 'hidden'); add(kind, cell.col, cell.row); }
    else place(d.boxes[box], cell.col, cell.row);
  }, { signal });
  document.addEventListener('pointercancel', () => { if (drag) { drag = null; render(); } }, { signal });

  svg.addEventListener('focusin', e => {
    const box = e.target.closest('[data-box]');
    if (box && !drag && pick.box !== +box.dataset.box) { pick = { box: +box.dataset.box }; render(); }
  });
  svg.addEventListener('keydown', e => {
    if (edit) {
      if (e.isComposing) return;
      if (e.key === 'Escape') closeEdit(false);
      if (e.key === 'Enter') { e.preventDefault(); if (e.target === edit.title) { edit.text.focus(); edit.text.select(); } else closeEdit(); }
      e.stopPropagation();
      return;
    }
    const b = d.boxes[pick.box], step = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[e.key];
    if (!b) return;
    if (step) {
      e.preventDefault();
      const col = Math.round(b.col + step[0]), row = b.row + step[1];
      if (col >= 0 && col <= 5 && row >= 0 && row <= 2) place(b, col, row);
    } else if (e.key === 'Enter') { e.preventDefault(); openEdit(pick.box); }
  });
  document.addEventListener('keydown', e => {
    if (e.target.closest('input,select')) return;
    if (e.key === 'Delete' || e.key === 'Backspace') { if (pick.box !== undefined || pick.line !== undefined) { e.preventDefault(); remove(); } }
    if ((e.ctrlKey || e.metaKey) && !e.shiftKey && e.key === 'z') { e.preventDefault(); undo(); }
  }, { signal });

  const field = (id, edit) => { $(id).oninput = e => change(() => edit(e.target.value), e.target); $(id).onblur = () => { typing = null; }; };
  field('draw-module', v => { d.module = v.trim(); });
  field('draw-version', v => { d.version = v.trim(); });
  field('draw-note', v => { d.note = v; });
  $('box-kind').onchange = e => change(() => { d.boxes[pick.box].kind = e.target.value; });
  $('box-line').onchange = e => { if (e.target.value !== '') toggleLine(pick.box, +e.target.value); };
  $('box-delete').onclick = remove;
  $('draw-undo').onclick = undo;
  $('draw-start').onchange = e => { load(e.target.value ? JSON.stringify(entries[e.target.value]) : EMPTY); e.target.selectedIndex = 0; };
  $('draw-open').onchange = async e => { const [f] = e.target.files; e.target.value = ''; if (f) load(await f.text()); };
  $('draw-copy').onclick = async () => { try { await navigator.clipboard.writeText(file()); say('Copied.'); } catch { say('Copy failed. Use Download.'); } };
  $('draw-download').onclick = () => {
    const url = URL.createObjectURL(new Blob([file()], { type: 'application/json' }));
    Object.assign(document.createElement('a'), { href: url, download: fileName() + '.json' }).click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  };
  $('draw-send').onclick = () => { navigator.clipboard?.writeText(file()).then(() => say('Copied too: if GitHub shows an old or empty file, paste it there.'), () => {}); };

  let saved = null;
  try { saved = localStorage.getItem(KEY); } catch {}
  try { d = read(saved || EMPTY); } catch { d = read(EMPTY); }
  render();
  let wanted = '';
  try { wanted = decodeURIComponent(location.hash.slice(1)); } catch {}
  if (Object.hasOwn(entries, wanted)) wanted = JSON.stringify(entries[wanted]);
  const mine = d.boxes.length && !Object.values(entries).some(e => JSON.stringify(read(JSON.stringify(e))) === JSON.stringify(d));
  if (wanted.startsWith('{')) { if (!mine || confirm('Replace your saved drawing with this one?')) load(wanted); history.replaceState(null, '', location.pathname); }
}
