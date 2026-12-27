'use strict';
/* Personal Download Manager — user interface */

// ---------------- icons ----------------
const P = {
  plus: '<path d="M12 5v14M5 12h14"/>',
  play: '<path d="M8 5.5v13l10.5-6.5z"/>',
  pause: '<path d="M9 5v14M15 5v14"/>',
  pauseAll: '<rect x="3" y="4" width="18" height="16" rx="3"/><path d="M10 9v6M14 9v6"/>',
  trash: '<path d="M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3"/>',
  folder: '<path d="M3 7.5A2.5 2.5 0 0 1 5.5 5H9l2 2h7.5A2.5 2.5 0 0 1 21 9.5v7a2.5 2.5 0 0 1-2.5 2.5h-13A2.5 2.5 0 0 1 3 16.5z"/>',
  sliders: '<path d="M4 6h9M17 6h3M4 12h3M11 12h9M4 18h11M19 18h1"/><circle cx="15" cy="6" r="2"/><circle cx="9" cy="12" r="2"/><circle cx="17" cy="18" r="2"/>',
  search: '<circle cx="11" cy="11" r="6.5"/><path d="M20 20l-4.2-4.2"/>',
  video: '<rect x="3" y="6" width="13" height="12" rx="2.5"/><path d="M16 10.5l5-3v9l-5-3"/>',
  music: '<path d="M9 18V6l11-2v12"/><circle cx="6" cy="18" r="3"/><circle cx="17" cy="16" r="3"/>',
  file: '<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z"/><path d="M14 3v5h5"/>',
  archive: '<rect x="3" y="4" width="18" height="5" rx="1.5"/><path d="M5 9v10a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V9M10 13h4"/>',
  program: '<rect x="3" y="4" width="18" height="16" rx="2.5"/><path d="M3 9h18M7 6.6h.01M10 6.6h.01"/>',
  doc: '<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z"/><path d="M14 3v5h5M9 13h6M9 17h6"/>',
  check: '<path d="M5 12.5l4.5 4.5L19 7"/>',
  checkCircle: '<circle cx="12" cy="12" r="9"/><path d="M8 12.5l3 3 5-6"/>',
  alert: '<circle cx="12" cy="12" r="9"/><path d="M12 7.5v5.5M12 16.5v.01"/>',
  x: '<path d="M6 6l12 12M18 6L6 18"/>',
  download: '<path d="M12 4v11M7 10l5 5 5-5M5 20h14"/>',
  clipboard: '<rect x="8" y="3" width="8" height="4" rx="1"/><path d="M8 5H6a1 1 0 0 0-1 1v14a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V6a1 1 0 0 0-1-1h-2"/>',
  refresh: '<path d="M20 11a8 8 0 1 0-2.3 5.7"/><path d="M20 5v6h-6"/>',
  list: '<path d="M9 6h11M9 12h11M9 18h11M4.5 6h.01M4.5 12h.01M4.5 18h.01"/>',
  zap: '<path d="M13 3L4 14h7l-1 7 9-11h-7z"/>',
  puzzle: '<path d="M10 4.5a2 2 0 1 1 4 0V6h4v4h-1.5a2 2 0 1 0 0 4H18v4h-4v-1.5a2 2 0 1 0-4 0V18H6v-4h1.5a2 2 0 1 0 0-4H6V6h4z"/>',
  package: '<path d="M12 3l8 4.5v9L12 21l-8-4.5v-9z"/><path d="M12 12l8-4.5M12 12v9M12 12L4 7.5"/>',
  info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8v.01"/>',
  globe: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/>',
  clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
  gauge: '<path d="M4.5 18a8.5 8.5 0 1 1 15 0"/><path d="M12 14l4-5"/>',
  copy: '<rect x="8" y="8" width="12" height="12" rx="2"/><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"/>',
  power: '<path d="M12 3v8"/><path d="M6.3 7a8 8 0 1 0 11.4 0"/>',
  link: '<path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1"/><path d="M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1"/>',
  down: '<path d="M12 5v14M6 13l6 6 6-6"/>',
  layers: '<path d="M12 3l9 5-9 5-9-5z"/><path d="M3 13l9 5 9-5"/>',
  open: '<path d="M14 4h6v6M20 4l-9 9"/><path d="M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5"/>',
  broom: '<path d="M4 20l6-6M14 4l6 6-7 7-6-6z"/>',
  palette: '<circle cx="12" cy="12" r="9"/><circle cx="8" cy="10" r="1.2"/><circle cx="12" cy="7.5" r="1.2"/><circle cx="16" cy="10" r="1.2"/>',
  calendar: '<rect x="3.5" y="5" width="17" height="15" rx="2.5"/><path d="M3.5 10h17M8 3v4M16 3v4"/>',
  moon: '<path d="M20 14.5A8 8 0 1 1 9.5 4a6.5 6.5 0 0 0 10.5 10.5z"/>',
  cc: '<rect x="3" y="5" width="18" height="14" rx="3"/><path d="M10.5 10.2a2.5 2.5 0 1 0 0 3.6M17 10.2a2.5 2.5 0 1 0 0 3.6"/>',
  heart: '<path d="M12 20s-7-4.4-7-10a4 4 0 0 1 7-2.6A4 4 0 0 1 19 10c0 5.6-7 10-7 10z"/>',
  shield: '<path d="M12 3l7 3v6c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V6l7-3z"/><path d="M9 12l2 2 4-4"/>',
  magnet: '<path d="M6 3h4v7a2 2 0 0 0 4 0V3h4v7a6 6 0 0 1-12 0V3z"/><path d="M6 7h4M14 7h4"/>',
  playCircle: '<circle cx="12" cy="12" r="9"/><path d="M10 8.5l5.5 3.5-5.5 3.5z" fill="currentColor"/>',
  volume: '<path d="M4 10v4h4l5 4V6L8 10H4z"/><path d="M16 9a4 4 0 0 1 0 6M18.5 6.5a8 8 0 0 1 0 11"/>',
  mute: '<path d="M4 10v4h4l5 4V6L8 10H4z"/><path d="M17 10l4 4M21 10l-4 4"/>',
  expand: '<path d="M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5"/>',
  shrink: '<path d="M9 4v5H4M15 4v5h5M9 20v-5H4M15 20v-5h5"/>',
  back10: '<path d="M4 12a8 8 0 1 0 2.3-5.7"/><path d="M4 4v4h4"/>',
  fwd10: '<path d="M20 12a8 8 0 1 1-2.3-5.7"/><path d="M20 4v4h-4"/>',
  antenna: '<path d="M4.9 16.1a10 10 0 0 1 0-14.1M19.1 2a10 10 0 0 1 0 14.1M7.8 13.2a6 6 0 0 1 0-8.4M16.2 4.8a6 6 0 0 1 0 8.4"/><circle cx="12" cy="9" r="1.5"/><path d="M12 10.5L9 21M12 10.5L15 21"/>',
  chevR: '<path d="M9 6l6 6-6 6"/>',
  hash: '<path d="M9 4L7 20M17 4l-2 16M4.5 9h16M3.5 15h16"/>',
  external: '<path d="M14 4h6v6M20 4l-9 9"/><path d="M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5"/>',
};
const FILLED = new Set(['play']);
function ic(name, cls = '') {
  return `<svg class="i ${FILLED.has(name) ? 'fill' : ''} ${cls}" viewBox="0 0 24 24" aria-hidden="true">${P[name] || ''}</svg>`;
}
const CAT_ICON = { video: 'video', audio: 'music', archive: 'archive', program: 'program', document: 'doc', other: 'file' };

// ---------------- helpers ----------------
// Every text goes through t() (ui/i18n.js), messages of the engine through tb().
const $ = (s, el = document) => el.querySelector(s);
const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
function fmtBytes(n) {
  if (!n || n <= 0) return '—';
  const u = ['B', 'KB', 'MB', 'GB', 'TB']; let i = 0; let f = n;
  while (f >= 1024 && i < u.length - 1) { f /= 1024; i++; }
  return num(f, i <= 1 || f >= 100 ? 0 : 1) + ' ' + u[i];
}
const fmtSpeed = (n) => (n > 0 ? fmtBytes(n) + '/s' : '—');
const fmtPct = (p, digits = 0) => t('{n}%', { n: num(p, digits) });
function fmtEta(s) {
  if (!s || s <= 0) return '—';
  if (s < 60) return t('{s} s', { s });
  if (s < 3600) return t('{m} min {s} s', { m: Math.floor(s / 60), s: s % 60 });
  return t('{h} h {m} min', { h: Math.floor(s / 3600), m: Math.floor((s % 3600) / 60) });
}
function fmtDur(sec) {
  if (!sec) return '';
  sec = Math.round(sec);
  const h = Math.floor(sec / 3600), m = Math.floor((sec % 3600) / 60), s = sec % 60;
  return (h ? h + ':' + String(m).padStart(2, '0') : m) + ':' + String(s).padStart(2, '0');
}
function fmtMs(ms) {
  if (!ms || ms <= 0) return '—';
  const sec = Math.round(ms / 1000);
  return sec < 1 ? t('under 1 s') : fmtEta(sec);
}
function fmtLimit(kb) {
  if (kb >= 1024) return num(kb / 1024, kb % 1024 === 0 ? 0 : 1) + ' MB/s';
  return kb + ' KB/s';
}
// date texts are cached: formatting dates is slow and the list shows hundreds of them
const dateCache = new Map();
let dateDay = new Date().toDateString();
function fmtDate(ms) {
  if (!ms) return '';
  const today = new Date().toDateString();
  if (today !== dateDay) { dateCache.clear(); dateDay = today; } // "Today" becomes "Yesterday" at midnight
  let v = dateCache.get(ms);
  if (v === undefined) { v = fmtDateNow(ms); dateCache.set(ms, v); }
  return v;
}
function fmtDateNow(ms) {
  const d = new Date(ms), now = new Date();
  const time = d.toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' });
  if (d.toDateString() === now.toDateString()) return t('Today {time}', { time });
  const y = new Date(now); y.setDate(now.getDate() - 1);
  if (d.toDateString() === y.toDateString()) return t('Yesterday {time}', { time });
  return d.toLocaleDateString(LANG === 'tr' ? 'tr-TR' : 'en-GB', { day: '2-digit', month: 'short' });
}
function ago(ms) {
  const s = Math.round((Date.now() - ms) / 1000);
  if (s < 60) return t('just now');
  if (s < 3600) return t('{n} min ago', { n: Math.floor(s / 60) });
  if (s < 86400) return t('{n} h ago', { n: Math.floor(s / 3600) });
  return t('{n} days ago', { n: Math.floor(s / 86400) });
}
const isUrl = (s) => /^((?:https?|ftp):\/\/\S+|magnet:\?\S+)$/i.test((s || '').trim());
const isTorrentUrl = (s) => /^magnet:\?/i.test((s || '').trim()) || /^https?:\/\/[^?#]+\.torrent([?#].*)?$/i.test((s || '').trim());
// the different links in a text (one per line or separated by spaces)
const linksIn = (s) => [...new Set((s || '').split(/\s+/).filter(isUrl))];
function isYouTube(u) {
  try { const h = new URL(u).hostname.toLowerCase(); return h === 'youtu.be' || h.endsWith('youtube.com') || h.endsWith('youtube-nocookie.com'); } catch (_) { return false; }
}
const segDefault = (u) => !!S.settings.useAria2 && !isYouTube(u);

async function api(path, body, signal) {
  const opt = body === undefined ? {} : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) };
  if (signal) opt.signal = signal;
  const r = await fetch(path, opt);
  let data = null;
  try { data = await r.json(); } catch (_) { /* empty */ }
  if (!r.ok) {
    const raw = (data && data.error) || '';
    const er = new Error(raw ? tb(raw) : t('Error {n}', { n: r.status }));
    er.raw = raw;
    throw er;
  }
  return data;
}

// Reads a text to screen readers without showing it.
function say(text, urgent = false) {
  const el = $(urgent ? '#sayNow' : '#say');
  el.textContent = '';
  setTimeout(() => { el.textContent = text; }, 60); // the same text twice is read twice
}
function toast(msg, kind = 'info', ms = 3800, action = null) {
  const el = document.createElement('div');
  el.className = 'toast ' + kind;
  el.innerHTML = ic(kind === 'success' ? 'checkCircle' : kind === 'error' ? 'alert' : 'info') + '<div>' + esc(msg) + '</div>';
  if (action) {
    const b = document.createElement('button');
    b.className = 'btn primary sm act';
    b.textContent = action.label;
    b.onclick = () => { el.remove(); action.run(); };
    el.appendChild(b);
  }
  $('#toasts').appendChild(el);
  say(msg, kind === 'error');
  setTimeout(() => { el.style.transition = 'opacity .3s'; el.style.opacity = '0'; setTimeout(() => el.remove(), 320); }, ms);
}
const copyText = (text, msg) => navigator.clipboard.writeText(text).then(() => toast(msg, 'success', 2200)).catch(() => toast(t('Could not copy'), 'error'));

// ---------------- keyboard focus ----------------
const focusable = (el) => [...el.querySelectorAll('a[href],button,input,select,textarea,summary,[tabindex]')].filter((x) => !x.disabled && x.tabIndex >= 0 && x.getClientRects().length);
function refocus(el) {
  if (el && !el.isConnected && el.id) el = document.getElementById(el.id); // it was drawn again meanwhile
  if (el && el.isConnected && el !== document.body) el.focus({ preventScroll: true });
}
// Replaces the contents of el. The control that had the keyboard focus (found by its id or data-…) keeps it.
function setHtml(el, html) {
  const a = document.activeElement;
  let key = null;
  if (a && a !== el && el.contains(a)) {
    const at = a.id ? null : [...a.attributes].find((x) => x.name.startsWith('data-'));
    key = a.id ? '#' + CSS.escape(a.id) : at ? `[${at.name}="${CSS.escape(at.value)}"]` : '';
  }
  el.innerHTML = html;
  if (key === null) return;
  const n = (key && el.querySelector(key + ':not(:disabled)')) || focusable(el)[0];
  if (n) n.focus({ preventScroll: true });
}
function bar(p, cls = '', label = '') {
  const now = /indet|processing/.test(cls) ? '' : ` aria-valuenow="${Math.round(p)}"`; // unknown progress has no value
  return `<div class="bar ${cls}" role="progressbar" aria-label="${esc(label || t('Progress'))}" aria-valuemin="0" aria-valuemax="100"${now}><i style="width:${p}%"></i></div>`;
}

// ---------------- state ----------------
const S = {
  downloads: new Map(),
  settings: {},
  components: [],
  version: '',
  os: '',
  filter: 'all',
  query: '',
  selected: new Set(),
  anchor: null,
  speedHist: new Array(60).fill(0),
  browsers: [],
  palettes: [],
  afterDone: '',
  appUpdate: {},
  uiLang: '', // what "Automatic" means on this computer
  focusId: null, // the row the keyboard is on
  updHidden: '', // "Later" was clicked for this version (until the app restarts)
};

const CATS = [
  { id: 'all', name: tk('All downloads'), icon: 'list' },
  { id: 'active', name: tk('Unfinished'), icon: 'down' },
  { id: 'done', name: tk('Completed'), icon: 'checkCircle' },
  { id: 'failed', name: tk('Failed'), icon: 'alert' },
  { sep: tk('Types') },
  { id: 'video', name: tk('Video'), icon: 'video' },
  { id: 'audio', name: tk('Music'), icon: 'music' },
  { id: 'archive', name: tk('Archives'), icon: 'archive' },
  { id: 'program', name: tk('Programs'), icon: 'program' },
  { id: 'document', name: tk('Documents'), icon: 'doc' },
  { id: 'other', name: tk('Other'), icon: 'file' },
];
const ACTIVE = new Set(['queued', 'starting', 'downloading', 'processing']);
// lost its connection and waits to try again by itself
const retrying = (d) => d.status === 'queued' && d.retryAt > 0 && !schedWaiting(d);
const resumable = (d) => d.status === 'paused' || d.status === 'error' || retrying(d);
const retryLeft = (d) => Math.ceil((d.retryAt - Date.now()) / 1000);
function retryText(d) {
  const left = retryLeft(d);
  return (tb(d.phase) || t('Connection lost')) + ' · ' + (left > 0 ? t('trying again in {time}', { time: fmtEta(left) }) : t('trying again…'));
}
function inCat(d, c) {
  switch (c) {
    case 'all': return true;
    case 'active': return ACTIVE.has(d.status) || d.status === 'paused';
    case 'done': return d.status === 'completed';
    case 'failed': return d.status === 'error';
    default: return d.category === c;
  }
}
function visible() {
  const q = S.query.trim().toLocaleLowerCase();
  return [...S.downloads.values()]
    .filter((d) => inCat(d, S.filter))
    .filter((d) => !q || (d.title || '').toLocaleLowerCase().includes(q) || (d.site || '').toLowerCase().includes(q) || (d.url || '').toLowerCase().includes(q))
    .sort((a, b) => b.addedAt - a.addedAt);
}

// ---------------- language ----------------
// "auto" follows Windows: the engine resolves it (uiLang)
function wantedLang() {
  const l = S.settings.language || 'auto';
  if (l !== 'auto') return l;
  return S.uiLang || (/^tr\b/i.test(navigator.language || '') ? 'tr' : 'en');
}
function applyLang() {
  const l = wantedLang();
  if (l === LANG) return;
  setLang(l);
  dateCache.clear();
  translatePage();
  labelToolbar();
  render();
  if (prefsOv) prefsOv.ctl.relabel();
}
// "Automatic" was chosen: ask the engine which language that is
async function refreshAutoLang() {
  try { S.uiLang = (await api('/api/state')).uiLang || ''; } catch (_) { S.uiLang = ''; }
  applyLang();
}

// ---------------- toolbar ----------------
function labelToolbar() {
  const label = (id, icon, text) => setHtml($(id), ic(icon) + `<span class="tb-label">${text}</span>`);
  label('#bAdd', 'plus', t('Add URL'));
  label('#bResume', 'play', t('Resume'));
  label('#bPause', 'pause', t('Pause'));
  label('#bPauseAll', 'pauseAll', t('Stop all'));
  label('#bDelete', 'trash', t('Delete'));
  label('#bFolder', 'folder', t('Folder'));
  $('#bPrefs').innerHTML = ic('sliders');
  $('#iSearch').innerHTML = ic('search');
}
function initToolbar() {
  labelToolbar();
  $('#bAdd').onclick = () => openAdd();
  $('#bResume').onclick = () => act([...S.selected], 'resume');
  $('#bPause').onclick = () => act([...S.selected], 'pause');
  $('#bPauseAll').onclick = () => api('/api/bulk', { action: 'pauseAll' }).catch((e) => toast(e.message, 'error'));
  $('#bDelete').onclick = () => confirmDelete([...S.selected]);
  $('#bFolder').onclick = () => {
    const id = [...S.selected][0];
    if (id) act([id], 'folder'); else api('/api/action', { ids: [], action: 'folder' });
  };
  $('#bPrefs').onclick = () => openPrefs();
  $('#q').oninput = (e) => { S.query = e.target.value; render(); };
}
function updateToolbar() {
  const sel = [...S.selected].map((id) => S.downloads.get(id)).filter(Boolean);
  const res = sel.filter(resumable);
  $('#bResume').disabled = !res.length;
  const label = res.length && res.every(retrying) ? t('Try now') : t('Resume');
  const el = $('#bResume .tb-label');
  if (el.textContent !== label) { el.textContent = label; $('#bResume').title = label; }
  $('#bPause').disabled = !sel.some((d) => ACTIVE.has(d.status));
  $('#bDelete').disabled = sel.length === 0;
  $('#bFolder').disabled = sel.length !== 1;
  $('#bPauseAll').disabled = ![...S.downloads.values()].some((d) => ACTIVE.has(d.status));
}
async function act(ids, action) {
  if (!ids.length) return;
  try { await api('/api/action', { ids, action }); } catch (e) { toast(e.message, 'error'); }
}

// ---------------- sidebar ----------------
let sideHtml = '', speedTxt = '';
function renderSidebar() {
  const sb = $('#sidebar');
  // built once (and when the language changes); afterwards only the parts that changed are touched
  const html = `<div id="cats" style="display:contents">${CATS.map((c) => c.sep ? `<div class="side-title">${t(c.sep)}</div>`
    : `<button class="cat" data-cat="${c.id}">${ic(c.icon)}<span>${t(c.name)}</span><span class="count num"></span></button>`).join('')}</div>
    <div class="speed-card"><div class="lbl">${ic('gauge')}${t('Total speed')}</div><div class="val num" id="spVal"></div><canvas id="spark" width="360" height="88" aria-hidden="true"></canvas></div>`;
  if (html !== sideHtml) {
    setHtml(sb, html);
    $('#cats', sb).onclick = (e) => { const el = e.target.closest('.cat'); if (el) { S.filter = el.dataset.cat; render(); } };
    sideHtml = html; speedTxt = '';
  }
  const counts = {};
  for (const c of CATS) if (!c.sep) counts[c.id] = 0;
  let total = 0;
  for (const d of S.downloads.values()) {
    for (const id in counts) if (inCat(d, id)) counts[id]++;
    if (ACTIVE.has(d.status)) total += d.speed || 0;
  }
  sb.querySelectorAll('.cat').forEach((el) => {
    const id = el.dataset.cat, on = S.filter === id, cnt = $('.count', el), n = counts[id] ? String(counts[id]) : '';
    if (el.classList.contains('active') !== on || !el.hasAttribute('aria-pressed')) { el.classList.toggle('active', on); el.setAttribute('aria-pressed', on); }
    if (cnt.textContent !== n) cnt.textContent = n;
    cnt.classList.toggle('hidden', !n);
  });
  const [v, u] = total > 0 ? fmtSpeed(total).split(' ') : ['0', 'MB/s'];
  const txt = `${v} <small>${u}</small>`;
  if (txt !== speedTxt) { $('#spVal', sb).innerHTML = txt; speedTxt = txt; }
}
function drawSpark() {
  const cv = $('#spark'); if (!cv) return;
  const ctx = cv.getContext('2d'), w = cv.width, h = cv.height, data = S.speedHist;
  ctx.clearRect(0, 0, w, h);
  const max = Math.max(1, ...data);
  const [ca, cb] = themeColors();
  const g = ctx.createLinearGradient(0, 0, w, 0); g.addColorStop(0, ca); g.addColorStop(1, cb);
  ctx.beginPath();
  data.forEach((v, i) => { const x = (i / (data.length - 1)) * w, y = h - 4 - (v / max) * (h - 12); i ? ctx.lineTo(x, y) : ctx.moveTo(x, y); });
  ctx.strokeStyle = g; ctx.lineWidth = 3; ctx.lineJoin = 'round'; ctx.stroke();
  ctx.lineTo(w, h); ctx.lineTo(0, h); ctx.closePath();
  const f = ctx.createLinearGradient(0, 0, 0, h); f.addColorStop(0, rgba(ca, 0.3)); f.addColorStop(1, rgba(ca, 0));
  ctx.fillStyle = f; ctx.fill();
}
setInterval(() => {
  const total = [...S.downloads.values()].reduce((s, d) => s + (ACTIVE.has(d.status) ? d.speed || 0 : 0), 0);
  S.speedHist.push(total); S.speedHist.shift();
  drawSpark();
}, 1000);

