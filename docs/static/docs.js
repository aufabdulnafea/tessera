// Docs site behaviour: the table of contents and the search dialog. The Preview/Code tabs are the kit's own.

document.addEventListener('DOMContentLoaded', () => {
  // On this page: every h2 with an id, highlighted while it is in view
  const toc = document.getElementById('toc');
  const heads = [...document.querySelectorAll('.doc>h2[id]')];
  if (toc && heads.length > 1) {
    for (const h of heads) {
      const a = document.createElement('a');
      a.href = '#' + h.id;
      a.textContent = h.textContent;
      const li = document.createElement('li');
      li.append(a);
      toc.append(li);
    }
    const links = [...toc.querySelectorAll('a')];
    const spy = () => {
      let cur = 0;
      heads.forEach((h, i) => { if (h.getBoundingClientRect().top < 120) cur = i; });
      links.forEach((a, i) => a.toggleAttribute('aria-current', i === cur));
    };
    addEventListener('scroll', spy, { passive: true });
    spy();
  }
  document.querySelector('.side a[aria-current]')?.scrollIntoView({ block: 'center' });
});

// Search: Ctrl/⌘ K or "/" opens it; typing filters; arrows move; Enter opens the selected page.
const search = () => document.getElementById('search');
document.addEventListener('keydown', (e) => {
  const typing = e.target.closest?.('input,textarea,select,[contenteditable]');
  if (((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') || (e.key === '/' && !typing)) {
    e.preventDefault();
    openDialog(search());
  }
});
const shown = () => [...search().querySelectorAll('.search-list li')].filter((li) => !li.hidden);
const select = (li) => {
  search().querySelectorAll('li.sel').forEach((x) => x.classList.remove('sel'));
  li?.classList.add('sel');
  li?.scrollIntoView({ block: 'nearest' });
};
document.addEventListener('input', (e) => {
  if (!e.target.closest('#search')) return;
  const q = e.target.value.trim().toLowerCase();
  search().querySelectorAll('.search-list li').forEach((li) => { li.hidden = q !== '' && !li.textContent.toLowerCase().includes(q); });
  search().querySelector('.search-none').hidden = shown().length > 0;
  select(shown()[0]);
});
document.addEventListener('keydown', (e) => {
  if (!e.target.closest?.('#search input')) return;
  const items = shown(), i = items.findIndex((li) => li.classList.contains('sel'));
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault();
    select(items[(i + (e.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length]);
  } else if (e.key === 'Enter') {
    const a = (items[i] || items[0])?.querySelector('a');
    if (a) location.href = a.href;
  }
});

// Icons page: the filter box hides icons whose name doesn't match; a click copies the {{icon "…"}} call.
document.addEventListener('input', (e) => {
  if (e.target.id !== 'iconfilter') return;
  const q = e.target.value.trim().toLowerCase();
  let n = 0;
  document.querySelectorAll('.icons button').forEach((b) => { b.hidden = !b.dataset.icon.includes(q); n += !b.hidden; });
  document.getElementById('iconnone').hidden = n > 0;
});
document.addEventListener('click', async (e) => {
  const b = e.target.closest('.icons button');
  if (!b) return;
  const label = b.querySelector('span');
  try {
    await navigator.clipboard.writeText(`{{icon "${b.dataset.icon}"}}`);
    label.textContent = 'copied';
  } catch {
    label.textContent = 'copy failed';
  }
  b.dataset.done = '';
  setTimeout(() => { label.textContent = b.dataset.icon; delete b.dataset.done; }, 1200);
});

// Theme builder: the form overrides the variables on <html> while you tune, and writes the CSS to copy.
const COLORS = [['--bg', 'Page'], ['--card', 'Cards, menus'], ['--field', 'Inputs'], ['--fg', 'Text, primary'], ['--muted', 'Secondary text'],
  ['--on-fg', 'Text on primary'], ['--accent', 'Accent'], ['--ok', 'Success'], ['--warn', 'Warning'], ['--fail', 'Danger']];
// base colours: [light, dark] for the neutral variables; zinc is the kit's own
const BASES = {
  zinc: { '--bg': ['#f3f3f5', '#0e0f11'], '--card': ['#ffffff', '#16171a'], '--field': ['#ffffff', '#121315'], '--fg': ['#18181b', '#ececee'], '--muted': ['#62656d', '#8b8e96'], '--on-fg': ['#ffffff', '#0e0f11'] },
  slate: { '--bg': ['#f1f5f9', '#0b1120'], '--card': ['#ffffff', '#0f172a'], '--field': ['#ffffff', '#0b1222'], '--fg': ['#0f172a', '#e2e8f0'], '--muted': ['#64748b', '#94a3b8'], '--on-fg': ['#ffffff', '#0f172a'] },
  stone: { '--bg': ['#f5f5f4', '#0f0e0d'], '--card': ['#ffffff', '#1c1917'], '--field': ['#ffffff', '#151311'], '--fg': ['#1c1917', '#e7e5e4'], '--muted': ['#78716c', '#a8a29e'], '--on-fg': ['#ffffff', '#1c1917'] },
  neutral: { '--bg': ['#f5f5f5', '#0a0a0a'], '--card': ['#ffffff', '#171717'], '--field': ['#ffffff', '#121212'], '--fg': ['#171717', '#ededed'], '--muted': ['#737373', '#a3a3a3'], '--on-fg': ['#ffffff', '#0a0a0a'] },
};
// WCAG contrast ratio of two #rrggbb colours
function contrast(a, b) {
  const lum = (h) => [1, 3, 5].map((i) => parseInt(h.slice(i, i + 2), 16) / 255).map((c) => (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4)).reduce((s, c, i) => s + c * [0.2126, 0.7152, 0.0722][i], 0);
  const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p);
  return (x + 0.05) / (y + 0.05);
}
function themer() {
  const f = document.getElementById('themer'), root = document.documentElement;
  if (!f) return;
  const el = (n) => f.elements[n];
  const rows = document.getElementById('themer-rows');
  for (const [v, label] of COLORS) {
    rows.insertAdjacentHTML('beforeend', `<tr><td><code>${v}</code> <span class="hint">${label}</span></td><td><input type="color" name="${v}-l" aria-label="${v} light"></td><td><input type="color" name="${v}-d" aria-label="${v} dark"></td></tr>`);
  }
  const pair = (v) => [el(v + '-l').value, el(v + '-d').value];
  const props = () => {
    const p = {};
    for (const [v] of COLORS) p[v] = `light-dark(${pair(v).join(',')})`;
    p['--r'] = el('r').value + 'px';
    p['--primary'] = el('fill').checked ? 'var(--accent)' : 'var(--fg)';
    if (el('font').value) p['--font'] = el('font').value;
    if (el('shadow').value) p['--shadow'] = el('shadow').value;
    return p;
  };
  // what the page shows with no palette and no overrides, to leave unchanged values out of the CSS
  const read = () => {
    const s = getComputedStyle(root), v = {};
    for (const [n] of COLORS) v[n] = (s.getPropertyValue(n).match(/#[0-9a-f]{6}/gi) || []).join(',');
    v['--r'] = s.getPropertyValue('--r').trim();
    return v;
  };
  const clear = () => ['--r', '--primary', '--font', '--shadow', ...COLORS.map((c) => c[0])].forEach((v) => root.style.removeProperty(v));
  const pal = root.dataset.palette;
  delete root.dataset.palette;
  const defaults = read();
  if (pal) root.dataset.palette = pal;

  const update = () => {
    const name = el('name').value.trim().replace(/[^a-z0-9-]/gi, '') || 'mine', p = props(), lines = [];
    for (const [v] of COLORS) if (pair(v).join(',') !== defaults[v]) lines.push(`${v}:${p[v]};`);
    if (p['--r'] !== defaults['--r']) lines.push(`--r:${p['--r']};`);
    if (!el('fill').checked) lines.push('--primary:var(--fg);');
    for (const v of ['--font', '--shadow']) if (p[v]) lines.push(`${v}:${p[v]};`);
    document.querySelector('#themecss pre').textContent = `[data-palette=${name}]{\n  ${lines.join('\n  ')}\n}`;
    f.querySelector('[data-rv]').textContent = el('r').value + ' px';
    // contrast in the mode on screen
    const i = matchMedia('(prefers-color-scheme: dark)').matches && root.dataset.theme !== 'light' || root.dataset.theme === 'dark' ? 1 : 0;
    const c = (v) => pair(v)[i], fill = el('fill').checked ? c('--accent') : c('--fg');
    document.getElementById('themer-contrast').innerHTML = [['Text', c('--fg'), c('--card')], ['Secondary text', c('--muted'), c('--card')], ['Links', c('--accent'), c('--card')], ['Primary button', c('--on-fg'), fill], ['Danger text', c('--fail'), c('--card')]]
      .map(([label, a, b]) => { const r = contrast(a, b); return `<span class="chip ${r >= 4.5 ? 'ok' : r >= 3 ? 'warn' : 'fail'}">${label} ${r.toFixed(1)}:1</span>`; }).join('');
  };
  const apply = () => {
    Object.entries(props()).forEach(([k, v]) => root.style.setProperty(k, v));
    if (!el('font').value) root.style.removeProperty('--font');
    if (!el('shadow').value) root.style.removeProperty('--shadow');
    update();
  };
  const load = () => {
    clear();
    const v = read();
    for (const [n] of COLORS) [el(n + '-l').value, el(n + '-d').value] = v[n].split(',');
    el('r').value = parseInt(v['--r']) || 0;
    el('fill').checked = !!root.dataset.palette;
    el('font').value = el('shadow').value = '';
    update();
  };
  // a new palette brings its accent; the rest of your edits stay
  const accent = () => {
    root.style.removeProperty('--accent');
    [el('--accent-l').value, el('--accent-d').value] = read()['--accent'].split(',');
    el('fill').checked = !!root.dataset.palette;
    apply();
  };
  f.addEventListener('submit', (e) => e.preventDefault());
  f.addEventListener('input', (e) => (e.target.name === 'name' ? update() : apply()));
  f.addEventListener('click', (e) => {
    if (e.target.closest('[data-reset]')) return load();
    const b = e.target.closest('[data-base]');
    if (!b) return;
    for (const [v, [l, d]] of Object.entries(BASES[b.dataset.base])) [el(v + '-l').value, el(v + '-d').value] = [l, d];
    apply();
  });
  document.addEventListener('click', (e) => {
    if (e.target.closest('[data-palette-set]')) setTimeout(accent); // after ui.js switches
    if (e.target.closest('[data-theme-set]')) setTimeout(update); // contrast follows the mode
  });
  load();
}
document.addEventListener('DOMContentLoaded', themer);
