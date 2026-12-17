// NBTEditor interface: file selector → saves browser → editor.
// Go owns the open document; every edit goes through it and comes back as
// a fresh tree, so this file only renders and collects input.

const api = window.go.main.App;
const rt = window.runtime;

const $main = document.getElementById('main');
const $titlebar = document.getElementById('titlebar');
const $modalRoot = document.getElementById('modal-root');
const $toasts = document.getElementById('toasts');

// ---------------------------------------------------------------- helpers

function h(tag, attrs = {}, ...children) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v == null || v === false) continue;
    if (k === 'class') el.className = v;
    else if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
    else if (k === 'html') el.innerHTML = v;
    else el.setAttribute(k, v === true ? '' : v);
  }
  for (const c of children.flat()) {
    if (c == null || c === false) continue;
    el.append(c instanceof Node ? c : document.createTextNode(String(c)));
  }
  return el;
}

const ICONS = {
  chevron: '<path d="M6 4l4 4-4 4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>',
  back: '<path d="M10 3.5L5.5 8 10 12.5" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>',
  folder: '<path d="M1.75 4.25c0-.83.67-1.5 1.5-1.5h3.1l1.5 1.6h4.9c.83 0 1.5.67 1.5 1.5v6.4c0 .83-.67 1.5-1.5 1.5H3.25c-.83 0-1.5-.67-1.5-1.5z" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"/>',
  file: '<path d="M4 1.75h5l3.25 3.25v9.25H4z M9 1.75V5h3.25" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"/>',
  star: '<path d="M8 1.9l1.85 3.85 4.2.55-3.07 2.92.78 4.18L8 11.38l-3.76 2.02.78-4.18L1.95 6.3l4.2-.55z" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"/>',
  starOn: '<path d="M8 1.9l1.85 3.85 4.2.55-3.07 2.92.78 4.18L8 11.38l-3.76 2.02.78-4.18L1.95 6.3l4.2-.55z" fill="currentColor" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"/>',
  x: '<path d="M4.5 4.5l7 7m0-7l-7 7" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>',
  search: '<circle cx="7" cy="7" r="4.5" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="M10.5 10.5L14 14" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>',
  plus: '<path d="M8 3.5v9M3.5 8h9" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>',
  pencil: '<path d="M10.8 2.7l2.5 2.5-7.6 7.6-3.2.7.7-3.2z" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"/>',
  trash: '<path d="M2.75 4.25h10.5M6.25 4V2.75h3.5V4M4 4.25l.6 9h6.8l.6-9" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round" stroke-linecap="round"/>',
  warn: '<path d="M8 2l6.5 11.5h-13z" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"/><path d="M8 6.5v3.2" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/><circle cx="8" cy="11.6" r=".85" fill="currentColor"/>',
  expand: '<path d="M4 6l4 4 4-4" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 2.5h8M4 13.5h8" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/>',
  collapse: '<path d="M4 10l4-4 4 4" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 2.5h8M4 13.5h8" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/>',
  copy: '<rect x="5.25" y="5.25" width="8" height="8.5" rx="1.5" fill="none" stroke="currentColor" stroke-width="1.3"/><path d="M10.75 5.25V3.5c0-.83-.67-1.5-1.5-1.5H4.25c-.83 0-1.5.67-1.5 1.5v6.5c0 .83.67 1.5 1.5 1.5h1" fill="none" stroke="currentColor" stroke-width="1.3"/>',
  reveal: '<path d="M6.5 3H3.75c-.83 0-1.5.67-1.5 1.5v7.75c0 .83.67 1.5 1.5 1.5h7.75c.83 0 1.5-.67 1.5-1.5V9.5 M9 2.25h4.75V7 M13.5 2.5L7.5 8.5" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"/>',
  globe: '<path d="M3 5.5L8 3l5 2.5v5L8 13l-5-2.5z M3 5.5L8 8l5-2.5 M8 8v5" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"/>',
};

function icon(name) {
  const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  s.setAttribute('viewBox', '0 0 16 16');
  s.setAttribute('aria-hidden', 'true');
  s.innerHTML = ICONS[name];
  return s;
}

function basename(p) {
  const parts = p.replace(/\/+$/, '').split('/');
  return parts[parts.length - 1] || p;
}

function tildify(p) {
  return state.home?.homeDir && p.startsWith(state.home.homeDir) ? '~' + p.slice(state.home.homeDir.length) : p;
}

const rtf = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' });
function ago(ms) {
  if (!ms) return '';
  const sec = (ms - Date.now()) / 1000;
  const steps = [[60, 'second'], [60, 'minute'], [24, 'hour'], [7, 'day'], [4.35, 'week'], [12, 'month'], [Infinity, 'year']];
  let v = sec;
  for (const [n, unit] of steps) {
    if (Math.abs(v) < n) return rtf.format(Math.round(v), unit);
    v /= n;
  }
  return '';
}

function size(bytes) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

function errText(e) {
  return String(e?.message ?? e).replace(/^(changed-on-disk|world-in-use): /, '');
}

// ---------------------------------------------------------------- NBT types