// ---------------- list ----------------
const ST_TEXT = { queued: tk('Queued'), starting: tk('Starting'), downloading: tk('Downloading'), processing: tk('Processing'), paused: tk('Paused'), completed: tk('Completed'), error: tk('Error') };
function statusLabel(d) {
  if (retrying(d)) return t('Reconnecting');
  if (d.status === 'queued' && schedWaiting(d)) return t('Scheduled');
  if (d.status === 'downloading' && d.itemCount > 1) return t('Downloading {i}/{n}', { i: d.itemIndex, n: d.itemCount });
  return ST_TEXT[d.status] ? t(ST_TEXT[d.status]) : d.status;
}
function statusCell(d) {
  const p = Math.max(0, Math.min(100, d.progress || 0));
  let cls = '', label = statusLabel(d), right = p ? fmtPct(p, p < 10 ? 1 : 0) : '';
  if (d.status === 'completed') { cls = 'done'; right = ''; }
  else if (d.status === 'error') cls = 'err';
  else if (d.status === 'paused') cls = 'paused';
  else if (retrying(d)) {
    cls = 'paused';
    if (retryLeft(d) > 0) { label = t('Retry in {time}', { time: fmtEta(retryLeft(d)) }); right = ''; }
  } else if (d.status === 'processing') { cls = 'processing'; right = ''; }
  else if (d.status === 'starting' || (d.status === 'downloading' && !d.total)) cls = 'indet';
  const width = d.status === 'completed' || d.status === 'processing' ? 100 : p;
  return `<div class="status-cell"><div class="status-line"><b class="st-${retrying(d) ? 'paused' : d.status}">${esc(label)}</b><span class="num">${right}</span></div>${bar(width, cls)}</div>`;
}
function subLine(d) {
  const parts = [];
  if (d.kind === 'media') {
    if (d.mode === 'audio') parts.push('<span class="chip pink">MP3</span>');
    else parts.push(`<span class="chip blue">${d.quality && d.quality !== 'best' ? esc(d.quality) + 'p' : t('Best')}</span>`);
  }
  if (d.kind === 'torrent') parts.push(`<span class="chip blue">${d.watchOnly ? t('Watching') : 'Torrent'}</span>`);
  if (d.playlist) parts.push(`<span class="chip">${t('Playlist')}</span>`);
  if (d.subs && !d.noSubs) parts.push(`<span class="chip">${t('Subtitles')}</span>`);
  if (d.status !== 'completed' && d.limitKB > 0) parts.push(`<span class="chip lim" title="${t('This download\'s speed limit')}">≤ ${fmtLimit(d.limitKB)}</span>`);
  else if (d.status !== 'completed' && d.limitKB < 0 && S.settings.speedLimitKB > 0) parts.push(`<span class="chip lim" title="${t('The global speed limit does not apply to this download')}">${t('Unlimited')}</span>`);
  if (d.scheduled && S.settings.schedEnabled && d.status !== 'completed') parts.push(`<span class="chip sched" title="${t('Downloads on the schedule')}">${ic('clock').replace('class="i ', 'style="width:11px;height:11px;vertical-align:-1.5px" class="i ')}</span>`);
  let txt = d.kind === 'torrent' && d.site === 'Torrent' ? '' : d.site || ''; // the chip already says it
  if (d.status === 'downloading' || d.status === 'processing' || d.status === 'starting') txt = tb(d.phase) || txt;
  if (d.status === 'error') txt = tb(d.error) || t('Error');
  if (d.status === 'queued') txt = retrying(d) ? retryText(d) : schedWaiting(d) ? t('Waiting for the scheduler ({hours})', { hours: schedText() }) : t('Waiting in the queue');
  if (d.status === 'completed' && d.activeMs > 0) txt = (txt ? txt + ' · ' : '') + t('{time} total', { time: fmtMs(d.activeMs + (d.procMs || 0)) });
  parts.push(`<span style="overflow:hidden;text-overflow:ellipsis"${retrying(d) || d.status === 'error' ? ` title="${esc(txt)}"` : ''}>${esc(txt)}</span>`);
  return parts.join('');
}
function rowInner(d) {
  const sizeTxt = d.total ? (d.status === 'completed' ? fmtBytes(d.total) : (d.downloaded ? fmtBytes(d.downloaded) + ' / ' : '') + fmtBytes(d.total)) : d.downloaded && d.status !== 'completed' ? fmtBytes(d.downloaded) : '—';
  const isAct = ACTIVE.has(d.status);
  return `<div class="fname" role="gridcell"><div class="ficon ${d.category}">${ic(CAT_ICON[d.category] || 'file')}</div>
      <div class="ftext"><div class="ftitle" title="${esc(d.title)}">${esc(d.title || d.url)}</div><div class="fsub">${subLine(d)}</div></div></div>
    <div class="r cell-muted num" role="gridcell" style="font-size:12.5px">${sizeTxt}</div>
    <div role="gridcell">${statusCell(d)}</div>
    <div class="r num" role="gridcell">${isAct ? fmtSpeed(d.speed) : d.status === 'completed' && d.avgSpeed > 0 ? `<span class="cell-muted" title="${t('Average speed')}">ø ${fmtSpeed(d.avgSpeed)}</span>` : '<span class="cell-muted">—</span>'}</div>
    <div class="r num cell-muted" role="gridcell">${isAct ? fmtEta(d.eta) : '—'}</div>
    <div class="r cell-muted c-date" role="gridcell" style="font-size:12.5px">${fmtDate(d.completedAt || d.addedAt)}</div>`;
}
function emptyHtml() {
  if (S.downloads.size && S.filter !== 'all') return `<div class="empty"><div><div class="art">${ic('list')}</div><h2>${t('Nothing here')}</h2><p>${t('There are no downloads in this section.')}</p></div></div>`;
  if (S.query) return `<div class="empty"><div><div class="art">${ic('search')}</div><h2>${t('No results')}</h2><p>${t('No download matches “{query}”.', { query: esc(S.query) })}</p></div></div>`;
  return `<div class="empty"><div><div class="art">${ic('download')}</div><h2>${t('No downloads yet')}</h2>
    <p>${t('Copy a video or file link, then press {keys}.', { keys: '<span class="kbd">Ctrl</span> + <span class="kbd">V</span>' })}<br>${t('Or install the browser extension and use the <b>⬇</b> download button on videos.')}</p>
    <button class="btn primary" id="eAdd">${ic('plus')}${t('Add URL')}</button> <button class="btn outline" id="eExt">${ic('puzzle')}${t('Install extension')}</button></div></div>`;
}
let renderQueued = false;
function render() {
  if (renderQueued) return;
  renderQueued = true;
  requestAnimationFrame(() => { renderQueued = false; renderNow(); });
}
const rowCache = new Map(); // id -> { el, inner, label }
let emptyShown = '';
function renderList(rows) {
  const list = $('#list');
  // the keyboard focus must not get lost when the row that has it goes away
  const focused = document.activeElement && document.activeElement.closest('.row');
  const at = focused ? [...list.children].indexOf(focused) : -1;
  if (!rows.length) {
    const html = emptyHtml();
    if (html !== emptyShown) {
      rowCache.clear();
      setHtml(list, html);
      emptyShown = html;
      if ($('#eAdd')) { $('#eAdd').onclick = () => openAdd(); $('#eExt').onclick = () => openPrefs('ext'); }
    }
    return;
  }
  if (emptyShown) { list.innerHTML = ''; emptyShown = ''; }
  // one row takes part in the Tab order; the arrow keys move between the rows
  const tabRow = rows.some((d) => d.id === S.focusId) ? S.focusId : (rows.find((d) => S.selected.has(d.id)) || rows[0]).id;
  const keep = new Set();
  let prev = null;
  for (const d of rows) {
    keep.add(d.id);
    const inner = rowInner(d);
    const sel = S.selected.has(d.id);
    const cls = 'row' + (sel ? ' sel' : '');
    const label = `${d.title || d.url}, ${statusLabel(d)}`;
    let c = rowCache.get(d.id);
    if (!c) {
      const el = document.createElement('div');
      el.dataset.id = d.id;
      el.setAttribute('role', 'row');
      c = { el, inner: null, label: null };
      rowCache.set(d.id, c);
    }
    if (c.el.className !== cls) { c.el.className = cls; c.el.setAttribute('aria-selected', sel); }
    const tab = d.id === tabRow ? 0 : -1;
    if (c.el.tabIndex !== tab || !c.el.hasAttribute('tabindex')) c.el.tabIndex = tab;
    if (c.label !== label) { c.el.setAttribute('aria-label', label); c.label = label; }
    if (c.inner !== inner) { c.el.innerHTML = inner; c.inner = inner; }
    const want = prev ? prev.nextSibling : list.firstChild;
    if (want !== c.el) list.insertBefore(c.el, want);
    prev = c.el;
  }
  for (const [id, c] of rowCache) if (!keep.has(id)) { c.el.remove(); rowCache.delete(id); }
  if (focused && document.activeElement === document.body && !topModal()) {
    const next = focused.isConnected ? focused : list.children[Math.min(Math.max(at, 0), rows.length - 1)];
    if (next) next.focus({ preventScroll: true });
  }
}
function renderNow() {
  const rows = visible();
  for (const id of [...S.selected]) if (!S.downloads.has(id)) S.selected.delete(id);
  renderList(rows);
  renderSidebar();
  renderDetails();
  renderStatus();
  renderBanner();
  updateToolbar();
}
// the countdown of downloads that wait to try again
setInterval(() => { if ([...S.downloads.values()].some(retrying)) render(); }, 1000);

function selectRange(id) {
  const ids = visible().map((d) => d.id); const a = ids.indexOf(S.anchor), b = ids.indexOf(id);
  S.selected = new Set(ids.slice(Math.min(a, b), Math.max(a, b) + 1));
}
function initList() {
  const list = $('#list');
  list.addEventListener('mousedown', (e) => {
    const row = e.target.closest('.row');
    if (!row) { if (e.button === 0) { S.selected.clear(); render(); } return; }
    const id = row.dataset.id;
    S.focusId = id;
    if (e.button === 2 && S.selected.has(id)) return;
    if (e.ctrlKey) { S.selected.has(id) ? S.selected.delete(id) : S.selected.add(id); S.anchor = id; }
    else if (e.shiftKey && S.anchor) selectRange(id);
    else { S.selected = new Set([id]); S.anchor = id; }
    render();
  });
  list.addEventListener('focusin', (e) => { const row = e.target.closest('.row'); if (row) S.focusId = row.dataset.id; });
  list.addEventListener('dblclick', (e) => {
    const row = e.target.closest('.row'); if (!row) return;
    const d = S.downloads.get(row.dataset.id); if (!d) return;
    if (d.status === 'completed') act([d.id], 'open');
    else if (resumable(d)) act([d.id], 'resume');
    else if (ACTIVE.has(d.status)) act([d.id], 'pause');
  });
  list.addEventListener('contextmenu', (e) => {
    e.preventDefault();
    const row = e.target.closest('.row'); if (!row) return;
    if (e.button === 2) showCtx(e.clientX, e.clientY); else rowMenu(row); // the Menu key
  });
}
// the context menu opened with the keyboard: below the row that has the focus
function rowMenu(row) {
  const id = row.dataset.id;
  if (!S.selected.has(id)) { S.selected = new Set([id]); S.anchor = id; renderNow(); }
  const r = row.getBoundingClientRect();
  showCtx(r.left + 56, r.bottom - 12, true);
}
// arrows, Home, End, Page Up/Down; with Shift they extend the selection, with Ctrl they only move the focus
function listKey(e) {
  const ids = visible().map((d) => d.id);
  if (!ids.length) return;
  e.preventDefault();
  const cur = ids.indexOf(S.focusId), last = ids.length - 1;
  const page = Math.max(1, Math.floor($('#list').clientHeight / 58) - 1);
  const to = { ArrowDown: cur + 1, ArrowUp: cur < 0 ? 0 : cur - 1, Home: 0, End: last, PageDown: cur + page, PageUp: cur - page }[e.key];
  const id = ids[Math.max(0, Math.min(last, to))];
  if (e.shiftKey) {
    if (!ids.includes(S.anchor)) S.anchor = ids[Math.max(0, cur)];
    selectRange(id);
  } else if (!e.ctrlKey) { S.selected = new Set([id]); S.anchor = id; }
  S.focusId = id;
  renderNow();
  const el = rowCache.get(id).el;
  el.focus({ preventScroll: true });
  el.scrollIntoView({ block: 'nearest' });
}

// ---------------- menus ----------------
// The same behaviour for every pop-up menu: arrow keys, Home, End; Escape, Tab and ← (in a sub
// menu) close it. open: item that opens a sub menu with →.
function menuKeys(m, label, close, open = null) {
  m.setAttribute('role', 'menu');
  m.setAttribute('aria-label', label);
  m.tabIndex = -1;
  m.querySelectorAll('button').forEach((b) => { b.tabIndex = -1; if (!b.hasAttribute('role')) b.setAttribute('role', 'menuitem'); });
  m.addEventListener('keydown', (e) => {
    const items = [...m.querySelectorAll('button:not(:disabled)')], i = items.indexOf(document.activeElement);
    const to = { ArrowDown: i + 1, ArrowUp: i < 0 ? items.length - 1 : i - 1, Home: 0, End: items.length - 1 }[e.key];
    e.stopPropagation();
    if (to !== undefined) { e.preventDefault(); if (items.length) items[(to + items.length) % items.length].focus(); }
    else if (e.key === 'Escape' || e.key === 'Tab' || (e.key === 'ArrowLeft' && m.classList.contains('subctx'))) { e.preventDefault(); close(); }
    else if (e.key === 'ArrowRight' && open && document.activeElement === open.item) { e.preventDefault(); open.run(); }
    else if (e.ctrlKey || e.key === 'F5') e.preventDefault(); // no page reload, printing…
  });
}
const menuFirst = (m) => { const b = $('button:not(:disabled)', m); if (b) b.focus(); };
// A small menu next to a button. html: buttons with data-v; pick(v) runs after it closes.
function popMenu(label, html, anchor, above, pick) {
  document.querySelectorAll('.menu-pop').forEach((m) => m.remove());
  const back = document.activeElement;
  const m = document.createElement('div');
  m.className = 'menu-pop';
  m.innerHTML = `<div class="side-title" style="padding:6px 10px 4px">${label}</div>` + html;
  document.body.appendChild(m);
  const r = anchor ? anchor.getBoundingClientRect() : { left: innerWidth / 2 - 150, bottom: innerHeight / 2, top: innerHeight / 2 }, mr = m.getBoundingClientRect();
  m.style.left = Math.max(8, Math.min(r.left, innerWidth - mr.width - 8)) + 'px';
  m.style.top = Math.max(8, above ? r.top - mr.height - 6 : Math.min(r.bottom + 6, innerHeight - mr.height - 8)) + 'px';
  const close = () => { const had = m.contains(document.activeElement); m.remove(); document.removeEventListener('mousedown', out, true); if (had) refocus(back); };
  const out = (e) => { if (!m.contains(e.target)) close(); };
  setTimeout(() => document.addEventListener('mousedown', out, true), 0);
  menuKeys(m, label, close);
  m.onclick = (e) => { const b = e.target.closest('button'); if (!b) return; close(); pick(b.dataset.v); };
  menuFirst(m);
}

// ---------------- context menu ----------------
let ctxBack = null; // what had the focus before the menu
function showCtx(x, y, byKey = false) {
  closeCtx();
  const sel = [...S.selected].map((id) => S.downloads.get(id)).filter(Boolean);
  if (!sel.length) return;
  const one = sel.length === 1 ? sel[0] : null;
  const res = sel.filter(resumable);
  const canPause = sel.some((d) => ACTIVE.has(d.status));
  const items = [
    one && playable(one) ? ['play', 'playCircle', t('Play in PDM'), true] : null,
    ['open', 'open', t('Open'), one && one.status === 'completed', 'Enter'],
    ['folder', 'folder', t('Show in folder'), !!one],
    null,
    ['resume', 'play', res.length && res.every(retrying) ? t('Try now') : t('Resume'), res.length > 0],
    ['pause', 'pause', t('Pause'), canPause],
    ['retry', 'refresh', t('Download again from the start'), sel.some((d) => d.status === 'error')],
    S.settings.schedEnabled && sel.some((d) => !d.scheduled && d.status !== 'completed') ? ['schedule', 'clock', t('Leave to the scheduler'), true] : null,
    S.settings.schedEnabled && sel.some((d) => d.scheduled && d.status !== 'completed') ? ['now', 'zap', t('Start now (remove from the schedule)'), true] : null,
    null,
    ['limit', 'gauge', t('Speed limit'), sel.some((d) => d.status !== 'completed'), '', 'sub'],
    one && one.kind === 'torrent' && !one.watchOnly ? ['trackers', 'antenna', t('Add trackers…'), one.status !== 'completed'] : null,
    one && one.kind === 'file' ? ['relink', 'refresh', t('Change link…'), one.status !== 'completed' && (!ACTIVE.has(one.status) || retrying(one))] : null,
    null,
    ['copy', 'link', t('Copy link'), !!one],
    ['browser', 'globe', t('Open in browser'), !!one && one.kind === 'file' && one.status !== 'completed'],
    one && one.status === 'completed' && one.kind !== 'torrent' && !one.playlist ? ['checksum', 'hash', t('Check file (SHA-256)…'), true] : null,
    null,
    ['delete', 'x', t('Remove from list'), true, 'Del'],
    ['deleteFile', 'trash', t('Delete with file'), true, '', 'red'],
  ];
  const m = document.createElement('div');
  m.className = 'ctx';
  m.innerHTML = items.filter((it, i) => it || (i > 0 && items[i - 1])).map((it) => it ? `<button data-a="${it[0]}" class="${it[5] || ''}" ${it[3] ? '' : 'disabled'} ${it[5] === 'sub' ? 'aria-haspopup="menu"' : ''}>${ic(it[1])}${it[2]}${it[4] ? `<kbd aria-hidden="true">${it[4]}</kbd>` : ''}${it[5] === 'sub' ? ic('chevR', 'chev') : ''}</button>` : '<hr>').join('');
  ctxBack = document.activeElement;
  document.body.appendChild(m);
  const r = m.getBoundingClientRect();
  m.style.left = Math.max(8, Math.min(x, innerWidth - r.width - 8)) + 'px';
  m.style.top = Math.max(8, Math.min(y, innerHeight - r.height - 8)) + 'px';
  const limBtn = $('[data-a="limit"]', m);
  menuKeys(m, t('Download menu'), () => closeCtx(true), { item: limBtn, run: () => limitMenu(limBtn, sel, true) });
  if (limBtn && !limBtn.disabled) {
    limBtn.addEventListener('mouseenter', () => limitMenu(limBtn, sel));
    m.addEventListener('mouseover', (e) => { const b = e.target.closest('button'); if (b && b !== limBtn) closeSubCtx(); });
  }
  if (byKey) menuFirst(m); else m.focus({ preventScroll: true });
  m.onclick = (e) => {
    const b = e.target.closest('button'); if (!b || b.disabled) return;
    const a = b.dataset.a;
    if (a === 'limit') { limitMenu(b, sel, e.detail === 0); return; }
    closeCtx(true);
    const ids = sel.map((d) => d.id);
    if (a === 'trackers') { openTrackers(one.id); return; }
    if (a === 'relink') { openRelink(one); return; }
    if (a === 'checksum') { openChecksum(one); return; }
    if (a === 'play') { playDownload(one); return; }
    if (a === 'copy') { copyText(one.url, t('Link copied')); return; }
    if (a === 'delete') { act(ids, 'delete'); return; }
    if (a === 'deleteFile') { confirmDelete(ids, true); return; }
    act(ids, a);
  };
  setTimeout(() => document.addEventListener('mousedown', ctxOutside), 0);
}
function ctxOutside(e) { if (!e.target.closest('.ctx')) closeCtx(); }
function closeCtx(back = false) {
  document.querySelectorAll('.ctx').forEach((m) => m.remove());
  document.removeEventListener('mousedown', ctxOutside);
  if (back) refocus(ctxBack);
}
function closeSubCtx() { document.querySelectorAll('.ctx.subctx').forEach((m) => m.remove()); }

// ---------------- speed limit ----------------
const LIMIT_PRESETS = [256, 512, 1024, 2048, 5120, 10240];
function limitMenu(anchor, sel, byKey = false) {
  const open = document.querySelector('.ctx.subctx');
  if (open) { if (byKey) menuFirst(open); return; }
  const ids = sel.filter((d) => d.status !== 'completed').map((d) => d.id);
  const vals = new Set(sel.filter((d) => d.status !== 'completed').map((d) => d.limitKB || 0));
  const cur = vals.size === 1 ? [...vals][0] : null;
  const g = S.settings.speedLimitKB || 0;
  const opts = [[0, g > 0 ? t('Global setting ({limit})', { limit: fmtLimit(g) }) : t('Global setting (unlimited)')], [-1, t('Unlimited')], null, ...LIMIT_PRESETS.map((k) => [k, fmtLimit(k)])];
  if (cur > 0 && !LIMIT_PRESETS.includes(cur)) opts.push([cur, fmtLimit(cur)]);
  const m = document.createElement('div');
  m.className = 'ctx subctx';
  m.innerHTML = opts.map((o) => o ? `<button data-kb="${o[0]}" role="menuitemradio" aria-checked="${cur === o[0]}">${o[1]}${cur === o[0] ? ic('check', 'cur') : ''}</button>` : '<hr>').join('') + `<hr><button data-kb="custom">${ic('sliders')}${t('Custom…')}</button>`;
  document.body.appendChild(m);
  const r = anchor.getBoundingClientRect(), mr = m.getBoundingClientRect();
  let left = r.right + 4; if (left + mr.width > innerWidth - 8) left = r.left - mr.width - 4;
  m.style.left = Math.max(8, left) + 'px';
  m.style.top = Math.max(8, Math.min(r.top - 5, innerHeight - mr.height - 8)) + 'px';
  menuKeys(m, t('Speed limit'), () => { closeSubCtx(); anchor.focus(); });
  if (byKey) menuFirst(m);
  m.onclick = (e) => {
    const b = e.target.closest('button'); if (!b) return;
    closeCtx(true);
    if (b.dataset.kb === 'custom') { customLimit(ids, cur); return; }
    setLimit(ids, parseInt(b.dataset.kb, 10));
  };
}
async function setLimit(ids, kb) {
  try {
    await api('/api/limit', { ids, kb });
    const n = ids.length, limit = fmtLimit(kb);
    toast(kb > 0 ? tn(n, 'Download limited to {limit}', '{n} downloads limited to {limit}', { limit })
      : kb < 0 ? tn(n, 'Download now unlimited', '{n} downloads now unlimited')
        : tn(n, 'Download using the global setting', '{n} downloads using the global setting'), 'success');
  } catch (er) { toast(er.message, 'error'); }
}
function customLimit(ids, cur) {
  const start = cur > 0 ? cur : 1024;
  const mb = start >= 1024;
  const ov = modal(`<div class="modal-head"><h3>${t('Custom speed limit')}</h3></div>
    <div class="modal-body"><p style="margin:0 0 12px;color:var(--muted);font-size:13px;line-height:1.5">${tn(ids.length, 'This download will download at most this fast. Other downloads are not affected.', 'Each of the {n} downloads will download at most this fast. Other downloads are not affected.')}</p>
    <div style="display:flex;gap:8px;align-items:center"><input class="inp num" type="number" min="1" step="1" id="limV" aria-label="${t('Speed limit')}" value="${mb ? +(start / 1024).toFixed(1) : start}" style="width:120px">
    <select class="inp" id="limU" aria-label="${t('Unit')}" style="min-width:0;width:100px"><option value="1">KB/s</option><option value="1024" ${mb ? 'selected' : ''}>MB/s</option></select></div></div>
    <div class="modal-foot"><button class="btn outline" data-x>${t('Cancel')}</button><button class="btn primary" data-ok>${ic('check')}${t('Apply')}</button></div>`);
  $('.modal', ov).style.width = '400px';
  const inp = $('#limV', ov);
  const ok = () => {
    const kb = Math.round((parseFloat(inp.value) || 0) * parseInt($('#limU', ov).value, 10));
    if (kb < 1) { inp.focus(); toast(t('Enter a valid speed'), 'error'); return; }
    ov.close(); setLimit(ids, kb);
  };
  $('[data-x]', ov).onclick = () => ov.close();
  $('[data-ok]', ov).onclick = ok;
  inp.onkeydown = (e) => { if (e.key === 'Enter') ok(); };
  setTimeout(() => { inp.focus(); inp.select(); }, 30);
}

