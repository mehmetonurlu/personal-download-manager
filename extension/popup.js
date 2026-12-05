'use strict';

const $ = (id) => document.getElementById(id);
const send = (msg) => new Promise((res) => chrome.runtime.sendMessage(msg, (r) => res(chrome.runtime.lastError ? null : r)));

function fmt(n) {
  if (!n) return '';
  const u = ['B', 'KB', 'MB', 'GB']; let i = 0;
  while (n >= 1024 && i < u.length - 1) { n /= 1024; i++; }
  return n.toFixed(i < 2 ? 0 : 1) + ' ' + u[i];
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
  message('Sending…');
  const r = await send({ type: 'download', ...req });
  if (r && r.ok) {
    message(r.launched ? 'Opening PDM…' : r.quick ? 'Added to the queue ✓' : 'Sent to PDM ✓', 'ok');
    setTimeout(() => window.close(), 900);
  } else {
    message((r && r.error) || 'Could not send.', 'err');
  }
}

(async () => {
  $('ver').textContent = 'v' + chrome.runtime.getManifest().version;
  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
  const okPage = tab && /^https?:/i.test(tab.url || '');
  $('page').disabled = !okPage;
  if (!okPage) message('There is nothing to download on this page.');

  $('page').onclick = () => sendLink({ pageUrl: tab.url, title: tab.title, tabId: tab.id });
  $('open').onclick = async () => { await send({ type: 'openApp' }); window.close(); };

  // theme colours of the program
  chrome.storage.local.get('theme').then(({ theme }) => {
    if (theme && /^#[0-9a-f]{6}$/i.test(theme.a) && /^#[0-9a-f]{6}$/i.test(theme.b)) {
      document.documentElement.style.setProperty('--a', theme.a);
      document.documentElement.style.setProperty('--b', theme.b);
    }
  }).catch(() => {});

  // put the video button of this site back to the top centre
  let host = '';
  try { host = okPage ? new URL(tab.url).hostname : ''; } catch (_) { host = ''; }
  const posKey = 'pos:' + host;
  $('resetPos').disabled = true;
  if (host) {
    chrome.storage.local.get(posKey).then((v) => { $('resetPos').disabled = !v[posKey]; }).catch(() => {});
  }
  $('resetPos').onclick = async () => {
    try { await chrome.storage.local.remove(posKey); } catch (_) { /* ignore */ }
    $('resetPos').disabled = true;
    message('The button is back at the top centre on this site.', 'ok');
  };

  send({ type: 'getCapture' }).then((r) => {
    if (!r || !r.connected) return;
    $('cap').disabled = false;
    $('cap').checked = r.on;
    $('capRow').classList.remove('off');
  });
  $('cap').onchange = async () => {
    const r = await send({ type: 'setCapture', on: $('cap').checked });
    if (r && r.connected) message(r.on ? 'Downloads will go to PDM.' : 'Downloads will stay in the browser.', 'ok');
  };

  send({ type: 'status' }).then((s) => {
    const on = s && s.connected;
    $('dot').className = 'dot ' + (on ? 'on' : 'off');
    $('st').textContent = on ? 'Connected to PDM' : 'PDM is closed — it opens when you click';
  });

  if (tab) {
    const r = await send({ type: 'media', tabId: tab.id });
    const items = (r && r.items) || [];
    if (items.length) {
      const list = $('list');
      list.innerHTML = '';
      for (const it of items) {
        const b = document.createElement('button');
        b.className = 'it';
        b.title = it.url;
        b.innerHTML = `<span class="tag"></span><span class="nm"></span><span class="sz"></span>`;
        b.querySelector('.tag').textContent = it.type;
        b.querySelector('.nm').textContent = nameOf(it.url);
        b.querySelector('.sz').textContent = fmt(it.size);
        b.onclick = () => sendLink({ pageUrl: it.url, referer: tab.url, title: tab.title, tabId: tab.id });
        list.appendChild(b);
      }
    }
  }
})();