const T = { Byte: 1, Short: 2, Int: 3, Long: 4, Float: 5, Double: 6, ByteArray: 7, String: 8, List: 9, Compound: 10, IntArray: 11, LongArray: 12 };
const TYPE_INFO = {
  1: { name: 'Byte', badge: 'B', cls: 'num' },
  2: { name: 'Short', badge: 'S', cls: 'num' },
  3: { name: 'Int', badge: 'I', cls: 'num' },
  4: { name: 'Long', badge: 'L', cls: 'num' },
  5: { name: 'Float', badge: 'F', cls: 'num' },
  6: { name: 'Double', badge: 'D', cls: 'num' },
  7: { name: 'Byte Array', badge: '[B]', cls: 'arr' },
  8: { name: 'String', badge: 'Aa', cls: 'str' },
  9: { name: 'List', badge: '[ ]', cls: 'list' },
  10: { name: 'Compound', badge: '{ }', cls: 'comp' },
  11: { name: 'Int Array', badge: '[I]', cls: 'arr' },
  12: { name: 'Long Array', badge: '[L]', cls: 'arr' },
};
const ARRAY_ELEM = { 7: T.Byte, 11: T.Int, 12: T.Long };
const isArray = (t) => t in ARRAY_ELEM;
const isContainer = (t) => t === T.List || t === T.Compound || isArray(t);

function typeBadge(t) {
  const info = TYPE_INFO[t];
  return h('span', { class: `type ${info.cls}`, title: info.name }, info.badge);
}

// Children of a node as rows: compound/list children, or array elements.
function childrenOf(node) {
  if (isArray(node.t)) return (node.v || []).map((v) => ({ t: ARRAY_ELEM[node.t], n: '', v: String(v) }));
  return node.c || [];
}

function childCount(node) {
  return isArray(node.t) ? (node.v || []).length : (node.c || []).length;
}

function summary(node) {
  const n = childCount(node);
  if (node.t === T.Compound) return `${n} ${n === 1 ? 'entry' : 'entries'}`;
  if (node.t === T.List) return n ? `${n} × ${TYPE_INFO[node.e].name}` : 'empty list';
  return `${n} ${n === 1 ? 'value' : 'values'}`;
}

const keyOf = (path) => JSON.stringify(path);

// ---------------------------------------------------------------- state

const state = {
  screen: 'loading',
  home: null,
  browse: null,
  browseQuery: '',
  openWorlds: new Set(),
  doc: null,
  expanded: new Set(),
  selected: null,
  query: '',
  limits: new Map(),
  editing: null, // { key, field: 'value' | 'name' }
  homeOpen: new Set(), // which home folder lists are expanded
  pathDraft: '',
};

const PAGE = 200;

// ---------------------------------------------------------------- modal & toast

function modal({ title, body, content, buttons, onEnter }) {
  return new Promise((resolve) => {
    const prevFocus = document.activeElement;
    const close = (value) => {
      backdrop.remove();
      document.removeEventListener('keydown', onKey, true);
      prevFocus?.focus?.();
      resolve(value);
    };
    const onKey = (e) => {
      if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); close(null); }
      if (e.key === 'Enter' && !e.isComposing) {
        e.preventDefault(); e.stopPropagation();
        if (onEnter) onEnter(close);
        else close(buttons.find((b) => b.kind === 'primary' || b.kind === 'danger')?.value ?? null);
      }
    };
    const btns = buttons.map((b) => h('button', {
      class: `btn ${b.kind || ''} ${b.left ? 'left' : ''}`,
      onclick: () => (b.onClick ? b.onClick(close) : close(b.value)),
    }, b.label));
    const box = h('div', { class: 'modal', role: 'dialog', 'aria-modal': 'true' },
      h('h3', {}, title),
      body ? h('p', {}, body) : null,
      content || null,
      h('div', { class: 'buttons' }, btns));
    const backdrop = h('div', { class: 'modal-backdrop', onmousedown: (e) => { if (e.target === backdrop) close(null); } }, box);
    $modalRoot.append(backdrop);
    document.addEventListener('keydown', onKey, true);
    const focusTarget = box.querySelector('input, select') || btns.find((b) => b.classList.contains('primary')) || btns[btns.length - 1];
    focusTarget?.focus();
  });
}

function toast(message, { kind = '', action, timeout = 4000 } = {}) {
  const el = h('div', { class: `toast ${kind}` }, h('span', {}, message));
  if (action) el.append(h('button', { onclick: () => { action.fn(); el.remove(); } }, action.label));
  $toasts.append(el);
  setTimeout(() => el.remove(), kind === 'error' ? Math.max(timeout, 6000) : timeout);
}

// ---------------------------------------------------------------- navigation

// Resolves true if it's fine to leave the open document.
async function confirmLeave() {
  if (!state.doc?.dirty) return true;
  const choice = await modal({
    title: `Save changes to ${state.doc.name}?`,
    body: 'Your edits will be lost if you leave without saving.',
    buttons: [
      { label: "Don't Save", value: 'discard', left: true },
      { label: 'Cancel', value: null },
      { label: 'Save', value: 'save', kind: 'primary' },
    ],
  });
  if (choice === 'discard') return true;
  if (choice === 'save') return save();
  return false;
}

async function leaveEditor() {
  if (state.doc) await api.CloseFile();
  state.doc = null;
  state.editing = null;
}

async function goHome() {
  if (!(await confirmLeave())) return;
  await leaveEditor();
  state.home = await api.Home();
  state.screen = 'home';
  render();
}