// ---------------- check file ----------------
// Shows the checksums of a finished file; a value copied from the web page can be compared with them.
function openChecksum(d) {
  const ctrl = new AbortController(), since = Date.now();
  let sums = null;
  const ov = modal(`<div class="modal-head"><h3>${t('Check file')}</h3></div>
    <div class="modal-body">
      <div class="cell-muted file-line" title="${esc(d.title)}">${esc(d.title)}</div>
      <div class="lbl"><label for="ckWant">${t('Expected value')}</label></div>
      <div class="field">${ic('shield')}<input id="ckWant" class="mono" placeholder="${t('Paste the SHA-256, SHA-1 or MD5 value from the web page')}" spellcheck="false" autocomplete="off"></div>
      <div id="ckRes" class="ck-res" role="status"></div>
      <div id="ckSums"><div class="loading" style="padding:14px 0 4px"><div class="spin"></div><span>${t('Reading the file… Big files take a while.')} <span class="num" id="ckTime" aria-hidden="true"></span></span></div></div>
    </div>
    <div class="modal-foot"><button class="btn primary" data-x>${t('Close')}</button></div>`);
  $('.modal', ov).style.width = '600px';
  const tick = setInterval(() => { const el = $('#ckTime', ov); if (el) el.textContent = t('{s} s', { s: Math.round((Date.now() - since) / 1000) }); }, 1000);
  ov.onclose = () => { clearInterval(tick); ctrl.abort(); };
  $('[data-x]', ov).onclick = () => ov.close();
  const inp = $('#ckWant', ov);
  function compare() {
    const el = $('#ckRes', ov), raw = inp.value.trim().toLowerCase();
    let html = '';
    if (raw && sums) {
      // "abc… *file.zip" (a line of a checksum file), "sha256:abc…" or a value written in groups
      const words = raw.split(/[\s:=*]+/), all = raw.replace(/\s+/g, '');
      const hit = [['SHA-256', sums.sha256], ['SHA-1', sums.sha1], ['MD5', sums.md5]].find(([, v]) => v && (words.includes(v) || all === v));
      if (hit) html = `<div class="note good">${ic('checkCircle')}<div><b>${t('Match')}</b> · ${t('The {kind} values are the same: the file is complete and unchanged.', { kind: hit[0] })}</div></div>`;
      else if (words.some((w) => /^[0-9a-f]{32}$|^[0-9a-f]{40}$|^[0-9a-f]{64}$/.test(w)) || /^[0-9a-f]{32}$|^[0-9a-f]{40}$|^[0-9a-f]{64}$/.test(all)) html = `<div class="note err">${ic('alert')}<div><b>${t('No match')}</b> · ${t('The file is different from the one this value belongs to. It may be damaged or changed; download it again.')}</div></div>`;
      else html = `<div class="note">${ic('info')}<div>${t('This does not look like a complete SHA-256, SHA-1 or MD5 value.')}</div></div>`;
    }
    if (el._html !== html) { el.innerHTML = html; el._html = html; }
  }
  inp.oninput = compare;
  setTimeout(() => inp.focus(), 30);
  api('/api/checksum', { id: d.id }, ctrl.signal).then((r) => {
    sums = { sha256: (r.sha256 || '').toLowerCase(), sha1: (r.sha1 || '').toLowerCase(), md5: (r.md5 || '').toLowerCase() };
    $('#ckSums', ov).innerHTML = [['SHA-256', sums.sha256], ['SHA-1', sums.sha1], ['MD5', sums.md5]].filter((x) => x[1]).map(([k, v]) => `<div class="ck-row"><span class="k">${k}</span><code>${esc(v)}</code><button class="btn outline sm" data-copy="${esc(v)}" aria-label="${t('Copy {what}', { what: k })}">${ic('copy')}${t('Copy')}</button></div>`).join('');
    ov.querySelectorAll('[data-copy]').forEach((b) => (b.onclick = () => copyText(b.dataset.copy, t('Copied'))));
    say(t('The checksums are ready'));
    compare();
  }).catch((e) => { if (e.name !== 'AbortError') $('#ckSums', ov).innerHTML = `<div class="note err" role="alert">${ic('alert')}<div>${esc(e.message)}</div></div>`; }).finally(() => clearInterval(tick));
}

// ---------------- change link ----------------
// The download link expired (or a faster mirror was found): give it a new one and keep the
// progress. The engine checks that the new link serves a file of the same size.
function openRelink(d) {
  const ov = modal(`<div class="modal-head"><h3>${t('Change link')}</h3></div>
    <div class="modal-body">
      <div class="cell-muted file-line" title="${esc(d.title)}">${esc(d.title)}</div>
      <div class="field">${ic('link')}<input id="rlUrl" placeholder="${t('Paste the new link')}" aria-label="${t('Paste the new link')}" spellcheck="false" value=""></div>
      <div class="note" style="margin-top:12px">${ic('info')}<div>${t('Use this when the link has expired or you found a faster mirror. What is already downloaded ({size}) is kept if the new link serves the same file; otherwise the download starts again from the beginning.', { size: fmtBytes(d.downloaded) })}</div></div>
    </div>
    <div class="modal-foot"><button class="btn outline" data-x>${t('Cancel')}</button><button class="btn primary" data-ok>${ic('check')}${t('Use this link')}</button></div>`);
  $('.modal', ov).style.width = '520px';
  const inp = $('#rlUrl', ov);
  const ok = async () => {
    const url = inp.value.trim();
    if (!isUrl(url) || /^magnet:/i.test(url)) { inp.focus(); toast(t('Enter a valid http, https or ftp link'), 'error'); return; }
    try {
      await api('/api/relink', { id: d.id, url });
      ov.close();
      toast(t('Link changed'), 'success', 2200, { label: t('Resume'), run: () => act([d.id], 'resume') });
    } catch (e) { toast(e.message, 'error'); }
  };
  $('[data-x]', ov).onclick = () => ov.close();
  $('[data-ok]', ov).onclick = ok;
  inp.onkeydown = (e) => { if (e.key === 'Enter') ok(); };
  setTimeout(() => inp.focus(), 30);
}

// ---------------- torrent trackers ----------------
function openTrackers(id) {
  const d0 = S.downloads.get(id); if (!d0) return;
  const ov = modal(`<div class="modal-head"><h3>${t('Trackers')}</h3><span class="cell-muted trk-count" style="font-size:12.5px"></span></div>
    <div class="modal-body">
      <div class="cell-muted file-line" title="${esc(d0.title)}">${esc(d0.title)}</div>
      <div class="trk-list" tabindex="0" role="group" aria-label="${t('Trackers')}"><div class="loading" style="padding:14px"><div class="spin"></div>${t('Loading…')}</div></div>
      <div class="lbl">${t('Add new trackers')}</div>
      <textarea class="inp trk-in" rows="4" spellcheck="false" aria-label="${t('Add new trackers')}" placeholder="${t('Type or paste one address per line:')}&#10;udp://tracker.example.org:1337/announce&#10;https://tracker.example.org/announce&#10;${t('(A magnet link that contains trackers works too.)')}"></textarea>
      <div class="note">${ic('info')}<div>${t('Trackers give out the addresses of the people sharing this torrent. If no peers are found or the speed is low, adding trackers helps. PDM only asks trackers for peer lists and never uploads anything.')}</div></div>
    </div>
    <div class="modal-foot"><button class="btn outline" data-pub title="${t('Long-running public trackers')}">${ic('globe')}${t('Add well-known public trackers')}</button><span style="flex:1"></span><button class="btn outline" data-x>${t('Close')}</button><button class="btn primary" data-add>${ic('plus')}${t('Add')}</button></div>`);
  $('.modal', ov).style.width = '620px';
  const ta = $('.trk-in', ov);
  function draw(list) {
    $('.trk-count', ov).textContent = tn(list.length, '{n} tracker', '{n} trackers');
    const d = S.downloads.get(id);
    const running = d && ['starting', 'downloading'].includes(d.status);
    $('.trk-list', ov).innerHTML = list.length ? list.map((k) => {
      const st = k.state === 'ok' ? `<span class="trk-ok">${tn(k.peers, '{n} address', '{n} addresses')}</span>` : k.state === 'error' ? `<span class="trk-err" title="${esc(tb(k.error))}">${esc(trkErr(k.error))}</span>` : `<span class="cell-muted">${running ? t('Asking…') : t('Asked when the download starts')}</span>`;
      return `<div class="trk-row"><i class="dot ${k.state || ''}"></i><span class="u" title="${esc(k.url)}">${esc(k.url)}</span>${st}</div>`;
    }).join('') : `<div class="cell-muted" style="padding:12px 14px;font-size:12.5px">${t('This torrent has no trackers; peers are only searched through DHT. You can add trackers below.')}</div>`;
  }
  async function load() {
    try { const r = await api('/api/torrent/trackers', { id }); draw(r.trackers || []); } catch (er) { $('.trk-list', ov).innerHTML = `<div class="note err">${ic('alert')}${esc(er.message)}</div>`; }
  }
  async function add(pub) {
    const text = ta.value.trim();
    if (!text && !pub) { ta.focus(); toast(t('Enter a tracker address first'), 'error'); return; }
    const btn = $(pub ? '[data-pub]' : '[data-add]', ov); btn.disabled = true;
    try {
      const r = await api('/api/torrent/trackers/add', { id, text: pub ? '' : text, public: pub });
      draw(r.trackers || []);
      if (!pub) ta.value = (r.invalid || []).join('\n');
      let msg = r.added ? tn(r.added, '{n} tracker added', '{n} trackers added') : t('All of them were already there');
      if (r.invalid && r.invalid.length) msg += ' · ' + tn(r.invalid.length, '{n} address does not look like a tracker', '{n} addresses do not look like trackers');
      toast(msg, r.added ? 'success' : 'info');
    } catch (er) { toast(er.message, 'error'); }
    btn.disabled = false;
  }
  $('[data-x]', ov).onclick = () => ov.close();
  $('[data-add]', ov).onclick = () => add(false);
  $('[data-pub]', ov).onclick = () => add(true);
  ta.onkeydown = (e) => { if (e.key === 'Enter' && e.ctrlKey) add(false); };
  const timer = setInterval(() => { if (document.body.contains(ov)) load(); }, 3000);
  ov.onclose = () => clearInterval(timer);
  load();
  setTimeout(() => ta.focus(), 30);
}
function trkErr(e) {
  const l = String(e || '').toLowerCase();
  if (l.includes('timeout') || l.includes('deadline') || l.includes('timed out') || l.includes('did not answer')) return t('No answer');
  if (l.includes('no such host') || l.includes('lookup')) return t('Address not found');
  if (l.includes('refused')) return t('Connection refused');
  if (l.includes('unsupported') || l.includes('only http')) return t('Not supported');
  return t('Error');
}

// ---------------- details ----------------
function renderDetails() {
  const el = $('#details');
  const d = S.selected.size === 1 ? S.downloads.get([...S.selected][0]) : null;
  if (!d) { el.classList.add('hidden'); el.dataset.key = ''; return; }
  el.classList.remove('hidden');
  const p = Math.max(0, Math.min(100, d.progress || 0));
  const conns = Math.max(0, Math.min(32, d.connections || 0));
  const isAct = ACTIVE.has(d.status), wait = retrying(d);
  const thumb = d.thumbnail ? `<img class="thumb" alt="" src="${esc(d.thumbnail)}" referrerpolicy="no-referrer" onerror="this.replaceWith(Object.assign(document.createElement('div'),{className:'thumb ficon ${d.category}',innerHTML:'${ic(CAT_ICON[d.category] || 'file').replace(/"/g, '&quot;')}'}))">`
    : `<div class="thumb ficon ${d.category}">${ic(CAT_ICON[d.category] || 'file')}</div>`;
  const barCls = d.status === 'completed' ? 'done' : d.status === 'error' ? 'err' : d.status === 'paused' || wait ? 'paused' : d.status === 'processing' ? 'processing' : ((d.status === 'starting' || d.status === 'downloading') && !d.total ? 'indet' : '');
  const key = d.id + '|' + (d.thumbnail || '') + '|' + d.category;
  if (el.dataset.key !== key) {
    el.innerHTML = `<div class="d-thumb" style="display:contents">${thumb}</div><div class="d-main" style="min-width:0"></div><div class="d-actions"></div>`;
    el.dataset.key = key;
    el._main = el._acts = '';
    $('.d-actions', el).onclick = (e) => {
      const b = e.target.closest('[data-a]'); const cur = S.selected.size === 1 ? [...S.selected][0] : null;
      if (!b || !cur) return;
      if (b.dataset.a === 'play') playDownload(S.downloads.get(cur), b); else act([cur], b.dataset.a);
    };
  }
  const connText = d.kind === 'torrent' ? (isAct ? esc(tb(d.phase) || '—') : (d.files ? tn(d.files.length, '{n} file', '{n} files') : '—'))
    : isAct && !wait ? tn(conns || 1, '{n} connection', '{n} parallel connections') : '—';
  const main = `
    <div style="min-width:0">
      <div class="d-title" title="${esc(d.title)}">${esc(d.title)}</div>
      <div class="d-grid">
        <span class="k">${t('Source')}</span><span class="v" title="${esc(d.url)}">${esc(d.url)}</span>
        <span class="k">${t('Size')}</span><span class="v num">${d.total ? fmtBytes(d.downloaded) + ' / ' + fmtBytes(d.total) : '—'}</span>
        <span class="k">${t('Saved to')}</span><span class="v" title="${esc(d.filePath || d.dir)}">${esc(d.filePath || d.dir)}</span>
        <span class="k">${d.kind === 'torrent' ? (isAct ? t('Peers') : t('Files')) : t('Connections')}</span><span class="v">${connText}${d.status !== 'completed' && limitOf(d) > 0 ? ` · ≤ ${fmtLimit(limitOf(d))}` : ''}</span>
      </div>
      ${d.status === 'completed' && d.activeMs > 0 ? statsHtml(d) : `<div class="d-bar">${bar(d.status === 'completed' ? 100 : p, barCls)}
        ${isAct && conns > 1 && d.kind !== 'torrent' ? `<div class="conns" title="${t('{n} connections', { n: conns })}">${Array.from({ length: conns }, (_, i) => `<i style="--p:${Math.min(100, Math.max(0, p + ((i * 37) % 11) - 5))}%"></i>`).join('')}</div>` : ''}
        <b class="num" style="min-width:48px;text-align:right">${d.status === 'completed' ? fmtPct(100) : fmtPct(p, 1)}</b></div>`}
      ${d.status === 'error' ? `<div class="errbox">${esc(tb(d.error) || t('Unknown error'))}</div>` : ''}
      ${wait ? `<div class="waitbox">${ic('clock')}<span><b class="num">${esc(retryText(d))}</b> ${t('What was already downloaded is kept.')}</span></div>` : ''}
    </div>`;
  const acts = `
      ${playable(d) ? `<button class="btn primary sm" data-a="play">${ic('playCircle')}${t('Play')}</button>` : ''}
      ${d.status === 'completed' ? `<button class="btn ${playable(d) ? 'outline' : 'primary'} sm" data-a="open">${ic('play')}${t('Open')}</button>` : ''}
      ${wait ? `<button class="btn primary sm" data-a="resume">${ic('refresh')}${t('Try now')}</button>` : ''}
      ${isAct ? `<button class="btn outline sm" data-a="pause">${ic('pause')}${t('Pause')}</button>` : ''}
      ${d.status === 'paused' ? `<button class="btn primary sm" data-a="resume">${ic('play')}${t('Resume')}</button>` : ''}
      ${d.status === 'error' ? `<button class="btn primary sm" data-a="resume">${ic('refresh')}${t('Retry')}</button>` : ''}
      <button class="btn outline sm" data-a="folder">${ic('folder')}${t('Folder')}</button>`;
  if (el._main !== main) { $('.d-main', el).innerHTML = main; el._main = main; }
  if (el._acts !== acts) { setHtml($('.d-actions', el), acts); el._acts = acts; }
}

function limitOf(d) { return d.limitKB > 0 ? d.limitKB : d.limitKB < 0 || d.stream ? 0 : (S.settings.speedLimitKB || 0); }
function statsHtml(d) {
  const st = [['clock', t('Download time'), fmtMs(d.activeMs)]];
  if (d.avgSpeed > 0) st.push(['gauge', t('Average speed'), fmtSpeed(d.avgSpeed)]);
  if (d.peakSpeed > 0) st.push(['zap', t('Top speed'), fmtSpeed(d.peakSpeed)]);
  if (d.procMs >= 1000) st.push(['layers', d.kind === 'media' ? t('Merging') : t('Processing'), fmtMs(d.procMs)]);
  const wall = d.completedAt && d.firstStartAt ? d.completedAt - d.firstStartAt : 0;
  if (d.sessions > 1) st.push(['pause', t('Paused'), tn(d.sessions - 1, '{n} time', '{n} times')]);
  if (wall - d.activeMs - (d.procMs || 0) > 5000) st.push(['calendar', t('Total elapsed'), fmtMs(wall)]);
  return `<div class="d-stats">${st.map(([i, k, v]) => `<div>${ic(i)}<span>${k}</span><b class="num">${v}</b></div>`).join('')}</div>`;
}

// ---------------- status bar & banner ----------------
function renderStatus() {
  const all = [...S.downloads.values()];
  const active = all.filter((d) => d.status === 'downloading' || d.status === 'starting' || d.status === 'processing').length;
  const queued = all.filter((d) => d.status === 'queued').length;
  const yt = S.components.find((c) => c.id === 'ytdlp');
  const conn = (S.browsers || []).filter((b) => b.lastSeen).length;
  const after = { sleep: t('When done: sleep'), shutdown: t('When done: shut down') }[S.afterDone] || t('When done: nothing');
  const html = `
    <span><span class="dot ${active ? 'on' : ''}"></span>${active ? t('{n} downloading', { n: active }) : t('Idle')}${queued ? ' · ' + t('{n} queued', { n: queued }) : ''}</span>
    <span>${ic('zap', '').replace('class="i ', 'style="width:13px;height:13px;vertical-align:-2px;margin-right:4px" class="i ')}${S.settings.useAria2 ? tn(S.settings.connections, '{n} connection', '{n} connections') + (S.settings.autoBoost ? ' · ' + t('auto boost') : '') : t('Acceleration off')}</span>
    ${S.settings.schedEnabled ? `<span class="sched" title="${t('Scheduled downloads run during these hours')}">${ic('clock')}${t('Scheduler {hours}', { hours: esc(schedText()) })}${schedOpen() ? ' · ' + t('active now') : ''}</span>` : ''}
    <span class="spacer"></span>
    <button class="after ${S.afterDone ? 'on' : ''}" id="sAfter" aria-haspopup="menu" title="${t('What should happen when all downloads finish?')}">${ic(S.afterDone ? 'power' : 'moon')}${after}</button>
    ${conn ? `<span>${tn(conn, '{n} browser connected', '{n} browsers connected')}</span>` : ''}
    <span class="s-ver">yt-dlp ${esc(yt && yt.version ? yt.version : '—')}</span>
    <span class="s-ver">v${esc(S.version)}</span>`;
  const sb = $('#statusbar');
  if (sb._html === html) return;
  setHtml(sb, html);
  sb._html = html;
  $('#sAfter').onclick = (e) => afterMenu(e.currentTarget);
}
function renderBanner() {
  const el = $('#banner');
  const u = S.appUpdate || {};
  const key = JSON.stringify(S.components.map((c) => [c.id, c.installed, c.busy, Math.round(c.progress || 0), c.error || ''])) + S.os + LANG +
    JSON.stringify([u.available, u.latest, u.state, Math.round(u.progress || 0), u.hasAsset, S.updHidden]);
  if (el._key === key) return;
  el._key = key;
  setHtml(el, updateBannerHtml() + compBannerHtml());
  const bm = $('#bInstMissing');
  if (bm) bm.onclick = () => api('/api/components/install', { id: 'missing' }).catch((e) => toast(e.message, 'error'));
  const bu = $('#bUpdNow');
  if (bu) bu.onclick = () => installAppUpdate();
  const bn = $('#bUpdNotes');
  if (bn) bn.onclick = () => showReleaseNotes();
  const bp = $('#bUpdPage');
  if (bp) bp.onclick = () => api('/api/open-url', { url: u.pageUrl }).catch((e) => toast(e.message, 'error'));
  const bl = $('#bUpdLater');
  if (bl) bl.onclick = () => { S.updHidden = u.latest; renderBanner(); };
}
// "a, b and c"
const listText = (a, last) => (a.length > 1 ? a.slice(0, -1).join(', ') + ' ' + last + ' ' + a[a.length - 1] : a[0] || '');
function compBannerHtml() {
  const missing = S.components.filter((c) => !c.installed && (c.id === 'ffmpeg' || c.id === 'deno' || c.id === 'ytdlp'));
  if (!missing.length || S.os !== 'windows' && !missing.some((c) => c.id === 'ytdlp')) return '';
  const busy = missing.filter((c) => c.busy);
  if (busy.length) {
    const avg = busy.reduce((s, c) => s + (c.progress || 0), 0) / busy.length;
    return `<div class="banner">${ic('package')}<div class="txt"><b>${t('Downloading extra components…')}</b><span>${t('{names} — this only happens once.', { names: busy.map((c) => esc(c.name)).join(', ') })}</span></div>${bar(avg)}<b class="num">${fmtPct(avg)}</b></div>`;
  }
  const err = missing.find((c) => c.error);
  const names = listText(missing.map((c) => esc(c.name)), t('and'));
  return `<div class="banner">${ic('package')}<div class="txt"><b>${tn(missing.length, '{names} is missing', '{names} are missing', { names })}</b><span>${err ? esc(tb(err.error)) : t('Needed for every YouTube quality and for MP3 conversion. Downloaded once.')}</span></div><button class="btn primary sm" id="bInstMissing">${ic('download')}${t('Install now')}</button></div>`;
}

