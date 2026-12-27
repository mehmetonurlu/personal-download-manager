'use strict';
// Personal Download Manager (PDM) — background

// Firefox answers with promises only in `browser`, Chrome in `chrome`.
const api = globalThis.browser && globalThis.browser.runtime ? globalThis.browser : chrome;
const FIREFOX = api.runtime.getURL('').startsWith('moz-extension:');
const t = (key) => api.i18n.getMessage(key);

const PORTS = Array.from({ length: 10 }, (_, i) => 41730 + i);
let installed = null; // browser.json, once it was read with a key in it

// Who we are and the key for PDM. The program writes both into browser.json when it installs
// this extension itself. A copy from a store has no such file: it gets its key by pairing
// (pair.js) and keeps it in storage. browser.json always wins.
async function config() {
  if (installed) return installed;
  let c = {};
  try { c = await (await fetch(api.runtime.getURL('browser.json'))).json(); } catch (_) { /* installed from a store */ }
  if (!c.browser) c.browser = detectBrowser();
  if (c.key) { installed = c; return c; }
  try {
    const { pairKey } = await api.storage.local.get('pairKey');
    if (pairKey) return { ...c, key: pairKey, paired: true };
  } catch (_) { /* ignore */ }
  return c;
}

function detectBrowser() {
  const ua = navigator.userAgent;
  if (/Edg\//.test(ua)) return 'edge';
  if (/OPR\//.test(ua)) return 'opera';
  if (/YaBrowser/.test(ua)) return 'yandex';
  if (/Firefox\//.test(ua)) return 'firefox';
  if (navigator.brave) return 'brave';
  return 'chrome';
}

async function sessionGet(key) {
  try { return (await api.storage.session.get(key))[key]; } catch (_) { return undefined; }
}
async function sessionSet(obj) {
  try { await api.storage.session.set(obj); } catch (_) { /* ignore */ }
}

// Every request carries the key from browser.json or from pairing;
// other extensions and web pages don't have it.
function headers(c, json) {
  const h = {};
  if (json) h['Content-Type'] = 'application/json';
  if (c && c.key) h['X-PDM-Key'] = c.key;
  return h;
}

// Remember the program's colours so the video button matches the chosen theme,
// even while the program is closed.
async function saveTheme(j) {
  if (!j || !/^#[0-9a-f]{6}$/i.test(j.accent || '') || !/^#[0-9a-f]{6}$/i.test(j.accent2 || '')) return;
  try {
    const cur = (await api.storage.local.get('theme')).theme || {};
    if (cur.a !== j.accent || cur.b !== j.accent2) await api.storage.local.set({ theme: { a: j.accent, b: j.accent2 } });
  } catch (_) { /* ignore */ }
}

let torrentOn = true; // "Open magnet links and .torrent files with PDM" in the app

async function ping(port, c) {
  const ctl = new AbortController();
  const t = setTimeout(() => ctl.abort(), 800);
  try {
    // "pair=1": a copy that is not connected to PDM yet, not an outdated one
    const r = await fetch(`http://127.0.0.1:${port}/api/ping?browser=${encodeURIComponent(c.browser)}${c.key ? '' : '&pair=1'}`, { signal: ctl.signal, cache: 'no-store', headers: headers(c) });
    const j = await r.json();
    if (j && j.app === 'pdm') { saveTheme(j); torrentOn = j.torrent !== false; return true; }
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

function needPairError() {
  const e = new Error(t('needPair'));
  e.needPair = true;
  return e;
}

// request asks the program something: a POST when there is a body, else a GET.
async function request(port, path, body, retried) {
  const c = await config();
  if (!c.key) throw needPairError();
  const r = await fetch(`http://127.0.0.1:${port}${path}`, body === undefined
    ? { cache: 'no-store', headers: headers(c) }
    : { method: 'POST', headers: headers(c, true), body: JSON.stringify(body) });
  const j = await r.json().catch(() => ({}));
  if (r.status === 403 && c.paired) {
    // PDM no longer knows this key: forget it, the popup offers to connect again
    // (unless a newer key was stored in the meantime)
    const { pairKey } = await api.storage.local.get('pairKey');
    if (pairKey === c.key) await api.storage.local.remove('pairKey');
    throw needPairError();
  }
  if (r.status === 403 && !retried) {
    // the program may have rewritten browser.json (new key): read it again once
    installed = null;
    return request(port, path, body, true);
  }
  if (!r.ok) throw new Error(j.error || 'HTTP ' + r.status);
  return j;
}

async function cookiesFor(url, storeId) {
  try {
    if (!/^https?:/i.test(url)) return [];
    const list = await api.cookies.getAll(storeId ? { url, storeId } : { url });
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
  if (port && !c.key) return { ok: false, needPair: true, error: t('needPair') };
  if (port) {
    payload.cookies = await cookiesFor(payload.pageUrl || payload.mediaUrl);
    try {
      const j = await request(port, '/api/ext/add', payload);
      return { ok: true, quick: !!j.quick };
    } catch (e) {
      if (e.needPair) return { ok: false, needPair: true, error: e.message };
      /* else fall through to protocol */
    }
  }
  // The app is not running: start it through the pdm:// protocol.
  const q = new URLSearchParams({ url: payload.pageUrl, media: payload.mediaUrl, title: payload.title, referer: payload.referer, browser: c.browser });
  const link = 'pdm://add?' + q.toString();
  try {
    if (tabId != null && tabId >= 0) await api.tabs.update(tabId, { url: link });
    else await api.tabs.create({ url: link });
    return { ok: true, launched: true };
  } catch (_) {
    return { ok: false, error: t('notRunning') };
  }
}

// ---------- context menu ----------
function setupMenus() {
  // `chrome` on purpose: it takes callbacks in every browser
  const add = (id, contexts, title) => chrome.contextMenus.create({ id, contexts, title: t(title) }, () => void chrome.runtime.lastError);
  chrome.contextMenus.removeAll(() => {
    add('hz-media', ['video', 'audio'], 'menuMedia');
    add('hz-link', ['link'], 'menuLink');
    add('hz-page', ['page'], 'menuPage');
  });
}

api.runtime.onInstalled.addListener(() => { setupMenus(); findApp(); });
// again at every start: the language of the browser may have changed
api.runtime.onStartup.addListener(() => { setupMenus(); findApp(); });

api.contextMenus.onClicked.addListener((info, tab) => {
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
api.runtime.onMessage.addListener((msg, sender, sendResponse) => {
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
        await request(port, '/api/ext/add', { pageUrl: msg.url, title: (msg.title || '').slice(0, 300), referer: msg.referer || '', browser: c.browser });
        sendResponse({ ok: true });
      } catch (_) { sendResponse({ fallback: true }); }
    } else if (msg.type === 'status') {
      sendResponse(await status());
    } else if (msg.type === 'media') {
      sendResponse({ items: (await sessionGet('tab_' + msg.tabId)) || [] });
    } else if (msg.type === 'openApp') {
      const port = await findApp();
      let shown = false;
      if (port) {
        try { await request(port, '/api/show', {}); shown = true; } catch (_) { /* not connected to PDM yet */ }
      }
      if (!shown) {
        // start the app through its protocol, then close the helper tab
        // (Firefox asks inside that tab, so there it has to be visible for a while)
        const tab = await api.tabs.create({ url: 'pdm://open', active: FIREFOX });
        setTimeout(() => api.tabs.remove(tab.id).catch(() => {}), FIREFOX ? 20000 : 4000);
      }
      sendResponse({ ok: true });
    } else if (msg.type === 'getCapture' || msg.type === 'setCapture') {
      const port = await findApp();
      if (!port) { sendResponse({ connected: false }); return; }
      try {
        const r = await request(port, '/api/ext/capture', msg.type === 'setCapture' ? { on: !!msg.on } : undefined);
        sendResponse({ connected: true, on: !!r.on });
      } catch (_) {
        sendResponse({ connected: false });
      }
    }
  })().catch(() => sendResponse(null));
  return true;
});

// Firefox lets the user take away the access to websites; without it there are no cookies
// and no video button. Chrome handles this itself.
async function hasAccess() {
  if (!FIREFOX) return true;
  try { return await api.permissions.contains({ origins: ['<all_urls>'] }); } catch (_) { return true; }
}

async function status() {
  const port = await findApp();
  const c = await config();
  return { connected: !!port, port, browser: c.browser, needPair: !!port && !c.key, needAccess: !(await hasAccess()) };
}

// ---------- media sniffing (for the popup list) ----------
const MEDIA_EXT = /\.(m3u8|mpd|mp4|webm|mkv|mov|m4v|flv|mp3|m4a|ogg|wav)(\?|#|$)/i;
const SKIP_HOSTS = /(^|\.)googlevideo\.com$|(^|\.)doubleclick\.net$|(^|\.)googlesyndication\.com$/i;

function header(details, name) {
  const h = (details.responseHeaders || []).find((x) => x.name.toLowerCase() === name);
  return h ? h.value || '' : '';
}

api.webRequest.onResponseStarted.addListener(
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
    else if (/^audio\//.test(ct) || /\.(mp3|m4a|ogg|wav)(\?|$)/i.test(d.url)) type = 'Audio';
    else { const m = d.url.match(/\.(mp4|webm|mkv|mov|m4v|flv)(\?|#|$)/i); if (m) type = m[1].toUpperCase(); }
    const key = 'tab_' + d.tabId;
    const list = (await sessionGet(key)) || [];
    const base = d.url.split('?')[0];
    if (list.some((x) => x.url.split('?')[0] === base)) return;
    list.unshift({ url: d.url, type, size: len, at: Date.now() });
    await sessionSet({ [key]: list.slice(0, 30) });
    try {
      await api.action.setBadgeBackgroundColor({ tabId: d.tabId, color: '#2563eb' });
      await api.action.setBadgeText({ tabId: d.tabId, text: String(Math.min(list.length, 99)) });
    } catch (_) { /* tab gone */ }
  },
  { urls: ['<all_urls>'], types: ['media', 'xmlhttprequest', 'other'] },
  ['responseHeaders'],
);

api.tabs.onUpdated.addListener((tabId, info) => {
  if (info.status === 'loading' && info.url) {
    try { api.storage.session.remove('tab_' + tabId); } catch (_) { /* ignore */ }
    api.action.setBadgeText({ tabId, text: '' }).catch(() => {});
  }
});
api.tabs.onRemoved.addListener((tabId) => { try { api.storage.session.remove('tab_' + tabId); } catch (_) { /* ignore */ } });

// ---------- how a link was asked for ----------
// PDM can only repeat a download with GET. A file that is the answer to a form (POST) would come
// out wrong, so remember which addresses were last opened with POST; those stay in the browser.
// A POST that redirects to an ordinary link is fine: the link is then opened with GET.
// Firefox only tells the last address of a download, so there we also remember what led to it.
// Kept in session storage: the worker may be asleep by the time a slow server sends the file.
const seen = { posts: [], from: [] };
const seenReady = sessionGet('seen').then((v) => { if (v) Object.assign(seen, v); });
const PAGE_REQUESTS = { urls: ['http://*/*', 'https://*/*'], types: ['main_frame', 'sub_frame', 'other'] };
const noHash = (u) => u.split('#')[0];

function recall(list, url) {
  const x = seen[list].find((e) => e.url === noHash(url));
  return x && x.value;
}

// remember stores a value for an address; undefined forgets it.
function remember(list, url, value) {
  const rest = seen[list].filter((e) => e.url !== noHash(url));
  if (value === undefined && rest.length === seen[list].length) return;
  if (value !== undefined) rest.push({ url: noHash(url), value });
  seen[list] = rest.slice(-200);
  sessionSet({ seen });
}

const heard = new Set(); // addresses whose request was already reported (since the worker woke up)

// called again for every redirect, with the method used from there on
api.webRequest.onBeforeRequest.addListener((d) => {
  const post = d.method !== 'GET' && d.method !== 'HEAD';
  seenReady.then(() => {
    remember('posts', d.url, post ? 1 : undefined);
    if (!FIREFOX) return;
    if (heard.size > 500) heard.clear();
    heard.add(noHash(d.url));
  });
}, PAGE_REQUESTS);

// Firefox may report a download a moment before the request it came from: give that a chance.
async function requestHeard(url) {
  let n = 0;
  do await new Promise((done) => { setTimeout(done, 100); }); while (!heard.has(noHash(url)) && ++n < 10);
}

if (FIREFOX) {
  api.webRequest.onBeforeRedirect.addListener((d) => {
    seenReady.then(() => remember('from', d.redirectUrl, d.method === 'GET' ? recall('from', d.url) || d.url : undefined));
  }, PAGE_REQUESTS);
}

// ---------- browser downloads → PDM ----------
// Chrome asks extensions for a file name *before* it shows the "Save as" window.
// We decide right there: if the app takes the file, the browser download is cancelled
// and no window ever appears. Otherwise suggest() lets the browser continue untouched.
// The browser download is never paused, so nothing is downloaded twice.

function baseName(p) {
  return (p || '').split(/[\\/]/).pop();
}

if (api.downloads.onDeterminingFilename) {
  api.downloads.onDeterminingFilename.addListener((item, suggest) => {
    let done = false;
    const letBrowser = () => { if (!done) { done = true; suggest(); } };
    const timer = setTimeout(letBrowser, 8000); // never keep the browser waiting too long
    takeOver(item)
      .then((took) => { clearTimeout(timer); if (took) done = true; else letBrowser(); })
      .catch(() => { clearTimeout(timer); letBrowser(); });
    return true; // we answer asynchronously
  });
} else {
  // Firefox has no such question: the download has already started when we hear of it. It goes on
  // while we ask PDM and is only cancelled once PDM wants it.
  api.downloads.onCreated.addListener((item) => {
    if (item.state === 'in_progress') takeOver(item).catch(() => {});
  });
}

const again = new Set(); // links given back to the browser: not to be caught a second time

async function takeOver(item) {
  const url = item.finalUrl || item.url || '';
  if (!/^https?:/i.test(url) || item.incognito) return false;
  if (again.delete(url) || (item.byExtensionId && item.byExtensionId === api.runtime.id)) return false; // our own fallback
  if (/^https?:\/\/(127\.0\.0\.1|localhost)([:/]|$)/i.test(url)) return false;
  await seenReady;
  if (FIREFOX) await requestHeard(url);
  if (recall('posts', url)) return false; // the answer to a form: PDM cannot ask for it again
  if (!(await hasAccess())) return false;

  const port = await findApp();
  if (!port) return false; // the app is closed: let the browser download it

  const c = await config();
  if (!c.key) return false; // not connected to PDM yet
  const info = {
    url,
    referer: item.referrer || '',
    filename: baseName(item.filename),
    mime: item.mime || '',
    size: item.totalBytes > 0 ? item.totalBytes : (item.fileSize > 0 ? item.fileSize : 0),
    browser: c.browser,
    userAgent: navigator.userAgent,
  };
  // the link before redirects: still good when the final, signed one has expired
  const orig = (FIREFOX && recall('from', url)) || item.url || '';
  if (/^https?:/i.test(orig) && orig !== url && !recall('posts', orig)) info.origUrl = orig;
  let accept = false;
  try { accept = !!(await request(port, '/api/ext/download/check', info)).accept; } catch (_) { accept = false; }
  if (!accept || recall('posts', url)) return false;

  try { await api.downloads.cancel(item.id); } catch (_) { return false; }
  const [now] = await api.downloads.search({ id: item.id });
  if (now && now.state === 'complete') return false; // should not happen, but never download it twice
  try { await api.downloads.erase({ id: item.id }); } catch (_) { /* ignore */ }

  try {
    // cookies for both addresses; PDM picks them by host
    const all = [...await cookiesFor(url, item.cookieStoreId), ...(info.origUrl ? await cookiesFor(info.origUrl, item.cookieStoreId) : [])];
    info.cookies = [...new Map(all.map((k) => [JSON.stringify([k.domain, k.path, k.name]), k])).values()];
    await request(port, '/api/ext/download', info);
  } catch (_) {
    // the app did not answer at the last moment: restart it in the browser so the file is not lost
    await giveBack(info, item);
  }
  return true;
}

async function giveBack(info, item) {
  again.add(info.url);
  if (FIREFOX) {
    // Firefox lets us repeat it as it was: from the same page, with the same name and container
    const opt = { url: info.url };
    if (info.filename) opt.filename = info.filename;
    if (/^https?:/i.test(info.referer)) opt.headers = [{ name: 'Referer', value: info.referer }];
    if (item.cookieStoreId) opt.cookieStoreId = item.cookieStoreId;
    try { await api.downloads.download(opt); return; } catch (_) { again.add(info.url); }
  }
  try { await api.downloads.download({ url: info.url }); } catch (_) { again.delete(info.url); }
}