async function openFolder(folder, { remember = true } = {}) {
  if (!(await confirmLeave())) return false;
  try {
    const browse = await api.OpenFolder(folder, remember);
    await leaveEditor();
    if (state.browse?.folder !== browse.folder) {
      state.openWorlds = new Set();
      state.browseQuery = '';
    }
    state.browse = browse;
    state.screen = 'browse';
    if (remember) state.home = await api.Home();
    // A single world opens straight to its files.
    const worlds = browse.groups.flatMap((g) => g.worlds);
    if (worlds.length === 1) state.openWorlds.add(worlds[0].path);
    render();
    return true;
  } catch (e) {
    toast(errText(e), { kind: 'error' });
    return false;
  }
}

async function backToSaves() {
  if (state.browse) return openFolder(state.browse.folder, { remember: false });
  if (state.doc?.worldPath) {
    const savesDir = state.doc.worldPath.replace(/\/[^/]+\/?$/, '');
    return openFolder(savesDir);
  }
}

async function openFile(path) {
  if (state.doc && state.doc.path !== path && !(await confirmLeave())) return false;
  try {
    const doc = await api.OpenFile(path);
    showDoc(doc);
    return true;
  } catch (e) {
    toast(errText(e), { kind: 'error' });
    return false;
  }
}

function showDoc(doc) {
  state.doc = doc;
  state.expanded = new Set([keyOf([])]);
  state.limits = new Map();
  state.query = '';
  state.editing = null;
  state.selected = keyOf([]);
  // Open the compound most files keep everything in: level.dat's Data, the
  // data/*.dat "data", or a lone child compound.
  const kids = (doc.root.t === T.Compound && doc.root.c) || [];
  const main = kids.find((c) => c.t === T.Compound && (c.n === 'Data' || c.n === 'data'))
    || (kids.length === 1 && kids[0].t === T.Compound ? kids[0] : null);
  if (main) state.expanded.add(keyOf([main.n]));
  state.screen = 'editor';
  render();
  document.querySelector('.tree')?.focus();
}

async function chooseFolder() {
  const folder = await api.ChooseFolder();
  if (folder) openFolder(folder);
}

async function chooseFile() {
  const file = await api.ChooseFile();
  if (file) openFile(file);
}

async function openDropped(paths) {
  if (!paths?.[0]) return;
  const r = await api.ResolvePath(paths[0]);
  if (r.kind === 'dir') openFolder(r.path);
  else if (r.kind === 'file') openFile(r.path);
}

// ---------------------------------------------------------------- render

function render() {
  document.body.dataset.screen = state.screen;
  $titlebar.replaceChildren();
  $main.replaceChildren();
  if (state.screen === 'home') renderHome();
  else if (state.screen === 'browse') renderBrowse();
  else if (state.screen === 'editor') renderEditor();
  else $main.append(h('div', { class: 'loading' }, 'Loading…'));
}

function title(main, sub) {
  return h('div', { class: 'title' }, h('strong', {}, main), sub ? h('span', {}, sub) : null);
}

function searchBox(placeholder, value, onInput) {
  let timer;
  const input = h('input', {
    type: 'search', placeholder, value, spellcheck: 'false', 'aria-label': placeholder,
    oninput: (e) => { clearTimeout(timer); timer = setTimeout(() => onInput(e.target.value), 120); },
    onkeydown: (e) => {
      if (e.key === 'Escape') { e.target.value = ''; onInput(''); e.target.blur(); }
      if (e.key === 'ArrowDown') { e.preventDefault(); document.querySelector('.tree')?.focus(); }
    },
  });
  return h('label', { class: 'search' }, icon('search'), input);
}

function starButton(folder) {
  const on = state.home?.default === folder;
  return h('button', {
    class: `icon-btn ${on ? 'on' : ''}`,
    title: on ? 'Default folder (opens on launch). Click to unset.' : 'Make this the default folder, opened on launch',
    onclick: async (e) => {
      e.stopPropagation();
      await api.SetDefault(on ? '' : folder);
      state.home = await api.Home();
      render();
    },
  }, icon(on ? 'starOn' : 'star'));
}

// Open-in-Finder and copy-path buttons for a folder.
function pathButtons(path, { missing = false } = {}) {
  return [
    missing ? null : h('button', {
      class: 'icon-btn', title: 'Open in Finder',
      onclick: async (e) => {
        e.stopPropagation();
        try { await api.OpenInFinder(path); } catch (err) { toast(errText(err), { kind: 'error' }); }
      },
    }, icon('reveal')),
    h('button', {
      class: 'icon-btn', title: 'Copy folder path',
      onclick: async (e) => {
        e.stopPropagation();
        if (await rt.ClipboardSetText(path)) toast('Copied folder path', { kind: 'ok', timeout: 1500 });
        else toast('Couldn\'t copy the path', { kind: 'error' });
      },
    }, icon('copy')),
  ];
}

// ---------- 1. File selector

