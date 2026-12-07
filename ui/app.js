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
  external: '<path d="M14 4h6v6M20 4l-9 9"/><path d="M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5"/>',
};
const FILLED = new Set(['play']);
function ic(name, cls = '') {
  return `<svg class="i ${FILLED.has(name) ? 'fill' : ''} ${cls}" viewBox="0 0 24 24">${P[name] || ''}</svg>`;
}
const CAT_ICON = { video: 'video', audio: 'music', archive: 'archive', program: 'program', document: 'doc', other: 'file' };

// ---------------- helpers ----------------
const $ = (s, el = document) => el.querySelector(s);
const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
function fmtBytes(n) {
  if (!n || n <= 0) return '—';
  const u = ['B', 'KB', 'MB', 'GB', 'TB']; let i = 0; let f = n;
  while (f >= 1024 && i < u.length - 1) { f /= 1024; i++; }
  return (i <= 1 ? f.toFixed(0) : f.toFixed(f >= 100 ? 0 : 1)) + ' ' + u[i];
}
const fmtSpeed = (n) => (n > 0 ? fmtBytes(n) + '/s' : '—');
function fmtEta(s) {
  if (!s || s <= 0) return '—';
  if (s < 60) return s + ' s';
  if (s < 3600) return Math.floor(s / 60) + ' min ' + (s % 60) + ' s';
  return Math.floor(s / 3600) + ' h ' + Math.floor((s % 3600) / 60) + ' min';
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
  return sec < 1 ? 'under 1 s' : fmtEta(sec);
}
function fmtLimit(kb) {
  if (kb >= 1024) return (kb % 1024 === 0 ? kb / 1024 : (kb / 1024).toFixed(1)) + ' MB/s';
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
  const hm = d.toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' });
  if (d.toDateString() === now.toDateString()) return 'Today ' + hm;
  const y = new Date(now); y.setDate(now.getDate() - 1);
  if (d.toDateString() === y.toDateString()) return 'Yesterday ' + hm;
  return d.toLocaleDateString('en-GB', { day: '2-digit', month: 'short' });
}
function ago(ms) {
  const s = Math.round((Date.now() - ms) / 1000);
  if (s < 60) return 'just now';
  if (s < 3600) return Math.floor(s / 60) + ' min ago';
  if (s < 86400) return Math.floor(s / 3600) + ' h ago';
  return Math.floor(s / 86400) + ' days ago';
}
const isUrl = (s) => /^((?:https?|ftp):\/\/\S+|magnet:\?\S+)$/i.test((s || '').trim());
const isTorrentUrl = (s) => /^magnet:\?/i.test((s || '').trim()) || /^https?:\/\/[^?#]+\.torrent([?#].*)?$/i.test((s || '').trim());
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
  if (!r.ok) throw new Error((data && data.error) || ('Error ' + r.status));
  return data;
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
  setTimeout(() => { el.style.transition = 'opacity .3s'; el.style.opacity = '0'; setTimeout(() => el.remove(), 320); }, ms);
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
  updHidden: '', // "Later" was clicked for this version (until the app restarts)
};

const CATS = [
  { id: 'all', name: 'All downloads', icon: 'list' },
  { id: 'active', name: 'Unfinished', icon: 'down' },
  { id: 'done', name: 'Completed', icon: 'checkCircle' },
  { id: 'failed', name: 'Failed', icon: 'alert' },
  { sep: 'Types' },
  { id: 'video', name: 'Video', icon: 'video' },
  { id: 'audio', name: 'Music', icon: 'music' },
  { id: 'archive', name: 'Archives', icon: 'archive' },
  { id: 'program', name: 'Programs', icon: 'program' },
  { id: 'document', name: 'Documents', icon: 'doc' },
  { id: 'other', name: 'Other', icon: 'file' },
];
const ACTIVE = new Set(['queued', 'starting', 'downloading', 'processing']);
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

