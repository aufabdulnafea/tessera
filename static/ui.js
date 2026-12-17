// Theme: system (default), light or dark, kept in localStorage. The inline script in <head> (tessera.ThemeJS) applies it before first paint.
function setTheme(t) {
  if (t === 'system') { delete document.documentElement.dataset.theme; localStorage.removeItem('theme'); } else { document.documentElement.dataset.theme = t; localStorage.setItem('theme', t); }
  document.querySelectorAll('[data-theme-set]').forEach((b) => b.setAttribute('aria-checked', b.dataset.themeSet === t));
  barColor();
}
// the phone status bar takes the page background, which a palette may change; "system" with the default palette keeps each meta's own colour for its media query
function barColor() {
  const r = document.documentElement, own = !r.dataset.theme && !r.dataset.palette, bg = getComputedStyle(document.body).backgroundColor;
  document.querySelectorAll('meta[name=theme-color]').forEach((m) => {
    m.dataset.own ??= m.content;
    m.content = own ? m.dataset.own : bg;
  });
}
// Palette: a named set of variables in CSS ([data-palette=name]); "" is the default. Kept in localStorage.
function setPalette(p) {
  if (p) { document.documentElement.dataset.palette = p; localStorage.setItem('palette', p); } else { delete document.documentElement.dataset.palette; localStorage.removeItem('palette'); }
  document.querySelectorAll('[data-palette-set]').forEach((b) => b.setAttribute('aria-checked', b.dataset.paletteSet === p));
  barColor();
}
document.addEventListener('DOMContentLoaded', () => {
  setTheme(document.documentElement.dataset.theme || 'system');
  setPalette(document.documentElement.dataset.palette || '');
  document.querySelectorAll('dialog[data-open]').forEach(openDialog); // server-rendered popups, e.g. two-factor setup
});