function renderHome() {
  const home = state.home;
  $titlebar.append(title('NBTEditor'));

  const pathInput = h('input', {
    class: 'path-input', type: 'text', value: state.pathDraft, spellcheck: 'false', autocomplete: 'off',
    placeholder: 'Paste a folder path, e.g. ~/Library/Application Support/minecraft',
    'aria-label': 'Folder path',
    oninput: (e) => { state.pathDraft = e.target.value; openBtn.disabled = !e.target.value.trim(); },
    onkeydown: (e) => { if (e.key === 'Enter') openTypedPath(); },
  });
  const openBtn = h('button', { class: 'btn', onclick: openTypedPath, disabled: !state.pathDraft.trim() }, 'Open');

  const recentItems = home.recent.map((r) => menuItem(r.path, basename(r.path), { missing: !r.exists, removable: true }));
  const detectedItems = home.detected.map((l) => menuItem(l.path, l.name));

  $main.append(h('div', { class: 'home' },
    h('div', { class: 'hero' },
      h('img', { src: '/icon.png', alt: '' }),
      h('div', {}, h('h1', {}, 'NBTEditor'), h('p', {}, 'Browse Minecraft Java saves and edit .dat files safely.'))),

    h('section', { class: 'open-folder' },
      h('h2', {}, 'Open a folder'),
      h('div', { class: 'path-row' },
        h('label', { class: 'path-field' }, icon('folder'), pathInput),
        openBtn,
        h('span', { class: 'or' }, 'or'),
        h('button', { class: 'btn primary', onclick: chooseFolder }, icon('folder'), 'Choose Folder…')),
      home.default ? h('div', { class: 'default-note' }, icon('starOn'), 'Opens on launch: ',
        h('button', { class: 'link', onclick: () => openFolder(home.default) }, tildify(home.default))) : null),

    h('section', { class: 'dropzone', onclick: chooseFile, title: 'Click to choose a file' },
      icon('file'),
      h('h2', {}, 'Drop a file to open it'),
      h('p', {}, '.dat, .dat_old or .nbt  ·  or click to choose one')),

    h('div', { class: 'menus' },
      dropdown('recent', 'Recent', recentItems, 'Folders you open will appear here.'),
      dropdown('detected', 'Found on this Mac', detectedItems, 'No launcher folders found.')),

    h('div', { class: 'foot-note' },
      'Every save keeps a backup of the previous version.',
      h('button', { class: 'link', onclick: () => api.RevealBackups() }, 'Show backups'))));
}

// A header that expands a list of folders beneath it.
function dropdown(id, label, items, emptyText) {
  const open = state.homeOpen.has(id);
  return h('div', { class: `dd ${open ? 'open' : ''}` },
    h('button', {
      class: 'dd-head', 'aria-expanded': open ? 'true' : 'false',
      onclick: () => { if (open) state.homeOpen.delete(id); else state.homeOpen.add(id); render(); },
    }, icon('chevron'), h('span', { class: 'dd-label' }, label), h('span', { class: 'count' }, String(items.length))),
    open ? h('div', { class: 'dd-panel' },
      items.length ? items : h('div', { class: 'empty-note' }, emptyText)) : null);
}

function menuItem(path, label, { missing = false, removable = false } = {}) {
  return h('div', {
    class: `list-row clickable ${missing ? 'missing' : ''}`, role: 'menuitem',
    onclick: () => {
      if (missing) return toast(`${tildify(path)} no longer exists`, { kind: 'error' });
      openFolder(path);
    },
  },
  h('div', { class: 'text' }, h('b', {}, label), h('small', {}, `\u200E${tildify(path)}`)),
  missing ? h('span', { class: 'badge' }, 'Not found') : null,
  h('div', { class: 'path-btns' }, ...pathButtons(path, { missing })),
  h('div', { class: 'row-actions' },
    starButton(path),
    removable ? h('button', {
      class: 'icon-btn', title: 'Remove from recent',
      onclick: async (e) => { e.stopPropagation(); await api.RemoveRecent(path); state.home = await api.Home(); render(); },
    }, icon('x')) : null));
}

async function openTypedPath() {
  if (!state.pathDraft.trim()) return;
  const r = await api.ResolvePath(state.pathDraft);
  if (r.kind === 'missing') return toast(`Nothing found at ${tildify(r.path)}`, { kind: 'error' });
  const ok = r.kind === 'dir' ? await openFolder(r.path) : await openFile(r.path);
  if (ok) state.pathDraft = '';
}

// ---------- 2. Saves browser

