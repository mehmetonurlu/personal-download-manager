'use strict';
// Hızlı İndir — arka plan

const PORTS = Array.from({ length: 10 }, (_, i) => 41730 + i);
let cfg = null;

async function config() {
  if (cfg) return cfg;
  try { cfg = await (await fetch(chrome.runtime.getURL('browser.json'))).json(); } catch (_) { cfg = {}; }
  if (!cfg.browser) cfg.browser = detectBrowser();
  return cfg;
}

function detectBrowser() {
  const ua = navigator.userAgent;
  if (/Edg\//.test(ua)) return 'edge';
  if (/OPR\//.test(ua)) return 'opera';
  if (/YaBrowser/.test(ua)) return 'yandex';
  if (navigator.brave) return 'brave';
  return 'chrome';
}

async function sessionGet(key) {
  try { return (await chrome.storage.session.get(key))[key]; } catch (_) { return undefined; }
}
async function sessionSet(obj) {
  try { await chrome.storage.session.set(obj); } catch (_) { /* ignore */ }
}

// Every request carries the key the program wrote into browser.json when it
// installed this extension; other extensions and web pages don't have it.
function headers(c, json) {
  const h = {};
  if (json) h['Content-Type'] = 'application/json';
  if (c && c.key) h['X-HZ-Key'] = c.key;
  return h;
}

// Remember the program's colours so the video button matches the chosen theme,
// even while the program is closed.
async function saveTheme(j) {
  if (!j || !/^#[0-9a-f]{6}$/i.test(j.accent || '') || !/^#[0-9a-f]{6}$/i.test(j.accent2 || '')) return;
  try {
    const cur = (await chrome.storage.local.get('theme')).theme || {};
    if (cur.a !== j.accent || cur.b !== j.accent2) await chrome.storage.local.set({ theme: { a: j.accent, b: j.accent2 } });
  } catch (_) { /* ignore */ }
}

let torrentOn = true; // "Magnet ve .torrent dosyalarını Hızlı İndir açsın" in the program

async function ping(port, c) {
  const ctl = new AbortController();
  const t = setTimeout(() => ctl.abort(), 800);
  try {
    const r = await fetch(`http://127.0.0.1:${port}/api/ping?browser=${encodeURIComponent(c.browser)}`, { signal: ctl.signal, cache: 'no-store', headers: headers(c) });
    const j = await r.json();
    if (j && j.app === 'hizliindir') { saveTheme(j); torrentOn = j.torrent !== false; return true; }
    return false;
  } catch (_) {
    return false;
  } finally {
    clearTimeout(t);
  }
}

async function findApp() {
  const c = await config();
  const last = await sessionGet('port');
  const order = last ? [last, ...PORTS.filter((p) => p !== last)] : PORTS;
  for (const p of order) {
    if (await ping(p, c)) {
      if (p !== last) sessionSet({ port: p });
      return p;
    }
  }
  return 0;
}

async function post(port, path, body, retried) {
  const c = await config();
  const r = await fetch(`http://127.0.0.1:${port}${path}`, {
    method: 'POST', headers: headers(c, true), body: JSON.stringify(body),
  });
  const j = await r.json().catch(() => ({}));
  if (r.status === 403 && !retried) {
    // the program may have rewritten browser.json (new key): read it again once
    cfg = null;
    return post(port, path, body, true);
  }
  if (!r.ok) throw new Error(j.error || 'HTTP ' + r.status);
  return j;
}

async function cookiesFor(url) {
  try {
    if (!/^https?:/i.test(url)) return [];
    const list = await chrome.cookies.getAll({ url });
    return list.map((c) => ({ domain: c.domain, hostOnly: c.hostOnly, path: c.path, secure: c.secure, expirationDate: c.expirationDate || 0, name: c.name, value: c.value }));
  } catch (_) {
    return [];
  }
}

async function sendToApp(req, tabId) {
  const c = await config();
  const port = await findApp();
  const payload = {
    pageUrl: req.pageUrl || '',
    mediaUrl: req.mediaUrl || '',
    title: (req.title || '').slice(0, 300),
    referer: req.referer || '',
    browser: c.browser,
  };
  if (port) {
    payload.cookies = await cookiesFor(payload.pageUrl || payload.mediaUrl);
    try {
      const j = await post(port, '/api/ext/add', payload);
      return { ok: true, quick: !!j.quick };
    } catch (_) { /* fall through to protocol */ }
  }
  // The app is not running: start it through the hizliindir:// protocol.
  const q = new URLSearchParams({ url: payload.pageUrl, media: payload.mediaUrl, title: payload.title, referer: payload.referer, browser: c.browser });
  const link = 'hizliindir://add?' + q.toString();
  try {
    if (tabId != null && tabId >= 0) await chrome.tabs.update(tabId, { url: link });
    else await chrome.tabs.create({ url: link });
    return { ok: true, launched: true };
  } catch (_) {
    return { ok: false, error: 'Hızlı İndir programı açık değil.' };
  }
}

// ---------- context menu ----------
function setupMenus() {
  chrome.contextMenus.removeAll(() => {
    chrome.contextMenus.create({ id: 'hz-media', title: 'Bu videoyu Hızlı İndir ile indir', contexts: ['video', 'audio'] });
    chrome.contextMenus.create({ id: 'hz-link', title: 'Bağlantıyı Hızlı İndir ile indir', contexts: ['link'] });
    chrome.contextMenus.create({ id: 'hz-page', title: 'Bu sayfadaki videoyu Hızlı İndir ile indir', contexts: ['page'] });
  });
}

chrome.runtime.onInstalled.addListener(() => { setupMenus(); findApp(); });
chrome.runtime.onStartup.addListener(() => { findApp(); });

chrome.contextMenus.onClicked.addListener((info, tab) => {
  const tabId = tab ? tab.id : -1;
  const title = tab ? tab.title : '';
  if (info.menuItemId === 'hz-link') {
    sendToApp({ pageUrl: info.linkUrl, referer: info.pageUrl, title: info.selectionText || '' }, tabId);
  } else if (info.menuItemId === 'hz-media') {
    const src = /^https?:/i.test(info.srcUrl || '') ? info.srcUrl : '';
    sendToApp({ pageUrl: info.frameUrl || info.pageUrl, mediaUrl: src, referer: info.pageUrl, title }, tabId);
  } else if (info.menuItemId === 'hz-page') {
    sendToApp({ pageUrl: info.pageUrl, title }, tabId);
  }
});

// ---------- messages from content script & popup ----------
chrome.runtime.onMessage.addListener((msg, sender, sendResponse) => {
  (async () => {
    if (msg.type === 'download') {
      const tabId = sender.tab ? sender.tab.id : msg.tabId;
      sendResponse(await sendToApp(msg, tabId));
    } else if (msg.type === 'magnet') {
      // a magnet link was clicked: the program shows the files to pick (and can play them)
      const port = await findApp();
      if (!port || !torrentOn) { sendResponse({ fallback: true }); return; }
      try {
        const c = await config();
        await post(port, '/api/ext/add', { pageUrl: msg.url, title: (msg.title || '').slice(0, 300), referer: msg.referer || '', browser: c.browser });
        sendResponse({ ok: true });
      } catch (_) { sendResponse({ fallback: true }); }
    } else if (msg.type === 'status') {
      sendResponse({ connected: !!(await findApp()) });
    } else if (msg.type === 'media') {
      sendResponse({ items: (await sessionGet('tab_' + msg.tabId)) || [] });
    } else if (msg.type === 'openApp') {
      const port = await findApp();
      if (port) {
        try { await post(port, '/api/show', {}); } catch (_) { /* ignore */ }
      } else {
        // start the app through its protocol, then close the helper tab
        const t = await chrome.tabs.create({ url: 'hizliindir://open', active: false });
        setTimeout(() => chrome.tabs.remove(t.id).catch(() => {}), 4000);
      }
      sendResponse({ ok: true });
    } else if (msg.type === 'getCapture' || msg.type === 'setCapture') {
      const port = await findApp();
      if (!port) { sendResponse({ connected: false }); return; }
      try {
        const r = msg.type === 'setCapture'
          ? await post(port, '/api/ext/capture', { on: !!msg.on })
          : await (await fetch(`http://127.0.0.1:${port}/api/ext/capture`, { cache: 'no-store', headers: headers(await config()) })).json();
        sendResponse({ connected: true, on: !!r.on });
      } catch (_) {
        sendResponse({ connected: false });
      }
    }
  })();
  return true;
});

// ---------- media sniffing (for the popup list) ----------
const MEDIA_EXT = /\.(m3u8|mpd|mp4|webm|mkv|mov|m4v|flv|mp3|m4a|ogg|wav)(\?|#|$)/i;
const SKIP_HOSTS = /(^|\.)googlevideo\.com$|(^|\.)doubleclick\.net$|(^|\.)googlesyndication\.com$/i;

function header(details, name) {
  const h = (details.responseHeaders || []).find((x) => x.name.toLowerCase() === name);
  return h ? h.value || '' : '';
}

chrome.webRequest.onResponseStarted.addListener(
  async (d) => {
    if (d.tabId < 0 || !/^https?:/i.test(d.url)) return;
    let host = '';
    try { host = new URL(d.url).hostname; } catch (_) { return; }
    if (SKIP_HOSTS.test(host)) return;
    const ct = header(d, 'content-type').toLowerCase();
    const len = parseInt(header(d, 'content-length'), 10) || 0;
    const manifest = /mpegurl|dash\+xml/.test(ct) || /\.(m3u8|mpd)(\?|#|$)/i.test(d.url);
    const media = manifest || /^(video|audio)\//.test(ct) || (MEDIA_EXT.test(d.url) && !ct.includes('html') && !ct.includes('json'));
    if (!media) return;
    if (/\.(ts|m4s|aac)(\?|#|$)/i.test(d.url) || /segment|\/seg-|chunk/i.test(d.url)) return;
    if (!manifest && len && len < 300 * 1024) return;
    let type = 'Video';
    if (/\.m3u8|mpegurl/i.test(d.url + ct)) type = 'HLS';
    else if (/\.mpd|dash\+xml/i.test(d.url + ct)) type = 'DASH';
    else if (/^audio\//.test(ct) || /\.(mp3|m4a|ogg|wav)(\?|$)/i.test(d.url)) type = 'Ses';
    else { const m = d.url.match(/\.(mp4|webm|mkv|mov|m4v|flv)(\?|#|$)/i); if (m) type = m[1].toUpperCase(); }
    const key = 'tab_' + d.tabId;
    const list = (await sessionGet(key)) || [];
    const base = d.url.split('?')[0];
    if (list.some((x) => x.url.split('?')[0] === base)) return;
    list.unshift({ url: d.url, type, size: len, at: Date.now() });
    await sessionSet({ [key]: list.slice(0, 30) });
    try {
      await chrome.action.setBadgeBackgroundColor({ tabId: d.tabId, color: '#2563eb' });
      await chrome.action.setBadgeText({ tabId: d.tabId, text: String(Math.min(list.length, 99)) });
    } catch (_) { /* tab gone */ }
  },
  { urls: ['<all_urls>'], types: ['media', 'xmlhttprequest', 'other'] },
  ['responseHeaders'],
);

chrome.tabs.onUpdated.addListener((tabId, info) => {
  if (info.status === 'loading' && info.url) {
    try { chrome.storage.session.remove('tab_' + tabId); } catch (_) { /* ignore */ }
    chrome.action.setBadgeText({ tabId, text: '' }).catch(() => {});
  }
});
chrome.tabs.onRemoved.addListener((tabId) => { try { chrome.storage.session.remove('tab_' + tabId); } catch (_) { /* ignore */ } });

// ---------- browser downloads → Hızlı İndir (IDM gibi) ----------
// Chrome asks extensions for a file name *before* it shows the "Save as" window.
// We decide right there: if the app takes the file, the browser download is cancelled
// and no window ever appears. Otherwise suggest() lets the browser continue untouched.
// The browser download is never paused, so nothing is downloaded twice.

function baseName(p) {
  return (p || '').split(/[\\/]/).pop();
}

chrome.downloads.onDeterminingFilename.addListener((item, suggest) => {
  let done = false;
  const letBrowser = () => { if (!done) { done = true; suggest(); } };
  const timer = setTimeout(letBrowser, 8000); // never keep the browser waiting too long
  takeOver(item)
    .then((took) => { clearTimeout(timer); if (took) done = true; else letBrowser(); })
    .catch(() => { clearTimeout(timer); letBrowser(); });
  return true; // we answer asynchronously
});

async function takeOver(item) {
  const url = item.finalUrl || item.url || '';
  if (!/^https?:/i.test(url) || item.incognito) return false;
  if (item.byExtensionId && item.byExtensionId === chrome.runtime.id) return false; // our own fallback
  if (/^https?:\/\/(127\.0\.0\.1|localhost)([:/]|$)/i.test(url)) return false;

  const port = await findApp();
  if (!port) return false; // program kapalı: tarayıcı indirsin

  const c = await config();
  const info = {
    url,
    referer: item.referrer || '',
    filename: baseName(item.filename),
    mime: item.mime || '',
    size: item.totalBytes > 0 ? item.totalBytes : (item.fileSize > 0 ? item.fileSize : 0),
    browser: c.browser,
    userAgent: navigator.userAgent,
  };
  let accept = false;
  try { accept = !!(await post(port, '/api/ext/download/check', info)).accept; } catch (_) { accept = false; }
  if (!accept) return false;

  try { await chrome.downloads.cancel(item.id); } catch (_) { return false; }
  const [now] = await chrome.downloads.search({ id: item.id });
  if (now && now.state === 'complete') return false; // olmaması gerekir ama ikinci kopyayı önle
  try { await chrome.downloads.erase({ id: item.id }); } catch (_) { /* ignore */ }

  info.cookies = await cookiesFor(url);
  try {
    await post(port, '/api/ext/download', info);
  } catch (_) {
    // program son anda cevap vermedi: dosya kaybolmasın, tarayıcıda yeniden başlat
    chrome.downloads.download({ url });
  }
  return true;
}