// Popups. On touch screens the sheet opens without focusing a field: an autofocus would pop the keyboard
// mid-slide and shove the sheet around. People tap the field when they are ready, as in native apps.
const coarse = matchMedia('(pointer: coarse)');
function openDialog(d) {
  if (d.hasAttribute('data-closing')) return void d.removeAttribute('data-closing'); // reopened mid-exit: stay open
  if (d.open) return;
  if (!coarse.matches) return d.showModal();
  d.querySelectorAll('[autofocus]').forEach((f) => f.removeAttribute('autofocus'));
  d.showModal();
  d.tabIndex = -1; // focus the sheet itself: a focused close button would show a focus ring
  d.focus({ preventScroll: true });
}
// Closing plays the exit animation first, then really closes, so the sheet slides away instead of vanishing.
function dismiss(d) {
  if (!d?.open || d.hasAttribute('data-closing')) return;
  d.setAttribute('data-closing', '');
  Promise.all(d.getAnimations().map((a) => a.finished)).catch(() => {}).then(() => {
    if (!d.hasAttribute('data-closing')) return; // reopened meanwhile
    d.close();
    d.removeAttribute('data-closing');
    d.style.removeProperty('transform');
    d.style.removeProperty('--pull');
  });
}
document.addEventListener('click', (e) => {
  const b = e.target.closest('[data-theme-set]');
  if (b) setTheme(b.dataset.themeSet);
  const pb = e.target.closest('[data-palette-set]');
  if (pb) setPalette(pb.dataset.paletteSet);
  document.querySelectorAll('details.menu[open]').forEach((m) => { if (b || !m.contains(e.target)) m.open = false; });
});
document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') document.querySelectorAll('details.menu[open]').forEach((m) => { m.open = false; m.querySelector('summary').focus(); });
});
// Arrow keys move through any open menu, wrapping at the ends.
document.addEventListener('keydown', (e) => {
  const m = e.target.closest?.('[role=menu]');
  if (!m || (e.key !== 'ArrowDown' && e.key !== 'ArrowUp')) return;
  e.preventDefault();
  const items = [...m.querySelectorAll('button:not(:disabled)')];
  items[(items.indexOf(e.target) + (e.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length]?.focus();
});
// Left and right arrows move between tabs and select them.
document.addEventListener('keydown', (e) => {
  const l = e.target.closest?.('[role=tablist]');
  if (!l || (e.key !== 'ArrowRight' && e.key !== 'ArrowLeft')) return;
  e.preventDefault();
  const items = [...l.querySelectorAll('[role=tab]')];
  const t = items[(items.indexOf(e.target) + (e.key === 'ArrowRight' ? 1 : -1) + items.length) % items.length];
  t?.focus();
  t?.click();
});
// Recovery codes are shown once: Escape must not dismiss them.
// Escape and Android's back gesture fire cancel: animate out like any other close. Chrome makes cancel
// uncancelable without a recent user gesture; the dialog then just closes.
document.addEventListener('cancel', (e) => {
  if (!e.target.matches('dialog')) return;
  if (e.cancelable) e.preventDefault();
  if (!e.target.matches('[data-lock]')) dismiss(e.target);
}, true);

// Alpine components (the CSP build allows no inline code, so they live here). Add your own the same way in your app's JS.
document.addEventListener('alpine:init', () => {
  Alpine.data('confirm', () => ({
    open: false,
    toggle() {
      this.open = !this.open;
      if (this.open) this.$nextTick(() => this.$root.querySelector('[role=menuitem]')?.focus()); // menus only; plain confirms have no items
    },
    close() { this.open = false; },
    esc() { this.open = false; this.$root.querySelector('button')?.focus(); },
  }));
  // Tabs: x-data="tabs" data-tab="first" on the wrapper; tabs call show('name'), panels use x-show="is('name')".
  Alpine.data('tabs', () => ({
    tab: '',
    init() { this.tab = this.$root.dataset.tab || ''; },
    is(t) { return this.tab === t; },
    show(t) { this.tab = t; },
  }));
  Alpine.data('reveal', () => ({
    shown: false,
    get type() { return this.shown ? 'text' : 'password'; },
    toggle() { this.shown = !this.shown; this.$el.setAttribute('aria-label', this.shown ? 'Hide password' : 'Show password'); },
  }));
  Alpine.data('copy', () => ({
    label: '',
    done: false,
    init() { this.label = this.$root.dataset.label || 'Copy'; },
    async copy() {
      const text = this.$refs.src.textContent.trim();
      try {
        await navigator.clipboard.writeText(text);
      } catch { // no clipboard API on plain-http pages (a LAN address): copy through a hidden textarea
        const t = document.createElement('textarea');
        t.value = text;
        t.style.position = 'fixed';
        t.style.opacity = '0';
        document.body.append(t);
        t.select();
        const ok = document.execCommand('copy');
        t.remove();
        if (!ok) {
          getSelection().selectAllChildren(this.$refs.src);
          this.label = 'Press Ctrl+C';
          return;
        }
      }
      const base = this.$root.dataset.label || 'Copy';
      this.done = true;
      this.label = 'Copied';
      setTimeout(() => { this.done = false; this.label = base; }, 1600);
    },
  }));
  // Server responses carry HX-Trigger {"toast":{msg,ok}}; htmx fires it as a DOM event.
  Alpine.data('toasts', () => ({
    items: [],
    n: 0,
    init() { document.body.addEventListener('toast', (e) => this.add(e.detail)); },
    add(d) {
      const id = ++this.n;
      this.items.push({ id, msg: d.msg, ok: d.ok });
      setTimeout(() => this.remove(id), d.ok ? 3500 : 7000);
    },
    remove(id) { this.items = this.items.filter((t) => t.id !== id); },
  }));
});

const modal = () => document.getElementById('modal');
document.addEventListener('htmx:afterSwap', (e) => {
  if (e.detail.target.id === 'modal-body') openDialog(modal());
  // a target marked data-rise animates content an htmx swap just delivered; a full page load renders it still
  if (e.detail.target.hasAttribute('data-rise')) e.detail.target.classList.add('fresh');
});
document.addEventListener('saved', () => dismiss(modal()));
document.addEventListener('click', (e) => {
  dismiss(e.target.closest('[data-close]')?.closest('dialog[open]'));
  const o = e.target.closest('[data-dialog]');
  if (o) openDialog(document.getElementById(o.dataset.dialog));
});
// Click on the backdrop closes any popup, except locked ones. The click must also start there,
// so a text selection dragged out of the card doesn't close it; the rect check skips the card's padding.
const outside = (e) => {
  const d = e.target;
  if (d.tagName !== 'DIALOG' || !d.open || d.matches('[data-lock]')) return false;
  const r = d.getBoundingClientRect();
  return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
};
let downOutside = null;
document.addEventListener('pointerdown', (e) => { downOutside = outside(e) ? e.target : null; });
document.addEventListener('click', (e) => { if (downOutside && downOutside === e.target && outside(e)) dismiss(e.target); downOutside = null; });
// Phones: drag a sheet down by its header to dismiss it, like a native sheet. A short or slow drag snaps back.
const phone = matchMedia('(max-width: 640px)');
let drag = null;
document.addEventListener('pointerdown', (e) => {
  const head = e.pointerType !== 'mouse' && phone.matches && e.target.closest('dialog[open]:not([data-lock],[data-closing]) .modalhead');
  if (!head || e.target.closest('a,button,input,select,textarea')) return;
  drag = { d: head.closest('dialog'), y0: e.clientY, y: e.clientY, t: e.timeStamp, v: 0, dy: 0 };
  drag.d.setAttribute('data-drag', '');
});
document.addEventListener('pointermove', (e) => {
  if (!drag) return;
  const raw = e.clientY - drag.y0;
  drag.dy = raw > 0 ? raw : -Math.sqrt(-raw) * 2; // upward pulls meet resistance, like iOS
  drag.v = (e.clientY - drag.y) / Math.max(1, e.timeStamp - drag.t);
  drag.y = e.clientY;
  drag.t = e.timeStamp;
  drag.d.style.transform = `translateY(${drag.dy}px)`;
  drag.d.style.setProperty('--pull', Math.max(0, drag.dy / drag.d.offsetHeight).toFixed(3));
});
const drop = () => {
  if (!drag) return;
  const { d, dy, v } = drag;
  drag = null;
  d.removeAttribute('data-drag');
  if (dy > d.offsetHeight / 3 || (dy > 24 && v > 0.5)) return dismiss(d); // exit continues from where the finger let go
  d.style.removeProperty('transform');
  d.style.removeProperty('--pull');
};
document.addEventListener('pointerup', drop);
document.addEventListener('pointercancel', drop);
// Server-rendered popups live at their own URL: closing one goes back.
document.addEventListener('close', (e) => { if (e.target.dataset.back) location.href = e.target.dataset.back; }, true);
document.addEventListener('close', (e) => {
  if (e.target.id === 'modal') document.getElementById('modal-body').replaceChildren();
}, true);

// Polling: an element with data-poll (and hx-trigger="every 2s") sends back the version it shows, so the
// server can answer 204 "unchanged" (tessera.Unchanged). It skips a poll while the tab is hidden or a menu or
// confirm inside it is open (x-bind:data-armed="open"), so a refresh never yanks it away.
document.addEventListener('htmx:configRequest', (e) => {
  if (e.detail.elt.hasAttribute('data-poll') && e.detail.elt.dataset.v) e.detail.headers['X-Version'] = e.detail.elt.dataset.v;
});
document.addEventListener('htmx:afterRequest', (e) => {
  const v = e.detail.elt.hasAttribute('data-poll') && e.detail.successful && e.detail.xhr.getResponseHeader('X-Version');
  if (v) e.detail.elt.dataset.v = v;
});
document.addEventListener('htmx:beforeRequest', (e) => {
  const el = e.detail.elt;
  if (el.hasAttribute('data-poll') && (document.hidden || el.querySelector('[data-armed="true"]'))) e.preventDefault();
});

// On-screen keyboard: browsers shrink only the visual viewport, so bottom sheets would sit behind it.
// Expose its height (--kb) and the visible height (--vvh) to CSS, and keep the focused field in view.
const vv = window.visualViewport;
if (vv) {
  const fit = () => {
    const kb = Math.max(0, Math.round(innerHeight - vv.height - vv.offsetTop));
    const root = document.documentElement;
    root.style.setProperty('--kb', kb + 'px');
    root.style.setProperty('--vvh', vv.height + 'px');
    root.toggleAttribute('data-kb', kb > 80); // smaller gaps are toolbars, not a keyboard
    if (kb > 80) document.activeElement?.closest('dialog')?.contains(document.activeElement) && document.activeElement.scrollIntoView({ block: 'nearest' });
  };
  vv.addEventListener('resize', fit);
  vv.addEventListener('scroll', fit);
}

// Installed app: lock zoom (iOS ignores user-scalable but honours maximum-scale and gesture events).
if (matchMedia('(display-mode: standalone)').matches || navigator.standalone) {
  document.querySelector('meta[name=viewport]').content += ', maximum-scale=1, user-scalable=no';
  document.addEventListener('gesturestart', (e) => e.preventDefault());
}

// Auth forms (main.auth): spinner on the submit button, and no double posts while the page loads.
document.addEventListener('submit', (e) => {
  if (!e.target.closest('main.auth')) return;
  if (e.target.dataset.sent) return e.preventDefault();
  e.target.dataset.sent = '1';
  e.target.querySelector('.btn.primary')?.classList.add('busy');
});
addEventListener('pageshow', () => document.querySelectorAll('main.auth form').forEach((f) => { delete f.dataset.sent; f.querySelector('.busy')?.classList.remove('busy'); }));
// Android: a long press on a tab, button or link opens the browser's context menu; a native app shows none.
// Touch only, so a right-click on desktop still works; text fields, code and text selections keep theirs.
addEventListener('contextmenu', (e) => {
  const touch = e.pointerType ? e.pointerType === 'touch' : matchMedia('(hover: none)').matches;
  if (touch && e.target.closest('a,button,summary,img,svg,.btn,[role=menuitem]') && !getSelection().toString()) e.preventDefault();
});

// Phones: tab pages slide like a native pager. A tab tap or a sideways swipe leaves the direction (and how far
// the finger already dragged the page) for the next page's inline script; CSS plays the slide as a view transition.
const root = document.documentElement;
const tabs = () => [...document.querySelectorAll('header.top nav a')];
const here = () => tabs().findIndex((a) => a.hasAttribute('aria-current'));
const slideTo = (a, dx = 0) => {
  const dir = tabs().indexOf(a) > here() ? 'fwd' : 'back';
  sessionStorage.vt = `${dir} ${Date.now()} ${Math.round(dx)}`;
  root.dataset.dir = dir; // the tab bar drops its blur before the old page is captured
};
document.addEventListener('click', (e) => {
  const a = e.target.closest('header.top nav a:not([aria-current])');
  if (a && phone.matches && !e.defaultPrevented && !(e.metaKey || e.ctrlKey || e.shiftKey || e.altKey)) slideTo(a);
});
addEventListener('pagehide', () => delete root.dataset.dir); // a back/forward restore must not replay it
if (root.dataset.dir) setTimeout(() => delete root.dataset.dir, 500); // slide done: the tab bar gets its blur back
// Touch events, not pointer events: the browser keeps its own scrolling (over fields too) and only a clearly
// sideways drag is taken over, by cancelling that touchmove before scrolling starts.
let sw = null;
const scrollsX = (el) => { for (; el && el !== document.body; el = el.parentElement) if (el.scrollWidth > el.clientWidth && getComputedStyle(el).overflowX !== 'visible') return true; return false; };
document.addEventListener('touchstart', (e) => {
  const m = document.querySelector('main.wrap'), p = e.touches[0];
  // anywhere but the bars, open popups, sideways scrollers and the screen edges (system back gesture)
  sw = e.touches.length === 1 && phone.matches && m && here() >= 0 && !drag && !document.querySelector('dialog[open]')
    && !e.target.closest('header.top,.toasts,[role=menu]') && !scrollsX(e.target) && p.clientX > 20 && p.clientX < innerWidth - 20
    ? { m, x0: p.clientX, y0: p.clientY, x: p.clientX, t: e.timeStamp, v: 0, dx: 0, on: false } : null;
}, { passive: true });
document.addEventListener('touchmove', (e) => {
  if (!sw) return;
  if (e.touches.length > 1) return void release(); // pinch: not a swipe
  const p = e.touches[0], dx = p.clientX - sw.x0, dy = p.clientY - sw.y0;
  if (!sw.on) {
    if (Math.abs(dx) < 10 && Math.abs(dy) < 10) return;
    if (Math.abs(dy) >= Math.abs(dx) || !e.cancelable) return void (sw = null); // vertical, or the browser already scrolls
    sw.on = true;
    sw.m.style.transition = 'none';
    document.activeElement?.blur?.(); // a focused field would keep the keyboard up mid-swipe
  }
  e.preventDefault();
  sw.to = tabs()[here() + (dx < 0 ? 1 : -1)];
  sw.dx = sw.to ? dx : dx / 4; // no tab that way: rubber-band
  sw.v = (p.clientX - sw.x) / Math.max(1, e.timeStamp - sw.t);
  sw.x = p.clientX;
  sw.t = e.timeStamp;
  sw.m.style.transform = `translateX(${sw.dx}px)`;
}, { passive: false });
const release = (e) => {
  if (!sw) return;
  const { m, dx, v, to, on } = sw;
  sw = null;
  if (!on) return;
  if (e?.type === 'touchend' && to && (Math.abs(dx) > innerWidth / 3 || (Math.abs(dx) > 30 && v * dx > 0 && Math.abs(v) > 0.4))) {
    slideTo(to, dx);
    return void (location.href = to.href); // the page stays where the finger left it; the transition carries it on
  }
  m.style.transition = 'transform .4s cubic-bezier(.32,.72,0,1)';
  m.style.transform = '';
};
document.addEventListener('touchend', release);
document.addEventListener('touchcancel', release);
addEventListener('pageshow', () => document.querySelector('main.wrap')?.style.removeProperty('transform')); // back from bfcache mid-swipe