function renderBrowse() {
  const { folder, groups } = state.browse;

  $titlebar.append(
    h('button', { class: 'btn ghost', onclick: goHome, title: 'Back to folders' }, icon('back'), 'Folders'),
    title(basename(folder), `‎${tildify(folder)}`),
    h('div', { class: 'tools' },
      h('div', { class: 'path-btns' }, ...pathButtons(folder), starButton(folder)),
      searchBox('Search worlds and files', state.browseQuery, (v) => { state.browseQuery = v; renderBrowseBody(); })));

  $main.append(h('div', { class: 'browse', id: 'browse-body' }));
  renderBrowseBody();

  function renderBrowseBody() {
    const body = document.getElementById('browse-body');
    const q = state.browseQuery.trim().toLowerCase();
    const out = [];
    for (const g of groups) {
      const worlds = [];
      for (const w of g.worlds) {
        const worldHit = !q || [w.name, w.folder, g.instance].some((s) => s.toLowerCase().includes(q));
        const files = worldHit ? w.files : w.files.filter((f) => f.rel.toLowerCase().includes(q));
        if (!worldHit && !files.length) continue;
        const open = state.openWorlds.has(w.path) || (!!q && !worldHit);
        worlds.push(worldCard(w, files, open));
      }
      if (!worlds.length) continue;
      out.push(h('section', { class: 'group' },
        groups.length > 1 || g.instance ? h('div', { class: 'group-head' },
          h('h2', {}, g.instance), h('small', {}, `‎${tildify(g.savesDir)}`),
          h('div', { class: 'path-btns' }, ...pathButtons(g.savesDir))) : null,
        h('div', { class: 'worlds' }, worlds)));
    }
    if (!out.length) out.push(h('div', { class: 'empty-note' }, `No worlds or files match “${state.browseQuery}”.`));
    body.replaceChildren(...out);
  }

  function worldCard(w, files, open) {
    const meta = [w.version, w.mode, w.lastPlayed ? `played ${ago(w.lastPlayed)}` : null].filter(Boolean);
    const metaEls = [];
    meta.forEach((m, i) => { if (i) metaEls.push(h('span', { class: 'sep' }, '·')); metaEls.push(h('span', {}, m)); });
    if (w.folder !== w.name) metaEls.push(h('span', { class: 'sep' }, '·'), h('span', {}, `folder “${w.folder}”`));

    const card = h('div', { class: `world ${open ? 'open' : ''}` },
      h('div', {
        class: 'world-head',
        onclick: () => {
          if (state.openWorlds.has(w.path)) state.openWorlds.delete(w.path);
          else state.openWorlds.add(w.path);
          renderBrowseBody();
        },
      },
      w.icon ? h('img', { class: 'world-icon', src: w.icon, alt: '' }) : h('div', { class: 'world-icon' }, icon('globe')),
      h('div', { class: 'world-text' }, h('b', {}, w.name), h('div', { class: 'meta' }, metaEls)),
      w.inUse ? h('span', { class: 'badge warn', title: 'Minecraft has this world open' }, 'Open in Minecraft') : null,
      h('span', { class: 'badge' }, `${w.files.length} files`),
      icon('chevron')));
    card.querySelector('.world-head > svg:last-child').classList.add('chev');

    if (open) {
      card.append(h('div', { class: 'files' }, files.length ? files.map((f) => {
        const slash = f.rel.lastIndexOf('/');
        return h('div', { class: 'file', onclick: () => openFile(f.path), title: f.path },
          icon('file'),
          h('span', { class: 'name' },
            slash >= 0 ? h('span', { class: 'dir' }, f.rel.slice(0, slash + 1)) : null,
            f.rel.slice(slash + 1)),
          h('small', {}, size(f.size)));
      }) : h('div', { class: 'empty-note' }, 'No .dat files in this world.')));
    }
    return card;
  }
}

// ---------- 3. Editor

function renderEditor() {
  const doc = state.doc;
  const canGoBack = state.browse || doc.worldPath;
  $titlebar.append(
    canGoBack ? h('button', { class: 'btn ghost', onclick: backToSaves, title: 'Back to saves' }, icon('back'), 'Saves') : null,
    h('button', { class: 'btn ghost', onclick: goHome, title: 'Back to folders' }, canGoBack ? null : icon('back'), 'Folders'),
    title(doc.name, doc.world ? `in ${doc.world}` : `‎${tildify(doc.path)}`),
    h('div', { class: 'tools' },
      h('span', { class: 'badge', title: 'Compression is kept when saving' }, doc.compression === 'none' ? 'uncompressed' : doc.compression),
      searchBox('Search names and values', state.query, (v) => { state.query = v; renderTree(); }),
      h('button', { class: 'btn icon', title: 'Expand all', onclick: () => setAllExpanded(true) }, icon('expand')),
      h('button', { class: 'btn icon', title: 'Collapse all', onclick: () => setAllExpanded(false) }, icon('collapse')),
      h('button', { class: 'btn primary', id: 'save-btn', onclick: () => save(), disabled: !doc.dirty, title: 'Save (⌘S)' },
        doc.dirty ? h('span', { class: 'dot', style: 'background:#fff' }) : null, doc.dirty ? 'Save' : 'Saved')));

  const editor = h('div', { class: 'editor' });
  if (doc.inUse) {
    editor.append(h('div', { class: 'banner' }, icon('warn'),
      h('span', {}, 'Minecraft has this world open. Close it in the game (Save and Quit to Title) before saving, or the game will overwrite your edits.')));
  }
  const tree = h('div', { class: 'tree', tabindex: '0', onkeydown: treeKey });
  editor.append(tree);
  $main.append(editor);
  renderTree();
}

function updateSaveButton() {
  const btn = document.getElementById('save-btn');
  if (!btn) return;
  btn.disabled = !state.doc.dirty;
  btn.replaceChildren(...(state.doc.dirty ? [h('span', { class: 'dot', style: 'background:#fff' }), 'Save'] : ['Saved']));
}