// ---------------- toolbar ----------------
function initToolbar() {
  $('#bAdd').innerHTML = ic('plus') + '<span class="tb-label">Add URL</span>';
  $('#bResume').innerHTML = ic('play') + '<span class="tb-label">Resume</span>';
  $('#bPause').innerHTML = ic('pause') + '<span class="tb-label">Pause</span>';
  $('#bPauseAll').innerHTML = ic('pauseAll') + '<span class="tb-label">Stop all</span>';
  $('#bDelete').innerHTML = ic('trash') + '<span class="tb-label">Delete</span>';
  $('#bFolder').innerHTML = ic('folder') + '<span class="tb-label">Folder</span>';
  $('#bPrefs').innerHTML = ic('sliders');
  $('#iSearch').innerHTML = ic('search');
  $('#bAdd').onclick = () => openAdd();
  $('#bResume').onclick = () => act([...S.selected], 'resume');
  $('#bPause').onclick = () => act([...S.selected], 'pause');
  $('#bPauseAll').onclick = () => api('/api/bulk', { action: 'pauseAll' });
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
  $('#bResume').disabled = !sel.some((d) => d.status === 'paused' || d.status === 'error');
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
  if (!$('#cats', sb)) {
    // built once; afterwards only the parts that changed are touched
    sb.innerHTML = `<div id="cats" style="display:contents"></div><div class="speed-card"><div class="lbl">${ic('gauge')}Total speed</div><div class="val num" id="spVal"></div><canvas id="spark" width="360" height="88"></canvas></div>`;
    $('#cats', sb).onclick = (e) => { const el = e.target.closest('.cat'); if (el) { S.filter = el.dataset.cat; render(); } };
    sideHtml = speedTxt = '';
  }
  const counts = {};
  for (const c of CATS) if (!c.sep) counts[c.id] = 0;
  let total = 0;
  for (const d of S.downloads.values()) {
    for (const id in counts) if (inCat(d, id)) counts[id]++;
    if (ACTIVE.has(d.status)) total += d.speed || 0;
  }
  let html = '';
  for (const c of CATS) {
    if (c.sep) { html += `<div class="side-title">${c.sep}</div>`; continue; }
    const n = counts[c.id];
    html += `<div class="cat ${S.filter === c.id ? 'active' : ''}" data-cat="${c.id}">${ic(c.icon)}<span>${c.name}</span>${n ? `<span class="count num">${n}</span>` : ''}</div>`;
  }
  if (html !== sideHtml) { $('#cats', sb).innerHTML = html; sideHtml = html; }
  const [v, u] = total > 0 ? fmtSpeed(total).split(' ') : ['0', 'MB/s'];
  const t = `${v} <small>${u}</small>`;
  if (t !== speedTxt) { $('#spVal', sb).innerHTML = t; speedTxt = t; }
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
const ST_TEXT = { queued: 'Queued', starting: 'Starting', downloading: 'Downloading', processing: 'Processing', paused: 'Paused', completed: 'Completed', error: 'Error' };
function statusCell(d) {
  const p = Math.max(0, Math.min(100, d.progress || 0));
  let cls = '', label = ST_TEXT[d.status] || d.status, right = p ? p.toFixed(p < 10 ? 1 : 0) + '%' : '';
  if (d.status === 'queued' && schedWaiting(d)) label = 'Scheduled';
  if (d.status === 'completed') { cls = 'done'; right = ''; }
  else if (d.status === 'error') cls = 'err';
  else if (d.status === 'paused') cls = 'paused';
  else if (d.status === 'processing') { cls = 'processing'; label = 'Processing'; right = ''; }
  else if (d.status === 'starting' || (d.status === 'downloading' && !d.total)) cls = 'indet';
  if (d.status === 'downloading' && d.itemCount > 1) label = `Downloading ${d.itemIndex}/${d.itemCount}`;
  const width = d.status === 'completed' || d.status === 'processing' ? 100 : p;
  return `<div class="status-cell"><div class="status-line"><b class="st-${d.status}">${label}</b><span class="num">${right}</span></div><div class="bar ${cls}"><i style="width:${width}%"></i></div></div>`;
}
function subLine(d) {
  const parts = [];
  if (d.kind === 'media') {
    if (d.mode === 'audio') parts.push('<span class="chip pink">MP3</span>');
    else parts.push(`<span class="chip blue">${d.quality && d.quality !== 'best' ? esc(d.quality) + 'p' : 'Best'}</span>`);
  }
  if (d.kind === 'torrent') parts.push(`<span class="chip blue">${d.watchOnly ? 'Watching' : 'Torrent'}</span>`);
  if (d.playlist) parts.push('<span class="chip">Playlist</span>');
  if (d.subs && !d.noSubs) parts.push('<span class="chip">Subtitles</span>');
  if (d.status !== 'completed' && d.limitKB > 0) parts.push(`<span class="chip lim" title="This download's speed limit">≤ ${fmtLimit(d.limitKB)}</span>`);
  else if (d.status !== 'completed' && d.limitKB < 0 && S.settings.speedLimitKB > 0) parts.push('<span class="chip lim" title="The global speed limit does not apply to this download">Unlimited</span>');
  if (d.scheduled && S.settings.schedEnabled && d.status !== 'completed') parts.push(`<span class="chip sched" title="Downloads on the schedule">${ic('clock').replace('class="i ', 'style="width:11px;height:11px;vertical-align:-1.5px" class="i ')}</span>`);
  let txt = d.kind === 'torrent' && d.site === 'Torrent' ? '' : d.site || ''; // the chip already says it
  if (d.status === 'downloading' || d.status === 'processing' || d.status === 'starting') txt = d.phase || txt;
  if (d.status === 'error') txt = d.error || 'Error';
  if (d.status === 'queued') txt = schedWaiting(d) ? `Waiting for the scheduler (${schedText()})` : 'Waiting in the queue';
  if (d.status === 'completed' && d.activeMs > 0) txt = (txt ? txt + ' · ' : '') + fmtMs(d.activeMs + (d.procMs || 0)) + ' total';
  parts.push(`<span style="overflow:hidden;text-overflow:ellipsis">${esc(txt)}</span>`);
  return parts.join('');
}
function rowInner(d) {
  const sizeTxt = d.total ? (d.status === 'completed' ? fmtBytes(d.total) : (d.downloaded ? fmtBytes(d.downloaded) + ' / ' : '') + fmtBytes(d.total)) : '—';
  const isAct = ACTIVE.has(d.status);
  return `<div class="fname"><div class="ficon ${d.category}">${ic(CAT_ICON[d.category] || 'file')}</div>
      <div class="ftext"><div class="ftitle" title="${esc(d.title)}">${esc(d.title || d.url)}</div><div class="fsub">${subLine(d)}</div></div></div>
    <div class="r cell-muted num" style="font-size:12.5px">${sizeTxt}</div>
    <div>${statusCell(d)}</div>
    <div class="r num">${isAct ? fmtSpeed(d.speed) : d.status === 'completed' && d.avgSpeed > 0 ? `<span class="cell-muted" title="Average speed">ø ${fmtSpeed(d.avgSpeed)}</span>` : '<span class="cell-muted">—</span>'}</div>
    <div class="r num cell-muted">${isAct ? fmtEta(d.eta) : '—'}</div>
    <div class="r cell-muted" style="font-size:12.5px">${fmtDate(d.completedAt || d.addedAt)}</div>`;
}
function emptyHtml() {
  if (S.downloads.size && S.filter !== 'all') return `<div class="empty"><div><div class="art">${ic('list')}</div><h2>Nothing here</h2><p>There are no downloads in this section.</p></div></div>`;
  if (S.query) return `<div class="empty"><div><div class="art">${ic('search')}</div><h2>No results</h2><p>No download matches “${esc(S.query)}”.</p></div></div>`;
  return `<div class="empty"><div><div class="art">${ic('download')}</div><h2>No downloads yet</h2>
    <p>Copy a video or file link, then press <span class="kbd">Ctrl</span> + <span class="kbd">V</span>.<br>Or install the browser extension and use the <b>⬇</b> download button on videos.</p>
    <button class="btn primary" id="eAdd">${ic('plus')}Add URL</button> <button class="btn outline" id="eExt">${ic('puzzle')}Install extension</button></div></div>`;
}
let renderQueued = false;
function render() {
  if (renderQueued) return;
  renderQueued = true;
  requestAnimationFrame(() => { renderQueued = false; renderNow(); });
}
const rowCache = new Map(); // id -> { el, inner }
let emptyShown = '';
function renderList(rows) {
  const list = $('#list');
  if (!rows.length) {
    const html = emptyHtml();
    if (html !== emptyShown) {
      rowCache.clear();
      list.innerHTML = html;
      emptyShown = html;
      if ($('#eAdd')) { $('#eAdd').onclick = () => openAdd(); $('#eExt').onclick = () => openPrefs('ext'); }
    }
    return;
  }
  if (emptyShown) { list.innerHTML = ''; emptyShown = ''; }
  const keep = new Set();
  let prev = null;
  for (const d of rows) {
    keep.add(d.id);
    const inner = rowInner(d);
    const cls = 'row' + (S.selected.has(d.id) ? ' sel' : '');
    let c = rowCache.get(d.id);
    if (!c) {
      const el = document.createElement('div');
      el.dataset.id = d.id;
      c = { el, inner: null };
      rowCache.set(d.id, c);
    }
    if (c.el.className !== cls) c.el.className = cls;
    if (c.inner !== inner) { c.el.innerHTML = inner; c.inner = inner; }
    const want = prev ? prev.nextSibling : list.firstChild;
    if (want !== c.el) list.insertBefore(c.el, want);
    prev = c.el;
  }
  for (const [id, c] of rowCache) if (!keep.has(id)) { c.el.remove(); rowCache.delete(id); }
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

function initList() {
  const list = $('#list');
  list.addEventListener('mousedown', (e) => {
    const row = e.target.closest('.row');
    if (!row) { if (e.button === 0) { S.selected.clear(); render(); } return; }
    const id = row.dataset.id;
    if (e.button === 2 && S.selected.has(id)) return;
    if (e.ctrlKey) { S.selected.has(id) ? S.selected.delete(id) : S.selected.add(id); S.anchor = id; }
    else if (e.shiftKey && S.anchor) {
      const ids = visible().map((d) => d.id); const a = ids.indexOf(S.anchor), b = ids.indexOf(id);
      S.selected = new Set(ids.slice(Math.min(a, b), Math.max(a, b) + 1));
    } else { S.selected = new Set([id]); S.anchor = id; }
    render();
  });
  list.addEventListener('dblclick', (e) => {
    const row = e.target.closest('.row'); if (!row) return;
    const d = S.downloads.get(row.dataset.id); if (!d) return;
    if (d.status === 'completed') act([d.id], 'open');
    else if (d.status === 'paused' || d.status === 'error') act([d.id], 'resume');
    else if (ACTIVE.has(d.status)) act([d.id], 'pause');
  });
  list.addEventListener('contextmenu', (e) => {
    e.preventDefault();
    const row = e.target.closest('.row'); if (!row) return;
    showCtx(e.clientX, e.clientY);
  });
}

// ---------------- context menu ----------------
function showCtx(x, y) {
  closeCtx();
  const sel = [...S.selected].map((id) => S.downloads.get(id)).filter(Boolean);
  if (!sel.length) return;
  const one = sel.length === 1 ? sel[0] : null;
  const canResume = sel.some((d) => d.status === 'paused' || d.status === 'error');
  const canPause = sel.some((d) => ACTIVE.has(d.status));
  const items = [
    one && playable(one) ? ['play', 'playCircle', 'Play in PDM', true] : null,
    ['open', 'open', 'Open', one && one.status === 'completed', 'Enter'],
    ['folder', 'folder', 'Show in folder', !!one],
    null,
    ['resume', 'play', 'Resume', canResume],
    ['pause', 'pause', 'Pause', canPause],
    ['retry', 'refresh', 'Download again from the start', sel.some((d) => d.status === 'error')],
    S.settings.schedEnabled && sel.some((d) => !d.scheduled && d.status !== 'completed') ? ['schedule', 'clock', 'Leave to the scheduler', true] : null,
    S.settings.schedEnabled && sel.some((d) => d.scheduled && d.status !== 'completed') ? ['now', 'zap', 'Start now (remove from the schedule)', true] : null,
    null,
    ['limit', 'gauge', 'Speed limit', sel.some((d) => d.status !== 'completed'), '', 'sub'],
    one && one.kind === 'torrent' && !one.watchOnly ? ['trackers', 'antenna', 'Add trackers…', one.status !== 'completed'] : null,
    one && one.kind === 'file' ? ['relink', 'refresh', 'Change link…', one.status !== 'completed' && !ACTIVE.has(one.status)] : null,
    null,
    ['copy', 'link', 'Copy link', !!one],
    ['browser', 'globe', 'Open in browser', !!one && one.kind === 'file' && one.status !== 'completed'],
    null,
    ['delete', 'x', 'Remove from list', true, 'Del'],
    ['deleteFile', 'trash', 'Delete with file', true, '', 'red'],
  ];
  const m = document.createElement('div');
  m.className = 'ctx';
  m.innerHTML = items.filter((it, i) => it || (i > 0 && items[i - 1])).map((it) => it ? `<button data-a="${it[0]}" class="${it[5] || ''}" ${it[3] ? '' : 'disabled'}>${ic(it[1])}${it[2]}${it[4] ? `<kbd>${it[4]}</kbd>` : ''}${it[5] === 'sub' ? ic('chevR', 'chev') : ''}</button>` : '<hr>').join('');
  document.body.appendChild(m);
  const r = m.getBoundingClientRect();
  m.style.left = Math.min(x, innerWidth - r.width - 8) + 'px';
  m.style.top = Math.min(y, innerHeight - r.height - 8) + 'px';
  const limBtn = $('[data-a="limit"]', m);
  if (limBtn && !limBtn.disabled) {
    limBtn.addEventListener('mouseenter', () => limitMenu(limBtn, sel));
    m.addEventListener('mouseover', (e) => { const b = e.target.closest('button'); if (b && b !== limBtn) closeSubCtx(); });
  }
  m.onclick = (e) => {
    const b = e.target.closest('button'); if (!b || b.disabled) return;
    const a = b.dataset.a;
    if (a === 'limit') { limitMenu(b, sel); return; }
    closeCtx();
    const ids = sel.map((d) => d.id);
    if (a === 'trackers') { openTrackers(one.id); return; }
    if (a === 'relink') { openRelink(one); return; }
    if (a === 'play') { playDownload(one); return; }
    if (a === 'copy') { navigator.clipboard.writeText(one.url).then(() => toast('Link copied', 'success')); return; }
    if (a === 'delete') { act(ids, 'delete'); return; }
    if (a === 'deleteFile') { confirmDelete(ids, true); return; }
    act(ids, a);
  };
  setTimeout(() => document.addEventListener('mousedown', ctxOutside), 0);
}
function ctxOutside(e) { if (!e.target.closest('.ctx')) closeCtx(); }
function closeCtx() { document.querySelectorAll('.ctx').forEach((m) => m.remove()); document.removeEventListener('mousedown', ctxOutside); }
function closeSubCtx() { document.querySelectorAll('.ctx.subctx').forEach((m) => m.remove()); }

// ---------------- speed limit ----------------
const LIMIT_PRESETS = [256, 512, 1024, 2048, 5120, 10240];
function limitMenu(anchor, sel) {
  if (document.querySelector('.ctx.subctx')) return;
  const ids = sel.filter((d) => d.status !== 'completed').map((d) => d.id);
  const vals = new Set(sel.filter((d) => d.status !== 'completed').map((d) => d.limitKB || 0));
  const cur = vals.size === 1 ? [...vals][0] : null;
  const g = S.settings.speedLimitKB || 0;
  const opts = [[0, `Global setting (${g > 0 ? fmtLimit(g) : 'unlimited'})`], [-1, 'Unlimited'], null, ...LIMIT_PRESETS.map((k) => [k, fmtLimit(k)])];
  if (cur > 0 && !LIMIT_PRESETS.includes(cur)) opts.push([cur, fmtLimit(cur)]);
  const m = document.createElement('div');
  m.className = 'ctx subctx';
  m.innerHTML = opts.map((o) => o ? `<button data-kb="${o[0]}">${o[1]}${cur === o[0] ? ic('check', 'cur') : ''}</button>` : '<hr>').join('') + `<hr><button data-kb="custom">${ic('sliders')}Custom…</button>`;
  document.body.appendChild(m);
  const r = anchor.getBoundingClientRect(), mr = m.getBoundingClientRect();
  let left = r.right + 4; if (left + mr.width > innerWidth - 8) left = r.left - mr.width - 4;
  m.style.left = Math.max(8, left) + 'px';
  m.style.top = Math.max(8, Math.min(r.top - 5, innerHeight - mr.height - 8)) + 'px';
  m.onclick = (e) => {
    const b = e.target.closest('button'); if (!b) return;
    closeCtx();
    if (b.dataset.kb === 'custom') { customLimit(ids, cur); return; }
    setLimit(ids, parseInt(b.dataset.kb, 10));
  };
}
async function setLimit(ids, kb) {
  try {
    await api('/api/limit', { ids, kb });
    const what = kb > 0 ? 'limited to ' + fmtLimit(kb) : kb < 0 ? 'now unlimited' : 'using the global setting';
    toast((ids.length === 1 ? 'Download ' : ids.length + ' downloads ') + what, 'success');
  } catch (er) { toast(er.message, 'error'); }
}
function customLimit(ids, cur) {
  const start = cur > 0 ? cur : 1024;
  const mb = start >= 1024;
  const ov = modal(`<div class="modal-head"><h3>Custom speed limit</h3></div>
    <div class="modal-body"><p style="margin:0 0 12px;color:var(--muted);font-size:13px;line-height:1.5">${ids.length === 1 ? 'This download' : 'Each of the ' + ids.length + ' downloads'} will download at most this fast. Other downloads are not affected.</p>
    <div style="display:flex;gap:8px;align-items:center"><input class="inp num" type="number" min="1" step="1" id="limV" value="${mb ? +(start / 1024).toFixed(1) : start}" style="width:120px">
    <select class="inp" id="limU" style="min-width:0;width:100px"><option value="1">KB/s</option><option value="1024" ${mb ? 'selected' : ''}>MB/s</option></select></div></div>
    <div class="modal-foot"><button class="btn outline" data-x>Cancel</button><button class="btn primary" data-ok>${ic('check')}Apply</button></div>`);
  $('.modal', ov).style.width = '400px';
  const inp = $('#limV', ov);
  const ok = () => {
    const kb = Math.round((parseFloat(inp.value) || 0) * parseInt($('#limU', ov).value, 10));
    if (kb < 1) { inp.focus(); toast('Enter a valid speed', 'error'); return; }
    ov.close(); setLimit(ids, kb);
  };
  $('[data-x]', ov).onclick = () => ov.close();
  $('[data-ok]', ov).onclick = ok;
  inp.onkeydown = (e) => { if (e.key === 'Enter') ok(); };
  setTimeout(() => { inp.focus(); inp.select(); }, 30);
}

// ---------------- change link ----------------
// The download link expired (or a faster mirror was found): give it a new one and keep the
// progress. The engine checks that the new link serves a file of the same size.
function openRelink(d) {
  const ov = modal(`<div class="modal-head"><h3>Change link</h3></div>
    <div class="modal-body">
      <div class="cell-muted" style="font-size:12.5px;margin:-6px 0 10px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis" title="${esc(d.title)}">${esc(d.title)}</div>
      <div class="field">${ic('link')}<input id="rlUrl" placeholder="Paste the new link" spellcheck="false" value=""></div>
      <div class="note" style="margin-top:12px">${ic('info')}<div>Use this when the link has expired or you found a faster mirror. What is already downloaded (${fmtBytes(d.downloaded)}) is kept if the new link serves the same file; otherwise the download starts again from the beginning.</div></div>
    </div>
    <div class="modal-foot"><button class="btn outline" data-x>Cancel</button><button class="btn primary" data-ok>${ic('check')}Use this link</button></div>`);
  $('.modal', ov).style.width = '520px';
  const inp = $('#rlUrl', ov);
  const ok = async () => {
    const url = inp.value.trim();
    if (!isUrl(url) || /^magnet:/i.test(url)) { inp.focus(); toast('Enter a valid http, https or ftp link', 'error'); return; }
    try {
      await api('/api/relink', { id: d.id, url });
      ov.close();
      toast('Link changed', 'success', 2200, { label: 'Resume', run: () => act([d.id], 'resume') });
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
  const ov = modal(`<div class="modal-head"><h3>Trackers</h3><span class="cell-muted trk-count" style="font-size:12.5px"></span></div>
    <div class="modal-body">
      <div class="cell-muted" style="font-size:12.5px;margin:-6px 0 10px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis" title="${esc(d0.title)}">${esc(d0.title)}</div>
      <div class="trk-list"><div class="loading" style="padding:14px"><div class="spin"></div>Loading…</div></div>
      <div class="lbl">Add new trackers</div>
      <textarea class="inp trk-in" rows="4" spellcheck="false" placeholder="Type or paste one address per line:&#10;udp://tracker.example.org:1337/announce&#10;https://tracker.example.org/announce&#10;(A magnet link that contains trackers works too.)"></textarea>
      <div class="note">${ic('info')}<div>Trackers give out the addresses of the people sharing this torrent. If no peers are found or the speed is low, adding trackers helps. PDM only asks trackers for peer lists and never uploads anything.</div></div>
    </div>
    <div class="modal-foot"><button class="btn outline" data-pub title="Long-running public trackers">${ic('globe')}Add well-known public trackers</button><span style="flex:1"></span><button class="btn outline" data-x>Close</button><button class="btn primary" data-add>${ic('plus')}Add</button></div>`);
  $('.modal', ov).style.width = '620px';
  const ta = $('.trk-in', ov);
  function draw(list) {
    $('.trk-count', ov).textContent = list.length + (list.length === 1 ? ' tracker' : ' trackers');
    const d = S.downloads.get(id);
    const running = d && ['starting', 'downloading'].includes(d.status);
    $('.trk-list', ov).innerHTML = list.length ? list.map((t) => {
      const st = t.state === 'ok' ? `<span class="trk-ok">${t.peers} addresses</span>` : t.state === 'error' ? `<span class="trk-err" title="${esc(t.error)}">${esc(trkErr(t.error))}</span>` : `<span class="cell-muted">${running ? 'Asking…' : 'Asked when the download starts'}</span>`;
      return `<div class="trk-row"><i class="dot ${t.state || ''}"></i><span class="u" title="${esc(t.url)}">${esc(t.url)}</span>${st}</div>`;
    }).join('') : '<div class="cell-muted" style="padding:12px 14px;font-size:12.5px">This torrent has no trackers; peers are only searched through DHT. You can add trackers below.</div>';
  }
  async function load() {
    try { const r = await api('/api/torrent/trackers', { id }); draw(r.trackers || []); } catch (er) { $('.trk-list', ov).innerHTML = `<div class="note err">${ic('alert')}${esc(er.message)}</div>`; }
  }
  async function add(pub) {
    const text = ta.value.trim();
    if (!text && !pub) { ta.focus(); toast('Enter a tracker address first', 'error'); return; }
    const btn = $(pub ? '[data-pub]' : '[data-add]', ov); btn.disabled = true;
    try {
      const r = await api('/api/torrent/trackers/add', { id, text: pub ? '' : text, public: pub });
      draw(r.trackers || []);
      if (!pub) ta.value = (r.invalid || []).join('\n');
      let msg = r.added ? r.added + (r.added === 1 ? ' tracker added' : ' trackers added') : 'All of them were already there';
      if (r.invalid && r.invalid.length) msg += ` · ${r.invalid.length} address(es) do not look like trackers`;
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
  if (l.includes('timeout') || l.includes('deadline') || l.includes('timed out') || l.includes('did not answer')) return 'No answer';
  if (l.includes('no such host') || l.includes('lookup')) return 'Address not found';
  if (l.includes('refused')) return 'Connection refused';
  if (l.includes('unsupported') || l.includes('only http')) return 'Not supported';
  return 'Error';
}

// ---------------- details ----------------
function renderDetails() {
  const el = $('#details');
  const d = S.selected.size === 1 ? S.downloads.get([...S.selected][0]) : null;
  if (!d) { el.classList.add('hidden'); el.dataset.key = ''; return; }
  el.classList.remove('hidden');
  const p = Math.max(0, Math.min(100, d.progress || 0));
  const conns = Math.max(0, Math.min(32, d.connections || 0));
  const isAct = ACTIVE.has(d.status);
  const thumb = d.thumbnail ? `<img class="thumb" src="${esc(d.thumbnail)}" referrerpolicy="no-referrer" onerror="this.replaceWith(Object.assign(document.createElement('div'),{className:'thumb ficon ${d.category}',innerHTML:'${ic(CAT_ICON[d.category] || 'file').replace(/"/g, '&quot;')}'}))">`
    : `<div class="thumb ficon ${d.category}">${ic(CAT_ICON[d.category] || 'file')}</div>`;
  const barCls = d.status === 'completed' ? 'done' : d.status === 'error' ? 'err' : d.status === 'paused' ? 'paused' : d.status === 'processing' ? 'processing' : ((d.status === 'starting' || d.status === 'downloading') && !d.total ? 'indet' : '');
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
  const main = `
    <div style="min-width:0">
      <div class="d-title" title="${esc(d.title)}">${esc(d.title)}</div>
      <div class="d-grid">
        <span class="k">Source</span><span class="v" title="${esc(d.url)}">${esc(d.url)}</span>
        <span class="k">Size</span><span class="v num">${d.total ? fmtBytes(d.downloaded) + ' / ' + fmtBytes(d.total) : '—'}</span>
        <span class="k">Saved to</span><span class="v" title="${esc(d.filePath || d.dir)}">${esc(d.filePath || d.dir)}</span>
        <span class="k">${d.kind === 'torrent' ? (isAct ? 'Peers' : 'Files') : 'Connections'}</span><span class="v">${d.kind === 'torrent' ? (isAct ? esc(d.phase || '—') : (d.files ? d.files.length + (d.files.length === 1 ? ' file' : ' files') : '—')) : isAct && conns ? conns + (conns === 1 ? ' connection' : ' parallel connections') : isAct ? '1 connection' : '—'}${d.status !== 'completed' && limitOf(d) > 0 ? ` · ≤ ${fmtLimit(limitOf(d))}` : ''}</span>
      </div>
      ${d.status === 'completed' && d.activeMs > 0 ? statsHtml(d) : `<div class="d-bar"><div class="bar ${barCls}"><i style="width:${d.status === 'completed' ? 100 : p}%"></i></div>
        ${isAct && conns > 1 && d.kind !== 'torrent' ? `<div class="conns" title="${conns} connections">${Array.from({ length: conns }, (_, i) => `<i style="--p:${Math.min(100, Math.max(0, p + ((i * 37) % 11) - 5))}%"></i>`).join('')}</div>` : ''}
        <b class="num" style="min-width:48px;text-align:right">${d.status === 'completed' ? '100%' : p.toFixed(1) + '%'}</b></div>`}
      ${d.status === 'error' ? `<div class="errbox">${esc(d.error || 'Unknown error')}</div>` : ''}
    </div>`;
  const acts = `
      ${playable(d) ? `<button class="btn primary sm" data-a="play">${ic('playCircle')}Play</button>` : ''}
      ${d.status === 'completed' ? `<button class="btn ${playable(d) ? 'outline' : 'primary'} sm" data-a="open">${ic('play')}Open</button>` : ''}
      ${isAct ? `<button class="btn outline sm" data-a="pause">${ic('pause')}Pause</button>` : ''}
      ${d.status === 'paused' ? `<button class="btn primary sm" data-a="resume">${ic('play')}Resume</button>` : ''}
      ${d.status === 'error' ? `<button class="btn primary sm" data-a="resume">${ic('refresh')}Retry</button>` : ''}
      <button class="btn outline sm" data-a="folder">${ic('folder')}Folder</button>`;
  if (el._main !== main) { $('.d-main', el).innerHTML = main; el._main = main; }
  if (el._acts !== acts) { $('.d-actions', el).innerHTML = acts; el._acts = acts; }
}

function limitOf(d) { return d.limitKB > 0 ? d.limitKB : d.limitKB < 0 || d.stream ? 0 : (S.settings.speedLimitKB || 0); }
function statsHtml(d) {
  const st = [['clock', 'Download time', fmtMs(d.activeMs)]];
  if (d.avgSpeed > 0) st.push(['gauge', 'Average speed', fmtSpeed(d.avgSpeed)]);
  if (d.peakSpeed > 0) st.push(['zap', 'Top speed', fmtSpeed(d.peakSpeed)]);
  if (d.procMs >= 1000) st.push(['layers', d.kind === 'media' ? 'Merging' : 'Processing', fmtMs(d.procMs)]);
  const wall = d.completedAt && d.firstStartAt ? d.completedAt - d.firstStartAt : 0;
  if (d.sessions > 1) st.push(['pause', 'Paused', (d.sessions - 1) + ((d.sessions - 1) === 1 ? ' time' : ' times')]);
  if (wall - d.activeMs - (d.procMs || 0) > 5000) st.push(['calendar', 'Total elapsed', fmtMs(wall)]);
  return `<div class="d-stats">${st.map(([i, k, v]) => `<div>${ic(i)}<span>${k}</span><b class="num">${v}</b></div>`).join('')}</div>`;
}

// ---------------- status bar & banner ----------------
function renderStatus() {
  const all = [...S.downloads.values()];
  const active = all.filter((d) => d.status === 'downloading' || d.status === 'starting' || d.status === 'processing').length;
  const queued = all.filter((d) => d.status === 'queued').length;
  const yt = S.components.find((c) => c.id === 'ytdlp');
  const conn = (S.browsers || []).filter((b) => b.lastSeen).length;
  const html = `
    <span><span class="dot ${active ? 'on' : ''}"></span>${active ? active + ' downloading' : 'Idle'}${queued ? ' · ' + queued + ' queued' : ''}</span>
    <span>${ic('zap', '').replace('class="i ', 'style="width:13px;height:13px;vertical-align:-2px;margin-right:4px" class="i ')}${S.settings.useAria2 ? S.settings.connections + ' connections' + (S.settings.autoBoost ? ' · auto boost' : '') : 'Acceleration off'}</span>
    ${S.settings.schedEnabled ? `<span class="sched" title="Scheduled downloads run during these hours">${ic('clock')}Scheduler ${esc(schedText())}${schedOpen() ? ' · active now' : ''}</span>` : ''}
    <span class="spacer"></span>
    <button class="after ${S.afterDone ? 'on' : ''}" id="sAfter" title="What should happen when all downloads finish?">${ic(S.afterDone ? 'power' : 'moon')}${AFTER_TEXT[S.afterDone] || 'When done: nothing'}</button>
    ${conn ? `<span>${conn} browser${conn === 1 ? '' : 's'} connected</span>` : ''}
    <span>yt-dlp ${esc(yt && yt.version ? yt.version : '—')}</span>
    <span>v${esc(S.version)}</span>`;
  const sb = $('#statusbar');
  if (sb._html === html) return;
  sb.innerHTML = html;
  sb._html = html;
  $('#sAfter').onclick = (e) => afterMenu(e.currentTarget);
}
function renderBanner() {
  const el = $('#banner');
  const u = S.appUpdate || {};
  const key = JSON.stringify(S.components.map((c) => [c.id, c.installed, c.busy, Math.round(c.progress || 0), c.error || ''])) + S.os +
    JSON.stringify([u.available, u.latest, u.state, Math.round(u.progress || 0), u.hasAsset, S.updHidden]);
  if (el._key === key) return;
  el._key = key;
  el.innerHTML = updateBannerHtml() + compBannerHtml();
  const bm = $('#bInstMissing');
  if (bm) bm.onclick = () => api('/api/components/install', { id: 'missing' }).catch((e) => toast(e.message, 'error'));
  const bu = $('#bUpdNow');
  if (bu) bu.onclick = () => installAppUpdate();
  const bn = $('#bUpdNotes');
  if (bn) bn.onclick = () => showReleaseNotes();
  const bl = $('#bUpdLater');
  if (bl) bl.onclick = () => { S.updHidden = u.latest; renderBanner(); };
}
function compBannerHtml() {
  const missing = S.components.filter((c) => !c.installed && (c.id === 'ffmpeg' || c.id === 'deno' || c.id === 'ytdlp'));
  if (!missing.length || S.os !== 'windows' && !missing.some((c) => c.id === 'ytdlp')) return '';
  const busy = missing.filter((c) => c.busy);
  if (busy.length) {
    const avg = busy.reduce((s, c) => s + (c.progress || 0), 0) / busy.length;
    return `<div class="banner">${ic('package')}<div class="txt"><b>Downloading extra components…</b><span>${busy.map((c) => esc(c.name)).join(', ')} — this only happens once.</span></div><div class="bar"><i style="width:${avg}%"></i></div><b class="num">${avg.toFixed(0)}%</b></div>`;
  }
  const err = missing.find((c) => c.error);
  return `<div class="banner">${ic('package')}<div class="txt"><b>${missing.map((c) => esc(c.name)).join(' and ')} ${missing.length === 1 ? 'is' : 'are'} missing</b><span>${err ? esc(err.error) : 'Needed for every YouTube quality and for MP3 conversion. Downloaded once.'}</span></div><button class="btn primary sm" id="bInstMissing">${ic('download')}Install now</button></div>`;
}

// ---------------- app updates ----------------
function updateBannerHtml() {
  const u = S.appUpdate || {};
  if (!u.available || (S.updHidden === u.latest && u.state !== 'installing')) return '';
  const v = esc(u.latest);
  if (u.state === 'installing') {
    return `<div class="banner upd">${ic('refresh')}<div class="txt"><b>Installing PDM ${v}…</b><span>PDM closes and opens again by itself in a few seconds.</span></div><div class="spin"></div></div>`;
  }
  if (u.state === 'downloading') {
    const p = u.progress || 0;
    return `<div class="banner upd">${ic('download')}<div class="txt"><b>Downloading PDM ${v}…</b><span>${u.size ? fmtBytes(u.size) + ' · ' : ''}in the background, you can keep using the app.</span></div><div class="bar"><i style="width:${p}%"></i></div><b class="num">${p.toFixed(0)}%</b></div>`;
  }
  const ready = u.state === 'ready';
  const notes = u.notes ? `<button class="btn ghost sm" id="bUpdNotes">What's new</button>` : '';
  const later = `<button class="btn ghost sm" id="bUpdLater" title="Hide until PDM restarts">Later</button>`;
  if (!u.hasAsset) {
    return `<div class="banner upd">${ic('info')}<div class="txt"><b>PDM ${v} is available</b><span>${u.error ? esc(u.error) : 'This release has no installer attached yet.'}</span></div>${notes}<button class="btn primary sm" id="bUpdNotes">${ic('external')}Open release page</button>${later}</div>`;
  }
  return `<div class="banner upd">${ic('refresh')}<div class="txt"><b>PDM ${v} is ${ready ? 'ready to install' : 'available'}</b><span>${u.error ? esc(u.error) : ready ? 'PDM restarts once; unfinished downloads continue where they stopped.' : 'Click Update to download and install it.'}</span></div>${notes}<button class="btn primary sm" id="bUpdNow">${ic(ready ? 'refresh' : 'download')}${ready ? 'Restart and update' : 'Update'}</button>${later}</div>`;
}
let updInstalling = false;
async function installAppUpdate() {
  if (updInstalling) return;
  const active = [...S.downloads.values()].filter((d) => ACTIVE.has(d.status)).length;
  if (active && !confirm(`${active} download${active === 1 ? ' is' : 's are'} running. ${active === 1 ? 'It' : 'They'} will pause for the update and continue by themselves when PDM opens again. Update now?`)) return;
  updInstalling = true;
  if ((S.appUpdate || {}).state !== 'ready') toast('Downloading the update…', 'info', 2500);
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
    if (!u.available) toast(`PDM is up to date (version ${S.version})`, 'success');
    else if (u.state === 'ready') toast(`PDM ${u.latest} is ready to install`, 'success', 6000, { label: 'Restart and update', run: installAppUpdate });
    else toast(`PDM ${u.latest} is available${u.hasAsset ? ', downloading…' : ''}`, 'info');
    renderBanner();
  } catch (e) { toast(e.message, 'error', 6000); }
  if (btn) btn.disabled = false;
}
function showReleaseNotes() {
  const u = S.appUpdate || {};
  if (!u.notes) { api('/api/open-url', { url: u.pageUrl }).catch(() => {}); return; }
  const ov = modal(`<div class="modal-head"><h3>What's new in PDM ${esc(u.latest)}</h3>${u.published ? `<span class="cell-muted" style="font-size:12.5px">${esc(fmtDate(u.published))}</span>` : ''}</div>
    <div class="modal-body"><div class="rel-notes">${esc(u.notes)}</div></div>
    <div class="modal-foot"><button class="btn ghost" data-page>${ic('external')}On GitHub</button><span style="flex:1"></span><button class="btn outline" data-x>Close</button>${u.available && u.hasAsset ? `<button class="btn primary" data-ok>${ic('refresh')}${u.state === 'ready' ? 'Restart and update' : 'Update'}</button>` : ''}</div>`);
  $('.modal', ov).style.width = '560px';
  $('[data-x]', ov).onclick = () => ov.close();
  $('[data-page]', ov).onclick = () => api('/api/open-url', { url: u.pageUrl }).catch((e) => toast(e.message, 'error'));
  const ok = $('[data-ok]', ov);
  if (ok) ok.onclick = () => { ov.close(); installAppUpdate(); };
}
function updateCardHtml() {
  const u = S.appUpdate || {};
  let line;
  if (u.checking) line = 'Checking…';
  else if (u.available) line = u.state === 'ready' ? `<b style="color:var(--accent)">PDM ${esc(u.latest)} is ready to install</b>` : u.state === 'downloading' ? `Downloading PDM ${esc(u.latest)}… ${Math.round(u.progress || 0)}%` : `<b style="color:var(--accent)">PDM ${esc(u.latest)} is available</b>`;
  else if (u.lastCheck) line = `You have the latest version · checked ${esc(ago(u.lastCheck))}`;
  else line = 'Not checked yet';
  const err = u.error ? `<div class="d" style="color:var(--bad);margin-top:4px">${esc(u.error)}</div>` : '';
  const btns = u.available && u.hasAsset
    ? `${u.notes ? `<button class="btn ghost sm" data-u="notes">What's new</button>` : ''}<button class="btn primary sm" data-u="install" ${u.state === 'downloading' || u.state === 'installing' ? 'disabled' : ''}>${ic('refresh')}${u.state === 'ready' ? 'Restart and update' : 'Update'}</button>`
    : `<button class="btn outline sm" data-u="check" ${u.checking ? 'disabled' : ''}>${ic('refresh')}Check for updates</button>`;
  return `<div class="upd-card"><div class="t"><b>Updates</b><span>${line}</span>${err}</div><div class="b">${btns}</div></div>`;
}

// ---------------- delete confirm ----------------
function modal(html, cls = '') {
  const ov = document.createElement('div');
  ov.className = 'overlay';
  ov.innerHTML = `<div class="modal ${cls}">${html}</div>`;
  document.body.appendChild(ov);
  ov.addEventListener('mousedown', (e) => { if (e.target === ov) ov.dataset.down = '1'; });
  ov.addEventListener('mouseup', (e) => { if (e.target === ov && ov.dataset.down) close(); ov.dataset.down = ''; });
  function close() { ov.remove(); if (ov.onclose) ov.onclose(); }
  ov.close = close;
  return ov;
}
function topModal() { const all = document.querySelectorAll('.overlay'); return all[all.length - 1]; }

function confirmDelete(ids, withFile = false) {
  if (!ids.length) return;
  const n = ids.length;
  const name = n === 1 ? '“' + esc((S.downloads.get(ids[0]) || {}).title || '') + '”' : n + ' downloads';
  const ov = modal(`<div class="modal-head"><h3>Delete?</h3></div>
    <div class="modal-body"><p style="margin:0 0 14px;line-height:1.5">${name} will be removed from the list.</p>
    <label class="check"><input type="checkbox" id="delFile" ${withFile ? 'checked' : ''}> Also delete the downloaded files from this computer</label></div>
    <div class="modal-foot"><button class="btn outline" data-x>Cancel</button><button class="btn danger" data-ok>${ic('trash')}Delete</button></div>`);
  ov.style.zIndex = 60;
  $('.modal', ov).style.width = '440px';
  $('[data-x]', ov).onclick = () => ov.close();
  $('[data-ok]', ov).onclick = () => { act(ids, $('#delFile', ov).checked ? 'deleteFile' : 'delete'); ov.close(); };
  $('[data-ok]', ov).focus();
}

// ---------------- add dialog ----------------
let addOv = null;
function openAdd(prefill = {}) {
  if (addOv && document.body.contains(addOv)) {
    if (prefill.url || prefill.analysis) { addOv.ctl.setUrl(prefill.url || '', prefill); }
    return;
  }
  const st = { url: '', mediaUrl: '', referer: '', cookieId: '', userAgent: '', fromBrowser: '', a: null, mode: S.settings.defaultMode || 'video', quality: 'best', playlist: false, dir: S.settings.downloadDir, fileName: '', loading: false, err: '', triedMedia: false, req: 0, segmented: true, subs: false, sched: false,
    sel: new Set(), watch: '', playFile: -1, ctrl: null, since: 0 };
  const ov = modal(`<div class="modal-head"><h3>New download</h3><button class="btn icon" data-x>${ic('x')}</button></div>
    <div class="modal-body">
      <div class="field">${ic('link')}<input id="aUrl" placeholder="Paste a video, file, FTP or magnet link" spellcheck="false">
        <button class="btn sm outline" id="aPaste">${ic('clipboard')}Paste</button>
        <button class="btn sm outline" id="aTorFile" title="Choose a .torrent file">${ic('magnet')}.torrent</button><input type="file" id="aTorInput" accept=".torrent,application/x-bittorrent" hidden></div>
      <div id="aBody"></div>
    </div>
    <div class="modal-foot"><button class="btn outline hidden" id="aBrowser" title="Let the browser download this file">${ic('globe')}Leave to browser</button><span class="spacer"></span><button class="btn outline" data-x>Cancel</button><button class="btn outline" id="aLater" disabled>Download later</button><button class="btn primary" id="aGo" disabled>${ic('download')}Download now</button></div>`);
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
    if (el && st.loading) el.textContent = Math.round((Date.now() - st.since) / 1000) + ' s';
  }, 1000);
  $('#aBrowser', ov).onclick = async () => {
    try { await api('/api/leave-to-browser', { url: st.url }); ov.close(); toast('Opened in the browser', 'info', 2200); } catch (e) { toast(e.message, 'error'); }
  };
  ov.querySelectorAll('[data-x]').forEach((b) => (b.onclick = () => ov.close()));
  const inp = $('#aUrl', ov);
  let timer = null;
  inp.addEventListener('input', () => {
    clearTimeout(timer);
    if (isUrl(inp.value)) timer = setTimeout(() => analyze(), 350);
  });
  inp.addEventListener('keydown', (e) => { if (e.key === 'Enter') { clearTimeout(timer); analyze(); } });
  $('#aPaste', ov).onclick = async () => {
    try { const t = (await navigator.clipboard.readText()).trim(); if (t) { inp.value = t; analyze(); } } catch (_) { toast('Could not read the clipboard', 'error'); }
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
    if (f.size > 20 * 1024 * 1024) { st.err = 'This file is too large to be a .torrent.'; draw(); return; }
    const my = newRequest();
    st.loading = true; st.err = ''; st.a = null; inp.value = f.name; draw();
    try {
      const data = await new Promise((res, rej) => { const r = new FileReader(); r.onload = () => res(r.result); r.onerror = rej; r.readAsDataURL(f); });
      const a = await api('/api/torrent/upload', { name: f.name, data }, st.ctrl.signal);
      if (my !== st.req) return;
      inp.value = a.url || f.name;
      setTorrent(a);
    } catch (e) { if (my === st.req) st.err = e.message || 'The file could not be read'; }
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
    if (!isUrl(url)) { st.err = 'Enter a valid link (it must start with http://, https:// or ftp://).'; st.a = null; draw(); return; }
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
      return `<div class="qgrid"><button class="q on"><b>MP3 · Best audio</b><span>${a.audioSize ? '~' + fmtBytes(a.audioSize) : 'Size unknown'}</span></button></div>`;
    }
    const qs = [{ id: 'best', label: 'Best', size: a.qualities && a.qualities[0] ? a.qualities[0].size : 0 }, ...(a.qualities || [])];
    return `<div class="qgrid">${qs.map((q) => `<button class="q ${st.quality === q.id ? 'on' : ''}" data-q="${q.id}">
      <b>${esc(q.label)}${q.badge ? `<span class="badge">${esc(q.badge)}</span>` : ''}</b><span>${q.size ? '~' + fmtBytes(q.size) : (q.id === 'best' ? 'Automatic' : '—')}</span></button>`).join('')}</div>`;
  }

  function segRow() {
    const yt = isYouTube(st.url);
    const n = S.settings.connections || 8;
    const hint = yt
      ? 'Off by default, because YouTube can slow down multiple connections.'
      : (st.segmented ? `Downloads over ${n} connections at once${S.settings.autoBoost && (!st.a || st.a.kind === 'file') ? ', adding more while it gets faster' : ''}.` : 'Downloads over a single connection (more stable with some servers).');
    return `<label class="opt" style="cursor:pointer;margin-top:10px;padding:10px 12px;border:1px solid var(--border);border-radius:10px;background:var(--panel-2)">
      <div class="t"><b>${ic('zap').replace('class="i ', 'style="width:15px;height:15px;vertical-align:-3px;margin-right:5px;color:var(--accent)" class="i ')}Multi-connection download${st.segmented ? ` <span class="chip blue">${n} connections</span>` : ''}</b><span>${hint}</span></div>
      <span class="switch"><input type="checkbox" id="aSeg" ${st.segmented ? 'checked' : ''}><span></span></span></label>`;
  }

  function draw() {
    const body = $('#aBody', ov);
    $('#aBrowser', ov).classList.toggle('hidden', !st.fromBrowser || !st.a || st.a.kind !== 'file');
    const go = $('#aGo', ov), later = $('#aLater', ov);
    go.disabled = later.disabled = !st.a || st.loading;
    $('#aLater', ov).classList.toggle('hidden', !!(st.a && st.a.kind === 'torrent' && st.watch));
    if (st.loading) {
      const tor = isTorrentUrl(inp.value) || /\.torrent$/i.test(inp.value);
      body.innerHTML = `<div class="info-card"><div class="thumbwrap skel"></div><div><div class="skel" style="height:18px;width:85%"></div><div class="skel" style="height:14px;width:45%;margin-top:10px"></div><div class="loading" style="padding:16px 0 0"><div class="spin"></div>${tor ? 'Getting torrent information… With magnet links this can take a minute or two while peers are found.' : 'Analysing the link…'} <span class="num cell-muted" id="aElapsed"></span></div></div></div>`;
      return;
    }
    if (st.err) {
      body.innerHTML = `<div class="note err">${ic('alert')}<div>${esc(st.err)}<div style="margin-top:8px"><button class="btn sm outline" id="aRetry">${ic('refresh')}Try again</button></div></div></div>`;
      $('#aRetry', ov).onclick = () => analyze();
      return;
    }
    const a = st.a;
    if (!a) {
      body.innerHTML = `<div class="note">${ic('info')}<div>Paste a link and the video details appear automatically. YouTube, Instagram, TikTok, X, Facebook, Vimeo and 1000+ other sites are supported. Direct file links (zip, exe, pdf…) and <b>FTP</b> links download fast over many connections. You can also paste a <b>magnet</b> link or drop a <b>.torrent</b> file here.</div></div>`;
      return;
    }
    if (a.kind === 'torrent') { drawTorrent(a, body); return; }
    const isFile = a.kind === 'file';
    const isPl = a.kind === 'playlist';
    const thumb = a.thumbnail ? `<img src="${esc(a.thumbnail)}" referrerpolicy="no-referrer" onerror="this.remove()">` : ic(isFile ? 'file' : isPl ? 'layers' : 'video');
    body.innerHTML = `
      <div class="info-card">
        <div class="thumbwrap">${thumb}${a.duration ? `<span class="dur">${fmtDur(a.duration)}</span>` : ''}${isPl ? `<span class="dur">${a.count} videos</span>` : ''}</div>
        <div style="min-width:0">
          <div class="t">${esc(a.title || a.fileName || st.url)}</div>
          <div class="meta">${st.fromBrowser && isFile ? `<span class="chip blue">${esc(st.fromBrowser)} download</span>` : ''}<span class="chip">${esc(a.site || '')}</span>${a.uploader ? esc(a.uploader) : ''}${isFile && a.size ? ' · ' + fmtBytes(a.size) : ''}${a.isLive ? ' · <b style="color:var(--bad)">LIVE</b>' : ''}</div>
          ${!isFile ? `<div style="margin-top:12px" class="seg"><button data-m="video" class="${st.mode === 'video' ? 'on' : ''}">${ic('video')}Video</button><button data-m="audio" class="${st.mode === 'audio' ? 'on' : ''}">${ic('music')}Audio only (MP3)</button></div>` : ''}
        </div>
      </div>
      ${a.inPlaylist ? `<label class="check note" style="cursor:pointer">${'<input type="checkbox" id="aPl">'}<div><b style="color:var(--text)">This video is part of a playlist.</b> Tick to download the whole playlist.</div></label>` : ''}
      ${isPl ? `<div class="lbl">Videos in the playlist</div><div class="pl-list">${(a.entries || []).map((t, i) => `<div><b>${i + 1}.</b>${esc(t)}</div>`).join('')}</div>` : ''}
      ${!isFile ? `<div class="lbl">${st.mode === 'audio' ? 'Audio quality' : 'Video quality'}</div>${qualityHtml(a)}` : ''}
      ${segRow()}
      ${!isFile && st.mode === 'video' ? `<label class="opt" style="cursor:pointer;margin-top:8px;padding:10px 12px;border:1px solid var(--border);border-radius:10px;background:var(--panel-2)">
        <div class="t"><b>${ic('cc').replace('class="i ', 'style="width:15px;height:15px;vertical-align:-3px;margin-right:5px;color:var(--accent)" class="i ')}Download subtitles too</b><span>If there are ${esc(langNames(S.settings.subLangs))} subtitles, they are embedded in the video and also saved next to it as .srt files.</span></div>
        <span class="switch"><input type="checkbox" id="aSubs" ${st.subs ? 'checked' : ''}><span></span></span></label>` : ''}
      ${S.settings.schedEnabled ? `<label class="opt" style="cursor:pointer;margin-top:8px;padding:10px 12px;border:1px solid var(--border);border-radius:10px;background:var(--panel-2)">
        <div class="t"><b>${ic('clock').replace('class="i ', 'style="width:15px;height:15px;vertical-align:-3px;margin-right:5px;color:var(--accent)" class="i ')}Leave to the scheduler</b><span>${schedOpen() ? 'The scheduler is active now, so it starts at once and pauses at ' + esc(schedText().split('–')[1] || '') + '.' : 'Downloads between ' + esc(schedText()) + '.'}</span></div>
        <span class="switch"><input type="checkbox" id="aSched" ${st.sched ? 'checked' : ''}><span></span></span></label>` : ''}
      ${!isPl ? `<div class="lbl">File name</div><div class="field"><input id="aName" value="${esc(st.fileName)}" spellcheck="false">${!isFile ? `<span class="chip">${st.mode === 'audio' ? '.mp3' : '.mp4'}</span>` : ''}</div>` : ''}
      <div class="lbl">Save to</div>
      <div class="path"><div class="p" title="${esc(st.dir)}">${esc(st.dir)}</div><button class="btn outline sm" id="aDir">${ic('folder')}Change</button></div>`;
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
    if (st.a && st.a.kind === 'torrent' && st.watch) return ic('playCircle') + (st.watch === 'watch' ? 'Watch' : 'Watch and download');
    return st.sched && !schedOpen() ? ic('clock') + 'Schedule' : ic('download') + 'Download now';
  }

  function drawTorrent(a, body) {
    const files = a.files || [];
    const vids = files.filter((f) => f.video).sort((x, y) => y.size - x.size);
    const selSize = files.filter((f) => st.sel.has(f.index)).reduce((n, f) => n + f.size, 0);
    const watchOnly = st.watch === 'watch';
    const fileIcon = (f) => ic(f.video ? 'video' : f.sub ? 'cc' : 'file');
    const choice = (id, icon, title, desc) => `<button class="tchoice ${st.watch === id ? 'on' : ''}" data-w="${id}">${ic(icon)}<b>${title}</b><span>${desc}</span></button>`;
    body.innerHTML = `
      <div class="info-card">
        <div class="thumbwrap">${ic('magnet')}</div>
        <div style="min-width:0">
          <div class="t">${esc(a.title || 'Torrent')}</div>
          <div class="meta"><span class="chip blue">Torrent</span>${fmtBytes(a.size)} · ${files.length} file${files.length === 1 ? '' : 's'}${vids.length ? ` · ${vids.length} video${vids.length === 1 ? '' : 's'}` : ''}</div>
          <div class="cell-muted" style="font-size:12px;margin-top:8px">${ic('shield').replace('class="i ', 'style="width:13px;height:13px;vertical-align:-2px" class="i ')} Download only: nothing is ever shared (no uploading).</div>
        </div>
      </div>
      ${vids.length ? `<div class="lbl">What would you like to do?</div>
        <div class="tchoices">
          ${choice('watch', 'playCircle', 'Just watch', 'Downloads while you watch and is deleted when the player closes.')}
          ${choice('both', 'video', 'Watch and download', 'Start watching now and keep the file on your computer.')}
          ${choice('', 'download', 'Just download', 'Download normally and open it whenever you like.')}
        </div>
        ${st.watch && vids.length > 1 ? `<div class="lbl">Video to watch</div><select class="inp" id="aPlay" style="width:100%">${vids.map((f) => `<option value="${f.index}" ${f.index === st.playFile ? 'selected' : ''}>${esc(f.path)} (${fmtBytes(f.size)})</option>`).join('')}</select>` : ''}` : ''}
      ${watchOnly ? `<div class="note" style="margin-top:12px">${ic('info')}<div>Only the chosen video (and its subtitles) is downloaded, temporarily. The parts at your playback position come first.</div></div>` : `
      <div class="lbl" style="display:flex;align-items:center;gap:10px">Files <span class="cell-muted" style="text-transform:none;letter-spacing:0;font-weight:500">${st.sel.size} selected · ${fmtBytes(selSize)}</span><span class="spacer"></span>
        <button class="link-btn" id="aAll">All</button><button class="link-btn" id="aNone">None</button>${vids.length ? '<button class="link-btn" id="aVids">Videos only</button>' : ''}</div>
      <div class="tfiles">${files.map((f) => `<label class="tfile ${f.video ? 'vid' : ''}"><input type="checkbox" data-f="${f.index}" ${st.sel.has(f.index) ? 'checked' : ''}>${fileIcon(f)}<span class="p" title="${esc(f.path)}">${esc(f.path)}</span><span class="s num">${fmtBytes(f.size)}</span></label>`).join('')}</div>
      ${S.settings.schedEnabled && !st.watch ? `<label class="opt" style="cursor:pointer;margin-top:8px;padding:10px 12px;border:1px solid var(--border);border-radius:10px;background:var(--panel-2)">
        <div class="t"><b>${ic('clock').replace('class="i ', 'style="width:15px;height:15px;vertical-align:-3px;margin-right:5px;color:var(--accent)" class="i ')}Leave to the scheduler</b><span>Downloads between ${esc(schedText())}.</span></div>
        <span class="switch"><input type="checkbox" id="aSched" ${st.sched ? 'checked' : ''}><span></span></span></label>` : ''}
      <div class="lbl">Save to</div>
      <div class="path"><div class="p" title="${esc(st.dir)}">${esc(st.dir)}</div><button class="btn outline sm" id="aDir">${ic('folder')}Change</button></div>`}`;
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
    if (st.watch && st.playFile < 0) { toast('There is no video to watch', 'error'); return; }
    try {
      const d = await api('/api/add', {
        kind: 'torrent', torrentId: a.torrentId, files: st.watch === 'watch' ? [st.playFile] : [...st.sel], watch: st.watch,
        playFile: st.watch ? st.playFile : -1, dir: st.dir, paused: !st.watch && paused, title: a.title || '',
        scheduled: !st.watch && !!(S.settings.schedEnabled && st.sched),
      });
      ov.close();
      S.filter = 'all';
      if (st.watch) openPlayer(d, st.playFile);
      else toast(paused ? 'Added to the list' : 'Torrent download started', 'success', 2200);
    } catch (e) {
      if (e.message && /already/i.test(e.message)) toast('This torrent is already in the list', 'info'); else toast(e.message, 'error');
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
        segmented: st.segmented, userAgent: st.userAgent,
        subs: !isFile && st.mode === 'video' && st.subs, scheduled: !!(S.settings.schedEnabled && st.sched),
      });
      ov.close();
      S.filter = 'all';
      const later = S.settings.schedEnabled && st.sched && !schedOpen();
      toast(paused ? 'Added to the list' : later ? 'Scheduled: ' + schedText() : 'Download started', 'success', 2200);
    } catch (e) { toast(e.message, 'error'); }
  }

  const BROWSER_NAMES = { chrome: 'Chrome', edge: 'Edge', brave: 'Brave', opera: 'Opera', operagx: 'Opera GX', vivaldi: 'Vivaldi', yandex: 'Yandex' };
  ov.ctl = {
    setUrl(url, pf = {}) {
      if (pf.analysis) { newRequest(); st.loading = false; inp.value = pf.analysis.url || ''; setTorrent(pf.analysis); draw(); return; }
      inp.value = url; st.mediaUrl = pf.mediaUrl || ''; st.referer = pf.referer || ''; st.cookieId = pf.cookieId || ''; st.triedMedia = false; st.playlist = false;
      st.userAgent = pf.userAgent || '';
      st.fromBrowser = pf.file ? (BROWSER_NAMES[pf.browser] || 'Browser') : '';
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
      navigator.clipboard.readText().then((t) => { t = (t || '').trim(); if (isUrl(t) && !inp.value) { inp.value = t; analyze(); } }).catch(() => {});
    }
  }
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
  document.querySelectorAll('.menu-pop').forEach((m) => m.remove());
  const m = document.createElement('div');
  m.className = 'menu-pop';
  m.innerHTML = '<div class="side-title" style="padding:6px 10px 4px">Which video?</div>' + vids.map((f) => `<button data-i="${f.index}" title="${esc(f.path)}">${ic('playCircle')}<span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;max-width:360px">${esc(f.path.split('/').pop())}</span><span class="cell-muted num" style="margin-left:auto;padding-left:12px">${fmtBytes(f.size)}</span></button>`).join('');
  document.body.appendChild(m);
  const r = anchor ? anchor.getBoundingClientRect() : { left: innerWidth / 2 - 150, bottom: innerHeight / 2 }, mr = m.getBoundingClientRect();
  m.style.left = Math.max(8, Math.min(r.left, innerWidth - mr.width - 8)) + 'px';
  m.style.top = Math.max(8, Math.min(r.bottom + 6, innerHeight - mr.height - 8)) + 'px';
  const close = () => { m.remove(); document.removeEventListener('mousedown', out, true); };
  const out = (e) => { if (!m.contains(e.target)) close(); };
  setTimeout(() => document.addEventListener('mousedown', out, true), 0);
  m.onclick = (e) => { const b = e.target.closest('[data-i]'); if (!b) return; close(); go(vids.find((f) => f.index === +b.dataset.i)); };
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
      <button class="btn sm ghost" id="plExt" title="Open in an installed player such as VLC or PotPlayer">${ic('external')}External player</button>
      <button class="btn icon ghost" id="plClose" title="Close (Esc)">${ic('x')}</button></div>
    <div class="pl-stage" id="plStage">
      <video id="plVideo" playsinline preload="auto"></video>
      <div class="pl-wait" id="plWait"><div class="spin"></div><div id="plWaitText">Preparing…</div></div>
      <div class="pl-err hidden" id="plErr"></div>
      <div class="pl-bar" id="plBar">
        <div class="pl-seek" id="plSeek"><div class="pl-buf" id="plBuf"></div><div class="pl-fill" id="plFill"></div><div class="pl-knob" id="plKnob"></div><div class="pl-tip num" id="plTip"></div></div>
        <div class="pl-ctrls">
          <button class="pl-b" id="plPlay" title="Play / Pause (Space)">${ic('play')}</button>
          <button class="pl-b" id="plBack" title="Back 10 s (←)">${ic('back10')}</button>
          <button class="pl-b" id="plFwd" title="Forward 10 s (→)">${ic('fwd10')}</button>
          <button class="pl-b" id="plMute" title="Mute (M)">${ic('volume')}</button>
          <input type="range" class="pl-vol" id="plVol" min="0" max="1" step="0.02">
          <span class="pl-time num" id="plTime">0:00 / 0:00</span>
          <span class="spacer"></span>
          <select class="pl-sel hidden" id="plAudio" title="Audio language"></select>
          <select class="pl-sel hidden" id="plSubs" title="Subtitles"></select>
          <button class="pl-b" id="plFs" title="Full screen (F)">${ic('expand')}</button>
        </div>
      </div>
    </div>`, 'player');
  ov.classList.add('player-ov');
  const v = $('#plVideo', ov), stage = $('#plStage', ov);
  const P = { info: null, mode: 'direct', offset: 0, audio: 0, sub: -1, tried: new Set(), closed: false, dur: 0, seeking: false };
  v.volume = PLAYER_PREF.volume != null ? PLAYER_PREF.volume : 1;
  v.muted = !!PLAYER_PREF.muted;
  $('#plVol', ov).value = v.volume;

  const waitMsg = (t) => { $('#plWait', ov).classList.toggle('hidden', !t); if (t) $('#plWaitText', ov).textContent = t; };
  const showErr = (msg) => {
    waitMsg('');
    const e = $('#plErr', ov);
    e.classList.remove('hidden');
    e.innerHTML = `${ic('alert')}<div>${esc(msg)}</div><button class="btn outline sm" id="plErrExt">${ic('external')}Open in an external player</button>`;
    $('#plErrExt', ov).onclick = openExternal;
  };
  const cur = () => (P.mode === 'direct' ? 0 : P.offset) + (v.currentTime || 0);
  const total = () => P.dur || (P.mode === 'direct' && isFinite(v.duration) ? v.duration : 0);
  const fmtT = (t) => { t = Math.max(0, Math.floor(t || 0)); const h = Math.floor(t / 3600), m = Math.floor(t / 60) % 60, s = t % 60; return (h ? h + ':' + String(m).padStart(2, '0') : m) + ':' + String(s).padStart(2, '0'); };

  function srcFor(t) {
    if (P.mode === 'direct') return `/api/stream/${d.id}/${fileIndex}`;
    const a = P.info && P.info.audio[P.audio];
    const q = new URLSearchParams({ t: t.toFixed(2), mode: P.mode, a: a ? a.index : 0, ac: a ? a.codec : '', v: P.info ? P.info.video : '', enc: (P.info && P.info.encoder) || '' });
    return `/api/play/${d.id}/${fileIndex}?${q}`;
  }
  function setSubs() {
    [...v.querySelectorAll('track')].forEach((t) => t.remove());
    if (P.sub < 0) return;
    const t = document.createElement('track');
    t.kind = 'subtitles'; t.srclang = 'en'; t.label = 'Subtitles'; t.default = true;
    t.src = `/api/subs/${d.id}/${P.sub}?offset=${P.mode === 'direct' ? 0 : P.offset}`;
    v.appendChild(t);
    t.addEventListener('load', () => { t.track.mode = 'showing'; placeCues(); });
    setTimeout(() => { if (t.track) t.track.mode = 'showing'; }, 50);
  }
  function load(t, play = true) {
    $('#plErr', ov).classList.add('hidden');
    waitMsg(d.kind === 'torrent' ? 'Downloading pieces…' : 'Loading…');
    if (P.mode === 'direct') {
      if (!v.src.endsWith(srcFor(0))) v.src = srcFor(0);
      if (t) v.currentTime = t;
    } else {
      P.offset = t || 0;
      v.src = srcFor(P.offset);
    }
    setSubs();
    if (play) v.play().catch(() => {});
    paint();
  }
  function seek(t) {
    const T = Math.max(0, Math.min(t, (total() || t + 1) - 0.5));
    if (P.mode === 'direct') { v.currentTime = T; paint(); return; }
    load(T);
  }
  function fallback() {
    // the engine couldn't play this: try the next, heavier way
    const order = ['direct', 'remux', 'transcode'];
    const i = order.indexOf(P.mode);
    P.tried.add(P.mode);
    if (i < order.length - 1 && P.info && !(P.info.note || '').includes('FFmpeg is not installed')) {
      const t = cur();
      P.mode = order[i + 1];
      if (P.mode === 'transcode' && !P.info.encoder) P.info.encoder = 'libx264';
      load(t);
      return;
    }
    showErr('This video could not be played inside PDM. You can open it in an external player such as VLC.');
  }
  async function openExternal() {
    try { await api('/api/open-player', { id: d.id, file: fileIndex }); v.pause(); toast('Opened in the external player', 'success', 2500); } catch (e) { toast(e.message, 'error', 7000); }
  }

  // ----- controls -----
  function paint() {
    const T = total(), c = cur();
    $('#plTime', ov).textContent = `${fmtT(c)} / ${T ? fmtT(T) : '--:--'}`;
    const pct = T ? Math.min(100, (c / T) * 100) : 0;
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
      $('#plStats', ov).textContent = `%${(live.progress || 0).toFixed(1)} · ${live.speed ? fmtSpeed(live.speed) : '—'} · ${live.connections || 0} peers`;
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
    $('#plFs', ov).title = on ? 'Exit full screen (F / Esc)' : 'Full screen (F)';
  };
  document.addEventListener('fullscreenchange', fsIcon);
  $('#plExt', ov).onclick = openExternal;
  $('#plAudio', ov).onchange = (e) => {
    P.audio = +e.target.value;
    const t = cur();
    if (P.mode === 'direct' && P.audio !== 0) P.mode = 'remux'; // the engine can only play the first track itself
    load(t);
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
  v.addEventListener('waiting', () => waitMsg(d.kind === 'torrent' ? 'Downloading pieces…' : 'Loading…'));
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
    waitMsg(d.kind === 'torrent' ? 'Downloading the first parts of the video… (this can take a few seconds, depending on the peers)' : 'Preparing…');
    try {
      const info = await api(`/api/probe/${d.id}/${fileIndex}${hevcSupported() ? '?hevc=1' : ''}`);
      if (P.closed) return;
      P.info = info; P.mode = info.mode || 'direct'; P.dur = info.duration || 0;
      if (info.audio && info.audio.length > 1) {
        const a = $('#plAudio', ov);
        a.innerHTML = info.audio.map((t, i) => `<option value="${i}">${esc(t.label)}</option>`).join('');
        a.classList.remove('hidden');
      }
      if (info.subs && info.subs.length) {
        const sEl = $('#plSubs', ov);
        sEl.innerHTML = '<option value="-1">No subtitles</option>' + info.subs.map((t) => `<option value="${t.index}">${esc(t.label)}</option>`).join('');
        sEl.classList.remove('hidden');
        const want = (S.settings.subLangs || 'en').split(',').map((c) => LANG_NAMES[c.trim()]).filter(Boolean);
        const tr = want.map((n) => info.subs.find((t) => t.label.startsWith(n))).find(Boolean) || info.subs[0];
        P.sub = tr.index; sEl.value = String(tr.index);
      }
      if (info.note) toast(info.note, 'info', 6000);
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
  edge: { dev: '<b>Developer mode</b> at the bottom of the left menu', load: '<b>Load unpacked</b>' },
  opera: { dev: '<b>Developer mode</b> at the top right', load: '<b>Load unpacked</b>' },
  operagx: { dev: '<b>Developer mode</b> at the top right', load: '<b>Load unpacked</b>' },
  default: { dev: '<b>Developer mode</b> at the top right', load: '<b>Load unpacked</b> at the top left' },
};
let prefsOv = null;
function openPrefs(tab = 'general') {
  if (prefsOv && document.body.contains(prefsOv)) { prefsOv.ctl.show(tab); return; }
  const tabs = [
    ['general', 'sliders', 'General'], ['look', 'palette', 'Appearance'], ['speed', 'zap', 'Speed'], ['sched', 'clock', 'Scheduler'],
    ['ext', 'puzzle', 'Browser extensions'], ['comp', 'package', 'Components'], ['about', 'info', 'About'],
  ];
  const ov = modal(`<nav class="prefs-nav"><h3>Preferences</h3>${tabs.map((t) => `<div class="cat" data-t="${t[0]}">${ic(t[1])}<span>${t[2]}</span></div>`).join('')}</nav>
    <div class="prefs-main"><div class="modal-body" id="pBody"></div><div class="modal-foot"><span class="cell-muted" style="font-size:12px;margin-right:auto">Changes are saved automatically.</span><button class="btn primary" data-x>Done</button></div></div>`, 'prefs');
  prefsOv = ov;
  $('[data-x]', ov).onclick = () => ov.close();
  let cur = tab;
  let guide = null;
  ov.querySelectorAll('[data-t]').forEach((el) => (el.onclick = () => show(el.dataset.t)));

  let saveT = null;
  function save(patch) {
    Object.assign(S.settings, patch);
    clearTimeout(saveT);
    saveT = setTimeout(() => api('/api/settings', S.settings).then((s) => { S.settings = s; applyTheme(); render(); }).catch((e) => toast(e.message, 'error')), 250);
  }
  function opt(title, desc, control) { return `<div class="opt"><div class="t"><b>${title}</b>${desc ? `<span>${desc}</span>` : ''}</div>${control}</div>`; }
  function sw(key) { return `<label class="switch"><input type="checkbox" data-k="${key}" ${S.settings[key] ? 'checked' : ''}><span></span></label>`; }
  function bindSwitches(root) {
    root.querySelectorAll('input[data-k]').forEach((el) => (el.onchange = () => save({ [el.dataset.k]: el.checked })));
  }

  function show(t) {
    cur = t;
    ov.querySelectorAll('[data-t]').forEach((el) => el.classList.toggle('active', el.dataset.t === t));
    const b = $('#pBody', ov);
    const s = S.settings;
    if (t === 'general') {
      b.innerHTML = `<h4>General</h4><p class="sub">Where downloads are saved and how the app behaves.</p>
        <div class="lbl" style="margin-top:0">Default download folder</div>
        <div class="path" style="margin-bottom:6px"><div class="p" title="${esc(s.downloadDir)}">${esc(s.downloadDir)}</div><button class="btn outline sm" id="pDir">${ic('folder')}Change</button></div>
        ${opt('Sort into subfolders by type', 'Video, Music, Archives, Programs… folders are created automatically.', sw('subfolderByType'))}
        ${opt('Maximum simultaneous downloads', 'The rest wait in the queue.', `<div class="stepper"><button data-st="-1">−</button><span class="num" id="pMax">${s.maxConcurrent}</span><button data-st="1">+</button></div>`)}
        ${opt('Show a notification when a download finishes', 'A small notification appears at the bottom right of the screen.', sw('notify'))}
        ${opt('Keep running in the system tray when closed', 'Downloads continue after you close the window; open it again from the icon next to the clock.', sw('closeToTray'))}
        ${opt('Start with Windows', 'Starts quietly in the tray, ready for videos sent by the extension.', sw('startWithWindows'))}
        ${opt('Open magnet links and .torrent files with PDM', 'Clicking a magnet link or double-clicking a .torrent file opens PDM. Torrents are only downloaded, never shared.', sw('torrentHandler'))}
        ${opt('Catch copied links', 'When you copy a video or file link, a “Download this?” notification appears in the corner. Ordinary page links are ignored.', sw('clipboardWatch'))}
        ${opt('Subtitle languages', 'Used when “Download subtitles too” is on in the New download window. Separate with commas (en, tr, de…).', `<input class="inp" id="pSubs" value="${esc(s.subLangs || 'en')}" style="width:150px" spellcheck="false">`)}`;
      bindSwitches(b);
      $('#pDir', ov).onclick = async () => {
        try { const r = await api('/api/pick-folder', { start: s.downloadDir }); if (r.path) { save({ downloadDir: r.path }); setTimeout(() => show('general'), 300); } } catch (e) { toast(e.message, 'error'); }
      };
      b.querySelectorAll('[data-st]').forEach((x) => (x.onclick = () => { const v = Math.max(1, Math.min(10, (S.settings.maxConcurrent || 3) + +x.dataset.st)); save({ maxConcurrent: v }); $('#pMax', ov).textContent = v; }));
      $('#pSubs', ov).onchange = (e) => save({ subLangs: e.target.value });
    }
    if (t === 'look') {
      const pal = s.palette || 'blue';
      const custom = /^#[0-9a-f]{6}$/i.test(s.accentColor || '') ? s.accentColor : '#3b82f6';
      b.innerHTML = `<h4>Appearance</h4><p class="sub">Choose the app's colours. The download button of the browser extension uses the same colour.</p>
        ${opt('Theme', '', `<div class="seg"><button data-th="dark" class="${s.theme !== 'light' ? 'on' : ''}">Dark</button><button data-th="light" class="${s.theme === 'light' ? 'on' : ''}">Light</button></div>`)}
        <div class="lbl">Colour palette</div>
        <div class="swatches">${S.palettes.map((p) => `<button class="swatch ${pal === p.id ? 'on' : ''}" data-pal="${p.id}" title="${p.id === 'blue' ? 'Default theme' : ''}"><i style="background:linear-gradient(135deg,${p.accent},${p.accent2})"></i><span>${esc(p.name)}</span></button>`).join('')}
          <label class="swatch ${pal === 'custom' ? 'on' : ''}" data-pal="custom" title="Pick your own colour"><i style="background:linear-gradient(135deg,${custom},${shiftHue(custom, 32)})"></i><span>My own colour…</span><input type="color" id="pColor" value="${custom}"></label></div>
        <div class="preview-card"><button class="btn primary sm">${ic('download')}Sample button</button><div class="bar"><i style="width:62%"></i></div><span class="chip blue">1080p</span></div>`;
      b.querySelectorAll('[data-th]').forEach((x) => (x.onclick = () => { save({ theme: x.dataset.th }); S.settings.theme = x.dataset.th; applyTheme(); show('look'); }));
      b.querySelectorAll('button[data-pal]').forEach((x) => (x.onclick = () => { save({ palette: x.dataset.pal }); S.settings.palette = x.dataset.pal; applyTheme(); show('look'); }));
      const col = $('#pColor', ov);
      $('label[data-pal="custom"]', ov).onclick = (e) => { if (e.target !== col) { e.preventDefault(); col.click(); } };
      col.oninput = () => { S.settings.palette = 'custom'; S.settings.accentColor = col.value; applyTheme(); b.querySelectorAll('.swatch').forEach((x) => x.classList.toggle('on', x.dataset.pal === 'custom')); $('label[data-pal="custom"] i', ov).style.background = `linear-gradient(135deg,${col.value},${shiftHue(col.value, 32)})`; };
      col.onchange = () => save({ palette: 'custom', accentColor: col.value });
    }
    if (t === 'sched') {
      const days = new Set(s.schedDays && s.schedDays.length ? s.schedDays : [0, 1, 2, 3, 4, 5, 6]);
      const DN = [[1, 'Mon'], [2, 'Tue'], [3, 'Wed'], [4, 'Thu'], [5, 'Fri'], [6, 'Sat'], [0, 'Sun']];
      b.innerHTML = `<h4>Scheduler</h4><p class="sub">Scheduled downloads only run during the hours you choose. When the time is up they pause and continue where they left off the next day. Ideal for downloading at night when the connection is free. Use “Leave to the scheduler” in the New download window or in the list's right-click menu.</p>
        ${opt('Turn the scheduler on', '', sw('schedEnabled'))}
        <div class="opt"><div class="t"><b>Time window</b><span>If the end is earlier than the start, the window runs past midnight (e.g. 23:00 – 07:00).</span></div>
          <div style="display:flex;align-items:center;gap:8px"><input class="inp num" type="time" id="pS1" value="${esc(s.schedStart || '02:00')}"><span class="cell-muted">–</span><input class="inp num" type="time" id="pS2" value="${esc(s.schedStop || '08:00')}"></div></div>
        <div class="opt" style="display:block"><div class="t"><b>Days</b><span>The scheduler runs on the selected days (a window that runs past midnight counts for the day it starts).</span></div>
          <div class="days" style="margin-top:10px">${DN.map(([n, l]) => `<button data-day="${n}" class="${days.has(n) ? 'on' : ''}">${l}</button>`).join('')}</div></div>
        <div class="note" style="margin-top:14px">${ic('info')}<div>To put the computer to sleep or shut it down when downloads finish, use the <b>When done</b> button in the status bar.</div></div>`;
      bindSwitches(b);
      $('#pS1', ov).onchange = (e) => save({ schedStart: e.target.value });
      $('#pS2', ov).onchange = (e) => save({ schedStop: e.target.value });
      b.querySelectorAll('[data-day]').forEach((x) => (x.onclick = () => {
        x.classList.toggle('on');
        if (!b.querySelector('[data-day].on')) { x.classList.add('on'); toast('At least one day must be selected', 'info', 2200); return; }
        const sel = [...b.querySelectorAll('[data-day].on')].map((y) => +y.dataset.day);
        save({ schedDays: sel.length === 7 ? [] : sel });
      }));
    }
    if (t === 'speed') {
      const c = s.connections || 8;
      b.innerHTML = `<h4>Speed</h4><p class="sub">PDM's own engine splits files into pieces and downloads them over several connections at once, straight into one file. A connection that finishes early takes over half of the slowest remaining piece, so no connection holds the download back. This gets around per-connection server limits; it cannot go faster than your internet plan.</p>
        ${opt('Multi-connection downloading', 'When off, every file downloads over a single connection.', sw('useAria2'))}
        ${opt('Auto boost', 'While the speed is steady, PDM adds connections (up to twice the number below) as long as each one makes the download faster, and stops when it no longer helps.', sw('autoBoost'))}
        <div class="opt" style="display:block"><div class="t"><b>Connections per file</b><span>8 suits most sites. 16 can be faster, but some sites may block you for a while.</span></div>
          <div class="range-row" style="margin-top:12px"><input type="range" min="1" max="16" value="${c}" id="pConn"><output class="num" id="pConnV">${c}</output></div>
          <div class="speed-demo" id="pDemo"></div></div>
        ${opt('Speed limit', 'Limit the download speed if you use the connection for other things too. 0 = unlimited.', `<div style="display:flex;align-items:center;gap:8px"><input class="inp num" type="number" min="0" step="100" id="pLimit" value="${s.speedLimitKB || 0}" style="width:110px;min-width:0"><span class="cell-muted">KB/s</span></div>`)}
        ${opt('Default quality', 'Pre-selected in the New download window.', `<select class="inp" id="pQ">${['best', '2160', '1440', '1080', '720', '480', '360'].map((q) => `<option value="${q}" ${s.defaultQuality === q ? 'selected' : ''}>${q === 'best' ? 'Best' : q + 'p'}</option>`).join('')}</select>`)}
        ${opt('Default type', '', `<select class="inp" id="pMode"><option value="video" ${s.defaultMode !== 'audio' ? 'selected' : ''}>Video</option><option value="audio" ${s.defaultMode === 'audio' ? 'selected' : ''}>Audio only (MP3)</option></select>`)}
        ${opt('MP4 that plays everywhere (H.264)', 'Prefers the format that opens on phones, TVs and every player.', sw('compatMP4'))}`;
      bindSwitches(b);
      const demo = () => {
        const n = +$('#pConn', ov).value;
        $('#pDemo', ov).innerHTML = `<span>1 connection</span><div class="bar slow"><i style="width:${100 / 16}%"></i></div><span>${n} connections</span><div class="bar"><i style="width:${(n / 16) * 100}%"></i></div>`;
      };
      demo();
      $('#pConn', ov).oninput = (e) => { $('#pConnV', ov).textContent = e.target.value; demo(); };
      $('#pConn', ov).onchange = (e) => save({ connections: +e.target.value });
      $('#pLimit', ov).onchange = (e) => save({ speedLimitKB: Math.max(0, parseInt(e.target.value, 10) || 0) });
      $('#pQ', ov).onchange = (e) => save({ defaultQuality: e.target.value });
      $('#pMode', ov).onchange = (e) => save({ defaultMode: e.target.value });
    }
    if (t === 'ext') {
      b.innerHTML = `<h4>Browser extensions</h4><p class="sub">The extension puts a <b>⬇</b> download button on videos and sends the link here with one click. For videos that need a sign-in it also uses your browser session.<br><span style="color:var(--warn)">After updating the app,</span> press PDM's <b>↻ reload</b> icon once on the browser's extensions page (or restart the browser).</p>
        ${opt('Download from the extension without asking', 'When on, videos and files caught from the browser go straight to the queue with the default settings, without a confirmation window.', sw('quickExtDownloads'))}
        ${opt('Catch browser downloads', 'PDM takes over file downloads that start in the browser. If the app is closed, the browser downloads normally; the same file is never downloaded twice.', sw('captureDownloads'))}
        ${opt('Leave files smaller than this to the browser', '0 = catch everything.', `<div style="display:flex;align-items:center;gap:8px"><input class="inp num" type="number" min="0" step="100" id="pCapMin" value="${s.captureMinKB || 0}" style="width:100px;min-width:0"><span class="cell-muted">KB</span></div>`)}
        ${opt('File types not to catch', 'Separate with spaces, e.g. jpg png gif', `<input class="inp" id="pCapSkip" value="${esc(s.captureSkipExts || '')}" style="width:230px" spellcheck="false">`)}
        <div class="lbl">Browsers</div><div class="browsers" id="pBrowsers"><div class="loading"><div class="spin"></div>Looking for browsers…</div></div>`;
      bindSwitches(b);
      $('#pCapMin', ov).onchange = (e) => save({ captureMinKB: Math.max(0, parseInt(e.target.value, 10) || 0) });
      $('#pCapSkip', ov).onchange = (e) => save({ captureSkipExts: e.target.value.trim() });
      loadBrowsers();
    }
    if (t === 'comp') {
      b.innerHTML = `<h4>Components</h4><p class="sub">Free, open-source tools PDM uses. Sites change often, so keeping yt-dlp up to date matters.</p>
        ${opt('Update yt-dlp automatically', 'Checks for a new version once a day when the app starts.', sw('autoUpdateYtdlp'))}
        <div id="pComps"></div>
        <div style="margin-top:14px;display:flex;gap:8px"><button class="btn outline sm" id="pCheck">${ic('refresh')}Check for updates</button></div>`;
      bindSwitches(b);
      drawComps();
      $('#pCheck', ov).onclick = async (e) => {
        e.target.disabled = true;
        try {
          const r = await api('/api/check-updates', {});
          if (r.update) {
            toast(`yt-dlp ${r.latest} is available, updating…`, 'info');
            await api('/api/components/install', { id: 'ytdlp' });
          } else toast('yt-dlp is up to date (' + (r.current || r.latest) + ')', 'success');
        } catch (er) { toast(er.message, 'error'); }
        e.target.disabled = false;
      };
    }
    if (t === 'about') {
      b.innerHTML = `<div class="about"><img src="logo.svg" alt=""><h2>Personal Download Manager</h2><div class="cell-muted">PDM · version ${esc(S.version)}</div>
        <div class="credit">${ic('heart').replace('class="i ', 'style="width:13px;height:13px;vertical-align:-2px;color:var(--bad)" class="i ')} Made by <b>Mehmet Onurlu</b> with <b>Claude</b></div>
        <div class="legal">Copyright © 2026 Mehmet Onurlu · Free software under the <a href="#" id="pLic">GNU GPL v3</a> with additional terms. No warranty.</div>
        <div id="pUpd">${updateCardHtml()}</div>
        <div class="upd-opt">${opt('Check for updates automatically', 'Every 15 minutes. A new version is downloaded in the background; it is installed only when you click “Restart and update”.', sw('autoCheckApp'))}</div>
        <p class="sub" style="max-width:460px;margin:18px auto;line-height:1.6">A free, ad-free, open-source download manager that downloads videos and files fast over many connections. Files use PDM's own engine; videos use yt-dlp, with aria2, FFmpeg and Deno behind the scenes.<br><br>DRM-protected platforms (Netflix, Disney+, Prime Video…) are not supported. Only download content you have the right to download.</p>
        <button class="btn outline" id="pQuit">${ic('power')}Quit PDM completely</button></div>`;
      bindSwitches(b);
      bindUpd();
      $('#pLic', ov).onclick = (e) => { e.preventDefault(); api('/api/open-url', { url: 'https://github.com/mehmetonurlu/personal-download-manager/blob/main/NOTICE.md' }).catch((er) => toast(er.message, 'error')); };
      $('#pQuit', ov).onclick = () => {
        const active = [...S.downloads.values()].some((d) => ACTIVE.has(d.status));
        if (!active || confirm('Running downloads will be paused. Quit anyway?')) api('/api/quit', {});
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
    el.innerHTML = updateCardHtml();
    bindUpd();
  }

  function drawComps() {
    const el = $('#pComps', ov); if (!el) return;
    el.innerHTML = S.components.map((c) => `<div class="comp">
      <div><b>${esc(c.name)}</b> ${c.installed ? `<span class="pill ok">${c.version ? esc(c.version) : 'Installed'}</span>` : '<span class="pill no">Not installed</span>'}
        <div class="d">${esc(c.desc)} · ${esc(c.size)}</div>${c.error ? `<div class="d" style="color:var(--bad)">${esc(c.error)}</div>` : ''}${c.busy ? `<div class="d">${esc(c.message || '')}</div>` : ''}</div>
      <div>${c.busy ? '<div class="spin"></div>' : `<button class="btn ${c.installed ? 'outline' : 'primary'} sm" data-c="${c.id}">${ic(c.installed ? 'refresh' : 'download')}${c.installed ? (c.id === 'ytdlp' ? 'Update' : 'Reinstall') : 'Install'}</button>`}</div>
      ${c.busy ? `<div class="bar"><i style="width:${c.progress || 0}%"></i></div>` : ''}</div>`).join('');
    el.querySelectorAll('[data-c]').forEach((x) => (x.onclick = () => api('/api/components/install', { id: x.dataset.c }).catch((e) => toast(e.message, 'error'))));
  }

  async function loadBrowsers() {
    try { S.browsers = await api('/api/browsers'); } catch (_) { S.browsers = []; }
    drawBrowsers();
  }
  function drawBrowsers() {
    const el = $('#pBrowsers', ov); if (!el) return;
    const list = [...S.browsers].sort((a, b) => (b.installed - a.installed) || (b.supported - a.supported));
    el.innerHTML = list.map((br) => {
      const [col, letter] = BROWSER_STYLE[br.id] || ['#64748b', '?'];
      const connected = br.lastSeen ? `<span class="pill ok">${ic('check').replace('class="i ', 'style="width:11px;height:11px;vertical-align:-1px" class="i ')} Connected</span>` : '';
      const status = !br.supported ? `<span>${esc(br.note || 'Not supported')}</span>` : br.installed ? '<span>Found on this computer</span>' : '<span>Not found</span>';
      const btn = br.supported && br.installed ? `<button class="btn ${br.lastSeen ? 'outline' : 'primary'} sm" data-b="${br.id}">${ic('puzzle')}${br.lastSeen ? 'Reinstall' : 'Install extension'}</button>` : '';
      return `<div class="bcard ${!br.installed || !br.supported ? 'dim' : ''}"><div class="top"><div class="blogo" style="background:${col}">${letter}</div>
        <div class="nm"><b>${esc(br.name)}</b>${status}</div>${connected}</div>${btn ? `<div>${btn}${br.lastSeen ? ` <span class="cell-muted" style="font-size:11.5px">last seen ${ago(br.lastSeen)}</span>` : ''}</div>` : ''}</div>
        ${guide && guide.id === br.id ? guideHtml(br) : ''}`;
    }).join('') || '<div class="cell-muted">No browsers found.</div>';
    el.querySelectorAll('[data-b]').forEach((x) => (x.onclick = () => installExt(x.dataset.b)));
    const cp = $('#gCopy', ov);
    if (cp) cp.onclick = () => navigator.clipboard.writeText(guide.path).then(() => toast('Folder path copied', 'success'));
    const man = $('#gManual', ov);
    if (man) man.onclick = () => { guide.state = ''; guide.auto = false; navigator.clipboard.writeText(guide.path).catch(() => {}); drawBrowsers(); };
    const again = $('#gRetry', ov);
    if (again) again.onclick = () => installExt(guide.id, true);
  }
  function guideHtml(br) {
    const w = EXT_WORDS[br.id] || EXT_WORDS.default;
    const done = guide.state === 'done' || (br.lastSeen && br.lastSeen > guide.at);
    if (done) {
      return `<div class="guide">${'<h5>' + ic('checkCircle') + esc(br.name) + ' extension connected!</h5>'}<div class="cell-muted" style="font-size:12.8px;line-height:1.5">You will now see the <b>⬇</b> download button at the top centre of videos (you can drag it anywhere, and <b>Alt + D</b> works while the mouse is over a video). Pin PDM from the puzzle icon in the toolbar to use it with one click.</div></div>`;
    }
    if (guide.state === 'running') {
      return `<div class="guide"><h5>${ic('puzzle')}Installing the ${esc(br.name)} extension automatically</h5>
        <div style="display:flex;align-items:center;gap:10px;font-size:12.8px"><div class="spin"></div><b>${esc(guide.msg || 'Starting…')}</b></div>
        <div class="cell-muted" style="margin-top:10px;font-size:12.5px;line-height:1.5">In the ${esc(br.name)} window that opens, <b>Developer mode</b> is switched on and the extension folder is selected automatically. This takes a few seconds; please don't close windows or use the keyboard meanwhile.</div>
        <div style="margin-top:10px"><button class="link-btn" id="gManual">I want to install it myself</button></div></div>`;
    }
    const failed = guide.state === 'failed'
      ? `<div class="note err" style="margin:0 0 12px">${ic('alert')}<div><b>The automatic installation could not finish:</b> ${esc(guide.msg || 'unknown error')}<br>You can finish it yourself in a minute with the steps below.${guide.auto ? ` <button class="link-btn" id="gRetry">Try again</button>` : ''}</div></div>`
      : '';
    return `<div class="guide">${failed}<h5>${ic('puzzle')}Last 4 steps for ${esc(br.name)}</h5><ol>
      <li><div>${esc(br.name)} opened on its extensions page. If it didn't, type <code>${esc(guide.page)}</code> in the address bar and press Enter.</div></li>
      <li><div>Turn on ${w.dev}.</div></li>
      <li><div>Click ${w.load}.</div></li>
      <li><div>In the window that opens, press <b>Ctrl + V</b> in the <b>Folder</b> box at the bottom (the path has been copied) and click <b>Select Folder</b>.<div style="margin-top:6px;display:flex;gap:6px;align-items:center"><code>${esc(guide.path)}</code><button class="btn outline sm" id="gCopy">${ic('copy')}Copy</button></div></div></li>
    </ol><div class="cell-muted" style="margin-top:10px;font-size:12px">A ✓ will appear here once the extension connects.</div></div>`;
  }
  // auto: let the program click through the browser's extensions page (falls back to the steps above)
  async function installExt(id, auto = true) {
    try {
      const r = await api('/api/install-extension', { browser: id, auto });
      guide = { id, path: r.path, page: r.extPageUrl || 'chrome://extensions', at: Date.now(), auto: !!r.auto, state: r.auto ? 'running' : '', msg: '' };
      if (!r.auto) { try { await navigator.clipboard.writeText(r.path); } catch (_) { /* ignore */ } }
      drawBrowsers();
    } catch (e) { toast(e.message, 'error'); }
  }
  // progress of the automatic install ("extInstall" events)
  function extEvent(ev) {
    if (!guide || guide.id !== ev.id || !guide.auto) return;
    guide.state = ev.state;
    guide.msg = ev.msg || '';
    if (ev.state === 'failed') { try { navigator.clipboard.writeText(guide.path).catch(() => {}); } catch (_) { /* ignore */ } }
    if (ev.state === 'done') loadBrowsers(); else drawBrowsers();
  }

  ov.ctl = { show, drawComps, drawUpd, drawBrowsers, loadBrowsers, extEvent, get tab() { return cur; } };
  ov.onclose = () => { prefsOv = null; };
  show(tab);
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
  const p = (t) => { const m = /^(\d\d):(\d\d)$/.exec(t || ''); return m ? +m[1] * 60 + +m[2] : -1; };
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
const LANG_NAMES = { tr: 'Turkish', en: 'English', de: 'German', fr: 'French', es: 'Spanish', ar: 'Arabic', ru: 'Russian', it: 'Italian', ja: 'Japanese', ko: 'Korean', pt: 'Portuguese', nl: 'Dutch', az: 'Azerbaijani', zh: 'Chinese', hi: 'Hindi' };
function langNames(s) {
  const l = (s || 'en').split(',').map((x) => LANG_NAMES[x] || x.toUpperCase());
  return l.length > 1 ? l.slice(0, -1).join(', ') + ' or ' + l[l.length - 1] : l[0];
}
const AFTER_TEXT = { sleep: 'When done: sleep', shutdown: 'When done: shut down' };
function afterMenu(anchor) {
  document.querySelectorAll('.menu-pop').forEach((m) => m.remove());
  const m = document.createElement('div');
  m.className = 'menu-pop';
  const items = [['', 'moon', 'Do nothing'], ['sleep', 'moon', 'Put the computer to sleep'], ['shutdown', 'power', 'Shut down the computer']];
  m.innerHTML = '<div class="side-title" style="padding:6px 10px 4px">When downloads finish</div>' + items.map(([a, i, t]) => `<button data-a="${a}" class="${S.afterDone === a ? 'on' : ''}">${ic(i)}${t}${ic('check', 'tick')}</button>`).join('');
  document.body.appendChild(m);
  const r = anchor.getBoundingClientRect(), mr = m.getBoundingClientRect();
  m.style.left = Math.max(8, Math.min(r.left, innerWidth - mr.width - 8)) + 'px';
  m.style.top = (r.top - mr.height - 6) + 'px';
  const close = () => { m.remove(); document.removeEventListener('mousedown', out, true); };
  const out = (e) => { if (!m.contains(e.target)) close(); };
  setTimeout(() => document.addEventListener('mousedown', out, true), 0);
  m.onclick = async (e) => {
    const b = e.target.closest('button'); if (!b) return;
    close();
    try {
      const res = await api('/api/after-done', { action: b.dataset.a });
      S.afterDone = res.action; renderStatus();
      if (res.action) {
        const what = res.action === 'shutdown' ? 'the computer will shut down' : 'the computer will go to sleep';
        const busy = [...S.downloads.values()].some((d) => ACTIVE.has(d.status) && !schedWaiting(d));
        toast(busy ? `When all downloads finish, ${what} (you get 60 seconds to cancel).` : `Nothing is downloading right now. When the next downloads finish, ${what} (you get 60 seconds to cancel).`, 'info', 5000);
      }
    } catch (er) { toast(er.message, 'error'); }
  };
}
let powerOv = null, powerTick = null;
function showCountdown(data) {
  clearInterval(powerTick);
  if (powerOv) { powerOv.remove(); powerOv = null; }
  if (!data || !data.action) return;
  const total = data.seconds || 60;
  const C = 2 * Math.PI * 42;
  const ov = modal(`<div class="modal-head"><h3>Downloads finished</h3></div>
    <div class="modal-body countdown"><div class="ring"><svg viewBox="0 0 96 96"><circle class="bg" cx="48" cy="48" r="42"/><circle class="fg" cx="48" cy="48" r="42" stroke-dasharray="${C}" stroke-dashoffset="0"/></svg><b class="num" id="cdN">${total}</b></div>
      <div>The computer will ${data.action === 'shutdown' ? '<b>shut down</b>' : '<b>go to sleep</b>'} in <b id="cdS">${total}</b> seconds.</div></div>
    <div class="modal-foot"><button class="btn primary" data-cancel>${ic('x')}Cancel</button></div>`);
  $('.modal', ov).style.width = '400px';
  ov.style.zIndex = 70;
  powerOv = ov;
  ov.onclose = () => { if (powerOv === ov) { powerOv = null; clearInterval(powerTick); api('/api/power/cancel', {}).catch(() => {}); } };
  $('[data-cancel]', ov).onclick = () => { ov.close(); toast('Cancelled', 'info', 2000); };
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
      case 'settings': S.settings = m.data; applyTheme(); render(); break;
      case 'components':
        S.components = m.data; render();
        if (prefsOv && prefsOv.ctl.tab === 'comp') prefsOv.ctl.drawComps();
        break;
      case 'toast': toast(m.data.msg, m.data.kind || 'info'); break;
      case 'appUpdate':
        S.appUpdate = m.data; renderBanner();
        if (prefsOv && document.body.contains(prefsOv) && prefsOv.ctl.tab === 'about') prefsOv.ctl.drawUpd();
        break;
      case 'external':
        openAdd({ url: m.data.pageUrl, mediaUrl: m.data.mediaUrl, referer: m.data.referer, cookieId: m.data.cookieId, file: m.data.file, userAgent: m.data.userAgent, browser: m.data.browser, analysis: m.data.analysis });
        break;
      case 'openAdd': openAdd(); break;
      case 'afterDone': S.afterDone = m.data.action || ''; renderStatus(); break;
      case 'powerCountdown':
        if (m.data.action) showCountdown(m.data);
        else if (powerOv) { const o = powerOv; powerOv = null; clearInterval(powerTick); o.remove(); }
        break;
      case 'clipboard':
        toast('Copied link: ' + m.data.url, 'info', 9000, { label: 'Download', run: () => openAdd({ url: m.data.url }) });
        break;
      case 'extOutdated':
        toast('The browser extension is out of date. Press PDM\'s reload (↻) icon on the browser\'s extensions page, or restart the browser.', 'error', 12000, { label: 'How?', run: () => openPrefs('ext') });
        break;
      case 'extInstall':
        if (prefsOv) prefsOv.ctl.extEvent(m.data);
        if (m.data.state === 'done') toast('Browser extension installed and connected', 'success');
        break;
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
    if (st.justUpdated) toast(`PDM was updated to version ${st.version}`, 'success', 8000);
    S.downloads = new Map(st.downloads.map((d) => [d.id, d]));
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
    if (e.key === 'Escape') { closeCtx(); if (document.fullscreenElement) return; if (ov) ov.close(); return; }
    if (e.key === 'F5' || (e.ctrlKey && (e.key === 'r' || e.key === 'R' || e.key === 'p' || e.key === 'P' || e.key === 'f' || e.key === 'F'))) {
      e.preventDefault();
      if ((e.key === 'f' || e.key === 'F') && !ov) $('#q').focus();
      return;
    }
    if (ov || inField) return;
    if (e.ctrlKey && (e.key === 'n' || e.key === 'N')) { e.preventDefault(); openAdd(); }
    else if (e.ctrlKey && (e.key === 'v' || e.key === 'V')) {
      e.preventDefault();
      navigator.clipboard.readText().then((t) => { t = (t || '').trim(); if (isUrl(t)) openAdd({ url: t }); else openAdd(); }).catch(() => openAdd());
    } else if (e.ctrlKey && (e.key === 'a' || e.key === 'A')) { e.preventDefault(); S.selected = new Set(visible().map((d) => d.id)); render(); }
    else if (e.key === 'Delete') confirmDelete([...S.selected], e.shiftKey);
    else if (e.key === 'Enter') { const id = [...S.selected][0]; const d = id && S.downloads.get(id); if (d && d.status === 'completed') act([id], 'open'); }
    else if (e.key === ' ') {
      e.preventDefault();
      const sel = [...S.selected].map((id) => S.downloads.get(id)).filter(Boolean);
      const pause = sel.filter((d) => ACTIVE.has(d.status)).map((d) => d.id);
      const resume = sel.filter((d) => d.status === 'paused' || d.status === 'error').map((d) => d.id);
      if (pause.length) act(pause, 'pause'); else if (resume.length) act(resume, 'resume');
    }
  });
  document.addEventListener('contextmenu', (e) => { if (!e.target.closest('.row') && !/^(INPUT|TEXTAREA)$/.test(e.target.tagName)) e.preventDefault(); });
  document.addEventListener('dragover', (e) => e.preventDefault());
  document.addEventListener('drop', (e) => {
    e.preventDefault();
    const f = e.dataTransfer.files && e.dataTransfer.files[0];
    if (f && /\.torrent$/i.test(f.name)) { openAdd({ torrentFile: f }); return; }
    const t = (e.dataTransfer.getData('text/uri-list') || e.dataTransfer.getData('text/plain') || '').split('\n')[0].trim();
    if (isUrl(t)) openAdd({ url: t });
  });
}

// ---------------- start ----------------
initToolbar();
initList();
initKeys();
loadState().then(connectEvents);
setInterval(() => { if ([...S.downloads.values()].some((d) => d.completedAt)) renderStatus(); }, 60000);
