'use strict';

const $ = (id) => document.getElementById(id);
const send = (msg) => api.runtime.sendMessage(msg).catch(() => null);

function fmt(n) {
  if (!n) return '';
  const u = ['B', 'KB', 'MB', 'GB']; let i = 0;
  while (n >= 1024 && i < u.length - 1) { n /= 1024; i++; }
  const d = i < 2 ? 0 : 1;
  return n.toLocaleString(t('lang'), { minimumFractionDigits: d, maximumFractionDigits: d }) + ' ' + u[i];
}

function nameOf(url) {
  try {
    const u = new URL(url);
    const last = decodeURIComponent(u.pathname.split('/').filter(Boolean).pop() || u.hostname);
    return last.length > 60 ? last.slice(0, 57) + '…' : last;
  } catch (_) { return url; }
}

function message(text, cls = '') {
  const m = $('msg');
  m.className = 'msg ' + cls;
  m.textContent = text;
}

async function sendLink(req) {
  message(t('sending'));
  const r = await send({ type: 'download', ...req });
  if (r && r.ok) {
    message(r.launched ? t('opening') : (r.quick ? t('queued') : t('sent')) + ' ✓', 'ok');
    setTimeout(() => window.close(), 900);
  } else {
    message((r && r.error) || t('sendFailed'), 'err');
    if (r && r.needPair) refresh(); // the key may have just been refused
  }
}

// refresh shows whether PDM is there and what is still missing to work with it.
async function refresh() {
  // first: a key PDM no longer accepts is noticed (and forgotten) here
  const cap = await send({ type: 'getCapture' });
  const on = !!(cap && cap.connected);
  $('cap').disabled = !on;
  $('cap').checked = on && cap.on;
  $('capRow').classList.toggle('off', !on);

  const s = (await send({ type: 'status' })) || {};
  $('pair').hidden = !s.needPair;
  $('access').hidden = !s.needAccess;
  $('dot').className = 'dot ' + (s.connected && !s.needPair ? 'on' : 'off');
  $('st').textContent = t(s.needPair ? 'notPaired' : s.connected ? 'connected' : 'closed');
}

(async () => {
  $('ver').textContent = 'v' + api.runtime.getManifest().version;
  const [tab] = await api.tabs.query({ active: true, currentWindow: true });
  const okPage = tab && /^https?:/i.test(tab.url || '');
  $('page').disabled = !okPage;
  if (!okPage) message(t('nothingHere'));

  $('page').onclick = () => sendLink({ pageUrl: tab.url, title: tab.title, tabId: tab.id });
  $('open').onclick = async () => { await send({ type: 'openApp' }); window.close(); };

  // put the video button of this site back to the top centre
  let host = '';
  try { host = okPage ? new URL(tab.url).hostname : ''; } catch (_) { host = ''; }
  const posKey = 'pos:' + host;
  $('resetPos').disabled = true;
  if (host) {
    api.storage.local.get(posKey).then((v) => { $('resetPos').disabled = !v[posKey]; }).catch(() => {});
  }
  $('resetPos').onclick = async () => {
    try { await api.storage.local.remove(posKey); } catch (_) { /* ignore */ }
    $('resetPos').disabled = true;
    message(t('posReset'), 'ok');
  };

  // Firefox: the user can take the access to websites away, and give it back here
  $('allow').onclick = async () => {
    try { await api.permissions.request({ origins: ['<all_urls>'] }); } catch (_) { /* ignore */ }
    refresh();
  };
  // Pairing gets its own window: PDM comes to the front to ask, and this popup closes then.
  $('connect').onclick = async () => {
    try { await api.storage.session.set({ pairAsk: Date.now() }); } catch (_) { /* its button starts it */ }
    await api.windows.create({ url: 'pair.html', type: 'popup', width: 400, height: 430 });
    window.close();
  };

  refresh();
  $('cap').onchange = async () => {
    const r = await send({ type: 'setCapture', on: $('cap').checked });
    if (r && r.connected) message(t(r.on ? 'captureOn' : 'captureOff'), 'ok');
    else refresh();
  };

  if (tab) {
    const r = await send({ type: 'media', tabId: tab.id });
    const items = (r && r.items) || [];
    if (items.length) {
      const list = $('list');
      list.replaceChildren();
      for (const it of items) {
        const b = document.createElement('button');
        b.className = 'it';
        b.title = it.url;
        for (const [cls, text] of [['tag', it.type === 'Audio' ? t('audio') : it.type], ['nm', nameOf(it.url)], ['sz', fmt(it.size)]]) {
          const e = document.createElement('span');
          e.className = cls;
          e.textContent = text;
          b.append(e);
        }
        b.onclick = () => sendLink({ pageUrl: it.url, referer: tab.url, title: tab.title, tabId: tab.id });
        list.appendChild(b);
      }
    }
  }
})();