// Flatten the visible tree into rows.
function visibleRows() {
  const rows = [];
  const q = state.query.trim().toLowerCase();
  const hits = q ? new Map() : null;

  // Does node (or anything below it) match the search?
  const matches = (node, path) => {
    const k = keyOf(path);
    if (hits.has(k)) return hits.get(k);
    let hit = node.n.toLowerCase().includes(q) || (!isContainer(node.t) && String(node.v).toLowerCase().includes(q));
    if (node.c) node.c.forEach((c, i) => { if (matches(c, [...path, node.t === T.List ? i : c.n])) hit = true; });
    hits.set(k, hit);
    return hit;
  };

  const walk = (node, path, depth, parentType) => {
    const key = keyOf(path);
    if (q && !matches(node, path) && depth > 0) return;
    const container = isContainer(node.t);
    const childHit = q && node.c?.some((c, i) => hits.get(keyOf([...path, node.t === T.List ? i : c.n])));
    const expanded = container && (state.expanded.has(key) || !!childHit);
    rows.push({ node, path, key, depth, parentType, expanded });
    if (!expanded) return;
    const kids = childrenOf(node);
    const limit = state.limits.get(key) || PAGE;
    const shown = q ? kids.length : Math.min(kids.length, limit);
    for (let i = 0; i < shown; i++) {
      const c = kids[i];
      walk(c, [...path, node.t === T.Compound ? c.n : i], depth + 1, node.t);
    }
    if (shown < kids.length) rows.push({ more: true, key, depth: depth + 1, remaining: kids.length - shown, total: kids.length });
  };
  walk(state.doc.root, [], 0, 0);
  return rows;
}

function highlight(text, q) {
  if (!q) return [text];
  const i = text.toLowerCase().indexOf(q);
  if (i < 0) return [text];
  return [text.slice(0, i), h('mark', {}, text.slice(i, i + q.length)), text.slice(i + q.length)];
}

let currentRows = [];

function renderTree() {
  const tree = document.querySelector('.tree');
  if (!tree) return;
  const scroll = tree.scrollTop;
  const q = state.query.trim().toLowerCase();
  currentRows = visibleRows();
  const frag = document.createDocumentFragment();

  for (const row of currentRows) {
    const pad = 10 + row.depth * 18;
    if (row.more) {
      frag.append(h('div', { class: 'row more', style: `padding-left:${pad + 22}px` },
        h('button', {
          onclick: () => { state.limits.set(row.key, (state.limits.get(row.key) || PAGE) + 1000); renderTree(); },
        }, `Show ${Math.min(row.remaining, 1000)} more (${row.total} in total)`)));
      continue;
    }
    frag.append(treeRow(row, pad, q));
  }
  if (!currentRows.length) frag.append(h('div', { class: 'tree-empty' }, `Nothing matches “${state.query}”.`));
  tree.replaceChildren(frag);
  tree.scrollTop = scroll;

  const editing = state.editing && tree.querySelector('input.inline');
  if (editing) { editing.focus(); editing.select(); }
}

function treeRow(row, pad, q) {
  const { node, path, key, depth, parentType, expanded } = row;
  const container = isContainer(node.t);
  const isRoot = depth === 0;
  const named = isRoot || parentType === T.Compound;
  const editingName = state.editing?.key === key && state.editing.field === 'name';
  const editingValue = state.editing?.key === key && state.editing.field === 'value';

  const el = h('div', {
    class: `row ${state.selected === key ? 'selected' : ''} ${expanded ? 'expanded' : ''}`,
    style: `padding-left:${pad}px`,
    'data-key': key,
    onmousedown: () => { state.selected = key; markSelected(); },
    ondblclick: (e) => {
      if (e.target.closest('button, input')) return;
      if (container) toggle(key);
      else startEdit(key, 'value');
    },
  });
  for (let d = 1; d <= depth; d++) el.append(h('span', { class: 'guide', style: `left:${10 + (d - 1) * 18 + 7}px` }));

  el.append(h('button', {
    class: `twisty ${container ? '' : 'none'}`, tabindex: '-1',
    onclick: (e) => { e.stopPropagation(); toggle(key); },
  }, icon('chevron')));
  el.append(typeBadge(node.t));

  if (editingName) {
    el.append(inlineInput(node.n, 'name-input', async (text) => {
      const res = await api.Rename(path, text);
      remapExpanded(path, res.focus); // keep the renamed tag's open rows open
      return res;
    }));
  } else if (named) {
    const label = isRoot ? (node.n || 'root') : node.n;
    el.append(h('span', {
      class: 'name',
      ondblclick: (e) => { if (!isRoot) { e.stopPropagation(); startEdit(key, 'name'); } },
      title: isRoot ? 'Root tag' : 'Double-click to rename',
    }, highlight(label, q)));
  } else {
    el.append(h('span', { class: 'name index' }, `${path[path.length - 1]}`));
  }

  if (container) {
    el.append(h('span', { class: 'summary' }, summary(node)));
  } else if (editingValue) {
    el.append(h('span', { class: 'colon' }, ':'), inlineInput(String(node.v), '', (text) => api.SetValue(path, text)));
  } else {
    const str = node.t === T.String;
    el.append(h('span', { class: 'colon' }, ':'), h('span', {
      class: `value editable ${str ? 'v-str' : 'v-num'}`,
      title: 'Double-click to edit',
      ondblclick: (e) => { e.stopPropagation(); startEdit(key, 'value'); },
    }, str ? ['"', ...highlight(node.v, q), '"'] : highlight(String(node.v), q)));
  }

  const actions = h('div', { class: 'actions' });
  if (container) {
    actions.append(h('button', { class: 'icon-btn', title: isArray(node.t) ? 'Add value' : 'Add tag', onclick: (e) => { e.stopPropagation(); addTo(row); } }, icon('plus')));
  }
  if (!isRoot && parentType === T.Compound) {
    actions.append(h('button', { class: 'icon-btn', title: 'Rename', onclick: (e) => { e.stopPropagation(); startEdit(key, 'name'); } }, icon('pencil')));
  }
  if (!isRoot) {
    actions.append(h('button', { class: 'icon-btn', title: 'Delete', onclick: (e) => { e.stopPropagation(); remove(row); } }, icon('trash')));
  }
  el.append(actions);
  return el;
}

