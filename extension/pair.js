'use strict';
// Connects a copy of the extension that was installed from a store: PDM shows the same code and
// asks the user; if they allow it, PDM answers with the key for all later requests.
// This is a window of its own because the request waits for the user: a popup closes as soon as
// PDM's window comes to the front, and the service worker may be put to sleep.

const $ = (id) => document.getElementById(id);
document.title = t('pairButton');

function show({ code = '', text = '', cls = '', button = '' }) {
  $('ask').hidden = !code;
  $('code').textContent = [...code].join(' '); // read out digit by digit
  $('msg').className = 'msg ' + cls;
  $('msg').textContent = text;
  for (const id of ['go', 'close']) $(id).hidden = id !== button;
  if (button) $(button).focus();
}

async function pair() {
  show({ text: t('checking') });
  const s = await api.runtime.sendMessage({ type: 'status' }).catch(() => null);
  if (!s || !s.connected) { show({ text: t('pairClosed'), cls: 'err', button: 'go' }); return; }
  if (!s.needPair) { show({ text: t('pairDone'), cls: 'ok', button: 'close' }); return; }

  const code = String(crypto.getRandomValues(new Uint32Array(1))[0] % 10000).padStart(4, '0');
  show({ code, text: t('pairWaiting') });
  const ctl = new AbortController();
  const timer = setTimeout(() => ctl.abort(), 100000); // PDM itself gives up after about 90 seconds
  let error = 'pairRefused';
  try {
    const r = await fetch(`http://127.0.0.1:${s.port}/api/ext/pair`, {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ browser: s.browser, code }), signal: ctl.signal,
    });
    const j = await r.json().catch(() => ({}));
    if (r.ok && j.key && typeof j.key === 'string') {
      await api.storage.local.set({ pairKey: j.key });
      show({ text: t('pairDone'), cls: 'ok', button: 'close' });
      return;
    }
    // a PDM from before pairing says "outdated" to every extension without a key
    if (r.status !== 403 || j.outdated) error = 'pairOld';
  } catch (_) {
    if (!ctl.signal.aborted) error = 'pairClosed'; // PDM was closed meanwhile
  } finally {
    clearTimeout(timer);
  }
  show({ text: t(error), cls: 'err', button: 'go' });
}

$('go').onclick = pair;
$('close').onclick = () => window.close();

// Start at once when the user has just clicked "Connect to PDM" in the popup, but not when the
// browser reopens this window by itself.
(async () => {
  let asked = 0;
  try {
    asked = (await api.storage.session.get('pairAsk')).pairAsk || 0;
    await api.storage.session.remove('pairAsk');
  } catch (_) { /* ignore */ }
  if (Date.now() - asked < 15000) pair();
  else show({ button: 'go', text: t('pairOffer') });
})();