// ---------------- app updates ----------------
function updateBannerHtml() {
  const u = S.appUpdate || {};
  if (!u.available || (S.updHidden === u.latest && u.state !== 'installing')) return '';
  const v = esc(u.latest);
  if (u.state === 'installing') {
    return `<div class="banner upd">${ic('refresh')}<div class="txt"><b>${t('Installing PDM {v}…', { v })}</b><span>${t('PDM closes and opens again by itself in a few seconds.')}</span></div><div class="spin"></div></div>`;
  }
  if (u.state === 'downloading') {
    const p = u.progress || 0;
    return `<div class="banner upd">${ic('download')}<div class="txt"><b>${t('Downloading PDM {v}…', { v })}</b><span>${u.size ? fmtBytes(u.size) + ' · ' : ''}${t('in the background, you can keep using the app.')}</span></div>${bar(p)}<b class="num">${fmtPct(p)}</b></div>`;
  }
  const ready = u.state === 'ready';
  const notes = u.notes ? `<button class="btn ghost sm" id="bUpdNotes">${t('What\'s new')}</button>` : '';
  const later = `<button class="btn ghost sm" id="bUpdLater" title="${t('Hide until PDM restarts')}">${t('Later')}</button>`;
  if (!u.hasAsset) {
    return `<div class="banner upd">${ic('info')}<div class="txt"><b>${t('PDM {v} is available', { v })}</b><span>${u.error ? esc(tb(u.error)) : t('This release has no installer attached yet.')}</span></div>${notes}<button class="btn primary sm" id="bUpdPage">${ic('external')}${t('Open release page')}</button>${later}</div>`;
  }
  return `<div class="banner upd">${ic('refresh')}<div class="txt"><b>${ready ? t('PDM {v} is ready to install', { v }) : t('PDM {v} is available', { v })}</b><span>${u.error ? esc(tb(u.error)) : ready ? t('PDM restarts once; unfinished downloads continue where they stopped.') : t('Click Update to download and install it.')}</span></div>${notes}<button class="btn primary sm" id="bUpdNow">${ic(ready ? 'refresh' : 'download')}${ready ? t('Restart and update') : t('Update')}</button>${later}</div>`;
}
let updInstalling = false;
async function installAppUpdate() {
  if (updInstalling) return;
  const active = [...S.downloads.values()].filter((d) => ACTIVE.has(d.status)).length;
  if (active && !confirm(tn(active, '{n} download is running. It will pause for the update and continue by itself when PDM opens again. Update now?', '{n} downloads are running. They will pause for the update and continue by themselves when PDM opens again. Update now?'))) return;
  updInstalling = true;
  if ((S.appUpdate || {}).state !== 'ready') toast(t('Downloading the update…'), 'info', 2500);
  try {
    await api('/api/app-update/install', {});
  } catch (e) {
    toast(e.message, 'error', 9000);
  }
  updInstalling = false;
}
async function checkAppUpdate(btn) {
  if (btn) btn.disabled = true;
  try {
    const u = await api('/api/app-update/check', {});
    S.appUpdate = u; S.updHidden = '';
    const v = u.latest;
    if (!u.available) toast(t('PDM is up to date (version {v})', { v: S.version }), 'success');
    else if (u.state === 'ready') toast(t('PDM {v} is ready to install', { v }), 'success', 6000, { label: t('Restart and update'), run: installAppUpdate });
    else toast(u.hasAsset ? t('PDM {v} is available, downloading…', { v }) : t('PDM {v} is available', { v }), 'info');
    renderBanner();
  } catch (e) { toast(e.message, 'error', 6000); }
  if (btn) btn.disabled = false;
}
function showReleaseNotes() {
  const u = S.appUpdate || {};
  if (!u.notes) { api('/api/open-url', { url: u.pageUrl }).catch(() => {}); return; }
  const ov = modal(`<div class="modal-head"><h3>${t('What\'s new in PDM {v}', { v: esc(u.latest) })}</h3>${u.published ? `<span class="cell-muted" style="font-size:12.5px">${esc(fmtDate(u.published))}</span>` : ''}</div>
    <div class="modal-body"><div class="rel-notes" tabindex="0">${esc(u.notes)}</div></div>
    <div class="modal-foot"><button class="btn ghost" data-page>${ic('external')}${t('On GitHub')}</button><span style="flex:1"></span><button class="btn outline" data-x>${t('Close')}</button>${u.available && u.hasAsset ? `<button class="btn primary" data-ok>${ic('refresh')}${u.state === 'ready' ? t('Restart and update') : t('Update')}</button>` : ''}</div>`);
  $('.modal', ov).style.width = '560px';
  $('[data-x]', ov).onclick = () => ov.close();
  $('[data-page]', ov).onclick = () => api('/api/open-url', { url: u.pageUrl }).catch((e) => toast(e.message, 'error'));
  const ok = $('[data-ok]', ov);
  if (ok) ok.onclick = () => { ov.close(); installAppUpdate(); };
}
function updateCardHtml() {
  const u = S.appUpdate || {}, v = esc(u.latest);
  let line;
  if (u.checking) line = t('Checking…');
  else if (u.available) line = u.state === 'ready' ? `<b style="color:var(--accent)">${t('PDM {v} is ready to install', { v })}</b>` : u.state === 'downloading' ? `${t('Downloading PDM {v}…', { v })} ${fmtPct(u.progress || 0)}` : `<b style="color:var(--accent)">${t('PDM {v} is available', { v })}</b>`;
  else if (u.lastCheck) line = t('You have the latest version · checked {ago}', { ago: ago(u.lastCheck) });
  else line = t('Not checked yet');
  const err = u.error ? `<div class="d" style="color:var(--bad);margin-top:4px">${esc(tb(u.error))}</div>` : '';
  const btns = u.available && u.hasAsset
    ? `${u.notes ? `<button class="btn ghost sm" data-u="notes">${t('What\'s new')}</button>` : ''}<button class="btn primary sm" data-u="install" ${u.state === 'downloading' || u.state === 'installing' ? 'disabled' : ''}>${ic('refresh')}${u.state === 'ready' ? t('Restart and update') : t('Update')}</button>`
    : `<button class="btn outline sm" data-u="check" ${u.checking ? 'disabled' : ''}>${ic('refresh')}${t('Check for updates')}</button>`;
  return `<div class="upd-card"><div class="t"><b>${t('Updates')}</b><span>${line}</span>${err}</div><div class="b">${btns}</div></div>`;
}

// ---------------- dialogs ----------------
// The keyboard focus moves into the dialog, stays there (trapTab) and goes back when it closes.
let modalN = 0;
function modal(html, cls = '', label = '') {
  const back = document.activeElement;
  const ov = document.createElement('div');
  ov.className = 'overlay';
  ov.innerHTML = `<div class="modal ${cls}" role="dialog" aria-modal="true" tabindex="-1">${html}</div>`;
  const box = ov.firstElementChild, h = $('h3', box);
  if (label || !h) box.setAttribute('aria-label', label);
  else { h.id = 'dlg' + (++modalN); box.setAttribute('aria-labelledby', h.id); }
  document.body.appendChild(ov);
  box.focus({ preventScroll: true });
  ov.addEventListener('mousedown', (e) => { if (e.target === ov) ov.dataset.down = '1'; });
  ov.addEventListener('mouseup', (e) => { if (e.target === ov && ov.dataset.down) ov.close(); ov.dataset.down = ''; });
  // drop: only take it away; close: the user closed it
  ov.drop = () => {
    ov.remove();
    if (document.activeElement && document.activeElement !== document.body) return;
    const top = topModal();
    if (top && !top.contains(back)) top.firstElementChild.focus({ preventScroll: true }); else refocus(back);
  };
  ov.close = () => { if (!ov.isConnected) return; ov.drop(); if (ov.onclose) ov.onclose(); };
  return ov;
}
function topModal() { const all = document.querySelectorAll('.overlay'); return all[all.length - 1]; }
function trapTab(e, ov) {
  const f = focusable(ov), a = document.activeElement;
  if (!f.length) { e.preventDefault(); return; }
  const first = f[0], last = f[f.length - 1], box = ov.firstElementChild;
  if (!ov.contains(a)) { e.preventDefault(); (e.shiftKey ? last : first).focus(); }
  else if (e.shiftKey && (a === first || a === box)) { e.preventDefault(); last.focus(); }
  else if (!e.shiftKey && a === last) { e.preventDefault(); first.focus(); }
}

function confirmDelete(ids, withFile = false) {
  if (!ids.length) return;
  const text = tn(ids.length, '“{title}” will be removed from the list.', '{n} downloads will be removed from the list.', { title: esc((S.downloads.get(ids[0]) || {}).title || '') });
  const ov = modal(`<div class="modal-head"><h3>${t('Delete?')}</h3></div>
    <div class="modal-body"><p style="margin:0 0 14px;line-height:1.5;overflow-wrap:anywhere">${text}</p>
    <label class="check"><input type="checkbox" id="delFile" ${withFile ? 'checked' : ''}> ${t('Also delete the downloaded files from this computer')}</label></div>
    <div class="modal-foot"><button class="btn outline" data-x>${t('Cancel')}</button><button class="btn danger" data-ok>${ic('trash')}${t('Delete')}</button></div>`);
  ov.style.zIndex = 60;
  $('.modal', ov).style.width = '440px';
  $('[data-x]', ov).onclick = () => ov.close();
  $('[data-ok]', ov).onclick = () => { act(ids, $('#delFile', ov).checked ? 'deleteFile' : 'delete'); ov.close(); };
  $('[data-ok]', ov).focus();
}

// ---------------- add dialog ----------------
const BROWSER_NAMES = { chrome: 'Chrome', edge: 'Edge', brave: 'Brave', opera: 'Opera', operagx: 'Opera GX', vivaldi: 'Vivaldi', yandex: 'Yandex', firefox: 'Firefox' };
let addOv = null;
function openAdd(prefill = {}) {
  if (addOv && document.body.contains(addOv)) {
    if (prefill.url || prefill.analysis) { addOv.ctl.setUrl(prefill.url || '', prefill); }
    return;
  }
  const st = { url: '', mediaUrl: '', referer: '', cookieId: '', userAgent: '', origUrl: '', fromBrowser: '', a: null, mode: S.settings.defaultMode || 'video', quality: 'best', playlist: false, dir: S.settings.downloadDir, fileName: '', loading: false, err: '', triedMedia: false, req: 0, segmented: true, subs: false, sched: false,
    sel: new Set(), watch: '', playFile: -1, ctrl: null, since: 0 };
  const ov = modal(`<div class="modal-head"><h3>${t('New download')}</h3><button class="btn sm outline" id="aMany">${ic('list')}<span>${t('Add several links…')}</span></button><button class="btn icon" data-x aria-label="${t('Close')}">${ic('x')}</button></div>
    <div class="modal-body">
      <div class="field">${ic('link')}<input id="aUrl" placeholder="${t('Paste a video, file, FTP or magnet link')}" aria-label="${t('Paste a video, file, FTP or magnet link')}" spellcheck="false">
        <button class="btn sm outline" id="aPaste">${ic('clipboard')}${t('Paste')}</button>
        <button class="btn sm outline" id="aTorFile" title="${t('Choose a .torrent file')}">${ic('magnet')}.torrent</button><input type="file" id="aTorInput" accept=".torrent,application/x-bittorrent" hidden></div>
      <div id="aBody"></div>
    </div>
    <div class="modal-foot"><button class="btn outline hidden" id="aBrowser" title="${t('Let the browser download this file')}">${ic('globe')}${t('Leave to browser')}</button><span class="spacer"></span><button class="btn outline" data-x>${t('Cancel')}</button><button class="btn outline" id="aLater" disabled>${t('Download later')}</button><button class="btn primary" id="aGo" disabled>${ic('download')}${t('Download now')}</button></div>`);
  addOv = ov;
  // one analysis at a time: a new one (or closing the window) stops the one still running,
  // so the program stops asking peers for it
  const newRequest = () => {
    if (st.ctrl) st.ctrl.abort();
    st.ctrl = new AbortController();
    st.since = Date.now();
    return ++st.req;
  };
  ov.onclose = () => { st.req++; if (st.ctrl) st.ctrl.abort(); clearInterval(elapsedTick); };
  const elapsedTick = setInterval(() => {
    const el = $('#aElapsed', ov);
    if (el && st.loading) el.textContent = t('{s} s', { s: Math.round((Date.now() - st.since) / 1000) });
  }, 1000);
  $('#aBrowser', ov).onclick = async () => {
    try { await api('/api/leave-to-browser', { url: st.url }); ov.close(); toast(t('Opened in the browser'), 'info', 2200); } catch (e) { toast(e.message, 'error'); }
  };
  ov.querySelectorAll('[data-x]').forEach((b) => (b.onclick = () => ov.close()));
  const inp = $('#aUrl', ov);
  let timer = null;
  inp.addEventListener('input', () => {
    clearTimeout(timer);
    if (isUrl(inp.value)) timer = setTimeout(() => analyze(), 350);
  });
  inp.addEventListener('keydown', (e) => { if (e.key === 'Enter') { clearTimeout(timer); analyze(); } });
  const many = (text = '') => { ov.close(); openBatch(text, { mode: st.mode, dir: st.dir }); };
  let copied = ''; // several links in the clipboard when the window opened
  $('#aMany', ov).onclick = () => many(copied || (isUrl(inp.value) ? inp.value : ''));
  inp.addEventListener('paste', (e) => {
    const text = e.clipboardData ? e.clipboardData.getData('text') : '';
    if (linksIn(text).length > 1) { e.preventDefault(); many(text); }
  });
  $('#aPaste', ov).onclick = async () => {
    try {
      const text = (await navigator.clipboard.readText()).trim();
      if (linksIn(text).length > 1) many(text); else if (text) { inp.value = text; analyze(); }
    } catch (_) { toast(t('Could not read the clipboard'), 'error'); }
  };
  $('#aTorFile', ov).onclick = () => $('#aTorInput', ov).click();
  $('#aTorInput', ov).onchange = (e) => { const f = e.target.files[0]; if (f) loadTorrentFile(f); e.target.value = ''; };
  ov.addEventListener('drop', (e) => {
    const f = e.dataTransfer.files && e.dataTransfer.files[0];
    if (f && /\.torrent$/i.test(f.name)) { e.preventDefault(); e.stopPropagation(); loadTorrentFile(f); }
  });
  $('#aGo', ov).onclick = () => submit(false);
  $('#aLater', ov).onclick = () => submit(true);

  // a .torrent picked or dropped: send it to the program, which reads its file list
  async function loadTorrentFile(f) {
    if (f.size > 20 * 1024 * 1024) { st.err = t('This file is too large to be a .torrent.'); draw(); return; }
    const my = newRequest();
    st.loading = true; st.err = ''; st.a = null; inp.value = f.name; draw();
    try {
      const data = await new Promise((res, rej) => { const r = new FileReader(); r.onload = () => res(r.result); r.onerror = rej; r.readAsDataURL(f); });
      const a = await api('/api/torrent/upload', { name: f.name, data }, st.ctrl.signal);
      if (my !== st.req) return;
      inp.value = a.url || f.name;
      setTorrent(a);
    } catch (e) { if (my === st.req) st.err = e.message || t('The file could not be read'); }
    finally { if (my === st.req) { st.loading = false; draw(); } }
  }
  function setTorrent(a) {
    st.a = a; st.url = a.url; st.err = '';
    const files = a.files || [];
    st.sel = new Set(files.map((f) => f.index));
    const vids = files.filter((f) => f.video).sort((x, y) => y.size - x.size);
    st.playFile = vids.length ? vids[0].index : -1;
    st.watch = '';
    st.fileName = a.title || '';
  }

  function pickDefaultQuality(a) {
    const def = S.settings.defaultQuality || 'best';
    if (!a.qualities || !a.qualities.length || def === 'best') return 'best';
    if (a.qualities.some((q) => q.id === def)) return def;
    const lower = a.qualities.find((q) => +q.id <= +def);
    return lower ? lower.id : 'best';
  }

  async function analyze(useMedia) {
    const url = useMedia ? st.mediaUrl : inp.value.trim();
    if (!isUrl(url)) { st.err = t('Enter a valid link (it must start with http://, https:// or ftp://).'); st.a = null; draw(); return; }
    // the same link is being read already (pasted twice, Enter after pasting…): keep waiting for that
    if (st.loading && st.url === url && st.loadingPl === st.playlist) return;
    st.url = url; st.loading = true; st.err = ''; st.a = null; st.loadingPl = st.playlist;
    const my = newRequest();
    draw();
    try {
      const a = await api('/api/analyze', { url, playlist: st.playlist, cookieId: st.cookieId }, st.ctrl.signal);
      if (my !== st.req) return;
      if (a.kind === 'torrent') { setTorrent(a); return; }
      st.a = a;
      st.segmented = segDefault(a.url || url);
      st.quality = pickDefaultQuality(a);
      st.fileName = a.kind === 'file' ? a.fileName : (a.title || '');
      st.origName = st.fileName;
      if (a.kind === 'file' && st.mode === 'audio') st.mode = 'video';
    } catch (e) {
      if (my !== st.req) return;
      if (!useMedia && st.mediaUrl && !st.triedMedia && st.mediaUrl !== url) { st.triedMedia = true; return analyze(true); }
      st.err = e.message;
    } finally {
      if (my === st.req) { st.loading = false; draw(); }
    }
  }

  function qualityHtml(a) {
    if (st.mode === 'audio') {
      return `<div class="qgrid"><button class="q on" aria-pressed="true"><b>MP3 · ${t('Best audio')}</b><span>${a.audioSize ? '~' + fmtBytes(a.audioSize) : t('Size unknown')}</span></button></div>`;
    }
    const qs = [{ id: 'best', label: t('Best'), size: a.qualities && a.qualities[0] ? a.qualities[0].size : 0 }, ...(a.qualities || [])];
    return `<div class="qgrid" role="group" aria-label="${t('Video quality')}">${qs.map((q) => `<button class="q ${st.quality === q.id ? 'on' : ''}" aria-pressed="${st.quality === q.id}" data-q="${esc(q.id)}">
      <b>${esc(q.label)}${q.badge ? `<span class="badge">${esc(q.badge)}</span>` : ''}</b><span>${q.size ? '~' + fmtBytes(q.size) : (q.id === 'best' ? t('Automatic') : '—')}</span></button>`).join('')}</div>`;
  }

  function segRow() {
    const n = S.settings.connections || 8;
    const more = S.settings.autoBoost && (!st.a || st.a.kind === 'file');
    const hint = isYouTube(st.url) ? t('Off by default, because YouTube can slow down multiple connections.')
      : !st.segmented ? t('Downloads over a single connection (more stable with some servers).')
        : more ? t('Downloads over {n} connections at once, adding more while it gets faster.', { n }) : t('Downloads over {n} connections at once.', { n });
    return rowSwitch('aSeg', 'zap', t('Multi-connection download'), hint, st.segmented, st.segmented ? ` <span class="chip blue">${tn(n, '{n} connection', '{n} connections')}</span>` : '');
  }

  function draw() {
    const body = $('#aBody', ov);
    $('#aBrowser', ov).classList.toggle('hidden', !st.fromBrowser || !st.a || st.a.kind !== 'file');
    const go = $('#aGo', ov), later = $('#aLater', ov);
    go.disabled = later.disabled = !st.a || st.loading;
    $('#aLater', ov).classList.toggle('hidden', !!(st.a && st.a.kind === 'torrent' && st.watch));
    if (st.loading) {
      const tor = isTorrentUrl(inp.value) || /\.torrent$/i.test(inp.value);
      setHtml(body, `<div class="info-card" role="status"><div class="thumbwrap skel"></div><div><div class="skel" style="height:18px;width:85%"></div><div class="skel" style="height:14px;width:45%;margin-top:10px"></div><div class="loading" style="padding:16px 0 0"><div class="spin"></div>${tor ? t('Getting torrent information… With magnet links this can take a minute or two while peers are found.') : t('Analysing the link…')} <span class="num cell-muted" id="aElapsed" aria-hidden="true"></span></div></div></div>`);
      return;
    }
    if (st.err) {
      setHtml(body, `<div class="note err" role="alert">${ic('alert')}<div>${esc(st.err)}<div style="margin-top:8px"><button class="btn sm outline" id="aRetry">${ic('refresh')}${t('Try again')}</button></div></div></div>`);
      $('#aRetry', ov).onclick = () => analyze();
      return;
    }
    const a = st.a;
    if (!a) {
      body.innerHTML = `<div class="note">${ic('info')}<div>${t('Paste a link and the video details appear automatically. YouTube, Instagram, TikTok, X, Facebook, Vimeo and 1000+ other sites are supported. Direct file links (zip, exe, pdf…) and <b>FTP</b> links download fast over many connections. You can also paste a <b>magnet</b> link or drop a <b>.torrent</b> file here.')}</div></div>`;
      return;
    }
    if (a.kind === 'torrent') { drawTorrent(a, body); return; }
    const isFile = a.kind === 'file';
    const isPl = a.kind === 'playlist';
    const thumb = a.thumbnail ? `<img alt="" src="${esc(a.thumbnail)}" referrerpolicy="no-referrer" onerror="this.remove()">` : ic(isFile ? 'file' : isPl ? 'layers' : 'video');
    setHtml(body, `
      <div class="info-card">
        <div class="thumbwrap">${thumb}${a.duration ? `<span class="dur">${fmtDur(a.duration)}</span>` : ''}${isPl ? `<span class="dur">${tn(a.count, '{n} video', '{n} videos')}</span>` : ''}</div>
        <div style="min-width:0">
          <div class="t">${esc(a.title || a.fileName || st.url)}</div>
          <div class="meta">${st.fromBrowser && isFile ? `<span class="chip blue">${t('{browser} download', { browser: esc(st.fromBrowser) })}</span>` : ''}<span class="chip">${esc(a.site || '')}</span>${a.uploader ? esc(a.uploader) : ''}${isFile && a.size ? ' · ' + fmtBytes(a.size) : ''}${a.isLive ? ` · <b style="color:var(--bad)">${t('LIVE')}</b>` : ''}</div>
          ${!isFile ? `<div style="margin-top:12px" class="seg"><button data-m="video" aria-pressed="${st.mode === 'video'}" class="${st.mode === 'video' ? 'on' : ''}">${ic('video')}${t('Video')}</button><button data-m="audio" aria-pressed="${st.mode === 'audio'}" class="${st.mode === 'audio' ? 'on' : ''}">${ic('music')}${t('Audio only (MP3)')}</button></div>` : ''}
        </div>
      </div>
      ${a.inPlaylist ? `<label class="check note" style="cursor:pointer"><input type="checkbox" id="aPl"><div><b style="color:var(--text)">${t('This video is part of a playlist.')}</b> ${t('Tick to download the whole playlist.')}</div></label>` : ''}
      ${isPl ? `<div class="lbl">${t('Videos in the playlist')}</div><div class="pl-list" tabindex="0" role="group" aria-label="${t('Videos in the playlist')}">${(a.entries || []).map((name, i) => `<div><b>${i + 1}.</b>${esc(name)}</div>`).join('')}</div>` : ''}
      ${!isFile ? `<div class="lbl">${st.mode === 'audio' ? t('Audio quality') : t('Video quality')}</div>${qualityHtml(a)}` : ''}
      ${segRow()}
      ${!isFile && st.mode === 'video' ? rowSwitch('aSubs', 'cc', t('Download subtitles too'), t('If there are {langs} subtitles, they are embedded in the video and also saved next to it as .srt files.', { langs: esc(langNames(S.settings.subLangs)) }), st.subs) : ''}
      ${S.settings.schedEnabled ? rowSwitch('aSched', 'clock', t('Leave to the scheduler'), schedHint(), st.sched) : ''}
      ${!isPl ? `<div class="lbl">${t('File name')}</div><div class="field"><input id="aName" aria-label="${t('File name')}" value="${esc(st.fileName)}" spellcheck="false">${!isFile ? `<span class="chip">${st.mode === 'audio' ? '.mp3' : '.mp4'}</span>` : ''}</div>` : ''}
      <div class="lbl">${t('Save to')}</div>
      <div class="path"><div class="p" title="${esc(st.dir)}">${esc(st.dir)}</div><button class="btn outline sm" id="aDir">${ic('folder')}${t('Change')}</button></div>`);
    body.querySelectorAll('[data-m]').forEach((b) => (b.onclick = () => { st.mode = b.dataset.m; draw(); }));
    body.querySelectorAll('[data-q]').forEach((b) => (b.onclick = () => { st.quality = b.dataset.q; draw(); }));
    const pl = $('#aPl', ov);
    if (pl) pl.onchange = () => { st.playlist = pl.checked; analyze(); };
    const nm = $('#aName', ov);
    if (nm) nm.oninput = () => { st.fileName = nm.value; };
    const sb = $('#aSubs', ov);
    if (sb) sb.onchange = () => { st.subs = sb.checked; };
    const sc = $('#aSched', ov);
    if (sc) sc.onchange = () => { st.sched = sc.checked; $('#aGo', ov).innerHTML = goLabel(); };
    $('#aGo', ov).innerHTML = goLabel();
    const sg = $('#aSeg', ov);
    if (sg) sg.onchange = () => { st.segmented = sg.checked; const keep = nm ? nm.value : null; draw(); if (keep !== null && $('#aName', ov)) $('#aName', ov).value = keep; };
    $('#aDir', ov).onclick = async () => {
      try { const r = await api('/api/pick-folder', { start: st.dir }); if (r.path) { st.dir = r.path; draw(); } } catch (e) { if (e.message) toast(e.message, 'error'); }
    };
  }

  function goLabel() {
    if (st.a && st.a.kind === 'torrent' && st.watch) return ic('playCircle') + (st.watch === 'watch' ? t('Watch') : t('Watch and download'));
    return st.sched && !schedOpen() ? ic('clock') + t('Schedule') : ic('download') + t('Download now');
  }

  function drawTorrent(a, body) {
    const files = a.files || [];
    const vids = files.filter((f) => f.video).sort((x, y) => y.size - x.size);
    const selSize = files.filter((f) => st.sel.has(f.index)).reduce((n, f) => n + f.size, 0);
    const watchOnly = st.watch === 'watch';
    const fileIcon = (f) => ic(f.video ? 'video' : f.sub ? 'cc' : 'file');
    const choice = (id, icon, title, desc) => `<button class="tchoice ${st.watch === id ? 'on' : ''}" aria-pressed="${st.watch === id}" data-w="${id}">${ic(icon)}<b>${title}</b><span>${desc}</span></button>`;
    setHtml(body, `
      <div class="info-card">
        <div class="thumbwrap">${ic('magnet')}</div>
        <div style="min-width:0">
          <div class="t">${esc(a.title || 'Torrent')}</div>
          <div class="meta"><span class="chip blue">Torrent</span>${fmtBytes(a.size)} · ${tn(files.length, '{n} file', '{n} files')}${vids.length ? ' · ' + tn(vids.length, '{n} video', '{n} videos') : ''}</div>
          <div class="cell-muted" style="font-size:12px;margin-top:8px">${ic('shield').replace('class="i ', 'style="width:13px;height:13px;vertical-align:-2px" class="i ')} ${t('Download only: nothing is ever shared (no uploading).')}</div>
        </div>
      </div>
      ${vids.length ? `<div class="lbl">${t('What would you like to do?')}</div>
        <div class="tchoices">
          ${choice('watch', 'playCircle', t('Just watch'), t('Downloads while you watch and is deleted when the player closes.'))}
          ${choice('both', 'video', t('Watch and download'), t('Start watching now and keep the file on your computer.'))}
          ${choice('', 'download', t('Just download'), t('Download normally and open it whenever you like.'))}
        </div>
        ${st.watch && vids.length > 1 ? `<div class="lbl">${t('Video to watch')}</div><select class="inp" id="aPlay" aria-label="${t('Video to watch')}" style="width:100%">${vids.map((f) => `<option value="${f.index}" ${f.index === st.playFile ? 'selected' : ''}>${esc(f.path)} (${fmtBytes(f.size)})</option>`).join('')}</select>` : ''}` : ''}
      ${watchOnly ? `<div class="note" style="margin-top:12px">${ic('info')}<div>${t('Only the chosen video (and its subtitles) is downloaded, temporarily. The parts at your playback position come first.')}</div></div>` : `
      <div class="lbl" style="display:flex;align-items:center;gap:10px">${t('Files')} <span class="cell-muted" style="text-transform:none;letter-spacing:0;font-weight:500">${t('{n} selected', { n: st.sel.size })} · ${fmtBytes(selSize)}</span><span class="spacer"></span>
        <button class="link-btn" id="aAll">${t('All')}</button><button class="link-btn" id="aNone">${t('None')}</button>${vids.length ? `<button class="link-btn" id="aVids">${t('Videos only')}</button>` : ''}</div>
      <div class="tfiles">${files.map((f) => `<label class="tfile ${f.video ? 'vid' : ''}"><input type="checkbox" data-f="${f.index}" ${st.sel.has(f.index) ? 'checked' : ''}>${fileIcon(f)}<span class="p" title="${esc(f.path)}">${esc(f.path)}</span><span class="s num">${fmtBytes(f.size)}</span></label>`).join('')}</div>
      ${S.settings.schedEnabled && !st.watch ? rowSwitch('aSched', 'clock', t('Leave to the scheduler'), t('Downloads between {hours}.', { hours: esc(schedText()) }), st.sched) : ''}
      <div class="lbl">${t('Save to')}</div>
      <div class="path"><div class="p" title="${esc(st.dir)}">${esc(st.dir)}</div><button class="btn outline sm" id="aDir">${ic('folder')}${t('Change')}</button></div>`}`);
    body.querySelectorAll('[data-w]').forEach((b) => (b.onclick = () => { st.watch = b.dataset.w; draw(); }));
    const pl = $('#aPlay', ov);
    if (pl) pl.onchange = () => { st.playFile = +pl.value; };
    body.querySelectorAll('[data-f]').forEach((c) => (c.onchange = () => { const i = +c.dataset.f; if (c.checked) st.sel.add(i); else st.sel.delete(i); draw(); }));
    const all = $('#aAll', ov), none = $('#aNone', ov), onlyV = $('#aVids', ov);
    if (all) all.onclick = () => { st.sel = new Set(files.map((f) => f.index)); draw(); };
    if (none) none.onclick = () => { st.sel = new Set(); draw(); };
    if (onlyV) onlyV.onclick = () => { st.sel = new Set(files.filter((f) => f.video || f.sub).map((f) => f.index)); draw(); };
    const sc = $('#aSched', ov);
    if (sc) sc.onchange = () => { st.sched = sc.checked; $('#aGo', ov).innerHTML = goLabel(); };
    const dirBtn = $('#aDir', ov);
    if (dirBtn) dirBtn.onclick = async () => {
      try { const r = await api('/api/pick-folder', { start: st.dir }); if (r.path) { st.dir = r.path; draw(); } } catch (e) { if (e.message) toast(e.message, 'error'); }
    };
    const go = $('#aGo', ov);
    go.innerHTML = goLabel();
    go.disabled = !watchOnly && st.sel.size === 0;
    $('#aLater', ov).disabled = st.sel.size === 0;
  }

  async function submitTorrent(paused) {
    const a = st.a;
    if (st.watch && st.playFile < 0) { toast(t('There is no video to watch'), 'error'); return; }
    try {
      const d = await api('/api/add', {
        kind: 'torrent', torrentId: a.torrentId, files: st.watch === 'watch' ? [st.playFile] : [...st.sel], watch: st.watch,
        playFile: st.watch ? st.playFile : -1, dir: st.dir, paused: !st.watch && paused, title: a.title || '',
        scheduled: !st.watch && !!(S.settings.schedEnabled && st.sched),
      });
      ov.close();
      S.filter = 'all';
      if (st.watch) openPlayer(d, st.playFile);
      else toast(paused ? t('Added to the list') : t('Torrent download started'), 'success', 2200);
    } catch (e) {
      if (/already/i.test(e.raw || '')) toast(t('This torrent is already in the list'), 'info'); else toast(e.message, 'error');
    }
  }

  async function submit(paused) {
    const a = st.a; if (!a) return;
    if (a.kind === 'torrent') return submitTorrent(paused);
    const isFile = a.kind === 'file';
    let size = 0;
    if (isFile) size = a.size || 0;
    else if (st.mode === 'audio') size = a.audioSize || 0;
    else { const q = (a.qualities || []).find((x) => x.id === st.quality) || (a.qualities || [])[0]; size = q ? q.size : 0; }
    const fileName = isFile ? st.fileName : (st.fileName && st.fileName !== st.origName ? st.fileName : '');
    try {
      await api('/api/add', {
        url: a.url || st.url, mediaUrl: st.mediaUrl, referer: st.referer, kind: isFile ? 'file' : 'media', mode: st.mode,
        quality: st.quality, playlist: a.kind === 'playlist', title: isFile ? st.fileName : (st.fileName || a.title), thumbnail: a.thumbnail || '',
        site: a.site || '', duration: a.duration || 0, dir: st.dir, fileName, paused, total: size, cookieId: st.cookieId,
        segmented: st.segmented, userAgent: st.userAgent, origUrl: st.origUrl,
        subs: !isFile && st.mode === 'video' && st.subs, scheduled: !!(S.settings.schedEnabled && st.sched),
      });
      ov.close();
      S.filter = 'all';
      const later = S.settings.schedEnabled && st.sched && !schedOpen();
      toast(paused ? t('Added to the list') : later ? t('Scheduled: {hours}', { hours: schedText() }) : t('Download started'), 'success', 2200);
    } catch (e) { toast(e.message, 'error'); }
  }

  ov.ctl = {
    setUrl(url, pf = {}) {
      if (pf.analysis) { newRequest(); st.loading = false; inp.value = pf.analysis.url || ''; setTorrent(pf.analysis); draw(); return; }
      inp.value = url; st.mediaUrl = pf.mediaUrl || ''; st.referer = pf.referer || ''; st.cookieId = pf.cookieId || ''; st.triedMedia = false; st.playlist = false;
      st.userAgent = pf.userAgent || ''; st.origUrl = pf.origUrl || '';
      st.fromBrowser = pf.file ? (BROWSER_NAMES[pf.browser] || t('Browser')) : '';
      if (pf.file) {
        // a download captured from the browser: no need to analyse, show it for confirmation
        newRequest();
        st.url = url; st.loading = false; st.err = '';
        st.a = { kind: 'file', url, title: pf.file.fileName, fileName: pf.file.fileName, size: pf.file.size || 0, site: pf.file.site || '' };
        st.fileName = st.origName = pf.file.fileName;
        st.mode = 'video';
        st.segmented = segDefault(url);
        draw();
        return;
      }
      analyze();
    },
  };
  draw();
  if (prefill.torrentFile) { loadTorrentFile(prefill.torrentFile); }
  else if (prefill.analysis) { ov.ctl.setUrl('', prefill); }
  else if (prefill.url) { ov.ctl.setUrl(prefill.url, prefill); }
  else {
    inp.focus();
    if (navigator.clipboard && navigator.clipboard.readText) {
      navigator.clipboard.readText().then((text) => {
        text = (text || '').trim();
        const n = linksIn(text).length;
        if (isUrl(text) && !inp.value) { inp.value = text; analyze(); }
        else if (n > 1) { copied = text; $('#aMany span', ov).textContent = t('Add the {n} copied links…', { n }); }
      }).catch(() => {});
    }
  }
}