function inlineInput(initial, extraClass, submit) {
  let done = false;
  const input = h('input', {
    class: `inline ${extraClass}`, value: initial, spellcheck: 'false',
    onkeydown: async (e) => {
      e.stopPropagation();
      if (e.key === 'Escape') { done = true; stopEdit(); }
      if (e.key === 'Enter') { e.preventDefault(); await commit(); }
    },
    onblur: () => { if (!done) commit(); },
    onmousedown: (e) => e.stopPropagation(),
    ondblclick: (e) => e.stopPropagation(),
  });
  async function commit() {
    if (done) return;
    if (input.value === initial) { done = true; stopEdit(); return; }
    try {
      const res = await submit(input.value);
      done = true;
      state.editing = null;
      applyEdit(res);
    } catch (e) {
      input.classList.add('invalid');
      toast(errText(e), { kind: 'error' });
      if (!document.activeElement || document.activeElement === document.body) input.focus();
    }
  }
  return input;
}

function startEdit(key, field) {
  state.selected = key;
  state.editing = { key, field };
  renderTree();
}

function stopEdit() {
  state.editing = null;
  renderTree();
  document.querySelector('.tree')?.focus();
}

function markSelected() {
  document.querySelectorAll('.row.selected').forEach((r) => r.classList.remove('selected'));
  document.querySelector(`.row[data-key="${CSS.escape(state.selected)}"]`)?.classList.add('selected');
}

function toggle(key) {
  if (state.expanded.has(key)) state.expanded.delete(key);
  else state.expanded.add(key);
  renderTree();
}

function setAllExpanded(open) {
  state.expanded = new Set([keyOf([])]);
  if (open) {
    let budget = 5000; // keep huge files responsive
    const walk = (node, path) => {
      if (!isContainer(node.t) || isArray(node.t) || budget-- <= 0) return;
      state.expanded.add(keyOf(path));
      (node.c || []).forEach((c, i) => walk(c, [...path, node.t === T.List ? i : c.n]));
    };
    walk(state.doc.root, []);
  }
  renderTree();
}

// Apply a result from Go: new tree, dirty flag, and where to put focus.
function applyEdit(res, { editFocus = false } = {}) {
  state.doc.root = res.root;
  state.doc.dirty = res.dirty;
  if (res.focus) {
    const fk = keyOf(res.focus);
    state.selected = fk;
    for (let i = 0; i < res.focus.length; i++) state.expanded.add(keyOf(res.focus.slice(0, i)));
    if (editFocus) state.editing = { key: fk, field: 'value' };
  }
  updateSaveButton();
  renderTree();
  scrollToSelected();
  if (!state.editing) document.querySelector('.tree')?.focus();
}

function remapExpanded(from, to) {
  const next = new Set();
  for (const k of state.expanded) {
    const p = JSON.parse(k);
    const prefix = p.length >= from.length && from.every((s, i) => p[i] === s);
    next.add(prefix ? keyOf([...to, ...p.slice(from.length)]) : k);
  }
  state.expanded = next;
}

function scrollToSelected() {
  document.querySelector(`.row[data-key="${CSS.escape(state.selected || '')}"]`)?.scrollIntoView({ block: 'nearest' });
}

async function addTo(row) {
  const { node, path, key } = row;
  try {
    if (isArray(node.t)) {
      state.expanded.add(key);
      applyEdit(await api.Add(path, '', ARRAY_ELEM[node.t]), { editFocus: true });
      return;
    }
    const listLocked = node.t === T.List && childCount(node) > 0;
    const nameInput = node.t === T.Compound ? h('input', { class: 'field', placeholder: 'Name', spellcheck: 'false' }) : null;
    const typeSelect = h('select', { class: 'field', disabled: listLocked },
      Object.entries(TYPE_INFO).map(([id, info]) => h('option', { value: id, selected: listLocked ? +id === node.e : +id === T.Int }, info.name)));
    const error = h('div', { class: 'error' });
    const submit = async (close) => {
      try {
        const t = +typeSelect.value;
        const res = await api.Add(path, nameInput?.value ?? '', t);
        close(true);
        state.expanded.add(key);
        applyEdit(res, { editFocus: !isContainer(t) });
      } catch (e) {
        error.textContent = errText(e);
      }
    };
    await modal({
      title: node.t === T.Compound ? 'Add tag' : 'Add item to list',
      body: listLocked ? `This list holds ${TYPE_INFO[node.e].name} tags.` : null,
      content: h('div', {},
        h('div', { class: 'fields' },
          nameInput ? h('label', {}, 'Name', nameInput) : null,
          h('label', {}, 'Type', typeSelect)),
        error),
      onEnter: submit,
      buttons: [
        { label: 'Cancel', value: null },
        { label: 'Add', kind: 'primary', onClick: submit },
      ],
    });
  } catch (e) {
    toast(errText(e), { kind: 'error' });
  }
}

