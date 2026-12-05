'use strict';
/* Hızlı İndir — arayüz */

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
  if (s < 60) return s + ' sn';
  if (s < 3600) return Math.floor(s / 60) + ' dk ' + (s % 60) + ' sn';
  return Math.floor(s / 3600) + ' sa ' + Math.floor((s % 3600) / 60) + ' dk';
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
  return sec < 1 ? "1 sn'den kısa" : fmtEta(sec);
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
  if (today !== dateDay) { dateCache.clear(); dateDay = today; } // "Bugün" becomes "Dün" at midnight
  let v = dateCache.get(ms);
  if (v === undefined) { v = fmtDateNow(ms); dateCache.set(ms, v); }
  return v;
}
function fmtDateNow(ms) {
  const d = new Date(ms), now = new Date();
  const hm = d.toLocaleTimeString('tr-TR', { hour: '2-digit', minute: '2-digit' });
  if (d.toDateString() === now.toDateString()) return 'Bugün ' + hm;
  const y = new Date(now); y.setDate(now.getDate() - 1);
  if (d.toDateString() === y.toDateString()) return 'Dün ' + hm;
  return d.toLocaleDateString('tr-TR', { day: '2-digit', month: 'short' });
}
function ago(ms) {
  const s = Math.round((Date.now() - ms) / 1000);
  if (s < 60) return 'az önce';
  if (s < 3600) return Math.floor(s / 60) + ' dk önce';
  if (s < 86400) return Math.floor(s / 3600) + ' sa önce';
  return Math.floor(s / 86400) + ' gün önce';
}
const isUrl = (s) => /^(https?:\/\/\S+|magnet:\?\S+)$/i.test((s || '').trim());
const isTorrentUrl = (s) => /^magnet:\?/i.test((s || '').trim()) || /^https?:\/\/[^?#]+\.torrent([?#].*)?$/i.test((s || '').trim());
function isYouTube(u) {
  try { const h = new URL(u).hostname.toLowerCase(); return h === 'youtu.be' || h.endsWith('youtube.com') || h.endsWith('youtube-nocookie.com'); } catch (_) { return false; }
}
const segDefault = (u) => !!S.settings.useAria2 && !isYouTube(u);

async function api(path, body) {
  const opt = body === undefined ? {} : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) };
  const r = await fetch(path, opt);
  let data = null;
  try { data = await r.json(); } catch (_) { /* empty */ }
  if (!r.ok) throw new Error((data && data.error) || ('Hata ' + r.status));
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
};

const CATS = [
  { id: 'all', name: 'Tüm indirmeler', icon: 'list' },
  { id: 'active', name: 'İnenler', icon: 'down' },
  { id: 'done', name: 'Tamamlananlar', icon: 'checkCircle' },
  { id: 'failed', name: 'Hatalı', icon: 'alert' },
  { sep: 'Türler' },
  { id: 'video', name: 'Video', icon: 'video' },
  { id: 'audio', name: 'Müzik', icon: 'music' },
  { id: 'archive', name: 'Arşivler', icon: 'archive' },
  { id: 'program', name: 'Programlar', icon: 'program' },
  { id: 'document', name: 'Belgeler', icon: 'doc' },
  { id: 'other', name: 'Diğer', icon: 'file' },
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
  const q = S.query.trim().toLocaleLowerCase('tr');
  return [...S.downloads.values()]
    .filter((d) => inCat(d, S.filter))
    .filter((d) => !q || (d.title || '').toLocaleLowerCase('tr').includes(q) || (d.site || '').toLowerCase().includes(q) || (d.url || '').toLowerCase().includes(q))
    .sort((a, b) => b.addedAt - a.addedAt);
}