// ---------------- several links at once ----------------
let batchOv = null;
function openBatch(text = '', from = {}) {
  if (batchOv && document.body.contains(batchOv)) { batchOv.ctl.append(text); return; }
  const st = { mode: from.mode || S.settings.defaultMode || 'video', dir: from.dir || S.settings.downloadDir, busy: false };
  const quality = S.settings.defaultQuality || 'best';
  const ov = modal(`<div class="modal-head"><h3>${t('Add several links')}</h3><button class="btn icon" data-x aria-label="${t('Close')}">${ic('x')}</button></div>
    <div class="modal-body">
      <textarea class="inp" id="bLinks" rows="7" spellcheck="false" aria-label="${t('Links, one per line')}" aria-describedby="bCount" placeholder="${t('One link per line')}&#10;https://example.com/file.zip&#10;https://www.youtube.com/watch?v=…"></textarea>
      <div class="b-count" id="bCount"></div>
      <div id="bRes"></div>
      <div class="b-opts">
        <div><div class="lbl">${t('Videos')}</div><div class="seg" role="group" aria-label="${t('Videos')}"><button data-m="video">${ic('video')}${t('Video')}</button><button data-m="audio">${ic('music')}${t('Audio only (MP3)')}</button></div></div>
        <div id="bQual"><div class="lbl">${t('Video quality')}</div><select class="inp" id="bQ" aria-label="${t('Video quality')}">${qualityOptions(quality)}</select></div>
      </div>
      ${rowSwitch('bSubs', 'cc', t('Download subtitles too'), '', false)}
      ${S.settings.schedEnabled ? rowSwitch('bSched', 'clock', t('Leave to the scheduler'), schedHint(), false) : ''}
      <div class="lbl">${t('Save to')}</div>
      <div class="path"><div class="p" id="bPath"></div><button class="btn outline sm" id="bDir">${ic('folder')}${t('Change')}</button></div>
      <div class="note">${ic('info')}<div>${t('Files and videos can be mixed; every video gets the best quality up to the one you choose. Magnet links cannot be added here: paste them one at a time in the New download window.')}</div></div>
    </div>
    <div class="modal-foot"><div class="b-prog hidden" id="bProg" ><div class="spin"></div><span role="status"></span><small class="num"></small></div><span class="spacer"></span><button class="btn outline" data-x>${t('Cancel')}</button><button class="btn primary" id="bGo" disabled></button></div>`);
  batchOv = ov;
  const ta = $('#bLinks', ov), go = $('#bGo', ov);
  let ctrl = null;
  ov.onclose = () => { if (ctrl) ctrl.abort(); };
  const read = () => {
    const words = ta.value.split(/\s+/).filter(Boolean), all = linksIn(ta.value);
    return { all, good: all.filter((u) => !/^magnet:/i.test(u)), magnets: all.filter((u) => /^magnet:/i.test(u)).length, bad: words.filter((w) => !isUrl(w)).length };
  };
  function count() {
    const r = read(), parts = [`<b>${tn(r.good.length, '{n} link', '{n} links')}</b>`];
    if (r.magnets) parts.push(`<span class="warn">${tn(r.magnets, '{n} magnet link cannot be added here', '{n} magnet links cannot be added here')}</span>`);
    if (r.bad) parts.push(`<span class="warn">${tn(r.bad, '{n} part is not a link and is left out', '{n} parts are not links and are left out')}</span>`);
    $('#bCount', ov).innerHTML = parts.join(' · ');
    go.disabled = !r.good.length || st.busy;
    go.innerHTML = ic('download') + (r.good.length ? tn(r.good.length, 'Add {n} link', 'Add {n} links') : t('Add links'));
  }
  function mode() {
    ov.querySelectorAll('[data-m]').forEach((b) => { b.classList.toggle('on', b.dataset.m === st.mode); b.setAttribute('aria-pressed', b.dataset.m === st.mode); });
    const video = st.mode === 'video';
    $('#bQual', ov).classList.toggle('hidden', !video);
    $('#bSubs', ov).closest('.opt').classList.toggle('hidden', !video);
  }
  const path = () => { const el = $('#bPath', ov); el.textContent = el.title = st.dir; };
  ov.querySelectorAll('[data-m]').forEach((b) => (b.onclick = () => { st.mode = b.dataset.m; mode(); }));
  ov.querySelectorAll('[data-x]').forEach((b) => (b.onclick = () => ov.close()));
  ta.oninput = count;
  ta.onkeydown = (e) => { if (e.key === 'Enter' && e.ctrlKey && !go.disabled) submit(); };
  $('#bDir', ov).onclick = async () => {
    try { const r = await api('/api/pick-folder', { start: st.dir }); if (r.path) { st.dir = r.path; path(); } } catch (e) { if (e.message) toast(e.message, 'error'); }
  };
  go.onclick = submit;
  async function submit() {
    const urls = read().all, since = Date.now();
    if (st.busy || !urls.length) return;
    st.busy = true; ta.readOnly = true; $('#bRes', ov).innerHTML = ''; count();
    const prog = $('#bProg', ov), line = $('span', prog);
    prog.classList.remove('hidden');
    line.textContent = tn(urls.length, 'Looking at {n} link…', 'Looking at {n} links…');
    $('small', prog).textContent = '';
    // the engine looks at every link first, which takes a while; closing the window stops it
    const tick = setInterval(() => { $('small', prog).textContent = t('{s} s', { s: Math.round((Date.now() - since) / 1000) }); }, 1000);
    ctrl = new AbortController();
    try {
      const sub = $('#bSubs', ov), sch = $('#bSched', ov);
      const r = await api('/api/batch', { urls, dir: st.dir, mode: st.mode, quality: st.mode === 'video' ? $('#bQ', ov).value : 'best', scheduled: !!(sch && sch.checked), subs: st.mode === 'video' && sub.checked }, ctrl.signal);
      const failed = r.failed || [], parts = [];
      if (r.added) parts.push(tn(r.added, '{n} download added', '{n} downloads added'));
      if (r.duplicates) parts.push(tn(r.duplicates, '{n} was already in the list', '{n} were already in the list'));
      if (failed.length) parts.push(tn(failed.length, '{n} link could not be added', '{n} links could not be added'));
      const sum = parts.join(' · ') || t('Nothing was added');
      S.filter = 'all'; render();
      if (!failed.length) { ov.close(); toast(sum, r.added ? 'success' : 'info'); return; }
      say(sum, true);
      // the ones that failed stay, so they can be corrected and tried again
      ta.value = failed.map((f) => f.url).join('\n');
      $('#bRes', ov).innerHTML = `<div class="note ${r.added ? '' : 'err'}">${ic(r.added ? 'info' : 'alert')}<div><b>${esc(sum)}</b></div></div>
        <div class="b-fail" tabindex="0" role="group" aria-label="${t('Links that could not be added')}">${failed.map((f) => `<div><span class="u" title="${esc(f.url)}">${esc(f.url)}</span><span class="e">${esc(tb(f.error) || t('Error'))}</span></div>`).join('')}</div>`;
      $('#bRes', ov).scrollIntoView({ block: 'nearest' });
    } catch (e) {
      $('#bRes', ov).innerHTML = `<div class="note err" role="alert">${ic('alert')}<div>${esc(e.message)}</div></div>`;
    } finally {
      clearInterval(tick);
      st.busy = false; ta.readOnly = false; prog.classList.add('hidden'); count();
    }
  }
  ov.ctl = {
    append(more) {
      if (st.busy) return;
      const add = linksIn(more).filter((u) => !linksIn(ta.value).includes(u));
      if (add.length) ta.value = (ta.value.trim() ? ta.value.trimEnd() + '\n' : '') + add.join('\n');
      count();
    },
  };
  ov.ctl.append(text);
  mode(); path(); count();
  setTimeout(() => { ta.focus(); ta.setSelectionRange(ta.value.length, ta.value.length); }, 30);
}
const qualityOptions = (cur) => ['best', '2160', '1440', '1080', '720', '480', '360'].map((q) => `<option value="${q}" ${cur === q ? 'selected' : ''}>${q === 'best' ? t('Best') : q + 'p'}</option>`).join('');
// a boxed switch row of the New download window
function rowSwitch(id, icon, title, hint, on, chip = '') {
  return `<label class="opt row-sw"><div class="t"><b>${ic(icon)}${title}${chip}</b>${hint ? `<span>${hint}</span>` : ''}</div>
    <span class="switch"><input type="checkbox" role="switch" id="${id}" ${on ? 'checked' : ''}><span></span></span></label>`;
}
const schedHint = () => (schedOpen() ? t('The scheduler is active now, so it starts at once and pauses at {time}.', { time: esc(schedText().split('–')[1] || '') }) : t('Downloads between {hours}.', { hours: esc(schedText()) }));
// text with links that was pasted or dropped somewhere
function openLinks(text) {
  const links = linksIn(text);
  if (links.length > 1 || (batchOv && document.body.contains(batchOv))) {
    if (addOv && document.body.contains(addOv)) addOv.close();
    openBatch(links.join('\n'));
  } else openAdd(links.length ? { url: links[0] } : {});
}

// ---------------- player ----------------
// Plays a downloaded or downloading video inside the program. Formats the
// browser engine can't show (MKV, AC-3/DTS sound, HEVC…) are converted on the
// fly by FFmpeg; a torrent fetches the pieces around the playing position first.
function videoFiles(d) {
  if (d.kind === 'torrent') return (d.files || []).filter((f) => f.video).sort((a, b) => b.size - a.size);
  if (d.status === 'completed' && (d.category === 'video' || (d.kind === 'media' && d.mode !== 'audio'))) return [{ index: 0, path: d.title, size: d.total }];
  return [];
}
function playable(d) {
  if (!d || d.status === 'error') return false;
  if (d.kind === 'torrent') return videoFiles(d).length > 0 && (d.status === 'completed' || ACTIVE.has(d.status) || d.status === 'paused');
  return videoFiles(d).length > 0;
}
function playDownload(d, anchor) {
  const vids = videoFiles(d);
  if (!vids.length) return;
  const go = (f) => openPlayer(d, f.index); // a paused torrent starts again by itself
  if (vids.length === 1) { go(vids[0]); return; }
  // several videos: let the user pick
  popMenu(t('Which video?'), vids.map((f) => `<button data-v="${f.index}" title="${esc(f.path)}">${ic('playCircle')}<span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;max-width:360px">${esc(f.path.split('/').pop())}</span><span class="cell-muted num" style="margin-left:auto;padding-left:12px">${fmtBytes(f.size)}</span></button>`).join(''), anchor, false, (v) => go(vids.find((f) => f.index === +v)));
}

function hevcSupported() {
  try {
    return !!(window.MediaSource && MediaSource.isTypeSupported('video/mp4; codecs="hvc1.1.6.L120.90"'));
  } catch (_) { return false; }
}
const PLAYER_PREF = (() => { try { return JSON.parse(localStorage.getItem('player') || '{}'); } catch (_) { return {}; } })();
function savePlayerPref() { try { localStorage.setItem('player', JSON.stringify(PLAYER_PREF)); } catch (_) { /* ignore */ } }