async function remove(row) {
  const { node, path } = row;
  const n = isContainer(node.t) ? childCount(node) : 0;
  if (n > 0) {
    const label = row.parentType === T.Compound ? `“${node.n}”` : `item ${path[path.length - 1]}`;
    const ok = await modal({
      title: `Delete ${label}?`,
      body: `It holds ${summary(node)}. You can still close the file without saving to undo this.`,
      buttons: [{ label: 'Cancel', value: false }, { label: 'Delete', value: true, kind: 'danger' }],
    });
    if (!ok) return;
  }
  try {
    // Select the next row so keyboard deletes can continue.
    const idx = currentRows.findIndex((r) => r.key === row.key);
    const res = await api.Delete(path);
    applyEdit(res);
    const next = currentRows[Math.min(idx, currentRows.length - 1)];
    if (next && !next.more) { state.selected = next.key; markSelected(); }
  } catch (e) {
    toast(errText(e), { kind: 'error' });
  }
}

function treeKey(e) {
  if (state.editing || e.target.tagName === 'INPUT') return;
  const rows = currentRows.filter((r) => !r.more);
  let i = rows.findIndex((r) => r.key === state.selected);
  const row = rows[i];
  const select = (r) => { if (r) { state.selected = r.key; markSelected(); scrollToSelected(); } };
  switch (e.key) {
    case 'ArrowDown': select(rows[Math.min(i + 1, rows.length - 1)]); break;
    case 'ArrowUp': select(rows[Math.max(i - 1, 0)]); break;
    case 'ArrowRight':
      if (row && isContainer(row.node.t) && !row.expanded) toggle(row.key);
      else select(rows[i + 1]);
      break;
    case 'ArrowLeft':
      if (row && row.expanded) toggle(row.key);
      else if (row && row.path.length) select(rows.find((r) => r.key === keyOf(row.path.slice(0, -1))));
      break;
    case 'Enter':
      if (!row) break;
      if (isContainer(row.node.t)) toggle(row.key);
      else startEdit(row.key, 'value');
      break;
    case 'Backspace':
    case 'Delete':
      if (row && row.depth > 0) remove(row);
      break;
    default:
      return;
  }
  e.preventDefault();
}

// ---------------------------------------------------------------- saving

// Resolves true once saved.
async function save(force = false) {
  if (!state.doc) return false;
  try {
    const res = await api.Save(force);
    state.doc.dirty = false;
    updateSaveButton();
    toast(`Saved ${state.doc.name}`, { kind: 'ok', action: { label: 'Show backup', fn: () => api.Reveal(res.backup) } });
    return true;
  } catch (e) {
    const msg = String(e?.message ?? e);
    if (msg.startsWith('world-in-use:')) {
      const choice = await modal({
        title: 'Minecraft has this world open',
        body: 'While the world is loaded, the game will overwrite your edit the next time it saves. Use Save and Quit to Title in Minecraft, then save here.',
        buttons: [{ label: 'Cancel', value: null }, { label: 'Save Anyway', value: 'force', kind: 'danger' }],
      });
      return choice === 'force' ? save(true) : false;
    }
    if (msg.startsWith('changed-on-disk:')) {
      const choice = await modal({
        title: `${state.doc.name} changed on disk`,
        body: 'Something else, probably Minecraft, wrote to this file after you opened it. Saving now would throw that away, so nothing was saved. Reload to see the current file; your unsaved edits will be lost.',
        buttons: [{ label: 'Keep Editing', value: null }, { label: 'Reload', value: 'reload', kind: 'primary' }],
      });
      if (choice === 'reload') {
        try { showDoc(await api.Reload()); } catch (err) { toast(errText(err), { kind: 'error' }); }
      }
      return false;
    }
    toast(`Couldn't save: ${errText(e)}`, { kind: 'error' });
    return false;
  }
}

// ---------------------------------------------------------------- wiring

rt.EventsOn('menu', (name) => {
  if (name === 'open-folder') chooseFolder();
  if (name === 'open-file') chooseFile();
  if (name === 'save' && state.screen === 'editor' && state.doc?.dirty) save();
  if (name === 'find') document.querySelector('.titlebar .search input')?.focus();
});

rt.OnFileDrop((_x, _y, paths) => {
  document.body.classList.remove('dragging');
  openDropped(paths);
}, false);

let dragDepth = 0;
window.addEventListener('dragenter', (e) => {
  if (!e.dataTransfer?.types?.includes('Files')) return;
  dragDepth++;
  document.body.classList.add('dragging');
});
window.addEventListener('dragleave', () => {
  dragDepth = Math.max(0, dragDepth - 1);
  if (!dragDepth) document.body.classList.remove('dragging');
});
window.addEventListener('drop', () => { dragDepth = 0; document.body.classList.remove('dragging'); });

async function boot() {
  render();
  state.home = await api.Home();
  if (state.home.defaultExists && (await openFolder(state.home.default, { remember: false }))) return;
  state.screen = 'home';
  render();
}

boot();