// ---------------- toolbar ----------------
function initToolbar() {
  $('#bAdd').innerHTML = ic('plus') + '<span class="tb-label">URL Ekle</span>';
  $('#bResume').innerHTML = ic('play') + '<span class="tb-label">Devam</span>';
  $('#bPause').innerHTML = ic('pause') + '<span class="tb-label">Duraklat</span>';
  $('#bPauseAll').innerHTML = ic('pauseAll') + '<span class="tb-label">Tümünü durdur</span>';
  $('#bDelete').innerHTML = ic('trash') + '<span class="tb-label">Sil</span>';
  $('#bFolder').innerHTML = ic('folder') + '<span class="tb-label">Klasör</span>';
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
    sb.innerHTML = `<div id="cats" style="display:contents"></div><div class="speed-card"><div class="lbl">${ic('gauge')}Toplam hız</div><div class="val num" id="spVal"></div><canvas id="spark" width="360" height="88"></canvas></div>`;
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
const ST_TEXT = { queued: 'Sırada', starting: 'Başlıyor', downloading: 'İniyor', processing: 'İşleniyor', paused: 'Duraklatıldı', completed: 'Tamamlandı', error: 'Hata' };
function statusCell(d) {
  const p = Math.max(0, Math.min(100, d.progress || 0));
  let cls = '', label = ST_TEXT[d.status] || d.status, right = p ? p.toFixed(p < 10 ? 1 : 0) + '%' : '';
  if (d.status === 'queued' && schedWaiting(d)) label = 'Zamanlandı';
  if (d.status === 'completed') { cls = 'done'; right = ''; }
  else if (d.status === 'error') cls = 'err';
  else if (d.status === 'paused') cls = 'paused';
  else if (d.status === 'processing') { cls = 'processing'; label = 'İşleniyor'; right = ''; }
  else if (d.status === 'starting' || (d.status === 'downloading' && !d.total)) cls = 'indet';
  if (d.status === 'downloading' && d.itemCount > 1) label = `İniyor ${d.itemIndex}/${d.itemCount}`;
  const width = d.status === 'completed' || d.status === 'processing' ? 100 : p;
  return `<div class="status-cell"><div class="status-line"><b class="st-${d.status}">${label}</b><span class="num">${right}</span></div><div class="bar ${cls}"><i style="width:${width}%"></i></div></div>`;
}
function subLine(d) {
  const parts = [];
  if (d.kind === 'media') {
    if (d.mode === 'audio') parts.push('<span class="chip pink">MP3</span>');
    else parts.push(`<span class="chip blue">${d.quality && d.quality !== 'best' ? esc(d.quality) + 'p' : 'En iyi'}</span>`);
  }
  if (d.kind === 'torrent') parts.push(`<span class="chip blue">${d.watchOnly ? 'İzleniyor' : 'Torrent'}</span>`);
  if (d.playlist) parts.push('<span class="chip">Liste</span>');
  if (d.subs && !d.noSubs) parts.push('<span class="chip">Altyazı</span>');
  if (d.status !== 'completed' && d.limitKB > 0) parts.push(`<span class="chip lim" title="Bu indirmenin hız sınırı">≤ ${fmtLimit(d.limitKB)}</span>`);
  else if (d.status !== 'completed' && d.limitKB < 0 && S.settings.speedLimitKB > 0) parts.push('<span class="chip lim" title="Genel hız sınırı bu indirmeye uygulanmıyor">Sınırsız</span>');
  if (d.scheduled && S.settings.schedEnabled && d.status !== 'completed') parts.push(`<span class="chip sched" title="Zamanlayıcıyla iner">${ic('clock').replace('class="i ', 'style="width:11px;height:11px;vertical-align:-1.5px" class="i ')}</span>`);
  let txt = d.kind === 'torrent' && d.site === 'Torrent' ? '' : d.site || ''; // the chip already says it
  if (d.status === 'downloading' || d.status === 'processing' || d.status === 'starting') txt = d.phase || txt;
  if (d.status === 'error') txt = d.error || 'Hata';
  if (d.status === 'queued') txt = schedWaiting(d) ? `Zamanlayıcı bekleniyor (${schedText()})` : 'Sırada bekliyor';
  if (d.status === 'completed' && d.activeMs > 0) txt = (txt ? txt + ' · ' : '') + fmtMs(d.activeMs + (d.procMs || 0)) + ' sürdü';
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
    <div class="r num">${isAct ? fmtSpeed(d.speed) : d.status === 'completed' && d.avgSpeed > 0 ? `<span class="cell-muted" title="Ortalama hız">ø ${fmtSpeed(d.avgSpeed)}</span>` : '<span class="cell-muted">—</span>'}</div>
    <div class="r num cell-muted">${isAct ? fmtEta(d.eta) : '—'}</div>
    <div class="r cell-muted" style="font-size:12.5px">${fmtDate(d.completedAt || d.addedAt)}</div>`;
}
function emptyHtml() {
  if (S.downloads.size && S.filter !== 'all') return `<div class="empty"><div><div class="art">${ic('list')}</div><h2>Bu bölüm boş</h2><p>Burada gösterilecek indirme yok.</p></div></div>`;
  if (S.query) return `<div class="empty"><div><div class="art">${ic('search')}</div><h2>Sonuç yok</h2><p>“${esc(S.query)}” ile eşleşen indirme bulunamadı.</p></div></div>`;
  return `<div class="empty"><div><div class="art">${ic('download')}</div><h2>Henüz indirme yok</h2>
    <p>Bir video ya da dosya bağlantısı kopyala, sonra <span class="kbd">Ctrl</span> + <span class="kbd">V</span> yap.<br>Ya da tarayıcı eklentisini kurup videoların üstündeki <b>⬇</b> indirme düğmesini kullan.</p>
    <button class="btn primary" id="eAdd">${ic('plus')}URL Ekle</button> <button class="btn outline" id="eExt">${ic('puzzle')}Eklentiyi kur</button></div></div>`;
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
    one && playable(one) ? ['play', 'playCircle', 'Programda oynat', true] : null,
    ['open', 'open', 'Aç', one && one.status === 'completed', 'Enter'],
    ['folder', 'folder', 'Klasörde göster', !!one],
    null,
    ['resume', 'play', 'Devam ettir', canResume],
    ['pause', 'pause', 'Duraklat', canPause],
    ['retry', 'refresh', 'Baştan indir', sel.some((d) => d.status === 'error')],
    S.settings.schedEnabled && sel.some((d) => !d.scheduled && d.status !== 'completed') ? ['schedule', 'clock', 'Zamanlayıcıya bırak', true] : null,
    S.settings.schedEnabled && sel.some((d) => d.scheduled && d.status !== 'completed') ? ['now', 'zap', 'Şimdi başlat (zamanlayıcıdan çıkar)', true] : null,
    null,
    ['limit', 'gauge', 'Hız sınırı', sel.some((d) => d.status !== 'completed'), '', 'sub'],
    one && one.kind === 'torrent' && !one.watchOnly ? ['trackers', 'antenna', 'İzleyici ekle…', one.status !== 'completed'] : null,
    null,
    ['copy', 'link', 'Bağlantıyı kopyala', !!one],
    ['browser', 'globe', 'Tarayıcıda aç', !!one && one.kind === 'file' && one.status !== 'completed'],
    null,
    ['delete', 'x', 'Listeden kaldır', true, 'Del'],
    ['deleteFile', 'trash', 'Dosyayla birlikte sil', true, '', 'red'],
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
    if (a === 'play') { playDownload(one); return; }
    if (a === 'copy') { navigator.clipboard.writeText(one.url).then(() => toast('Bağlantı kopyalandı', 'success')); return; }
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
  const opts = [[0, `Genel ayar (${g > 0 ? fmtLimit(g) : 'sınırsız'})`], [-1, 'Sınırsız'], null, ...LIMIT_PRESETS.map((k) => [k, fmtLimit(k)])];
  if (cur > 0 && !LIMIT_PRESETS.includes(cur)) opts.push([cur, fmtLimit(cur)]);
  const m = document.createElement('div');
  m.className = 'ctx subctx';
  m.innerHTML = opts.map((o) => o ? `<button data-kb="${o[0]}">${o[1]}${cur === o[0] ? ic('check', 'cur') : ''}</button>` : '<hr>').join('') + `<hr><button data-kb="custom">${ic('sliders')}Özel…</button>`;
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
    const what = kb > 0 ? fmtLimit(kb) + ' ile sınırlandı' : kb < 0 ? 'artık sınırsız' : 'genel ayarı kullanıyor';
    toast((ids.length === 1 ? 'İndirme ' : ids.length + ' indirme ') + what, 'success');
  } catch (er) { toast(er.message, 'error'); }
}
function customLimit(ids, cur) {
  const start = cur > 0 ? cur : 1024;
  const mb = start >= 1024;
  const ov = modal(`<div class="modal-head"><h3>Özel hız sınırı</h3></div>
    <div class="modal-body"><p style="margin:0 0 12px;color:var(--muted);font-size:13px;line-height:1.5">${ids.length === 1 ? 'Bu indirme' : ids.length + ' indirmenin her biri'} en fazla bu hızla iner. Diğer indirmeler etkilenmez.</p>
    <div style="display:flex;gap:8px;align-items:center"><input class="inp num" type="number" min="1" step="1" id="limV" value="${mb ? +(start / 1024).toFixed(1) : start}" style="width:120px">
    <select class="inp" id="limU" style="min-width:0;width:100px"><option value="1">KB/s</option><option value="1024" ${mb ? 'selected' : ''}>MB/s</option></select></div></div>
    <div class="modal-foot"><button class="btn outline" data-x>Vazgeç</button><button class="btn primary" data-ok>${ic('check')}Uygula</button></div>`);
  $('.modal', ov).style.width = '400px';
  const inp = $('#limV', ov);
  const ok = () => {
    const kb = Math.round((parseFloat(inp.value) || 0) * parseInt($('#limU', ov).value, 10));
    if (kb < 1) { inp.focus(); toast('Geçerli bir hız yaz', 'error'); return; }
    ov.close(); setLimit(ids, kb);
  };
  $('[data-x]', ov).onclick = () => ov.close();
  $('[data-ok]', ov).onclick = ok;
  inp.onkeydown = (e) => { if (e.key === 'Enter') ok(); };
  setTimeout(() => { inp.focus(); inp.select(); }, 30);
}

// ---------------- torrent trackers ----------------
function openTrackers(id) {
  const d0 = S.downloads.get(id); if (!d0) return;
  const ov = modal(`<div class="modal-head"><h3>İzleyiciler</h3><span class="cell-muted trk-count" style="font-size:12.5px"></span></div>
    <div class="modal-body">
      <div class="cell-muted" style="font-size:12.5px;margin:-6px 0 10px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis" title="${esc(d0.title)}">${esc(d0.title)}</div>
      <div class="trk-list"><div class="loading" style="padding:14px"><div class="spin"></div>Yükleniyor…</div></div>
      <div class="lbl">Yeni izleyici ekle</div>
      <textarea class="inp trk-in" rows="4" spellcheck="false" placeholder="Her satıra bir adres yaz ya da yapıştır:&#10;udp://tracker.ornek.org:1337/announce&#10;https://tracker.ornek.org/announce&#10;(İçinde izleyici olan bir magnet bağlantısı da olur.)"></textarea>
      <div class="note">${ic('info')}<div>İzleyiciler, bu torrenti paylaşan kişilerin adreslerini verir. Eş bulunamıyorsa ya da hız düşükse yeni izleyici eklemek işe yarar. Hızlı İndir izleyicilere yalnızca eş listesi sorar, hiçbir şey yüklemez.</div></div>
    </div>
    <div class="modal-foot"><button class="btn outline" data-pub title="Uzun süredir çalışan, herkese açık izleyiciler">${ic('globe')}Bilinen genel izleyicileri ekle</button><span style="flex:1"></span><button class="btn outline" data-x>Kapat</button><button class="btn primary" data-add>${ic('plus')}Ekle</button></div>`);
  $('.modal', ov).style.width = '620px';
  const ta = $('.trk-in', ov);
  function draw(list) {
    $('.trk-count', ov).textContent = list.length + ' izleyici';
    const d = S.downloads.get(id);
    const running = d && ['starting', 'downloading'].includes(d.status);
    $('.trk-list', ov).innerHTML = list.length ? list.map((t) => {
      const st = t.state === 'ok' ? `<span class="trk-ok">${t.peers} adres</span>` : t.state === 'error' ? `<span class="trk-err" title="${esc(t.error)}">${esc(trkErr(t.error))}</span>` : `<span class="cell-muted">${running ? 'Soruluyor…' : 'İndirme başlayınca sorulur'}</span>`;
      return `<div class="trk-row"><i class="dot ${t.state || ''}"></i><span class="u" title="${esc(t.url)}">${esc(t.url)}</span>${st}</div>`;
    }).join('') : '<div class="cell-muted" style="padding:12px 14px;font-size:12.5px">Bu torrentte hiç izleyici yok; eşler yalnızca DHT ile aranıyor. Aşağıdan izleyici ekleyebilirsin.</div>';
  }
  async function load() {
    try { const r = await api('/api/torrent/trackers', { id }); draw(r.trackers || []); } catch (er) { $('.trk-list', ov).innerHTML = `<div class="note err">${ic('alert')}${esc(er.message)}</div>`; }
  }
  async function add(pub) {
    const text = ta.value.trim();
    if (!text && !pub) { ta.focus(); toast('Önce bir izleyici adresi yaz', 'error'); return; }
    const btn = $(pub ? '[data-pub]' : '[data-add]', ov); btn.disabled = true;
    try {
      const r = await api('/api/torrent/trackers/add', { id, text: pub ? '' : text, public: pub });
      draw(r.trackers || []);
      if (!pub) ta.value = (r.invalid || []).join('\n');
      let msg = r.added ? r.added + ' izleyici eklendi' : 'Bunların hepsi zaten ekliydi';
      if (r.invalid && r.invalid.length) msg += ` · ${r.invalid.length} adres izleyiciye benzemiyor`;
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
  if (l.includes('timeout') || l.includes('deadline') || l.includes('zaman')) return 'Cevap vermedi';
  if (l.includes('no such host') || l.includes('lookup')) return 'Adres bulunamadı';
  if (l.includes('refused')) return 'Bağlantı reddedildi';
  if (l.includes('desteklenmeyen')) return 'Desteklenmiyor';
  return 'Hata';
}

// ---------------- details ----------------
function renderDetails() {
  const el = $('#details');
  const d = S.selected.size === 1 ? S.downloads.get([...S.selected][0]) : null;
  if (!d) { el.classList.add('hidden'); el.dataset.key = ''; return; }
  el.classList.remove('hidden');
  const p = Math.max(0, Math.min(100, d.progress || 0));
  const conns = Math.max(0, Math.min(16, d.connections || 0));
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
        <span class="k">Kaynak</span><span class="v" title="${esc(d.url)}">${esc(d.url)}</span>
        <span class="k">Boyut</span><span class="v num">${d.total ? fmtBytes(d.downloaded) + ' / ' + fmtBytes(d.total) : '—'}</span>
        <span class="k">Kayıt yeri</span><span class="v" title="${esc(d.filePath || d.dir)}">${esc(d.filePath || d.dir)}</span>
        <span class="k">${d.kind === 'torrent' ? (isAct ? 'Eşler' : 'Dosyalar') : 'Bağlantı'}</span><span class="v">${d.kind === 'torrent' ? (isAct ? esc(d.phase || '—') : (d.files ? d.files.length + ' dosya' : '—')) : isAct && conns ? conns + ' paralel bağlantı' : isAct ? '1 bağlantı' : '—'}${d.status !== 'completed' && limitOf(d) > 0 ? ` · ≤ ${fmtLimit(limitOf(d))}` : ''}</span>
      </div>
      ${d.status === 'completed' && d.activeMs > 0 ? statsHtml(d) : `<div class="d-bar"><div class="bar ${barCls}"><i style="width:${d.status === 'completed' ? 100 : p}%"></i></div>
        ${isAct && conns > 1 && d.kind !== 'torrent' ? `<div class="conns" title="${conns} bağlantı">${Array.from({ length: conns }, (_, i) => `<i style="--p:${Math.min(100, Math.max(0, p + ((i * 37) % 11) - 5))}%"></i>`).join('')}</div>` : ''}
        <b class="num" style="min-width:48px;text-align:right">${d.status === 'completed' ? '100%' : p.toFixed(1) + '%'}</b></div>`}
      ${d.status === 'error' ? `<div class="errbox">${esc(d.error || 'Bilinmeyen hata')}</div>` : ''}
    </div>`;
  const acts = `
      ${playable(d) ? `<button class="btn primary sm" data-a="play">${ic('playCircle')}Oynat</button>` : ''}
      ${d.status === 'completed' ? `<button class="btn ${playable(d) ? 'outline' : 'primary'} sm" data-a="open">${ic('play')}Aç</button>` : ''}
      ${isAct ? `<button class="btn outline sm" data-a="pause">${ic('pause')}Duraklat</button>` : ''}
      ${d.status === 'paused' ? `<button class="btn primary sm" data-a="resume">${ic('play')}Devam</button>` : ''}
      ${d.status === 'error' ? `<button class="btn primary sm" data-a="resume">${ic('refresh')}Tekrar dene</button>` : ''}
      <button class="btn outline sm" data-a="folder">${ic('folder')}Klasör</button>`;
  if (el._main !== main) { $('.d-main', el).innerHTML = main; el._main = main; }
  if (el._acts !== acts) { $('.d-actions', el).innerHTML = acts; el._acts = acts; }
}

function limitOf(d) { return d.limitKB > 0 ? d.limitKB : d.limitKB < 0 || d.stream ? 0 : (S.settings.speedLimitKB || 0); }
function statsHtml(d) {
  const st = [['clock', 'İndirme süresi', fmtMs(d.activeMs)]];
  if (d.avgSpeed > 0) st.push(['gauge', 'Ortalama hız', fmtSpeed(d.avgSpeed)]);
  if (d.peakSpeed > 0) st.push(['zap', 'En yüksek hız', fmtSpeed(d.peakSpeed)]);
  if (d.procMs >= 1000) st.push(['layers', d.kind === 'media' ? 'Birleştirme' : 'İşleme', fmtMs(d.procMs)]);
  const wall = d.completedAt && d.firstStartAt ? d.completedAt - d.firstStartAt : 0;
  if (d.sessions > 1) st.push(['pause', 'Ara verildi', (d.sessions - 1) + ' kez']);
  if (wall - d.activeMs - (d.procMs || 0) > 5000) st.push(['calendar', 'Toplam geçen', fmtMs(wall)]);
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
    <span><span class="dot ${active ? 'on' : ''}"></span>${active ? active + ' indirme sürüyor' : 'Boşta'}${queued ? ' · ' + queued + ' sırada' : ''}</span>
    <span>${ic('zap', '').replace('class="i ', 'style="width:13px;height:13px;vertical-align:-2px;margin-right:4px" class="i ')}${S.settings.useAria2 ? S.settings.connections + ' bağlantı hızlandırma açık' : 'Hızlandırma kapalı'}</span>
    ${S.settings.schedEnabled ? `<span class="sched" title="Zamanlanmış indirmeler bu saatlerde iner">${ic('clock')}Zamanlayıcı ${esc(schedText())}${schedOpen() ? ' · şu an açık' : ''}</span>` : ''}
    <span class="spacer"></span>
    <button class="after ${S.afterDone ? 'on' : ''}" id="sAfter" title="Bütün indirmeler bitince ne olsun?">${ic(S.afterDone ? 'power' : 'moon')}${AFTER_TEXT[S.afterDone] || 'Bitince: hiçbir şey'}</button>
    ${conn ? `<span>${conn} tarayıcı bağlı</span>` : ''}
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
  const key = JSON.stringify(S.components.map((c) => [c.id, c.installed, c.busy, Math.round(c.progress || 0), c.error || ''])) + S.os;
  if (el._key === key) return;
  el._key = key;
  const missing = S.components.filter((c) => !c.installed && (c.id === 'ffmpeg' || c.id === 'deno' || c.id === 'ytdlp'));
  if (!missing.length || S.os !== 'windows' && !missing.some((c) => c.id === 'ytdlp')) { el.innerHTML = ''; return; }
  const busy = missing.filter((c) => c.busy);
  if (busy.length) {
    const avg = busy.reduce((s, c) => s + (c.progress || 0), 0) / busy.length;
    el.innerHTML = `<div class="banner">${ic('package')}<div class="txt"><b>Ek bileşenler indiriliyor…</b><span>${busy.map((c) => esc(c.name)).join(', ')} — bu yalnızca bir kez yapılır.</span></div><div class="bar"><i style="width:${avg}%"></i></div><b class="num">${avg.toFixed(0)}%</b></div>`;
    return;
  }
  const err = missing.find((c) => c.error);
  el.innerHTML = `<div class="banner">${ic('package')}<div class="txt"><b>${missing.map((c) => esc(c.name)).join(' ve ')} eksik</b><span>${err ? esc(err.error) : 'YouTube\'da tüm kaliteler ve MP3 dönüştürme için gerekli. Bir kez indirilir.'}</span></div><button class="btn primary sm" id="bInstMissing">${ic('download')}Şimdi kur</button></div>`;
  $('#bInstMissing').onclick = () => api('/api/components/install', { id: 'missing' }).catch((e) => toast(e.message, 'error'));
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
  const name = n === 1 ? '“' + esc((S.downloads.get(ids[0]) || {}).title || '') + '”' : n + ' indirme';
  const ov = modal(`<div class="modal-head"><h3>Silinsin mi?</h3></div>
    <div class="modal-body"><p style="margin:0 0 14px;line-height:1.5">${name} listeden kaldırılacak.</p>
    <label class="check"><input type="checkbox" id="delFile" ${withFile ? 'checked' : ''}> İndirilen dosyaları da bilgisayardan sil</label></div>
    <div class="modal-foot"><button class="btn outline" data-x>Vazgeç</button><button class="btn danger" data-ok>${ic('trash')}Sil</button></div>`);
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
    sel: new Set(), watch: '', playFile: -1 };
  const ov = modal(`<div class="modal-head"><h3>Yeni indirme</h3><button class="btn icon" data-x>${ic('x')}</button></div>
    <div class="modal-body">
      <div class="field">${ic('link')}<input id="aUrl" placeholder="Video, dosya ya da magnet bağlantısını yapıştır" spellcheck="false">
        <button class="btn sm outline" id="aPaste">${ic('clipboard')}Yapıştır</button>
        <button class="btn sm outline" id="aTorFile" title=".torrent dosyası seç">${ic('magnet')}.torrent</button><input type="file" id="aTorInput" accept=".torrent,application/x-bittorrent" hidden></div>
      <div id="aBody"></div>
    </div>
    <div class="modal-foot"><button class="btn outline hidden" id="aBrowser" title="Bu dosyayı tarayıcı indirsin">${ic('globe')}Tarayıcıya bırak</button><span class="spacer"></span><button class="btn outline" data-x>İptal</button><button class="btn outline" id="aLater" disabled>Sonra indir</button><button class="btn primary" id="aGo" disabled>${ic('download')}Şimdi indir</button></div>`);
  addOv = ov;
  $('#aBrowser', ov).onclick = async () => {
    try { await api('/api/leave-to-browser', { url: st.url }); ov.close(); toast('Tarayıcıda açıldı', 'info', 2200); } catch (e) { toast(e.message, 'error'); }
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
    try { const t = (await navigator.clipboard.readText()).trim(); if (t) { inp.value = t; analyze(); } } catch (_) { toast('Panoya erişilemedi', 'error'); }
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
    if (f.size > 20 * 1024 * 1024) { st.err = 'Bu dosya bir .torrent için çok büyük.'; draw(); return; }
    const my = ++st.req;
    st.loading = true; st.err = ''; st.a = null; inp.value = f.name; draw();
    try {
      const data = await new Promise((res, rej) => { const r = new FileReader(); r.onload = () => res(r.result); r.onerror = rej; r.readAsDataURL(f); });
      const a = await api('/api/torrent/upload', { name: f.name, data });
      if (my !== st.req) return;
      inp.value = a.url || f.name;
      setTorrent(a);
    } catch (e) { if (my === st.req) st.err = e.message || 'Dosya okunamadı'; }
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
    if (!isUrl(url)) { st.err = 'Geçerli bir bağlantı gir (http:// ya da https:// ile başlamalı).'; st.a = null; draw(); return; }
    st.url = url; st.loading = true; st.err = ''; st.a = null;
    const my = ++st.req;
    draw();
    try {
      const a = await api('/api/analyze', { url, playlist: st.playlist, cookieId: st.cookieId });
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
      return `<div class="qgrid"><button class="q on"><b>MP3 · En iyi ses</b><span>${a.audioSize ? '~' + fmtBytes(a.audioSize) : 'Boyut bilinmiyor'}</span></button></div>`;
    }
    const qs = [{ id: 'best', label: 'En iyi', size: a.qualities && a.qualities[0] ? a.qualities[0].size : 0 }, ...(a.qualities || [])];
    return `<div class="qgrid">${qs.map((q) => `<button class="q ${st.quality === q.id ? 'on' : ''}" data-q="${q.id}">
      <b>${esc(q.label)}${q.badge ? `<span class="badge">${esc(q.badge)}</span>` : ''}</b><span>${q.size ? '~' + fmtBytes(q.size) : (q.id === 'best' ? 'Otomatik' : '—')}</span></button>`).join('')}</div>`;
  }

  function segRow() {
    const yt = isYouTube(st.url);
    const n = S.settings.connections || 8;
    const hint = yt
      ? 'YouTube çok bağlantıyı yavaşlatabildiği için varsayılan olarak kapalı.'
      : (st.segmented ? `Dosya ${n} parçaya bölünüp aynı anda iner.` : 'Tek bağlantıyla iner (bazı sunucularda daha kararlı).');
    return `<label class="opt" style="cursor:pointer;margin-top:10px;padding:10px 12px;border:1px solid var(--border);border-radius:10px;background:var(--panel-2)">
      <div class="t"><b>${ic('zap').replace('class="i ', 'style="width:15px;height:15px;vertical-align:-3px;margin-right:5px;color:var(--accent)" class="i ')}Parçalı indirme${st.segmented ? ` <span class="chip blue">${n} bağlantı</span>` : ''}</b><span>${hint}</span></div>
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
      body.innerHTML = `<div class="info-card"><div class="thumbwrap skel"></div><div><div class="skel" style="height:18px;width:85%"></div><div class="skel" style="height:14px;width:45%;margin-top:10px"></div><div class="loading" style="padding:16px 0 0"><div class="spin"></div>${tor ? 'Torrent bilgisi alınıyor… Magnet bağlantılarında eşler aranırken bu 1-2 dakika sürebilir.' : 'Bağlantı çözümleniyor…'}</div></div></div>`;
      return;
    }
    if (st.err) {
      body.innerHTML = `<div class="note err">${ic('alert')}<div>${esc(st.err)}<div style="margin-top:8px"><button class="btn sm outline" id="aRetry">${ic('refresh')}Tekrar dene</button></div></div></div>`;
      $('#aRetry', ov).onclick = () => analyze();
      return;
    }
    const a = st.a;
    if (!a) {
      body.innerHTML = `<div class="note">${ic('info')}<div>Bağlantıyı yapıştırınca video bilgileri otomatik gelir. YouTube, Instagram, TikTok, X, Facebook, Vimeo ve 1000'den fazla site desteklenir. Doğrudan dosya bağlantıları (zip, exe, pdf…) da çok bağlantıyla hızlı iner. <b>Magnet</b> bağlantısı yapıştırabilir ya da bir <b>.torrent</b> dosyasını buraya sürükleyebilirsin.</div></div>`;
      return;
    }
    if (a.kind === 'torrent') { drawTorrent(a, body); return; }
    const isFile = a.kind === 'file';
    const isPl = a.kind === 'playlist';
    const thumb = a.thumbnail ? `<img src="${esc(a.thumbnail)}" referrerpolicy="no-referrer" onerror="this.remove()">` : ic(isFile ? 'file' : isPl ? 'layers' : 'video');
    body.innerHTML = `
      <div class="info-card">
        <div class="thumbwrap">${thumb}${a.duration ? `<span class="dur">${fmtDur(a.duration)}</span>` : ''}${isPl ? `<span class="dur">${a.count} video</span>` : ''}</div>
        <div style="min-width:0">
          <div class="t">${esc(a.title || a.fileName || st.url)}</div>
          <div class="meta">${st.fromBrowser && isFile ? `<span class="chip blue">${esc(st.fromBrowser)} indirmesi</span>` : ''}<span class="chip">${esc(a.site || '')}</span>${a.uploader ? esc(a.uploader) : ''}${isFile && a.size ? ' · ' + fmtBytes(a.size) : ''}${a.isLive ? ' · <b style="color:var(--bad)">CANLI</b>' : ''}</div>
          ${!isFile ? `<div style="margin-top:12px" class="seg"><button data-m="video" class="${st.mode === 'video' ? 'on' : ''}">${ic('video')}Video</button><button data-m="audio" class="${st.mode === 'audio' ? 'on' : ''}">${ic('music')}Sadece ses (MP3)</button></div>` : ''}
        </div>
      </div>
      ${a.inPlaylist ? `<label class="check note" style="cursor:pointer">${'<input type="checkbox" id="aPl">'}<div><b style="color:var(--text)">Bu video bir oynatma listesinde.</b> Tüm listeyi indirmek için işaretle.</div></label>` : ''}
      ${isPl ? `<div class="lbl">Listedeki videolar</div><div class="pl-list">${(a.entries || []).map((t, i) => `<div><b>${i + 1}.</b>${esc(t)}</div>`).join('')}</div>` : ''}
      ${!isFile ? `<div class="lbl">${st.mode === 'audio' ? 'Ses kalitesi' : 'Görüntü kalitesi'}</div>${qualityHtml(a)}` : ''}
      ${segRow()}
      ${!isFile && st.mode === 'video' ? `<label class="opt" style="cursor:pointer;margin-top:8px;padding:10px 12px;border:1px solid var(--border);border-radius:10px;background:var(--panel-2)">
        <div class="t"><b>${ic('cc').replace('class="i ', 'style="width:15px;height:15px;vertical-align:-3px;margin-right:5px;color:var(--accent)" class="i ')}Altyazıyı da indir</b><span>${esc(langNames(S.settings.subLangs))} altyazı varsa videonun içine eklenir, ayrıca .srt dosyası olarak yanına kaydedilir.</span></div>
        <span class="switch"><input type="checkbox" id="aSubs" ${st.subs ? 'checked' : ''}><span></span></span></label>` : ''}
      ${S.settings.schedEnabled ? `<label class="opt" style="cursor:pointer;margin-top:8px;padding:10px 12px;border:1px solid var(--border);border-radius:10px;background:var(--panel-2)">
        <div class="t"><b>${ic('clock').replace('class="i ', 'style="width:15px;height:15px;vertical-align:-3px;margin-right:5px;color:var(--accent)" class="i ')}Zamanlayıcıya bırak</b><span>${schedOpen() ? 'Zamanlayıcı şu an açık, hemen başlar; ' + esc(schedText().split('–')[1] || '') + ' olunca duraklar.' : esc(schedText()) + ' arasında iner.'}</span></div>
        <span class="switch"><input type="checkbox" id="aSched" ${st.sched ? 'checked' : ''}><span></span></span></label>` : ''}
      ${!isPl ? `<div class="lbl">Dosya adı</div><div class="field"><input id="aName" value="${esc(st.fileName)}" spellcheck="false">${!isFile ? `<span class="chip">${st.mode === 'audio' ? '.mp3' : '.mp4'}</span>` : ''}</div>` : ''}
      <div class="lbl">Kayıt yeri</div>
      <div class="path"><div class="p" title="${esc(st.dir)}">${esc(st.dir)}</div><button class="btn outline sm" id="aDir">${ic('folder')}Değiştir</button></div>`;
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
    if (st.a && st.a.kind === 'torrent' && st.watch) return ic('playCircle') + (st.watch === 'watch' ? 'İzle' : 'İzle ve indir');
    return st.sched && !schedOpen() ? ic('clock') + 'Zamanla' : ic('download') + 'Şimdi indir';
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
          <div class="meta"><span class="chip blue">Torrent</span>${fmtBytes(a.size)} · ${files.length} dosya${vids.length ? ` · ${vids.length} video` : ''}</div>
          <div class="cell-muted" style="font-size:12px;margin-top:8px">${ic('shield').replace('class="i ', 'style="width:13px;height:13px;vertical-align:-2px" class="i ')} Sadece indirir, hiç paylaşmaz (yükleme yapılmaz).</div>
        </div>
      </div>
      ${vids.length ? `<div class="lbl">Ne yapmak istersin?</div>
        <div class="tchoices">
          ${choice('watch', 'playCircle', 'Sadece izle', 'İzlerken iner, oynatıcıyı kapatınca silinir.')}
          ${choice('both', 'video', 'İzle ve indir', 'Hemen izlemeye başla, dosya bilgisayarına da kaydedilsin.')}
          ${choice('', 'download', 'Sadece indir', 'Normal indir, sonra istediğin zaman aç.')}
        </div>
        ${st.watch && vids.length > 1 ? `<div class="lbl">İzlenecek video</div><select class="inp" id="aPlay" style="width:100%">${vids.map((f) => `<option value="${f.index}" ${f.index === st.playFile ? 'selected' : ''}>${esc(f.path)} (${fmtBytes(f.size)})</option>`).join('')}</select>` : ''}` : ''}
      ${watchOnly ? `<div class="note" style="margin-top:12px">${ic('info')}<div>Yalnızca seçtiğin video (ve yanındaki altyazı) geçici olarak iner. İzlediğin yerin parçaları önce gelir.</div></div>` : `
      <div class="lbl" style="display:flex;align-items:center;gap:10px">Dosyalar <span class="cell-muted" style="text-transform:none;letter-spacing:0;font-weight:500">${st.sel.size} seçili · ${fmtBytes(selSize)}</span><span class="spacer"></span>
        <button class="link-btn" id="aAll">Tümü</button><button class="link-btn" id="aNone">Hiçbiri</button>${vids.length ? '<button class="link-btn" id="aVids">Sadece videolar</button>' : ''}</div>
      <div class="tfiles">${files.map((f) => `<label class="tfile ${f.video ? 'vid' : ''}"><input type="checkbox" data-f="${f.index}" ${st.sel.has(f.index) ? 'checked' : ''}>${fileIcon(f)}<span class="p" title="${esc(f.path)}">${esc(f.path)}</span><span class="s num">${fmtBytes(f.size)}</span></label>`).join('')}</div>
      ${S.settings.schedEnabled && !st.watch ? `<label class="opt" style="cursor:pointer;margin-top:8px;padding:10px 12px;border:1px solid var(--border);border-radius:10px;background:var(--panel-2)">
        <div class="t"><b>${ic('clock').replace('class="i ', 'style="width:15px;height:15px;vertical-align:-3px;margin-right:5px;color:var(--accent)" class="i ')}Zamanlayıcıya bırak</b><span>${esc(schedText())} arasında iner.</span></div>
        <span class="switch"><input type="checkbox" id="aSched" ${st.sched ? 'checked' : ''}><span></span></span></label>` : ''}
      <div class="lbl">Kayıt yeri</div>
      <div class="path"><div class="p" title="${esc(st.dir)}">${esc(st.dir)}</div><button class="btn outline sm" id="aDir">${ic('folder')}Değiştir</button></div>`}`;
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
    if (st.watch && st.playFile < 0) { toast('İzlenecek video yok', 'error'); return; }
    try {
      const d = await api('/api/add', {
        kind: 'torrent', torrentId: a.torrentId, files: st.watch === 'watch' ? [st.playFile] : [...st.sel], watch: st.watch,
        playFile: st.watch ? st.playFile : -1, dir: st.dir, paused: !st.watch && paused, title: a.title || '',
        scheduled: !st.watch && !!(S.settings.schedEnabled && st.sched),
      });
      ov.close();
      S.filter = 'all';
      if (st.watch) openPlayer(d, st.playFile);
      else toast(paused ? 'Listeye eklendi' : 'Torrent indirmesi başladı', 'success', 2200);
    } catch (e) {
      if (e.message && /zaten/i.test(e.message)) toast('Bu torrent zaten listede', 'info'); else toast(e.message, 'error');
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
      toast(paused ? 'Listeye eklendi' : later ? 'Zamanlandı: ' + schedText() : 'İndirme başladı', 'success', 2200);
    } catch (e) { toast(e.message, 'error'); }
  }

  const BROWSER_NAMES = { chrome: 'Chrome', edge: 'Edge', brave: 'Brave', opera: 'Opera', operagx: 'Opera GX', vivaldi: 'Vivaldi', yandex: 'Yandex' };
  ov.ctl = {
    setUrl(url, pf = {}) {
      if (pf.analysis) { st.req++; st.loading = false; inp.value = pf.analysis.url || ''; setTorrent(pf.analysis); draw(); return; }
      inp.value = url; st.mediaUrl = pf.mediaUrl || ''; st.referer = pf.referer || ''; st.cookieId = pf.cookieId || ''; st.triedMedia = false; st.playlist = false;
      st.userAgent = pf.userAgent || '';
      st.fromBrowser = pf.file ? (BROWSER_NAMES[pf.browser] || 'Tarayıcı') : '';
      if (pf.file) {
        // a download captured from the browser: no need to analyse, show it for confirmation
        st.req++;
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
  m.innerHTML = '<div class="side-title" style="padding:6px 10px 4px">Hangi video?</div>' + vids.map((f) => `<button data-i="${f.index}" title="${esc(f.path)}">${ic('playCircle')}<span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;max-width:360px">${esc(f.path.split('/').pop())}</span><span class="cell-muted num" style="margin-left:auto;padding-left:12px">${fmtBytes(f.size)}</span></button>`).join('');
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
      <button class="btn sm ghost" id="plExt" title="VLC / PotPlayer gibi kurulu bir oynatıcıda aç">${ic('external')}Harici oynatıcı</button>
      <button class="btn icon ghost" id="plClose" title="Kapat (Esc)">${ic('x')}</button></div>
    <div class="pl-stage" id="plStage">
      <video id="plVideo" playsinline preload="auto"></video>
      <div class="pl-wait" id="plWait"><div class="spin"></div><div id="plWaitText">Hazırlanıyor…</div></div>
      <div class="pl-err hidden" id="plErr"></div>
      <div class="pl-bar" id="plBar">
        <div class="pl-seek" id="plSeek"><div class="pl-buf" id="plBuf"></div><div class="pl-fill" id="plFill"></div><div class="pl-knob" id="plKnob"></div><div class="pl-tip num" id="plTip"></div></div>
        <div class="pl-ctrls">
          <button class="pl-b" id="plPlay" title="Oynat / Duraklat (Boşluk)">${ic('play')}</button>
          <button class="pl-b" id="plBack" title="10 sn geri (←)">${ic('back10')}</button>
          <button class="pl-b" id="plFwd" title="10 sn ileri (→)">${ic('fwd10')}</button>
          <button class="pl-b" id="plMute" title="Ses (M)">${ic('volume')}</button>
          <input type="range" class="pl-vol" id="plVol" min="0" max="1" step="0.02">
          <span class="pl-time num" id="plTime">0:00 / 0:00</span>
          <span class="spacer"></span>
          <select class="pl-sel hidden" id="plAudio" title="Ses dili"></select>
          <select class="pl-sel hidden" id="plSubs" title="Altyazı"></select>
          <button class="pl-b" id="plFs" title="Tam ekran (F)">${ic('expand')}</button>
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
    e.innerHTML = `${ic('alert')}<div>${esc(msg)}</div><button class="btn outline sm" id="plErrExt">${ic('external')}Harici oynatıcıda aç</button>`;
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
    t.kind = 'subtitles'; t.srclang = 'tr'; t.label = 'Altyazı'; t.default = true;
    t.src = `/api/subs/${d.id}/${P.sub}?offset=${P.mode === 'direct' ? 0 : P.offset}`;
    v.appendChild(t);
    t.addEventListener('load', () => { t.track.mode = 'showing'; placeCues(); });
    setTimeout(() => { if (t.track) t.track.mode = 'showing'; }, 50);
  }
  function load(t, play = true) {
    $('#plErr', ov).classList.add('hidden');
    waitMsg(d.kind === 'torrent' ? 'Parçalar indiriliyor…' : 'Yükleniyor…');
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
    if (i < order.length - 1 && P.info && !(P.info.note || '').includes('FFmpeg kurulu değil')) {
      const t = cur();
      P.mode = order[i + 1];
      if (P.mode === 'transcode' && !P.info.encoder) P.info.encoder = 'libx264';
      load(t);
      return;
    }
    showErr('Bu video programın içinde oynatılamadı. Harici bir oynatıcıyla (VLC gibi) açabilirsin.');
  }
  async function openExternal() {
    try { await api('/api/open-player', { id: d.id, file: fileIndex }); v.pause(); toast('Harici oynatıcıda açıldı', 'success', 2500); } catch (e) { toast(e.message, 'error', 7000); }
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
      $('#plStats', ov).textContent = `%${(live.progress || 0).toFixed(1)} · ${live.speed ? fmtSpeed(live.speed) : '—'} · ${live.connections || 0} eş`;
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
    else if (k === 'm' || k === 'M') { v.muted = !v.muted; paint(); }
    else return;
    wake();
  };
  document.addEventListener('keydown', keys, true);

  // ----- video events -----
  v.addEventListener('waiting', () => waitMsg(d.kind === 'torrent' ? 'Parçalar indiriliyor…' : 'Yükleniyor…'));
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
    if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
    v.pause(); v.removeAttribute('src'); v.load();
    // the engine ends "watching" once the stream is closed: "Sadece izle" is deleted, other
    // torrents go back to normal order (and a paused one pauses again)
    if (d.kind === 'torrent') api('/api/watch/stop', { id: d.id }).catch(() => {});
  };
  $('#plClose', ov).onclick = () => ov.close();

  // ----- start: find out how to play it -----
  (async () => {
    waitMsg(d.kind === 'torrent' ? 'Videonun ilk parçaları indiriliyor… (eş sayısına göre birkaç saniye sürebilir)' : 'Hazırlanıyor…');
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
        sEl.innerHTML = '<option value="-1">Altyazı yok</option>' + info.subs.map((t) => `<option value="${t.index}">${esc(t.label)}</option>`).join('');
        sEl.classList.remove('hidden');
        const tr = info.subs.find((t) => /^Türkçe/.test(t.label)) || info.subs[0];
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
  edge: { dev: 'Sol menünün altındaki <b>Geliştirici modu</b>', load: '<b>Paketlenmemiş öğeyi yükle</b>' },
  opera: { dev: 'Sağ üstteki <b>Geliştirici modu</b>', load: '<b>Paketlenmemiş öğeyi yükle</b>' },
  operagx: { dev: 'Sağ üstteki <b>Geliştirici modu</b>', load: '<b>Paketlenmemiş öğeyi yükle</b>' },
  default: { dev: 'Sağ üstteki <b>Geliştirici modu</b>', load: 'Sol üstteki <b>Paketlenmemiş öğe yükle</b>' },
};
let prefsOv = null;
function openPrefs(tab = 'general') {
  if (prefsOv && document.body.contains(prefsOv)) { prefsOv.ctl.show(tab); return; }
  const tabs = [
    ['general', 'sliders', 'Genel'], ['look', 'palette', 'Görünüm'], ['speed', 'zap', 'Hız'], ['sched', 'clock', 'Zamanlayıcı'],
    ['ext', 'puzzle', 'Tarayıcı eklentileri'], ['comp', 'package', 'Bileşenler'], ['about', 'info', 'Hakkında'],
  ];
  const ov = modal(`<nav class="prefs-nav"><h3>Tercihler</h3>${tabs.map((t) => `<div class="cat" data-t="${t[0]}">${ic(t[1])}<span>${t[2]}</span></div>`).join('')}</nav>
    <div class="prefs-main"><div class="modal-body" id="pBody"></div><div class="modal-foot"><span class="cell-muted" style="font-size:12px;margin-right:auto">Değişiklikler otomatik kaydedilir.</span><button class="btn primary" data-x>Tamam</button></div></div>`, 'prefs');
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
      b.innerHTML = `<h4>Genel</h4><p class="sub">İndirmelerin nereye kaydedileceği ve programın nasıl davranacağı.</p>
        <div class="lbl" style="margin-top:0">Varsayılan indirme klasörü</div>
        <div class="path" style="margin-bottom:6px"><div class="p" title="${esc(s.downloadDir)}">${esc(s.downloadDir)}</div><button class="btn outline sm" id="pDir">${ic('folder')}Değiştir</button></div>
        ${opt('Türüne göre alt klasörlere ayır', 'Video, Müzik, Arşiv, Programlar… klasörleri otomatik oluşturulur.', sw('subfolderByType'))}
        ${opt('Aynı anda en fazla indirme', 'Fazlası sıraya girer.', `<div class="stepper"><button data-st="-1">−</button><span class="num" id="pMax">${s.maxConcurrent}</span><button data-st="1">+</button></div>`)}
        ${opt('İndirme bitince bildirim göster', 'Ekranın sağ altında küçük bir bildirim çıkar.', sw('notify'))}
        ${opt('Kapatınca sistem tepsisinde çalışsın', 'Pencereyi kapatsan da indirmeler sürer; saat yanındaki simgeden açarsın.', sw('closeToTray'))}
        ${opt('Windows açılışında başlat', 'Tepside sessizce başlar, eklentiden gelen videoları hemen yakalar.', sw('startWithWindows'))}
        ${opt('Magnet ve .torrent dosyalarını Hızlı İndir açsın', 'Magnet bağlantılarına tıklayınca ya da bir .torrent dosyasına çift tıklayınca Hızlı İndir açılır. Torrentler sadece indirilir, hiç paylaşılmaz.', sw('torrentHandler'))}
        ${opt('Kopyalanan bağlantıları yakala', 'Bir video ya da dosya bağlantısı kopyaladığında köşede “İndireyim mi?” bildirimi çıkar (IDM gibi). Sıradan sayfa bağlantıları için çıkmaz.', sw('clipboardWatch'))}
        ${opt('Altyazı dilleri', 'Yeni indirme penceresinde “Altyazıyı da indir” seçilince bu diller alınır. Virgülle ayır (tr, en, de…).', `<input class="inp" id="pSubs" value="${esc(s.subLangs || 'tr,en')}" style="width:150px" spellcheck="false">`)}`;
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
      b.innerHTML = `<h4>Görünüm</h4><p class="sub">Programın renklerini seç. Tarayıcı eklentisindeki indirme düğmesi de aynı rengi alır.</p>
        ${opt('Tema', '', `<div class="seg"><button data-th="dark" class="${s.theme !== 'light' ? 'on' : ''}">Koyu</button><button data-th="light" class="${s.theme === 'light' ? 'on' : ''}">Açık</button></div>`)}
        <div class="lbl">Renk paleti</div>
        <div class="swatches">${S.palettes.map((p) => `<button class="swatch ${pal === p.id ? 'on' : ''}" data-pal="${p.id}" title="${p.id === 'blue' ? 'Varsayılan tema' : ''}"><i style="background:linear-gradient(135deg,${p.accent},${p.accent2})"></i><span>${esc(p.name)}</span></button>`).join('')}
          <label class="swatch ${pal === 'custom' ? 'on' : ''}" data-pal="custom" title="Kendi rengini seç"><i style="background:linear-gradient(135deg,${custom},${shiftHue(custom, 32)})"></i><span>Kendi rengim…</span><input type="color" id="pColor" value="${custom}"></label></div>
        <div class="preview-card"><button class="btn primary sm">${ic('download')}Örnek düğme</button><div class="bar"><i style="width:62%"></i></div><span class="chip blue">1080p</span></div>`;
      b.querySelectorAll('[data-th]').forEach((x) => (x.onclick = () => { save({ theme: x.dataset.th }); S.settings.theme = x.dataset.th; applyTheme(); show('look'); }));
      b.querySelectorAll('button[data-pal]').forEach((x) => (x.onclick = () => { save({ palette: x.dataset.pal }); S.settings.palette = x.dataset.pal; applyTheme(); show('look'); }));
      const col = $('#pColor', ov);
      $('label[data-pal="custom"]', ov).onclick = (e) => { if (e.target !== col) { e.preventDefault(); col.click(); } };
      col.oninput = () => { S.settings.palette = 'custom'; S.settings.accentColor = col.value; applyTheme(); b.querySelectorAll('.swatch').forEach((x) => x.classList.toggle('on', x.dataset.pal === 'custom')); $('label[data-pal="custom"] i', ov).style.background = `linear-gradient(135deg,${col.value},${shiftHue(col.value, 32)})`; };
      col.onchange = () => save({ palette: 'custom', accentColor: col.value });
    }
    if (t === 'sched') {
      const days = new Set(s.schedDays && s.schedDays.length ? s.schedDays : [0, 1, 2, 3, 4, 5, 6]);
      const DN = [[1, 'Pzt'], [2, 'Sal'], [3, 'Çar'], [4, 'Per'], [5, 'Cum'], [6, 'Cmt'], [0, 'Paz']];
      b.innerHTML = `<h4>Zamanlayıcı</h4><p class="sub">Zamanlanmış indirmeler yalnızca seçtiğin saatlerde iner, saat dolunca duraklayıp bir sonraki gün kaldığı yerden devam eder. Gece interneti boşken indirmek için ideal. Yeni indirme penceresinde ya da listede sağ tıklayıp “Zamanlayıcıya bırak” de.</p>
        ${opt('Zamanlayıcıyı aç', '', sw('schedEnabled'))}
        <div class="opt"><div class="t"><b>Saat aralığı</b><span>Bitiş saati başlangıçtan önceyse gece yarısını geçer (örn. 23:00 – 07:00).</span></div>
          <div style="display:flex;align-items:center;gap:8px"><input class="inp num" type="time" id="pS1" value="${esc(s.schedStart || '02:00')}"><span class="cell-muted">–</span><input class="inp num" type="time" id="pS2" value="${esc(s.schedStop || '08:00')}"></div></div>
        <div class="opt" style="display:block"><div class="t"><b>Günler</b><span>Zamanlayıcı seçili günlerde çalışır (gece yarısını geçen aralık başladığı güne sayılır).</span></div>
          <div class="days" style="margin-top:10px">${DN.map(([n, l]) => `<button data-day="${n}" class="${days.has(n) ? 'on' : ''}">${l}</button>`).join('')}</div></div>
        <div class="note" style="margin-top:14px">${ic('info')}<div>İndirmeler bitince bilgisayarın uyumasını ya da kapanmasını istiyorsan alt çubuktaki <b>Bitince</b> düğmesini kullan.</div></div>`;
      bindSwitches(b);
      $('#pS1', ov).onchange = (e) => save({ schedStart: e.target.value });
      $('#pS2', ov).onchange = (e) => save({ schedStop: e.target.value });
      b.querySelectorAll('[data-day]').forEach((x) => (x.onclick = () => {
        x.classList.toggle('on');
        if (!b.querySelector('[data-day].on')) { x.classList.add('on'); toast('En az bir gün seçili olmalı', 'info', 2200); return; }
        const sel = [...b.querySelectorAll('[data-day].on')].map((y) => +y.dataset.day);
        save({ schedDays: sel.length === 7 ? [] : sel });
      }));
    }
    if (t === 'speed') {
      const c = s.connections || 8;
      b.innerHTML = `<h4>Hız</h4><p class="sub">IDM'in yaptığı gibi dosyayı parçalara bölüp aynı anda birden çok bağlantıyla indirir. Sunucunun tek bağlantıya koyduğu sınırı aşar; internet paketinin hızını geçemez.</p>
        ${opt('Çok bağlantılı hızlandırma (aria2)', 'Kapatırsan her dosya tek bağlantıyla iner.', sw('useAria2'))}
        <div class="opt" style="display:block"><div class="t"><b>Dosya başına bağlantı sayısı</b><span>8 çoğu site için ideal. 16 daha hızlı olabilir ama bazı siteler geçici engel koyabilir.</span></div>
          <div class="range-row" style="margin-top:12px"><input type="range" min="1" max="16" value="${c}" id="pConn"><output class="num" id="pConnV">${c}</output></div>
          <div class="speed-demo" id="pDemo"></div></div>
        ${opt('Hız sınırı', 'İnterneti başka işler için de kullanıyorsan indirme hızını sınırla. 0 = sınırsız.', `<div style="display:flex;align-items:center;gap:8px"><input class="inp num" type="number" min="0" step="100" id="pLimit" value="${s.speedLimitKB || 0}" style="width:110px;min-width:0"><span class="cell-muted">KB/s</span></div>`)}
        ${opt('Varsayılan kalite', 'Yeni indirme penceresinde önceden seçili gelir.', `<select class="inp" id="pQ">${['best', '2160', '1440', '1080', '720', '480', '360'].map((q) => `<option value="${q}" ${s.defaultQuality === q ? 'selected' : ''}>${q === 'best' ? 'En iyi' : q + 'p'}</option>`).join('')}</select>`)}
        ${opt('Varsayılan tür', '', `<select class="inp" id="pMode"><option value="video" ${s.defaultMode !== 'audio' ? 'selected' : ''}>Video</option><option value="audio" ${s.defaultMode === 'audio' ? 'selected' : ''}>Sadece ses (MP3)</option></select>`)}
        ${opt('Her yerde açılan MP4 (H.264)', 'Videoyu telefon, TV ve her oynatıcıda sorunsuz açılan formatta tercih eder.', sw('compatMP4'))}`;
      bindSwitches(b);
      const demo = () => {
        const n = +$('#pConn', ov).value;
        $('#pDemo', ov).innerHTML = `<span>Tek bağlantı</span><div class="bar slow"><i style="width:${100 / 16}%"></i></div><span>${n} bağlantı</span><div class="bar"><i style="width:${(n / 16) * 100}%"></i></div>`;
      };
      demo();
      $('#pConn', ov).oninput = (e) => { $('#pConnV', ov).textContent = e.target.value; demo(); };
      $('#pConn', ov).onchange = (e) => save({ connections: +e.target.value });
      $('#pLimit', ov).onchange = (e) => save({ speedLimitKB: Math.max(0, parseInt(e.target.value, 10) || 0) });
      $('#pQ', ov).onchange = (e) => save({ defaultQuality: e.target.value });
      $('#pMode', ov).onchange = (e) => save({ defaultMode: e.target.value });
    }
    if (t === 'ext') {
      b.innerHTML = `<h4>Tarayıcı eklentileri</h4><p class="sub">Eklenti, sitelerdeki videoların üstüne <b>⬇</b> indirme düğmesi koyar ve bağlantıyı tek tıkla buraya gönderir. Giriş gerektiren videolar için tarayıcıdaki oturumunu da kullanır.<br><span style="color:var(--warn)">Programı güncelledikten sonra</span> tarayıcının eklentiler sayfasında Hızlı İndir'in <b>↻ yenile</b> simgesine bir kez bas (ya da tarayıcıyı kapatıp aç).</p>
        ${opt('Eklentiden gelenleri sormadan indir', 'Açıksa videolar ve tarayıcıdan yakalanan dosyalar onay penceresi açılmadan, varsayılan ayarlarla hemen kuyruğa eklenir.', sw('quickExtDownloads'))}
        ${opt('Tarayıcı indirmelerini yakala', 'Tarayıcıda başlayan dosya indirmelerini Hızlı İndir devralır (IDM gibi). Program kapalıysa tarayıcı normal şekilde indirir; aynı dosya asla iki kez inmez.', sw('captureDownloads'))}
        ${opt('Şundan küçük dosyaları tarayıcıya bırak', '0 = hepsini yakala.', `<div style="display:flex;align-items:center;gap:8px"><input class="inp num" type="number" min="0" step="100" id="pCapMin" value="${s.captureMinKB || 0}" style="width:100px;min-width:0"><span class="cell-muted">KB</span></div>`)}
        ${opt('Yakalanmayacak dosya türleri', 'Boşlukla ayır. Örn: jpg png gif', `<input class="inp" id="pCapSkip" value="${esc(s.captureSkipExts || '')}" style="width:230px" spellcheck="false">`)}
        <div class="lbl">Tarayıcılar</div><div class="browsers" id="pBrowsers"><div class="loading"><div class="spin"></div>Tarayıcılar aranıyor…</div></div>`;
      bindSwitches(b);
      $('#pCapMin', ov).onchange = (e) => save({ captureMinKB: Math.max(0, parseInt(e.target.value, 10) || 0) });
      $('#pCapSkip', ov).onchange = (e) => save({ captureSkipExts: e.target.value.trim() });
      loadBrowsers();
    }
    if (t === 'comp') {
      b.innerHTML = `<h4>Bileşenler</h4><p class="sub">Programın kullandığı ücretsiz, açık kaynak araçlar. Siteler sık değiştiği için yt-dlp'yi güncel tutmak önemli.</p>
        ${opt('yt-dlp\'yi otomatik güncelle', 'Program açılırken günde bir kez yeni sürüm var mı bakar.', sw('autoUpdateYtdlp'))}
        <div id="pComps"></div>
        <div style="margin-top:14px;display:flex;gap:8px"><button class="btn outline sm" id="pCheck">${ic('refresh')}Güncellemeleri denetle</button></div>`;
      bindSwitches(b);
      drawComps();
      $('#pCheck', ov).onclick = async (e) => {
        e.target.disabled = true;
        try {
          const r = await api('/api/check-updates', {});
          if (r.update) {
            toast(`yt-dlp ${r.latest} sürümü var, güncelleniyor…`, 'info');
            await api('/api/components/install', { id: 'ytdlp' });
          } else toast('yt-dlp güncel (' + (r.current || r.latest) + ')', 'success');
        } catch (er) { toast(er.message, 'error'); }
        e.target.disabled = false;
      };
    }
    if (t === 'about') {
      b.innerHTML = `<div class="about"><img src="logo.svg" alt=""><h2>Hızlı İndir</h2><div class="cell-muted">Sürüm ${esc(S.version)}</div>
        <div class="credit">${ic('heart').replace('class="i ', 'style="width:13px;height:13px;vertical-align:-2px;color:var(--bad)" class="i ')} <b>Mehmet Onurlu</b> tarafından <b>Claude</b> ile yapıldı</div>
        <p class="sub" style="max-width:460px;margin:18px auto;line-height:1.6">Videoları ve dosyaları çok bağlantıyla hızlıca indiren, reklamsız ve ücretsiz indirme yöneticisi. Arka planda yt-dlp, aria2, FFmpeg ve Deno kullanır.<br><br>DRM korumalı platformlar (Netflix, Disney+, Prime, Exxen…) desteklenmez. İndirdiğin içerikleri kişisel kullanım için sakla.</p>
        <button class="btn outline" id="pQuit">${ic('power')}Programdan tamamen çık</button></div>`;
      $('#pQuit', ov).onclick = () => {
        const active = [...S.downloads.values()].some((d) => ACTIVE.has(d.status));
        if (!active || confirm('Devam eden indirmeler duraklatılacak. Çıkılsın mı?')) api('/api/quit', {});
      };
    }
  }

  function drawComps() {
    const el = $('#pComps', ov); if (!el) return;
    el.innerHTML = S.components.map((c) => `<div class="comp">
      <div><b>${esc(c.name)}</b> ${c.installed ? `<span class="pill ok">${c.version ? esc(c.version) : 'Kurulu'}</span>` : '<span class="pill no">Kurulu değil</span>'}
        <div class="d">${esc(c.desc)} · ${esc(c.size)}</div>${c.error ? `<div class="d" style="color:var(--bad)">${esc(c.error)}</div>` : ''}${c.busy ? `<div class="d">${esc(c.message || '')}</div>` : ''}</div>
      <div>${c.busy ? '<div class="spin"></div>' : `<button class="btn ${c.installed ? 'outline' : 'primary'} sm" data-c="${c.id}">${ic(c.installed ? 'refresh' : 'download')}${c.installed ? (c.id === 'ytdlp' ? 'Güncelle' : 'Yeniden kur') : 'Kur'}</button>`}</div>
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
      const connected = br.lastSeen ? `<span class="pill ok">${ic('check').replace('class="i ', 'style="width:11px;height:11px;vertical-align:-1px" class="i ')} Bağlı</span>` : '';
      const status = !br.supported ? `<span>${esc(br.note || 'Desteklenmiyor')}</span>` : br.installed ? '<span>Bilgisayarında bulundu</span>' : '<span>Bulunamadı</span>';
      const btn = br.supported && br.installed ? `<button class="btn ${br.lastSeen ? 'outline' : 'primary'} sm" data-b="${br.id}">${ic('puzzle')}${br.lastSeen ? 'Yeniden kur' : 'Eklentiyi kur'}</button>` : '';
      return `<div class="bcard ${!br.installed || !br.supported ? 'dim' : ''}"><div class="top"><div class="blogo" style="background:${col}">${letter}</div>
        <div class="nm"><b>${esc(br.name)}</b>${status}</div>${connected}</div>${btn ? `<div>${btn}${br.lastSeen ? ` <span class="cell-muted" style="font-size:11.5px">son bağlantı ${ago(br.lastSeen)}</span>` : ''}</div>` : ''}</div>
        ${guide && guide.id === br.id ? guideHtml(br) : ''}`;
    }).join('') || '<div class="cell-muted">Tarayıcı bulunamadı.</div>';
    el.querySelectorAll('[data-b]').forEach((x) => (x.onclick = () => installExt(x.dataset.b)));
    const cp = $('#gCopy', ov);
    if (cp) cp.onclick = () => navigator.clipboard.writeText(guide.path).then(() => toast('Klasör yolu kopyalandı', 'success'));
    const man = $('#gManual', ov);
    if (man) man.onclick = () => { guide.state = ''; guide.auto = false; navigator.clipboard.writeText(guide.path).catch(() => {}); drawBrowsers(); };
    const again = $('#gRetry', ov);
    if (again) again.onclick = () => installExt(guide.id, true);
  }
  function guideHtml(br) {
    const w = EXT_WORDS[br.id] || EXT_WORDS.default;
    const done = guide.state === 'done' || (br.lastSeen && br.lastSeen > guide.at);
    if (done) {
      return `<div class="guide">${'<h5>' + ic('checkCircle') + esc(br.name) + ' eklentisi bağlandı!</h5>'}<div class="cell-muted" style="font-size:12.8px;line-height:1.5">Artık videoların üst ortasında <b>⬇</b> indirme düğmesini göreceksin (sürükleyip istediğin yere koyabilirsin, fare videonun üstündeyken <b>Alt + D</b> de çalışır). Araç çubuğundaki yapboz simgesinden Hızlı İndir'i sabitlersen tek tıkla da kullanabilirsin.</div></div>`;
    }
    if (guide.state === 'running') {
      return `<div class="guide"><h5>${ic('puzzle')}${esc(br.name)} eklentisi otomatik kuruluyor</h5>
        <div style="display:flex;align-items:center;gap:10px;font-size:12.8px"><div class="spin"></div><b>${esc(guide.msg || 'Başlatılıyor…')}</b></div>
        <div class="cell-muted" style="margin-top:10px;font-size:12.5px;line-height:1.5">Açılan ${esc(br.name)} penceresinde <b>Geliştirici modu</b> açılıp eklenti klasörü kendiliğinden seçilecek. Bu birkaç saniye sürer; o sırada pencereleri kapatma ve klavyeye dokunma.</div>
        <div style="margin-top:10px"><button class="link-btn" id="gManual">Elle kurmak istiyorum</button></div></div>`;
    }
    const failed = guide.state === 'failed'
      ? `<div class="note err" style="margin:0 0 12px">${ic('alert')}<div><b>Otomatik kurulum tamamlanamadı:</b> ${esc(guide.msg || 'bilinmeyen hata')}<br>Aşağıdaki adımlarla bir dakikada elle bitirebilirsin.${guide.auto ? ` <button class="link-btn" id="gRetry">Tekrar dene</button>` : ''}</div></div>`
      : '';
    return `<div class="guide">${failed}<h5>${ic('puzzle')}${esc(br.name)} için son 4 adım</h5><ol>
      <li><div>${esc(br.name)} eklentiler sayfasında açıldı. Açılmadıysa adres çubuğuna <code>${esc(guide.page)}</code> yazıp Enter'a bas.</div></li>
      <li><div>${w.dev} anahtarını aç.</div></li>
      <li><div>${w.load} düğmesine tıkla.</div></li>
      <li><div>Açılan pencerenin altındaki <b>Klasör</b> kutusuna <b>Ctrl + V</b> yap (yol panoya kopyalandı) ve <b>Klasör Seç</b>'e bas.<div style="margin-top:6px;display:flex;gap:6px;align-items:center"><code>${esc(guide.path)}</code><button class="btn outline sm" id="gCopy">${ic('copy')}Kopyala</button></div></div></li>
    </ol><div class="cell-muted" style="margin-top:10px;font-size:12px">Eklenti bağlanınca burada otomatik ✓ işareti çıkacak.</div></div>`;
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

  ov.ctl = { show, drawComps, drawBrowsers, loadBrowsers, extEvent, get tab() { return cur; } };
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

// ---------------- scheduler & "bitince" helpers ----------------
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
const LANG_NAMES = { tr: 'Türkçe', en: 'İngilizce', de: 'Almanca', fr: 'Fransızca', es: 'İspanyolca', ar: 'Arapça', ru: 'Rusça', it: 'İtalyanca', ja: 'Japonca', ko: 'Korece', pt: 'Portekizce', nl: 'Felemenkçe', az: 'Azerice' };
function langNames(s) {
  const l = (s || 'tr,en').split(',').map((x) => LANG_NAMES[x] || x.toUpperCase());
  return l.length > 1 ? l.slice(0, -1).join(', ') + ' ya da ' + l[l.length - 1] : l[0];
}
const AFTER_TEXT = { sleep: 'Bitince: uyku', shutdown: 'Bitince: kapat' };
function afterMenu(anchor) {
  document.querySelectorAll('.menu-pop').forEach((m) => m.remove());
  const m = document.createElement('div');
  m.className = 'menu-pop';
  const items = [['', 'moon', 'Hiçbir şey yapma'], ['sleep', 'moon', 'Bilgisayarı uyku moduna al'], ['shutdown', 'power', 'Bilgisayarı kapat']];
  m.innerHTML = '<div class="side-title" style="padding:6px 10px 4px">İndirmeler bitince</div>' + items.map(([a, i, t]) => `<button data-a="${a}" class="${S.afterDone === a ? 'on' : ''}">${ic(i)}${t}${ic('check', 'tick')}</button>`).join('');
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
        const what = res.action === 'shutdown' ? 'bilgisayar kapanacak' : 'bilgisayar uyku moduna geçecek';
        const busy = [...S.downloads.values()].some((d) => ACTIVE.has(d.status) && !schedWaiting(d));
        toast(busy ? `Bütün indirmeler bitince ${what} (60 sn önce sorar).` : `Şu an inen bir şey yok. Bundan sonraki indirmeler bitince ${what} (60 sn önce sorar).`, 'info', 5000);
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
  const ov = modal(`<div class="modal-head"><h3>İndirmeler bitti</h3></div>
    <div class="modal-body countdown"><div class="ring"><svg viewBox="0 0 96 96"><circle class="bg" cx="48" cy="48" r="42"/><circle class="fg" cx="48" cy="48" r="42" stroke-dasharray="${C}" stroke-dashoffset="0"/></svg><b class="num" id="cdN">${total}</b></div>
      <div>Bilgisayar <b id="cdS">${total}</b> saniye içinde ${data.action === 'shutdown' ? '<b>kapatılacak</b>' : '<b>uyku moduna</b> geçecek'}.</div></div>
    <div class="modal-foot"><button class="btn primary" data-cancel>${ic('x')}İptal et</button></div>`);
  $('.modal', ov).style.width = '400px';
  ov.style.zIndex = 70;
  powerOv = ov;
  ov.onclose = () => { if (powerOv === ov) { powerOv = null; clearInterval(powerTick); api('/api/power/cancel', {}).catch(() => {}); } };
  $('[data-cancel]', ov).onclick = () => { ov.close(); toast('İptal edildi', 'info', 2000); };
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
        toast('Kopyalanan bağlantı: ' + m.data.url, 'info', 9000, { label: 'İndir', run: () => openAdd({ url: m.data.url }) });
        break;
      case 'extOutdated':
        toast('Tarayıcı eklentisi eski sürümde kaldı. Tarayıcının eklentiler sayfasında Hızlı İndir\'in yenile (↻) simgesine bas ya da tarayıcıyı kapatıp aç.', 'error', 12000, { label: 'Nasıl?', run: () => openPrefs('ext') });
        break;
      case 'extInstall':
        if (prefsOv) prefsOv.ctl.extEvent(m.data);
        if (m.data.state === 'done') toast('Tarayıcı eklentisi kuruldu ve bağlandı', 'success');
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