function openPlayer(d, fileIndex) {
  const file = (d.files || []).find((f) => f.index === fileIndex);
  const name = file ? file.path.split('/').pop() : d.title;
  const ov = modal(`<div class="pl-top"><div class="pl-title" title="${esc(name)}">${ic('playCircle')}<span>${esc(name)}</span></div>
      <div class="pl-stats num" id="plStats"></div>
      <button class="btn sm ghost" id="plExt" title="${t('Open in an installed player such as VLC or PotPlayer')}">${ic('external')}${t('External player')}</button>
      <button class="btn icon ghost" id="plClose" title="${t('Close (Esc)')}" aria-label="${t('Close (Esc)')}">${ic('x')}</button></div>
    <div class="pl-stage" id="plStage">
      <video id="plVideo" playsinline preload="auto"></video>
      <div class="pl-wait" id="plWait"><div class="spin"></div><div id="plWaitText" role="status">${t('Preparing…')}</div></div>
      <div class="pl-err hidden" id="plErr" role="alert"></div>
      <div class="pl-bar" id="plBar">
        <div class="pl-seek" id="plSeek" role="slider" tabindex="0" aria-label="${t('Position')}" aria-valuemin="0" aria-valuemax="0" aria-valuenow="0"><div class="pl-buf" id="plBuf"></div><div class="pl-fill" id="plFill"></div><div class="pl-knob" id="plKnob"></div><div class="pl-tip num" id="plTip"></div></div>
        <div class="pl-ctrls">
          <button class="pl-b" id="plPlay" title="${t('Play / Pause (Space)')}" aria-label="${t('Play / Pause (Space)')}">${ic('play')}</button>
          <button class="pl-b" id="plBack" title="${t('Back 10 s (←)')}" aria-label="${t('Back 10 s (←)')}">${ic('back10')}</button>
          <button class="pl-b" id="plFwd" title="${t('Forward 10 s (→)')}" aria-label="${t('Forward 10 s (→)')}">${ic('fwd10')}</button>
          <button class="pl-b" id="plMute" title="${t('Mute (M)')}" aria-label="${t('Mute (M)')}">${ic('volume')}</button>
          <input type="range" class="pl-vol" id="plVol" aria-label="${t('Volume')}" min="0" max="1" step="0.02">
          <span class="pl-time num" id="plTime">0:00 / 0:00</span>
          <span class="spacer"></span>
          <select class="pl-sel hidden" id="plAudio" title="${t('Audio language')}" aria-label="${t('Audio language')}"></select>
          <select class="pl-sel hidden" id="plSubs" title="${t('Subtitles')}" aria-label="${t('Subtitles')}"></select>
          <button class="pl-b" id="plFs" title="${t('Full screen (F)')}" aria-label="${t('Full screen (F)')}">${ic('expand')}</button>
        </div>
      </div>
    </div>`, 'player', name);
  ov.classList.add('player-ov');
  const v = $('#plVideo', ov), stage = $('#plStage', ov);
  const P = { info: null, mode: 'direct', offset: 0, audio: 0, sub: -1, tried: new Set(), closed: false, dur: 0, seeking: false };
  v.volume = PLAYER_PREF.volume != null ? PLAYER_PREF.volume : 1;
  v.muted = !!PLAYER_PREF.muted;
  $('#plVol', ov).value = v.volume;

  const waitMsg = (msg) => { $('#plWait', ov).classList.toggle('hidden', !msg); if (msg) $('#plWaitText', ov).textContent = msg; };
  const showErr = (msg) => {
    waitMsg('');
    const e = $('#plErr', ov);
    e.classList.remove('hidden');
    e.innerHTML = `${ic('alert')}<div>${esc(msg)}</div><button class="btn outline sm" id="plErrExt">${ic('external')}${t('Open in an external player')}</button>`;
    $('#plErrExt', ov).onclick = openExternal;
  };
  const cur = () => (P.mode === 'direct' ? 0 : P.offset) + (v.currentTime || 0);
  const total = () => P.dur || (P.mode === 'direct' && isFinite(v.duration) ? v.duration : 0);
  const fmtT = (sec) => { sec = Math.max(0, Math.floor(sec || 0)); const h = Math.floor(sec / 3600), m = Math.floor(sec / 60) % 60, s = sec % 60; return (h ? h + ':' + String(m).padStart(2, '0') : m) + ':' + String(s).padStart(2, '0'); };

  function srcFor(at) {
    if (P.mode === 'direct') return `/api/stream/${d.id}/${fileIndex}`;
    const a = P.info && P.info.audio[P.audio];
    const q = new URLSearchParams({ t: at.toFixed(2), mode: P.mode, a: a ? a.index : 0, ac: a ? a.codec : '', v: P.info ? P.info.video : '', enc: (P.info && P.info.encoder) || '' });
    return `/api/play/${d.id}/${fileIndex}?${q}`;
  }
  function setSubs() {
    [...v.querySelectorAll('track')].forEach((x) => x.remove());
    if (P.sub < 0) return;
    const trk = document.createElement('track');
    trk.kind = 'subtitles'; trk.srclang = 'en'; trk.label = t('Subtitles'); trk.default = true;
    trk.src = `/api/subs/${d.id}/${P.sub}?offset=${P.mode === 'direct' ? 0 : P.offset}`;
    v.appendChild(trk);
    trk.addEventListener('load', () => { trk.track.mode = 'showing'; placeCues(); });
    setTimeout(() => { if (trk.track) trk.track.mode = 'showing'; }, 50);
  }
  function load(at, play = true) {
    $('#plErr', ov).classList.add('hidden');
    waitMsg(d.kind === 'torrent' ? t('Downloading pieces…') : t('Loading…'));
    if (P.mode === 'direct') {
      if (!v.src.endsWith(srcFor(0))) v.src = srcFor(0);
      if (at) v.currentTime = at;
    } else {
      P.offset = at || 0;
      v.src = srcFor(P.offset);
    }
    setSubs();
    if (play) v.play().catch(() => {});
    paint();
  }
  function seek(to) {
    const T = Math.max(0, Math.min(to, (total() || to + 1) - 0.5));
    if (P.mode === 'direct') { v.currentTime = T; paint(); return; }
    load(T);
  }
  function fallback() {
    // the engine couldn't play this: try the next, heavier way
    const order = ['direct', 'remux', 'transcode'];
    const i = order.indexOf(P.mode);
    P.tried.add(P.mode);
    if (i < order.length - 1 && P.info && !(P.info.note || '').includes('FFmpeg is not installed')) {
      const at = cur();
      P.mode = order[i + 1];
      if (P.mode === 'transcode' && !P.info.encoder) P.info.encoder = 'libx264';
      load(at);
      return;
    }
    showErr(t('This video could not be played inside PDM. You can open it in an external player such as VLC.'));
  }
  async function openExternal() {
    try { await api('/api/open-player', { id: d.id, file: fileIndex }); v.pause(); toast(t('Opened in the external player'), 'success', 2500); } catch (e) { toast(e.message, 'error', 7000); }
  }

  // ----- controls -----
  function paint() {
    const T = total(), c = cur();
    $('#plTime', ov).textContent = `${fmtT(c)} / ${T ? fmtT(T) : '--:--'}`;
    const pct = T ? Math.min(100, (c / T) * 100) : 0;
    const sk = $('#plSeek', ov);
    sk.setAttribute('aria-valuemax', Math.floor(T)); sk.setAttribute('aria-valuenow', Math.floor(c));
    sk.setAttribute('aria-valuetext', `${fmtT(c)} / ${T ? fmtT(T) : '--:--'}`);
    if (!P.seeking) { $('#plFill', ov).style.width = pct + '%'; $('#plKnob', ov).style.left = pct + '%'; }
    let buf = 0;
    if (T && v.buffered.length) {
      for (let i = 0; i < v.buffered.length; i++) if (v.buffered.start(i) <= v.currentTime + 0.5) buf = Math.max(buf, v.buffered.end(i));
      buf = ((P.mode === 'direct' ? 0 : P.offset) + buf) / T * 100;
    }
    $('#plBuf', ov).style.width = Math.min(100, buf) + '%';
    $('#plPlay', ov).innerHTML = ic(v.paused ? 'play' : 'pause');
    $('#plMute', ov).innerHTML = ic(v.muted || v.volume === 0 ? 'mute' : 'volume');
    const live = S.downloads.get(d.id);
    if (live && live.kind === 'torrent' && live.status !== 'completed') {
      $('#plStats', ov).textContent = `${fmtPct(live.progress || 0, 1)} · ${live.speed ? fmtSpeed(live.speed) : '—'} · ${t('{n} peers', { n: live.connections || 0 })}`;
    } else $('#plStats', ov).textContent = '';
  }
  const seekAt = (e) => { const r = $('#plSeek', ov).getBoundingClientRect(); return Math.max(0, Math.min(1, (e.clientX - r.left) / r.width)); };
  $('#plSeek', ov).addEventListener('pointerdown', (e) => {
    if (!total()) return;
    P.seeking = true;
    $('#plSeek', ov).setPointerCapture(e.pointerId);
    const move = (ev) => { const f = seekAt(ev); $('#plFill', ov).style.width = f * 100 + '%'; $('#plKnob', ov).style.left = f * 100 + '%'; };
    move(e);
    const up = (ev) => {
      $('#plSeek', ov).removeEventListener('pointermove', move);
      $('#plSeek', ov).removeEventListener('pointerup', up);
      P.seeking = false;
      seek(seekAt(ev) * total());
    };
    $('#plSeek', ov).addEventListener('pointermove', move);
    $('#plSeek', ov).addEventListener('pointerup', up);
  });
  $('#plSeek', ov).addEventListener('mousemove', (e) => {
    const T = total(); if (!T) return;
    const f = seekAt(e), tip = $('#plTip', ov);
    tip.textContent = fmtT(f * T); tip.style.left = f * 100 + '%';
  });
  const toggle = () => { if (v.paused) v.play().catch(() => {}); else v.pause(); };
  $('#plPlay', ov).onclick = toggle;
  v.addEventListener('click', toggle);
  v.addEventListener('dblclick', () => fullscreen());
  $('#plBack', ov).onclick = () => seek(cur() - 10);
  $('#plFwd', ov).onclick = () => seek(cur() + 10);
  $('#plMute', ov).onclick = () => { v.muted = !v.muted; PLAYER_PREF.muted = v.muted; savePlayerPref(); paint(); };
  $('#plVol', ov).oninput = (e) => { v.volume = +e.target.value; v.muted = v.volume === 0; PLAYER_PREF.volume = v.volume; PLAYER_PREF.muted = v.muted; savePlayerPref(); paint(); };
  function fullscreen() {
    if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
    else ov.requestFullscreen().catch(() => {});
  }
  $('#plFs', ov).onclick = fullscreen;
  const fsIcon = () => {
    const on = !!document.fullscreenElement;
    $('#plFs', ov).innerHTML = ic(on ? 'shrink' : 'expand');
    $('#plFs', ov).title = on ? t('Exit full screen (F / Esc)') : t('Full screen (F)');
    $('#plFs', ov).setAttribute('aria-label', $('#plFs', ov).title);
  };
  document.addEventListener('fullscreenchange', fsIcon);
  $('#plExt', ov).onclick = openExternal;
  $('#plAudio', ov).onchange = (e) => {
    P.audio = +e.target.value;
    const at = cur();
    if (P.mode === 'direct' && P.audio !== 0) P.mode = 'remux'; // the engine can only play the first track itself
    load(at);
  };
  $('#plSubs', ov).onchange = (e) => { P.sub = +e.target.value; setSubs(); };

  // subtitles sit above the control bar while it is visible
  function placeCues() {
    const line = ov.classList.contains('idle') ? -2 : -4;
    for (const tr of v.textTracks) if (tr.cues) for (const c of tr.cues) { c.snapToLines = true; c.line = line; }
  }
  // hide the controls while watching
  let idle = null;
  const wake = () => {
    const was = ov.classList.contains('idle');
    ov.classList.remove('idle'); clearTimeout(idle);
    if (was) placeCues();
    idle = setTimeout(() => { if (!v.paused) { ov.classList.add('idle'); placeCues(); } }, 2600);
  };
  stage.addEventListener('mousemove', wake);
  wake();

  const keys = (e) => {
    if (topModal() !== ov || /^(INPUT|SELECT|TEXTAREA)$/.test(e.target.tagName) && e.target.type !== 'range') return;
    const k = e.key;
    if (k === 'Tab') { wake(); return; } // the controls must be visible while moving through them
    if (k === ' ' && e.target.tagName === 'BUTTON' && e.target.matches(':focus-visible')) { wake(); return; } // presses that button
    if (k === ' ' || k === 'k' || k === 'K') { e.preventDefault(); toggle(); }
    else if (k === 'ArrowLeft') { e.preventDefault(); seek(cur() - (e.shiftKey ? 30 : 5)); }
    else if (k === 'ArrowRight') { e.preventDefault(); seek(cur() + (e.shiftKey ? 30 : 5)); }
    else if (k === 'ArrowUp') { e.preventDefault(); v.volume = Math.min(1, v.volume + 0.05); $('#plVol', ov).value = v.volume; paint(); }
    else if (k === 'ArrowDown') { e.preventDefault(); v.volume = Math.max(0, v.volume - 0.05); $('#plVol', ov).value = v.volume; paint(); }
    else if (k === 'f' || k === 'F') { e.preventDefault(); fullscreen(); }
    else if (k === 'Escape' && document.fullscreenElement) { e.preventDefault(); e.stopPropagation(); document.exitFullscreen().catch(() => {}); }
    else if (k === 'm' || k === 'M') { v.muted = !v.muted; paint(); }
    else return;
    wake();
  };
  document.addEventListener('keydown', keys, true);

  // ----- video events -----
  v.addEventListener('waiting', () => waitMsg(d.kind === 'torrent' ? t('Downloading pieces…') : t('Loading…')));
  v.addEventListener('playing', () => waitMsg(''));
  v.addEventListener('canplay', () => waitMsg(''));
  v.addEventListener('timeupdate', paint);
  v.addEventListener('progress', paint);
  v.addEventListener('pause', () => { paint(); wake(); });
  v.addEventListener('play', paint);
  v.addEventListener('loadedmetadata', paint);
  v.addEventListener('error', () => { if (!P.closed && v.getAttribute('src')) fallback(); });
  v.addEventListener('ended', () => {
    // a converted stream may end early when the network was slow; carry on from there
    if (P.mode !== 'direct' && total() && cur() < total() - 3) load(cur());
  });
  const tick = setInterval(paint, 1000);

  ov.onclose = () => {
    P.closed = true;
    clearInterval(tick); clearTimeout(idle);
    document.removeEventListener('keydown', keys, true);
    document.removeEventListener('fullscreenchange', fsIcon);
    if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
    v.pause(); v.removeAttribute('src'); v.load();
    // the engine ends "watching" once the stream is closed: "Just watch" is deleted, other
    // torrents go back to normal order (and a paused one pauses again)
    if (d.kind === 'torrent') api('/api/watch/stop', { id: d.id }).catch(() => {});
  };
  $('#plClose', ov).onclick = () => ov.close();

  // ----- start: find out how to play it -----
  (async () => {
    waitMsg(d.kind === 'torrent' ? t('Downloading the first parts of the video… (this can take a few seconds, depending on the peers)') : t('Preparing…'));
    try {
      const info = await api(`/api/probe/${d.id}/${fileIndex}${hevcSupported() ? '?hevc=1' : ''}`);
      if (P.closed) return;
      P.info = info; P.mode = info.mode || 'direct'; P.dur = info.duration || 0;
      if (info.audio && info.audio.length > 1) {
        const a = $('#plAudio', ov);
        a.innerHTML = info.audio.map((x, i) => `<option value="${i}">${esc(tb(x.label))}</option>`).join('');
        a.classList.remove('hidden');
      }
      if (info.subs && info.subs.length) {
        const sEl = $('#plSubs', ov);
        sEl.innerHTML = `<option value="-1">${t('No subtitles')}</option>` + info.subs.map((x) => `<option value="${x.index}">${esc(subLabel(x.label))}</option>`).join('');
        sEl.classList.remove('hidden');
        const want = (S.settings.subLangs || 'en').split(',').map((c) => LANG_NAMES[c.trim()]).filter(Boolean);
        const tr = want.map((n) => info.subs.find((x) => x.label.startsWith(n))).find(Boolean) || info.subs[0];
        P.sub = tr.index; sEl.value = String(tr.index);
      }
      if (info.note) toast(tb(info.note), 'info', 6000);
      load(0);
    } catch (e) {
      if (!P.closed) showErr(e.message);
    }
  })();
}

// ---------------- preferences ----------------
const BROWSER_STYLE = {
  chrome: ['#4285f4', 'C'], edge: ['#0c8f8f', 'E'], brave: ['#fb542b', 'B'], opera: ['#ff1b2d', 'O'], operagx: ['#a90f2b', 'GX'],
  vivaldi: ['#ef3939', 'V'], yandex: ['#fc3f1d', 'Y'], firefox: ['#ff7139', 'F'],
};
const EXT_WORDS = {
  edge: { dev: tk('<b>Developer mode</b> at the bottom of the left menu'), load: tk('<b>Load unpacked</b>') },
  opera: { dev: tk('<b>Developer mode</b> at the top right'), load: tk('<b>Load unpacked</b>') },
  operagx: { dev: tk('<b>Developer mode</b> at the top right'), load: tk('<b>Load unpacked</b>') },
  default: { dev: tk('<b>Developer mode</b> at the top right'), load: tk('<b>Load unpacked</b> at the top left') },
};
const extWords = (id) => EXT_WORDS[id] || EXT_WORDS.default;
// names of the engine's palettes (a palette that is not here shows its own name)
const PALETTE_NAMES = { blue: tk('Ocean'), purple: tk('Midnight'), green: tk('Emerald'), teal: tk('Turquoise'), orange: tk('Sunset'), pink: tk('Pink'), red: tk('Ember'), gray: tk('Graphite') };
const DAYS = [[1, tk('Mon'), tk('Monday')], [2, tk('Tue'), tk('Tuesday')], [3, tk('Wed'), tk('Wednesday')], [4, tk('Thu'), tk('Thursday')], [5, tk('Fri'), tk('Friday')], [6, tk('Sat'), tk('Saturday')], [0, tk('Sun'), tk('Sunday')]];
// "" if the text cannot be a proxy address; an address without http:// gets it
function proxyAddress(text) {
  let s = (text || '').trim();
  if (s && !/^[a-z][a-z0-9+.-]*:\/\//i.test(s)) s = 'http://' + s;
  const m = /^(https?|socks5h?):\/\/(?:[^\s/@]+@)?(\[[0-9a-f:.]+\]|[^\s/:@[\]]+)(?::(\d{1,5}))?\/?$/i.exec(s);
  return m && (!m[3] || (+m[3] > 0 && +m[3] < 65536)) ? s.replace(/\/$/, '') : '';
}
let prefsOv = null, optN = 0;
function openPrefs(tab = 'general') {
  if (prefsOv && document.body.contains(prefsOv)) { prefsOv.ctl.show(tab); return; }
  const shell = () => {
    const tabs = [
      ['general', 'sliders', t('General')], ['look', 'palette', t('Appearance')], ['speed', 'zap', t('Speed')], ['sched', 'clock', t('Scheduler')],
      ['ext', 'puzzle', t('Browser extensions')], ['comp', 'package', t('Components')], ['about', 'info', t('About')],
    ];
    return `<nav class="prefs-nav"><h3 id="pTitle">${t('Preferences')}</h3>${tabs.map(([id, icon, name]) => `<button class="cat" data-tab="${id}">${ic(icon)}<span>${name}</span></button>`).join('')}</nav>
    <div class="prefs-main"><div class="modal-body" id="pBody"></div><div class="modal-foot"><span class="cell-muted" style="font-size:12px;margin-right:auto">${t('Changes are saved automatically.')}</span><button class="btn primary" data-x>${t('Done')}</button></div></div>`;
  };
  const ov = modal('', 'prefs');
  const box = $('.modal', ov);
  box.removeAttribute('aria-label');
  box.setAttribute('aria-labelledby', 'pTitle');
  prefsOv = ov;
  let cur = tab;
  let guide = null;
  function drawShell() {
    box.innerHTML = shell();
    $('[data-x]', ov).onclick = () => ov.close();
    ov.querySelectorAll('[data-tab]').forEach((el) => (el.onclick = () => show(el.dataset.tab)));
  }

  let saveT = null, langSet = false;
  function save(patch) {
    Object.assign(S.settings, patch);
    if ('language' in patch) langSet = true;
    clearTimeout(saveT);
    saveT = setTimeout(() => api('/api/settings', S.settings).then((s) => {
      S.settings = s; applyTheme(); render();
      if (langSet && s.language === 'auto') refreshAutoLang(); else applyLang();
      langSet = false;
    }).catch((e) => toast(e.message, 'error')), 250);
  }
  // one line: the control is labelled by its title and described by the text below it
  function opt(title, desc, control) {
    const id = 'o' + (++optN);
    const ref = ` aria-labelledby="${id}"${desc ? ` aria-describedby="${id}d"` : ''}`;
    return `<div class="opt"><div class="t"><b id="${id}">${title}</b>${desc ? `<span id="${id}d">${desc}</span>` : ''}</div>${control.replace(/<(input|select|div class="(seg|stepper)" role="group")/, (m) => m + ref)}</div>`;
  }
  function sw(key) { return `<label class="switch"><input type="checkbox" role="switch" data-k="${key}" ${S.settings[key] ? 'checked' : ''}><span></span></label>`; }
  function bindSwitches(root) {
    root.querySelectorAll('input[data-k]').forEach((el) => (el.onchange = () => save({ [el.dataset.k]: el.checked })));
  }

  function show(tabId) {
    const moved = cur !== tabId;
    cur = tabId;
    ov.querySelectorAll('[data-tab]').forEach((el) => {
      const on = el.dataset.tab === tabId;
      el.classList.toggle('active', on);
      if (on) el.setAttribute('aria-current', 'page'); else el.removeAttribute('aria-current');
    });
    const b = $('#pBody', ov);
    if (moved) b.scrollTop = 0;
    const s = S.settings;
    if (tabId === 'general') {
      const lang = s.language || 'auto';
      setHtml(b, `<h4>${t('General')}</h4><p class="sub">${t('Where downloads are saved and how the app behaves.')}</p>
        <div class="lbl" style="margin-top:0">${t('Default download folder')}</div>
        <div class="path" style="margin-bottom:6px"><div class="p" title="${esc(s.downloadDir)}">${esc(s.downloadDir)}</div><button class="btn outline sm" id="pDir">${ic('folder')}${t('Change')}</button></div>
        ${opt(t('Language'), LANG === 'en' ? 'Dil' : 'Language', `<select class="inp" id="pLang"><option value="auto" ${lang === 'auto' ? 'selected' : ''}>${t('Automatic')}</option><option value="en" lang="en" ${lang === 'en' ? 'selected' : ''}>English</option><option value="tr" lang="tr" ${lang === 'tr' ? 'selected' : ''}>Türkçe</option></select>`)}
        ${opt(t('Sort into subfolders by type'), t('Video, Music, Archives, Programs… folders are created automatically.'), sw('subfolderByType'))}
        ${opt(t('Maximum simultaneous downloads'), t('The rest wait in the queue.'), `<div class="stepper" role="group"><button data-st="-1" aria-label="${t('Fewer')}">−</button><span class="num" id="pMax" aria-live="polite">${s.maxConcurrent}</span><button data-st="1" aria-label="${t('More')}">+</button></div>`)}
        ${opt(t('Show a notification when a download finishes'), t('A small notification appears at the bottom right of the screen.'), sw('notify'))}
        ${opt(t('Keep running in the system tray when closed'), t('Downloads continue after you close the window; open it again from the icon next to the clock.'), sw('closeToTray'))}
        ${opt(t('Start with Windows'), t('Starts quietly in the tray, ready for videos sent by the extension.'), sw('startWithWindows'))}
        ${opt(t('Open magnet links and .torrent files with PDM'), t('Clicking a magnet link or double-clicking a .torrent file opens PDM. Torrents are only downloaded, never shared.'), sw('torrentHandler'))}
        ${opt(t('Catch copied links'), t('When you copy a video or file link, a “Download this?” notification appears in the corner. Ordinary page links are ignored.'), sw('clipboardWatch'))}
        ${opt(t('Subtitle languages'), t('Used when “Download subtitles too” is on in the New download window. Separate with commas (en, tr, de…).'), `<input class="inp" id="pSubs" value="${esc(s.subLangs || 'en')}" style="width:150px" spellcheck="false">`)}`);
      bindSwitches(b);
      $('#pDir', ov).onclick = async () => {
        try { const r = await api('/api/pick-folder', { start: s.downloadDir }); if (r.path) { save({ downloadDir: r.path }); setTimeout(() => show('general'), 300); } } catch (e) { toast(e.message, 'error'); }
      };
      $('#pLang', ov).onchange = (e) => { save({ language: e.target.value }); if (e.target.value !== 'auto') applyLang(); };
      b.querySelectorAll('[data-st]').forEach((x) => (x.onclick = () => { const v = Math.max(1, Math.min(10, (S.settings.maxConcurrent || 3) + +x.dataset.st)); save({ maxConcurrent: v }); $('#pMax', ov).textContent = v; }));
      $('#pSubs', ov).onchange = (e) => save({ subLangs: e.target.value });
    }
    if (tabId === 'look') {
      const pal = s.palette || 'blue';
      const custom = /^#[0-9a-f]{6}$/i.test(s.accentColor || '') ? s.accentColor : '#3b82f6';
      const palName = (p) => (PALETTE_NAMES[p.id] ? t(PALETTE_NAMES[p.id]) : esc(p.name));
      setHtml(b, `<h4>${t('Appearance')}</h4><p class="sub">${t('Choose the app\'s colours. The download button of the browser extension uses the same colour.')}</p>
        ${opt(t('Theme'), '', `<div class="seg" role="group"><button data-th="dark" aria-pressed="${s.theme !== 'light'}" class="${s.theme !== 'light' ? 'on' : ''}">${t('Dark')}</button><button data-th="light" aria-pressed="${s.theme === 'light'}" class="${s.theme === 'light' ? 'on' : ''}">${t('Light')}</button></div>`)}
        <div class="lbl">${t('Colour palette')}</div>
        <div class="swatches" role="group" aria-label="${t('Colour palette')}">${S.palettes.map((p) => `<button class="swatch ${pal === p.id ? 'on' : ''}" aria-pressed="${pal === p.id}" data-pal="${p.id}" title="${p.id === 'blue' ? t('Default theme') : ''}"><i style="background:linear-gradient(135deg,${p.accent},${p.accent2})"></i><span>${palName(p)}</span></button>`).join('')}
          <label class="swatch ${pal === 'custom' ? 'on' : ''}" data-pal="custom" title="${t('Pick your own colour')}"><i style="background:linear-gradient(135deg,${custom},${shiftHue(custom, 32)})"></i><span>${t('My own colour…')}</span><input type="color" id="pColor" value="${custom}"></label></div>
        <div class="preview-card" aria-hidden="true" inert><button class="btn primary sm">${ic('download')}${t('Sample button')}</button><div class="bar"><i style="width:62%"></i></div><span class="chip blue">1080p</span></div>`);
      b.querySelectorAll('[data-th]').forEach((x) => (x.onclick = () => { save({ theme: x.dataset.th }); S.settings.theme = x.dataset.th; applyTheme(); show('look'); }));
      b.querySelectorAll('button[data-pal]').forEach((x) => (x.onclick = () => { save({ palette: x.dataset.pal }); S.settings.palette = x.dataset.pal; applyTheme(); show('look'); }));
      const col = $('#pColor', ov);
      $('label[data-pal="custom"]', ov).onclick = (e) => { if (e.target !== col) { e.preventDefault(); col.click(); } };
      col.oninput = () => { S.settings.palette = 'custom'; S.settings.accentColor = col.value; applyTheme(); b.querySelectorAll('.swatch').forEach((x) => x.classList.toggle('on', x.dataset.pal === 'custom')); $('label[data-pal="custom"] i', ov).style.background = `linear-gradient(135deg,${col.value},${shiftHue(col.value, 32)})`; };
      col.onchange = () => save({ palette: 'custom', accentColor: col.value });
    }
    if (tabId === 'sched') {
      const days = new Set(s.schedDays && s.schedDays.length ? s.schedDays : [0, 1, 2, 3, 4, 5, 6]);
      setHtml(b, `<h4>${t('Scheduler')}</h4><p class="sub">${t('Scheduled downloads only run during the hours you choose. When the time is up they pause and continue where they left off the next day. Ideal for downloading at night when the connection is free. Use “Leave to the scheduler” in the New download window or in the list\'s right-click menu.')}</p>
        ${opt(t('Turn the scheduler on'), '', sw('schedEnabled'))}
        <div class="opt"><div class="t"><b>${t('Time window')}</b><span>${t('If the end is earlier than the start, the window runs past midnight (e.g. 23:00 – 07:00).')}</span></div>
          <div style="display:flex;align-items:center;gap:8px"><input class="inp num" type="time" id="pS1" aria-label="${t('Start time')}" value="${esc(s.schedStart || '02:00')}"><span class="cell-muted">–</span><input class="inp num" type="time" id="pS2" aria-label="${t('End time')}" value="${esc(s.schedStop || '08:00')}"></div></div>
        <div class="opt" style="display:block"><div class="t"><b>${t('Days')}</b><span>${t('The scheduler runs on the selected days (a window that runs past midnight counts for the day it starts).')}</span></div>
          <div class="days" style="margin-top:10px" role="group" aria-label="${t('Days')}">${DAYS.map(([n, short, long]) => `<button data-day="${n}" aria-label="${t(long)}" aria-pressed="${days.has(n)}" class="${days.has(n) ? 'on' : ''}">${t(short)}</button>`).join('')}</div></div>
        <div class="note" style="margin-top:14px">${ic('info')}<div>${t('To put the computer to sleep or shut it down when downloads finish, use the <b>When done</b> button in the status bar.')}</div></div>`);
      bindSwitches(b);
      $('#pS1', ov).onchange = (e) => save({ schedStart: e.target.value });
      $('#pS2', ov).onchange = (e) => save({ schedStop: e.target.value });
      b.querySelectorAll('[data-day]').forEach((x) => (x.onclick = () => {
        x.classList.toggle('on');
        if (!b.querySelector('[data-day].on')) { x.classList.add('on'); toast(t('At least one day must be selected'), 'info', 2200); return; }
        x.setAttribute('aria-pressed', x.classList.contains('on'));
        const sel = [...b.querySelectorAll('[data-day].on')].map((y) => +y.dataset.day);
        save({ schedDays: sel.length === 7 ? [] : sel });
      }));
    }
    if (tabId === 'speed') {
      const c = s.connections || 8;
      const proxy = s.proxyMode || 'system';
      setHtml(b, `<h4>${t('Speed')}</h4><p class="sub">${t('PDM\'s own engine splits files into pieces and downloads them over several connections at once, straight into one file. A connection that finishes early takes over half of the slowest remaining piece, so no connection holds the download back. This gets around per-connection server limits; it cannot go faster than your internet plan.')}</p>
        ${opt(t('Multi-connection downloading'), t('When off, every file downloads over a single connection.'), sw('useAria2'))}
        ${opt(t('Auto boost'), t('While the speed is steady, PDM adds connections (up to twice the number below) as long as each one makes the download faster, and stops when it no longer helps.'), sw('autoBoost'))}
        <div class="opt" style="display:block"><div class="t"><b id="pConnL">${t('Connections per file')}</b><span>${t('8 suits most sites. 16 can be faster, but some sites may block you for a while.')}</span></div>
          <div class="range-row" style="margin-top:12px"><input type="range" min="1" max="16" value="${c}" id="pConn" aria-labelledby="pConnL"><output class="num" id="pConnV">${c}</output></div>
          <div class="speed-demo" id="pDemo" aria-hidden="true"></div></div>
        ${opt(t('Speed limit'), t('Limit the download speed if you use the connection for other things too. 0 = unlimited.'), `<div style="display:flex;align-items:center;gap:8px"><input class="inp num" type="number" min="0" step="100" id="pLimit" value="${s.speedLimitKB || 0}" style="width:110px;min-width:0"><span class="cell-muted">KB/s</span></div>`)}
        ${opt(t('Default quality'), t('Pre-selected in the New download window.'), `<select class="inp" id="pQ">${qualityOptions(s.defaultQuality)}</select>`)}
        ${opt(t('Default type'), '', `<select class="inp" id="pMode"><option value="video" ${s.defaultMode !== 'audio' ? 'selected' : ''}>${t('Video')}</option><option value="audio" ${s.defaultMode === 'audio' ? 'selected' : ''}>${t('Audio only (MP3)')}</option></select>`)}
        ${opt(t('MP4 that plays everywhere (H.264)'), t('Prefers the format that opens on phones, TVs and every player.'), sw('compatMP4'))}
        ${opt(t('Proxy'), t('Another computer that downloads pass through, for example on a work or school network.'), `<select class="inp" id="pProxy"><option value="system" ${proxy === 'system' ? 'selected' : ''}>${t('Use Windows settings')}</option><option value="none" ${proxy === 'none' ? 'selected' : ''}>${t('No proxy')}</option><option value="manual" ${proxy === 'manual' ? 'selected' : ''}>${t('Manual')}</option></select>`)}
        <div id="pProxyBox" class="${proxy === 'manual' ? '' : 'hidden'}">
          <div class="lbl"><label for="pProxyURL">${t('Proxy address')}</label></div>
          <input class="inp mono" id="pProxyURL" style="width:100%" value="${esc(s.proxyURL || '')}" placeholder="http://192.168.1.10:8080" aria-describedby="pProxyMsg" spellcheck="false" autocomplete="off">
          <div class="field-msg" id="pProxyMsg" role="status"></div></div>
        <div class="note">${ic('info')}<div>${t('Torrents never go through the proxy. aria2 (FTP links and some videos) does not support SOCKS proxies.')}</div></div>`);
      bindSwitches(b);
      const demo = () => {
        const n = +$('#pConn', ov).value;
        $('#pDemo', ov).innerHTML = `<span>${tn(1, '{n} connection', '{n} connections')}</span><div class="bar slow"><i style="width:${100 / 16}%"></i></div><span>${tn(n, '{n} connection', '{n} connections')}</span><div class="bar"><i style="width:${(n / 16) * 100}%"></i></div>`;
      };
      demo();
      $('#pConn', ov).oninput = (e) => { $('#pConnV', ov).textContent = e.target.value; demo(); };
      $('#pConn', ov).onchange = (e) => save({ connections: +e.target.value });
      $('#pLimit', ov).onchange = (e) => save({ speedLimitKB: Math.max(0, parseInt(e.target.value, 10) || 0) });
      $('#pQ', ov).onchange = (e) => save({ defaultQuality: e.target.value });
      $('#pMode', ov).onchange = (e) => save({ defaultMode: e.target.value });
      const url = $('#pProxyURL', ov), msg = $('#pProxyMsg', ov);
      const proxyMsg = (text, bad) => { msg.textContent = text; msg.classList.toggle('bad', !!bad); url.setAttribute('aria-invalid', !!bad); };
      const hint = () => proxyMsg(t('http://, https:// or socks5:// address and port. If it needs a sign-in: http://name:password@address:port'), false);
      hint();
      // "Manual" only counts once there is a usable address; until then the old setting stays
      const useProxy = () => {
        const addr = proxyAddress(url.value);
        if (addr) { url.value = addr; hint(); save({ proxyMode: 'manual', proxyURL: addr }); }
        else proxyMsg(url.value.trim() ? t('This is not a proxy address. Example: http://192.168.1.10:8080 or socks5://127.0.0.1:1080') : t('Enter the address of the proxy to start using it.'), true);
      };
      $('#pProxy', ov).onchange = (e) => {
        const mode = e.target.value;
        $('#pProxyBox', ov).classList.toggle('hidden', mode !== 'manual');
        if (mode !== 'manual') save({ proxyMode: mode }); else { url.focus(); useProxy(); }
      };
      url.oninput = hint;
      url.onchange = useProxy;
      url.onkeydown = (e) => { if (e.key === 'Enter') useProxy(); };
    }
    if (tabId === 'ext') {
      setHtml(b, `<h4>${t('Browser extensions')}</h4><p class="sub">${t('The extension puts a <b>⬇</b> download button on videos and sends the link here with one click. For videos that need a sign-in it also uses your browser session.')}<br><span style="color:var(--warn)">${t('After updating the app,')}</span> ${t('press PDM\'s <b>↻ reload</b> icon once on the browser\'s extensions page (or restart the browser).')}</p>
        ${opt(t('Download from the extension without asking'), t('When on, videos and files caught from the browser go straight to the queue with the default settings, without a confirmation window.'), sw('quickExtDownloads'))}
        ${opt(t('Catch browser downloads'), t('PDM takes over file downloads that start in the browser. If the app is closed, the browser downloads normally; the same file is never downloaded twice.'), sw('captureDownloads'))}
        ${opt(t('Leave files smaller than this to the browser'), t('0 = catch everything.'), `<div style="display:flex;align-items:center;gap:8px"><input class="inp num" type="number" min="0" step="100" id="pCapMin" value="${s.captureMinKB || 0}" style="width:100px;min-width:0"><span class="cell-muted">KB</span></div>`)}
        ${opt(t('File types not to catch'), t('Separate with spaces, e.g. jpg png gif'), `<input class="inp" id="pCapSkip" value="${esc(s.captureSkipExts || '')}" style="width:230px" spellcheck="false">`)}
        <div class="lbl">${t('Browsers')}</div><div class="browsers" id="pBrowsers"><div class="loading"><div class="spin"></div>${t('Looking for browsers…')}</div></div>`);
      bindSwitches(b);
      $('#pCapMin', ov).onchange = (e) => save({ captureMinKB: Math.max(0, parseInt(e.target.value, 10) || 0) });
      $('#pCapSkip', ov).onchange = (e) => save({ captureSkipExts: e.target.value.trim() });
      loadBrowsers();
    }
    if (tabId === 'comp') {
      setHtml(b, `<h4>${t('Components')}</h4><p class="sub">${t('Free, open-source tools PDM uses. Sites change often, so keeping yt-dlp up to date matters.')}</p>
        ${opt(t('Update yt-dlp automatically'), t('Checks for a new version once a day when the app starts.'), sw('autoUpdateYtdlp'))}
        <div id="pComps"></div>
        <div style="margin-top:14px;display:flex;gap:8px"><button class="btn outline sm" id="pCheck">${ic('refresh')}${t('Check for updates')}</button></div>`);
      bindSwitches(b);
      drawComps();
      $('#pCheck', ov).onclick = async (e) => {
        const btn = e.currentTarget;
        btn.disabled = true;
        try {
          const r = await api('/api/check-updates', {});
          if (r.update) {
            toast(t('yt-dlp {v} is available, updating…', { v: r.latest }), 'info');
            await api('/api/components/install', { id: 'ytdlp' });
          } else toast(t('yt-dlp is up to date ({v})', { v: r.current || r.latest }), 'success');
        } catch (er) { toast(er.message, 'error'); }
        btn.disabled = false;
      };
    }
    if (tabId === 'about') {
      setHtml(b, `<div class="about"><img src="logo.svg" alt=""><h2>Personal Download Manager</h2><div class="cell-muted">PDM · ${t('version {v}', { v: esc(S.version) })}</div>
        <div class="credit">${ic('heart').replace('class="i ', 'style="width:13px;height:13px;vertical-align:-2px;color:var(--bad)" class="i ')} ${t('Made by {who} with {tool}', { who: '<b>Mehmet Onurlu</b>', tool: '<b>Claude</b>' })}</div>
        <div class="legal">Copyright © 2026 Mehmet Onurlu · ${t('Free software under the {license} with additional terms. No warranty.', { license: '<a href="#" id="pLic">GNU GPL v3</a>' })}</div>
        <div id="pUpd">${updateCardHtml()}</div>
        <div class="upd-opt">${opt(t('Check for updates automatically'), t('Every 15 minutes. A new version is downloaded in the background; it is installed only when you click “Restart and update”.'), sw('autoCheckApp'))}</div>
        <p class="sub" style="max-width:460px;margin:18px auto;line-height:1.6">${t('A free, ad-free, open-source download manager that downloads videos and files fast over many connections. Files use PDM\'s own engine; videos use yt-dlp, with aria2, FFmpeg and Deno behind the scenes.')}<br><br>${t('DRM-protected platforms (Netflix, Disney+, Prime Video…) are not supported. Only download content you have the right to download.')}</p>
        <button class="btn outline" id="pQuit">${ic('power')}${t('Quit PDM completely')}</button></div>`);
      bindSwitches(b);
      bindUpd();
      $('#pLic', ov).onclick = (e) => { e.preventDefault(); api('/api/open-url', { url: 'https://github.com/mehmetonurlu/personal-download-manager/blob/main/NOTICE.md' }).catch((er) => toast(er.message, 'error')); };
      $('#pQuit', ov).onclick = () => {
        const active = [...S.downloads.values()].some((d) => ACTIVE.has(d.status));
        if (!active || confirm(t('Running downloads will be paused. Quit anyway?'))) api('/api/quit', {}).catch(() => {});
      };
    }
  }

  function bindUpd() {
    const el = $('#pUpd', ov); if (!el) return;
    el.querySelectorAll('[data-u]').forEach((x) => (x.onclick = () => {
      if (x.dataset.u === 'check') checkAppUpdate(x);
      else if (x.dataset.u === 'notes') showReleaseNotes();
      else installAppUpdate();
    }));
  }
  function drawUpd() {
    const el = $('#pUpd', ov); if (!el) return;
    setHtml(el, updateCardHtml());
    bindUpd();
  }

  function drawComps() {
    const el = $('#pComps', ov); if (!el) return;
    setHtml(el, S.components.map((c) => `<div class="comp">
      <div><b>${esc(c.name)}</b> ${c.installed ? `<span class="pill ok">${c.version ? esc(c.version) : t('Installed')}</span>` : `<span class="pill no">${t('Not installed')}</span>`}
        <div class="d">${esc(tb(c.desc))} · ${esc(LANG === 'tr' ? String(c.size || '').replace('.', ',') : c.size)}</div>${c.error ? `<div class="d" style="color:var(--bad)">${esc(tb(c.error))}</div>` : ''}${c.busy ? `<div class="d">${esc(tb(c.message))}</div>` : ''}</div>
      <div>${c.busy ? '<div class="spin"></div>' : `<button class="btn ${c.installed ? 'outline' : 'primary'} sm" data-c="${c.id}" aria-label="${c.installed ? (c.id === 'ytdlp' ? t('Update') : t('Reinstall')) : t('Install')} ${esc(c.name)}">${ic(c.installed ? 'refresh' : 'download')}${c.installed ? (c.id === 'ytdlp' ? t('Update') : t('Reinstall')) : t('Install')}</button>`}</div>
      ${c.busy ? bar(c.progress || 0) : ''}</div>`).join(''));
    el.querySelectorAll('[data-c]').forEach((x) => (x.onclick = () => api('/api/components/install', { id: x.dataset.c }).catch((e) => toast(e.message, 'error'))));
  }

  async function loadBrowsers() {
    try { S.browsers = await api('/api/browsers'); } catch (_) { S.browsers = []; }
    drawBrowsers();
  }
  // ----- installing the extension -----
  // guide: the panel below a browser. mode "auto" (the program clicks through the browser),
  // "drag" (the user drags the tile onto the browser) or "store" (Firefox: the browser asks itself).
  function drawBrowsers() {
    const el = $('#pBrowsers', ov); if (!el) return;
    const list = [...S.browsers].sort((a, b) => (b.installed - a.installed) || (b.supported - a.supported));
    setHtml(el, list.map((br) => {
      const [col, letter] = BROWSER_STYLE[br.id] || ['#64748b', '?'];
      const connected = br.lastSeen ? `<span class="pill ok">${ic('check').replace('class="i ', 'style="width:11px;height:11px;vertical-align:-1px" class="i ')} ${t('Connected')}</span>` : '';
      const status = !br.supported ? `<span>${esc(tb(br.note) || t('Not supported'))}</span>` : br.installed ? `<span>${t('Found on this computer')}</span>` : `<span>${t('Not found')}</span>`;
      const label = br.lastSeen ? t('Reinstall') : t('Install extension');
      const btn = br.supported && br.installed ? `<button class="btn ${br.lastSeen ? 'outline' : 'primary'} sm" data-b="${br.id}" aria-label="${label}: ${esc(br.name)}">${ic('puzzle')}${label}</button>` : '';
      return `<div class="bcard ${!br.installed || !br.supported ? 'dim' : ''}"><div class="top"><div class="blogo" aria-hidden="true" style="background:${col}">${letter}</div>
        <div class="nm"><b>${esc(br.name)}</b>${status}</div>${connected}</div>${btn ? `<div>${btn}${br.lastSeen ? ` <span class="cell-muted" style="font-size:11.5px">${t('last seen {ago}', { ago: ago(br.lastSeen) })}</span>` : ''}</div>` : ''}</div>
        ${guide && guide.id === br.id ? guideHtml(br) : ''}`;
    }).join('') || `<div class="cell-muted">${t('No browsers found.')}</div>`);
    el.querySelectorAll('[data-b]').forEach((x) => (x.onclick = () => installExt(x.dataset.b)));
    const on = (id, fn) => { const x = $(id, el); if (x) x.onclick = fn; };
    on('#gCopy', () => copyText(guide.path, t('Folder path copied')));
    on('#gManual', () => openDrag(guide.id));
    on('#gRetry', () => installExt(guide.id));
    on('#gPrepare', () => openDrag(guide.id));
    const more = $('#gOther', el);
    if (more) more.ontoggle = () => { if (more.open && !guide.other) copyQuiet(guide.path); guide.other = more.open; };
    const tile = $('#gTile', el);
    if (tile) tile.ondragstart = (e) => { e.preventDefault(); dragExt(); };
    const panel = $('.guide', el);
    const step = guide && [guide.mode, guide.state, !!guide.dropped, guide.late, guide.missed].join();
    if (panel && guide.step !== step && !guide.dragging) { // keep what is new in view
      (guide.step ? $('.g-status', panel) || panel : panel).scrollIntoView({ block: 'nearest' });
      guide.step = step;
    }
  }
  const copyQuiet = (text) => { try { navigator.clipboard.writeText(text).catch(() => {}); } catch (_) { /* no clipboard */ } };
  function guideHtml(br) {
    const name = esc(br.name);
    if (guide.state === 'done' || (br.lastSeen && br.lastSeen > guide.at)) {
      return `<div class="guide" role="status"><h5>${ic('checkCircle')}${t('{browser} extension connected!', { browser: name })}</h5><div class="cell-muted" style="font-size:12.8px;line-height:1.5">${t('You will now see the <b>⬇</b> download button at the top centre of videos (you can drag it anywhere, and <b>Alt + D</b> works while the mouse is over a video). Pin PDM from the puzzle icon in the toolbar to use it with one click.')}</div></div>`;
    }
    const busy = (text) => `<div class="g-line" role="status"><div class="spin"></div><b>${text}</b></div>`;
    if (guide.mode === 'store') {
      return `<div class="guide"><h5>${ic('puzzle')}${t('Install the {browser} extension', { browser: name })}</h5>
        ${guide.state === 'running' ? busy(t('Opening {browser}…', { browser: name })) : `<div class="g-text">${esc(tb(guide.note)) || t('{browser} asks whether to add the extension: allow it there.', { browser: name })}</div>
          ${guide.page ? `<div class="cell-muted g-text">${t('If nothing opened, open this address in {browser}:', { browser: name })} <code>${esc(guide.page)}</code></div>` : ''}${guide.page ? busy(t('Waiting for the extension to connect…')) : ''}`}</div>`;
    }
    if (guide.mode === 'auto') {
      return `<div class="guide"><h5>${ic('puzzle')}${t('Installing the {browser} extension automatically', { browser: name })}</h5>
        ${busy(esc(tb(guide.msg)) || t('Starting…'))}
        <div class="cell-muted" style="margin-top:10px;font-size:12.5px;line-height:1.5">${t('In the {browser} window that opens, <b>Developer mode</b> is switched on and the extension folder is selected automatically. This takes a few seconds; please don\'t close windows or use the keyboard meanwhile.', { browser: name })}</div>
        <div style="margin-top:10px"><button class="link-btn" id="gManual">${t('I want to install it myself')}</button></div></div>`;
    }
    const failed = guide.why ? `<div class="note err" style="margin:0 0 12px">${ic('alert')}<div><b>${t('The automatic installation could not finish:')}</b> ${esc(guide.why)} <button class="link-btn" id="gRetry">${t('Try again')}</button></div></div>` : '';
    if (!guide.drag) return `<div class="guide">${failed}<h5>${ic('puzzle')}${t('4 steps for {browser}', { browser: name })}</h5>${stepsHtml(br)}</div>`;
    const dev = t(extWords(br.id).dev);
    let line;
    if (guide.dragging) line = `<div class="g-line">${ic('down')}<b>${t('Let go over the {browser} window.', { browser: name })}</b></div>`;
    else if (guide.dropped) line = busy(t('Waiting for the extension to connect…')) + (guide.late ? `<div class="note warn">${ic('alert')}<div>${t('Nothing has connected yet. Developer mode is probably off: switch on {dev}, then drag the tile again.', { dev })}</div></div>` : '');
    else if (guide.missed) line = `<div class="g-line warn" role="status">${ic('info')}<b>${t('It was not dropped on the browser. Hold the tile down, move it onto the {browser} window and let go there.', { browser: name })}</b></div>`;
    else if (guide.state === 'prepared') line = `<div class="g-line ok" role="status">${ic('checkCircle')}<b>${t('Developer mode is on. Just drag the tile now.')}</b></div>`;
    else if (guide.state === 'prepare-failed') line = `<div class="note warn" role="status">${ic('alert')}<div>${guide.msg ? `<b>${esc(tb(guide.msg).replace(/\.$/, ''))}.</b> ` : ''}${t('Open the extensions page and switch on {dev} yourself, then drag the tile.', { dev })}${guide.path ? '' : ` <button class="link-btn" id="gPrepare">${t('Try again')}</button>`}</div></div>`;
    else line = busy(esc(tb(guide.msg)) || t('Opening the extensions page of {browser}…', { browser: name }));
    return `<div class="guide">${failed}<h5>${ic('puzzle')}${t('Install it by dragging')}</h5>
      <div class="g-tile ${guide.dragging ? 'dragging' : ''} ${guide.state === 'prepared' && !guide.dropped ? 'ready' : ''}" id="gTile" draggable="true"><span class="g-ico">${ic('puzzle')}</span><span class="g-txt"><b>${t('Drag this onto the {browser} window', { browser: name })}</b><span>${t('Hold it down with the mouse and let go over the extensions page.')}</span></span></div>
      <div class="g-status">${line}</div>
      ${guide.path ? `<details id="gOther" class="g-other" ${guide.other ? 'open' : ''}><summary>${t('Other ways')}</summary>${stepsHtml(br)}</details>` : ''}</div>`;
  }
  // the way without dragging: load the folder by hand
  function stepsHtml(br) {
    const w = extWords(br.id), browser = esc(br.name);
    return `<ol>
      <li><div>${t('Open the extensions page of {browser}. If it is not open, type {page} in the address bar and press Enter.', { browser, page: `<code>${esc(guide.page)}</code>` })}</div></li>
      <li><div>${t('Turn on {dev}.', { dev: t(w.dev) })}</div></li>
      <li><div>${t('Click {load}.', { load: t(w.load) })}</div></li>
      <li><div>${t('In the window that opens, press <b>Ctrl + V</b> in the <b>Folder</b> box at the bottom (the path has been copied) and click <b>Select Folder</b>.')}<div style="margin-top:6px;display:flex;gap:6px;align-items:center"><code>${esc(guide.path)}</code><button class="btn outline sm" id="gCopy">${ic('copy')}${t('Copy')}</button></div></div></li>
    </ol><div class="cell-muted" style="margin-top:10px;font-size:12px">${t('A ✓ will appear here once the extension connects.')}</div>`;
  }
  // first the automatic way: the program clicks through the browser's extensions page itself
  async function installExt(id) {
    const br = S.browsers.find((x) => x.id === id) || {};
    const g = guide = { id, at: Date.now(), mode: br.store ? 'store' : 'auto', state: 'running', msg: '', path: '', page: '' };
    drawBrowsers();
    try {
      const r = await api('/api/install-extension', br.store ? { browser: id } : { browser: id, auto: true });
      if (r.path && guide && guide.id === id && !guide.path) { guide.path = r.path; guide.page = r.extPageUrl || 'chrome://extensions'; }
      if (guide !== g) return; // the user chose to do it by hand meanwhile
      if (g.mode === 'store') { g.state = 'manual'; g.note = r.note || br.note || ''; g.page = r.extPageUrl || ''; }
      else if (!r.auto) { openDrag(id); return; } // not possible here
      drawBrowsers();
    } catch (e) {
      if (guide !== g) return;
      if (g.mode === 'store') { guide = null; drawBrowsers(); toast(e.message, 'error', 7000); } else openDrag(id, e.message);
    }
  }
  // the program opens the extensions page next to PDM and switches on Developer mode, the user drags
  async function openDrag(id, why = '') {
    const old = guide && guide.id === id ? guide : {};
    const g = guide = { id, at: Date.now(), mode: 'drag', state: '', msg: '', why, drag: true, path: old.path || '', page: old.page || 'chrome://extensions' };
    drawBrowsers();
    prepareDrag(g);
  }
  async function prepareDrag(g) {
    try {
      const r = await api('/api/ext/prepare', { browser: g.id });
      if (r.path) g.path = r.path;
      if (r.extPageUrl) g.page = r.extPageUrl;
      g.drag = r.drag !== false;
      if (!g.drag) copyQuiet(g.path);
    } catch (e) {
      if (/already running/.test(e.raw || '')) { // the automatic way has not stopped yet
        g.msg = e.raw;
        setTimeout(() => { if (guide === g && ov.isConnected) prepareDrag(g); }, 2000);
      } else { g.state = 'prepare-failed'; g.msg = e.raw || e.message; }
    }
    if (guide === g) drawBrowsers();
  }
  // The native drag runs in the program while the mouse button is held down.
  async function dragExt() {
    const g = guide;
    if (!g || g.dragging) return;
    const req = api('/api/ext/drag', { browser: g.id });
    g.dragging = true; g.missed = false; g.late = false; g.dropped = 0;
    drawBrowsers();
    try {
      const r = await req;
      if (r.dropped) {
        const at = g.dropped = Date.now();
        setTimeout(() => { if (guide === g && g.dropped === at) { g.late = true; drawBrowsers(); } }, 12000);
      } else g.missed = true;
    } catch (e) { toast(e.message, 'error', 6000); }
    g.dragging = false;
    if (guide === g) drawBrowsers();
  }
  // progress of the installation ("extInstall" events)
  function extEvent(ev) {
    if (!guide || guide.id !== ev.id) return;
    if (ev.state === 'done') { guide.state = 'done'; loadBrowsers(); return; }
    const prep = /^prepare/.test(ev.state);
    if (guide.mode !== (prep ? 'drag' : 'auto')) return;
    if (ev.state === 'failed') { openDrag(guide.id, tb(ev.msg) || t('unknown error')); return; }
    guide.state = ev.state;
    guide.msg = ev.msg || '';
    drawBrowsers();
  }

  ov.ctl = {
    show, drawComps, drawUpd, drawBrowsers, loadBrowsers, extEvent, get tab() { return cur; },
    relabel() { drawShell(); show(cur); const f = $('#pLang', ov); if (f && topModal() === ov) f.focus({ preventScroll: true }); },
  };
  ov.onclose = () => { prefsOv = null; };
  drawShell();
  show(tab);
  $(`[data-tab="${tab}"]`, ov).focus({ preventScroll: true });
}

// ---------------- pairing ----------------
// An extension installed from a store does not know the program's key yet and asks to connect.
const pairOvs = new Map(); // id -> dialog
function showPair(p) {
  if (!p || pairOvs.has(p.id)) return;
  const browser = BROWSER_NAMES[p.browser] || p.browser || t('your browser');
  const ov = modal(`<div class="modal-head"><h3>${t('Connect the browser extension?')}</h3></div>
    <div class="modal-body pair"><div class="pair-ico">${ic('puzzle')}</div>
      <p>${t('The PDM extension in {browser} wants to connect. Allow it only if you just installed it and it shows the code {code}.', { browser: `<b>${esc(browser)}</b>`, code: `<b class="num">${esc(p.code)}</b>` })}</p>
      <div class="pair-code num" aria-hidden="true">${esc(p.code)}</div></div>
    <div class="modal-foot"><button class="btn outline" data-no>${t('Don\'t allow')}</button><button class="btn primary" data-yes>${ic('check')}${t('Allow')}</button></div>`);
  ov.style.zIndex = 75;
  const box = $('.modal', ov);
  box.style.width = '430px';
  box.setAttribute('role', 'alertdialog');
  $('p', box).id = 'pairText';
  box.setAttribute('aria-describedby', 'pairText');
  pairOvs.set(p.id, ov);
  const answer = (allow) => {
    pairOvs.delete(p.id);
    return api('/api/ext/pair/answer', { id: p.id, allow }).then(() => { if (allow) toast(t('The browser extension is connected'), 'success'); }).catch((e) => toast(e.message, 'error'));
  };
  ov.onclose = () => answer(false); // closing the window is a "no"
  $('[data-no]', ov).onclick = () => ov.close();
  $('[data-yes]', ov).onclick = () => { ov.onclose = null; ov.close(); answer(true); };
}
function endPair(id) {
  const ov = pairOvs.get(id);
  if (ov) { pairOvs.delete(id); ov.drop(); }
}

// ---------------- theme ----------------
function hexToHsl(hex) {
  const n = parseInt(hex.slice(1), 16), r = (n >> 16) / 255, g = ((n >> 8) & 255) / 255, b = (n & 255) / 255;
  const max = Math.max(r, g, b), min = Math.min(r, g, b), l = (max + min) / 2;
  if (max === min) return [0, 0, l];
  const d = max - min, s = l > 0.5 ? d / (2 - max - min) : d / (max + min);
  let h = max === r ? (g - b) / d + (g < b ? 6 : 0) : max === g ? (b - r) / d + 2 : (r - g) / d + 4;
  return [h * 60, s, l];
}
function hslToHex(h, s, l) {
  const f = (n) => { const k = (n + h / 30) % 12, a = s * Math.min(l, 1 - l); return Math.round((l - a * Math.max(-1, Math.min(k - 3, 9 - k, 1))) * 255); };
  return '#' + [f(0), f(8), f(4)].map((x) => x.toString(16).padStart(2, '0')).join('');
}
function shiftHue(hex, deg) { const [h, s, l] = hexToHsl(hex); return hslToHex((h + deg + 360) % 360, s, l); }
function rgba(hex, a) { const n = parseInt(hex.slice(1), 16); return `rgba(${n >> 16},${(n >> 8) & 255},${n & 255},${a})`; }
function themeColors() {
  const s = S.settings;
  if (s.palette === 'custom' && /^#[0-9a-f]{6}$/i.test(s.accentColor || '')) return [s.accentColor, shiftHue(s.accentColor, 32)];
  const p = S.palettes.find((x) => x.id === s.palette);
  return p ? [p.accent, p.accent2] : ['#3b82f6', '#06b6d4'];
}
// The original look (dark/light background tones). Other palettes keep their lightness
// but take the accent's hue, so backgrounds match the chosen colour.
const BASE_TONES = {
  dark: { '--bg': '#0d1016', '--panel': '#141821', '--panel-2': '#191e29', '--elev': '#1f2532', '--hover': '#232a38', '--border': '#262d3b', '--border-2': '#313949' },
  light: { '--bg': '#eef1f6', '--panel': '#ffffff', '--panel-2': '#f6f8fb', '--elev': '#ffffff', '--hover': '#eef3fb', '--border': '#e1e6ee', '--border-2': '#d3dae5' },
};
const THEME_PROPS = ['--accent', '--accent-g', '--accent-text', '--accent-glow', ...Object.keys(BASE_TONES.dark)];
function applyTheme() {
  const s = S.settings, el = document.documentElement, light = s.theme === 'light';
  el.classList.toggle('light', light);
  const [a, b] = themeColors();
  if (a.toLowerCase() === '#3b82f6' && b.toLowerCase() === '#06b6d4') { // default: exactly the original look
    THEME_PROPS.forEach((p) => el.style.removeProperty(p));
  } else {
    const [h, sat] = hexToHsl(a);
    el.style.setProperty('--accent', a);
    el.style.setProperty('--accent-g', b);
    el.style.setProperty('--accent-text', light ? `color-mix(in srgb, ${a} 80%, #000)` : `color-mix(in srgb, ${a} 72%, #fff)`);
    el.style.setProperty('--accent-glow', rgba(a, 0.28));
    const tint = Math.min(1, sat * 1.25); // grey palettes stay grey
    for (const [k, v] of Object.entries(BASE_TONES[light ? 'light' : 'dark'])) {
      const [, s0, l0] = hexToHsl(v);
      el.style.setProperty(k, hslToHex(h, s0 * tint, l0));
    }
  }
  drawSpark();
}

// ---------------- scheduler & "when done" helpers ----------------
function schedWaiting(d) { return !!(d.scheduled && S.settings.schedEnabled && !schedOpen()); }
function schedText() { return `${S.settings.schedStart || '02:00'}–${S.settings.schedStop || '08:00'}`; }
function schedOpen() {
  const s = S.settings;
  if (!s.schedEnabled) return false;
  const p = (hm) => { const m = /^(\d\d):(\d\d)$/.exec(hm || ''); return m ? +m[1] * 60 + +m[2] : -1; };
  const a = p(s.schedStart), b = p(s.schedStop);
  if (a < 0 || b < 0 || a === b) return false;
  const now = new Date(), m = now.getHours() * 60 + now.getMinutes();
  const days = s.schedDays && s.schedDays.length ? s.schedDays : null;
  const okDay = (d) => !days || days.includes(d);
  if (a < b) return m >= a && m < b && okDay(now.getDay());
  if (m >= a) return okDay(now.getDay());
  if (m < b) return okDay((now.getDay() + 6) % 7);
  return false;
}
const LANG_NAMES = { tr: tk('Turkish'), en: tk('English'), de: tk('German'), fr: tk('French'), es: tk('Spanish'), ar: tk('Arabic'), ru: tk('Russian'), it: tk('Italian'), ja: tk('Japanese'), ko: tk('Korean'), pt: tk('Portuguese'), nl: tk('Dutch'), az: tk('Azerbaijani'), zh: tk('Chinese'), hi: tk('Hindi') };
const langNames = (s) => listText((s || 'en').split(',').map((x) => x.trim()).filter(Boolean).map((x) => (LANG_NAMES[x] ? t(LANG_NAMES[x]) : x.toUpperCase())), t('or'));
// subtitle tracks from a file next to the video are named by the engine: "Turkish — name.srt"
const subLabel = (label) => String(label || '').replace(/^(\w+)(?= — |$)/, (w) => (Object.values(LANG_NAMES).includes(w) ? t(w) : w));
function afterMenu(anchor) {
  const items = [['', 'moon', t('Do nothing')], ['sleep', 'moon', t('Put the computer to sleep')], ['shutdown', 'power', t('Shut down the computer')]];
  popMenu(t('When downloads finish'), items.map(([a, i, name]) => `<button data-v="${a}" role="menuitemradio" aria-checked="${S.afterDone === a}" class="${S.afterDone === a ? 'on' : ''}">${ic(i)}${name}${ic('check', 'tick')}</button>`).join(''), anchor, true, async (action) => {
    try {
      const res = await api('/api/after-done', { action });
      S.afterDone = res.action; renderStatus();
      if (res.action) {
        const busy = [...S.downloads.values()].some((d) => ACTIVE.has(d.status) && !schedWaiting(d));
        const off = res.action === 'shutdown';
        toast(busy ? (off ? t('When all downloads finish, the computer will shut down (you get 60 seconds to cancel).') : t('When all downloads finish, the computer will go to sleep (you get 60 seconds to cancel).'))
          : (off ? t('Nothing is downloading right now. When the next downloads finish, the computer will shut down (you get 60 seconds to cancel).') : t('Nothing is downloading right now. When the next downloads finish, the computer will go to sleep (you get 60 seconds to cancel).')), 'info', 5000);
      }
    } catch (er) { toast(er.message, 'error'); }
  });
}
let powerOv = null, powerTick = null;
function showCountdown(data) {
  clearInterval(powerTick);
  if (powerOv) { powerOv.drop(); powerOv = null; }
  if (!data || !data.action) return;
  const total = data.seconds || 60;
  const C = 2 * Math.PI * 42;
  const ov = modal(`<div class="modal-head"><h3>${t('Downloads finished')}</h3></div>
    <div class="modal-body countdown"><div class="ring" aria-hidden="true"><svg viewBox="0 0 96 96"><circle class="bg" cx="48" cy="48" r="42"/><circle class="fg" cx="48" cy="48" r="42" stroke-dasharray="${C}" stroke-dashoffset="0"/></svg><b class="num" id="cdN">${total}</b></div>
      <div>${data.action === 'shutdown' ? t('The computer will <b>shut down</b> in {n} seconds.', { n: `<b id="cdS">${total}</b>` }) : t('The computer will <b>go to sleep</b> in {n} seconds.', { n: `<b id="cdS">${total}</b>` })}</div></div>
    <div class="modal-foot"><button class="btn primary" data-cancel>${ic('x')}${t('Cancel')}</button></div>`);
  $('.modal', ov).style.width = '400px';
  $('.modal', ov).setAttribute('role', 'alertdialog');
  ov.style.zIndex = 70;
  powerOv = ov;
  ov.onclose = () => { if (powerOv === ov) { powerOv = null; clearInterval(powerTick); api('/api/power/cancel', {}).catch(() => {}); } };
  $('[data-cancel]', ov).onclick = () => { ov.close(); toast(t('Cancelled'), 'info', 2000); };
  const tick = () => {
    const left = Math.max(0, Math.round((data.deadline - Date.now()) / 1000));
    $('#cdN', ov).textContent = left; $('#cdS', ov).textContent = left;
    $('.fg', ov).style.strokeDashoffset = String(C * (1 - left / total));
  };
  tick();
  powerTick = setInterval(tick, 500);
  $('[data-cancel]', ov).focus();
}

// ---------------- events ----------------
function connectEvents() {
  const es = new EventSource('/api/events');
  es.onmessage = (ev) => {
    let m; try { m = JSON.parse(ev.data); } catch (_) { return; }
    switch (m.type) {
      case 'update': S.downloads.set(m.data.id, m.data); render(); break;
      case 'remove': m.data.forEach((id) => { S.downloads.delete(id); S.selected.delete(id); }); render(); break;
      case 'settings': S.settings = m.data; applyTheme(); applyLang(); render(); break;
      case 'components':
        S.components = m.data; render();
        if (prefsOv && prefsOv.ctl.tab === 'comp') prefsOv.ctl.drawComps();
        break;
      case 'toast': toast(tb(m.data.msg), m.data.kind || 'info'); break;
      case 'appUpdate':
        S.appUpdate = m.data; renderBanner();
        if (prefsOv && document.body.contains(prefsOv) && prefsOv.ctl.tab === 'about') prefsOv.ctl.drawUpd();
        break;
      case 'external':
        openAdd({ url: m.data.pageUrl, mediaUrl: m.data.mediaUrl, referer: m.data.referer, cookieId: m.data.cookieId, file: m.data.file, userAgent: m.data.userAgent, origUrl: m.data.origUrl, browser: m.data.browser, analysis: m.data.analysis });
        break;
      case 'openAdd': openAdd(); break;
      case 'afterDone': S.afterDone = m.data.action || ''; renderStatus(); break;
      case 'powerCountdown':
        if (m.data.action) showCountdown(m.data);
        else if (powerOv) { const o = powerOv; powerOv = null; clearInterval(powerTick); o.drop(); }
        break;
      case 'clipboard':
        toast(t('Copied link: {url}', { url: m.data.url }), 'info', 9000, { label: t('Download'), run: () => openAdd({ url: m.data.url }) });
        break;
      case 'extOutdated':
        toast(t('The browser extension is out of date. Press PDM\'s reload (↻) icon on the browser\'s extensions page, or restart the browser.'), 'error', 12000, { label: t('How?'), run: () => openPrefs('ext') });
        break;
      case 'extInstall':
        if (prefsOv) prefsOv.ctl.extEvent(m.data);
        if (m.data.state === 'done') toast(t('Browser extension installed and connected'), 'success');
        break;
      case 'extPair': showPair(m.data); break;
      case 'extPairEnd': endPair(m.data.id); break;
      case 'browserSeen':
        if (prefsOv && prefsOv.ctl.tab === 'ext') prefsOv.ctl.loadBrowsers();
        else api('/api/browsers').then((b) => { S.browsers = b; renderStatus(); }).catch(() => {});
        break;
    }
  };
  es.onerror = () => { /* EventSource reconnects automatically */ };
  es.onopen = () => loadState();
}

async function loadState() {
  try {
    const st = await api('/api/state');
    S.settings = st.settings; S.components = st.components; S.version = st.version; S.os = st.os;
    S.palettes = st.palettes || []; S.afterDone = st.afterDone || '';
    S.appUpdate = st.appUpdate || {};
    S.uiLang = st.uiLang || '';
    S.downloads = new Map(st.downloads.map((d) => [d.id, d]));
    applyLang();
    if (st.justUpdated) toast(t('PDM was updated to version {v}', { v: st.version }), 'success', 8000);
    applyTheme();
    render();
  } catch (e) { /* retry on reconnect */ }
  api('/api/browsers').then((b) => { S.browsers = b; renderStatus(); }).catch(() => {});
}

// ---------------- keyboard ----------------
function initKeys() {
  document.addEventListener('keydown', (e) => {
    const inField = /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName);
    const ov = topModal();
    if (e.key === 'Escape') {
      if (document.querySelector('.ctx')) { closeCtx(); return; }
      if (document.fullscreenElement) return;
      if (ov) ov.close();
      return;
    }
    if (e.key === 'Tab' && ov) { trapTab(e, ov); return; }
    if (e.key === 'F5' || (e.ctrlKey && (e.key === 'r' || e.key === 'R' || e.key === 'p' || e.key === 'P' || e.key === 'f' || e.key === 'F'))) {
      e.preventDefault();
      if ((e.key === 'f' || e.key === 'F') && !ov) $('#q').focus();
      return;
    }
    if (ov || inField) return;
    const row = e.target.closest('.row');
    // a focused button or link reacts to Enter and Space itself
    if ((e.key === 'Enter' || e.key === ' ') && !row && e.target.closest('button,a,[role="button"]')) return;
    if (/^(Arrow(Up|Down)|Home|End|Page(Up|Down))$/.test(e.key) && (row || e.target === document.body)) { listKey(e); return; }
    if (e.key === 'ContextMenu' || (e.key === 'F10' && e.shiftKey)) {
      e.preventDefault();
      const id = row ? row.dataset.id : [...S.selected][0];
      if (id && rowCache.has(id)) rowMenu(rowCache.get(id).el);
      return;
    }
    if (e.key === ' ' && e.ctrlKey && row) { e.preventDefault(); const id = row.dataset.id; S.selected.has(id) ? S.selected.delete(id) : S.selected.add(id); S.anchor = id; render(); return; }
    if (e.ctrlKey && (e.key === 'n' || e.key === 'N')) { e.preventDefault(); openAdd(); }
    else if (e.ctrlKey && (e.key === 'v' || e.key === 'V')) {
      e.preventDefault();
      navigator.clipboard.readText().then(openLinks).catch(() => openAdd());
    } else if (e.ctrlKey && (e.key === 'a' || e.key === 'A')) { e.preventDefault(); S.selected = new Set(visible().map((d) => d.id)); render(); }
    else if (e.key === 'Delete') confirmDelete([...S.selected], e.shiftKey);
    else if (e.key === 'Enter') { const id = [...S.selected][0]; const d = id && S.downloads.get(id); if (d && d.status === 'completed') act([id], 'open'); }
    else if (e.key === ' ') {
      e.preventDefault();
      const sel = [...S.selected].map((id) => S.downloads.get(id)).filter(Boolean);
      const pause = sel.filter((d) => ACTIVE.has(d.status)).map((d) => d.id);
      const resume = sel.filter(resumable).map((d) => d.id);
      if (pause.length) act(pause, 'pause'); else if (resume.length) act(resume, 'resume');
    }
  });
  document.addEventListener('contextmenu', (e) => { if (!e.target.closest('.row') && !/^(INPUT|TEXTAREA)$/.test(e.target.tagName)) e.preventDefault(); });
  document.addEventListener('dragover', (e) => e.preventDefault());
  document.addEventListener('drop', (e) => {
    e.preventDefault();
    const f = e.dataTransfer.files && e.dataTransfer.files[0];
    if (f && /\.torrent$/i.test(f.name)) { openAdd({ torrentFile: f }); return; }
    const uris = e.dataTransfer.getData('text/uri-list'), plain = e.dataTransfer.getData('text/plain');
    const text = linksIn(plain).length > linksIn(uris).length ? plain : uris;
    if (linksIn(text).length) openLinks(text);
  });
}

// ---------------- start ----------------
translatePage();
initToolbar();
initList();
initKeys();
loadState().then(connectEvents);
setInterval(() => { if ([...S.downloads.values()].some((d) => d.completedAt)) renderStatus(); }, 60000);
