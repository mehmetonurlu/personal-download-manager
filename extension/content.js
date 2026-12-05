'use strict';
// Hızlı İndir — videoların üstüne indirme düğmesi
//  • varsayılan yer: videonun üst ortası
//  • sürüklenebilir; bırakılan yer site bazında hatırlanır (popup'tan sıfırlanır)
//  • fare videonun üstündeyken Alt+D ile de indirilir
//  • renkleri programda seçili temadan gelir

(() => {
  if (window.__hizliIndir) return;
  window.__hizliIndir = true;

  const MIN_W = 200, MIN_H = 120, MARGIN = 6, DRAG_PX = 5;
  const POS_KEY = 'pos:' + location.hostname;
  const SVG = (d) => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">${d}</svg>`;
  const ICONS = {
    dl: SVG('<path d="M12 4v11M7 10l5 5 5-5M5 20h14"/>'),
    ok: SVG('<path d="M5 12.5l4.5 4.5L19 7.5"/>'),
    err: SVG('<path d="M6 6l12 12M18 6L6 18"/>'),
    wait: SVG('<path d="M12 3a9 9 0 1 0 9 9" class="spin"/>'),
  };
  const TIP = 'İndir (Alt+D) — sürükleyerek yerini değiştirebilirsin';

  let host = null, root = null, btn = null, current = null, hideT = null, resetT = null, last = 0;
  let pos = null;            // {fx, fy}: button centre relative to the video (0…1), null = top centre
  let drag = null;           // active drag state
  let mouseX = -1, mouseY = -1;

  // ---------- settings from storage ----------
  function store() { try { return chrome.storage && chrome.storage.local; } catch (_) { return null; } }
  function applyTheme(t) {
    if (!root || !t || !/^#[0-9a-f]{6}$/i.test(t.a || '') || !/^#[0-9a-f]{6}$/i.test(t.b || '')) return;
    root.host.style.setProperty('--hz-a', t.a);
    root.host.style.setProperty('--hz-b', t.b);
  }
  function loadPrefs() {
    const st = store();
    if (!st) return;
    st.get([POS_KEY, 'theme']).then((v) => {
      pos = v[POS_KEY] || null;
      applyTheme(v.theme);
      place();
    }).catch(() => {});
  }
  try {
    chrome.storage.onChanged.addListener((ch, area) => {
      if (area !== 'local') return;
      if (ch[POS_KEY]) { pos = ch[POS_KEY].newValue || null; place(); }
      if (ch.theme) applyTheme(ch.theme.newValue);
    });
  } catch (_) { /* extension reloaded */ }

  // ---------- UI ----------
  function ensureUI() {
    if (host) return;
    host = document.createElement('div');
    host.style.cssText = 'all:initial;position:fixed;top:0;left:0;z-index:2147483647;pointer-events:none;--hz-a:#3b82f6;--hz-b:#06b6d4;';
    root = host.attachShadow({ mode: 'closed' });
    root.innerHTML = `<style>
      .b{pointer-events:auto;display:grid;place-items:center;width:38px;height:38px;padding:0;border:0;border-radius:11px;cursor:pointer;
        color:#fff;background:linear-gradient(135deg,var(--hz-a),var(--hz-b));box-shadow:0 6px 18px rgba(0,0,0,.38),0 0 0 1px rgba(255,255,255,.14) inset;
        opacity:0;transform:translateY(-4px) scale(.96);transition:opacity .15s ease,transform .15s ease,filter .1s;touch-action:none;user-select:none}
      .b.show{opacity:.94;transform:none}
      .b:hover{opacity:1;filter:brightness(1.12)}
      .b.drag{cursor:grabbing;opacity:1;transition:none;filter:brightness(1.12);box-shadow:0 10px 26px rgba(0,0,0,.5)}
      .b svg{width:19px;height:19px;pointer-events:none}
      .b.ok{background:#16a34a}.b.err{background:#dc2626}
      .spin{transform-origin:12px 12px;animation:r .8s linear infinite}
      @keyframes r{to{transform:rotate(360deg)}}
    </style><button class="b" type="button" title="${TIP}" aria-label="Videoyu indir">${ICONS.dl}</button>`;
    btn = root.querySelector('.b');
    btn.addEventListener('pointerdown', onDown, true);
    btn.addEventListener('pointermove', onMove, true);
    btn.addEventListener('pointerup', onUp, true);
    btn.addEventListener('pointercancel', () => { drag = null; btn.classList.remove('drag'); }, true);
    // keep the page (player) from reacting to our clicks
    for (const ev of ['mousedown', 'mouseup', 'click', 'dblclick', 'contextmenu']) {
      btn.addEventListener(ev, (e) => { e.stopPropagation(); if (ev !== 'contextmenu') e.preventDefault(); }, true);
    }
    btn.addEventListener('mouseenter', () => clearTimeout(hideT));
    btn.addEventListener('mouseleave', () => { if (!drag) scheduleHide(); });
    attach();
    loadPrefs();
  }

  function attach() {
    const fs = document.fullscreenElement;
    // a <video> in native fullscreen cannot hold children; the button stays hidden there
    const parent = fs && fs.tagName !== 'VIDEO' ? fs : document.documentElement;
    if (host && parent && host.parentNode !== parent) parent.appendChild(host);
  }

  function videoAt(x, y) {
    const vids = document.getElementsByTagName('video');
    let best = null, area = 0;
    for (const v of vids) {
      const r = v.getBoundingClientRect();
      if (r.width < MIN_W || r.height < MIN_H) continue;
      if (x < r.left || x > r.right || y < r.top || y > r.bottom) continue;
      const st = getComputedStyle(v);
      if (st.visibility === 'hidden' || st.display === 'none' || +st.opacity === 0) continue;
      if (r.width * r.height > area) { best = v; area = r.width * r.height; }
    }
    return best;
  }

  // where the button goes on video rect r
  function spot(r) {
    const w = btn.offsetWidth || 38, h = btn.offsetHeight || 38;
    let cx, top;
    if (pos && isFinite(pos.fx) && isFinite(pos.fy)) {
      cx = r.left + pos.fx * r.width;
      top = r.top + pos.fy * r.height - h / 2;
    } else {
      cx = r.left + r.width / 2; // top centre
      top = r.top + 12;
    }
    let x = cx - w / 2;
    x = Math.min(Math.max(x, r.left + MARGIN), r.right - w - MARGIN);
    top = Math.min(Math.max(top, r.top + MARGIN), r.bottom - h - MARGIN);
    x = Math.min(Math.max(x, 4), innerWidth - w - 4);
    top = Math.min(Math.max(top, 4), innerHeight - h - 4);
    return { x, y: top };
  }

  function place() {
    if (!current || !host || drag) return;
    const r = current.getBoundingClientRect();
    if (r.width < MIN_W || r.bottom < 0 || r.top > innerHeight) { hide(); return; }
    const p = spot(r);
    host.style.transform = `translate(${Math.round(p.x)}px, ${Math.round(p.y)}px)`;
  }

  function show(v) {
    ensureUI();
    attach();
    clearTimeout(hideT);
    if (current !== v) { current = v; resetIcon(); }
    place();
    btn.classList.add('show');
  }

  function hide() {
    if (drag) return;
    if (btn) btn.classList.remove('show');
    current = null;
  }

  function scheduleHide() {
    clearTimeout(hideT);
    hideT = setTimeout(hide, 1400);
  }

  function resetIcon() {
    if (!btn) return;
    btn.classList.remove('ok', 'err');
    btn.innerHTML = ICONS.dl;
    btn.title = TIP;
  }

  function feedback(kind, tip, ms = 2200) {
    btn.classList.remove('ok', 'err');
    if (kind === 'ok' || kind === 'err') btn.classList.add(kind);
    btn.innerHTML = ICONS[kind] || ICONS.dl;
    btn.title = tip;
    clearTimeout(resetT);
    if (ms) resetT = setTimeout(resetIcon, ms);
  }

  // ---------- drag & click ----------
  function onDown(e) {
    if (!e.isTrusted || e.button !== 0 || !current) return;
    e.preventDefault();
    e.stopPropagation();
    const r = current.getBoundingClientRect();
    const b = btn.getBoundingClientRect();
    drag = { sx: e.clientX, sy: e.clientY, ox: e.clientX - b.left, oy: e.clientY - b.top, moved: false, video: current, rect: r };
    try { btn.setPointerCapture(e.pointerId); } catch (_) { /* ignore */ }
  }

  function onMove(e) {
    if (!drag) return;
    e.preventDefault();
    e.stopPropagation();
    if (!drag.moved && Math.hypot(e.clientX - drag.sx, e.clientY - drag.sy) < DRAG_PX) return;
    drag.moved = true;
    btn.classList.add('drag');
    const r = drag.video.getBoundingClientRect();
    const w = btn.offsetWidth, h = btn.offsetHeight;
    const x = Math.min(Math.max(e.clientX - drag.ox, r.left + MARGIN), r.right - w - MARGIN);
    const y = Math.min(Math.max(e.clientY - drag.oy, r.top + MARGIN), r.bottom - h - MARGIN);
    host.style.transform = `translate(${Math.round(x)}px, ${Math.round(y)}px)`;
    drag.rect = r;
    drag.fx = (x + w / 2 - r.left) / r.width;
    drag.fy = (y + h / 2 - r.top) / r.height;
  }

  function onUp(e) {
    if (!drag || !e.isTrusted) return;
    e.preventDefault();
    e.stopPropagation();
    const d = drag;
    drag = null;
    btn.classList.remove('drag');
    try { btn.releasePointerCapture(e.pointerId); } catch (_) { /* ignore */ }
    if (d.moved && isFinite(d.fx)) {
      pos = { fx: +d.fx.toFixed(4), fy: +d.fy.toFixed(4) };
      const st = store();
      if (st) st.set({ [POS_KEY]: pos }).catch(() => {});
      place();
      return;
    }
    download(current);
  }

  function download(v) {
    if (!v) return;
    let mediaUrl = v.currentSrc || v.src || '';
    if (!/^https?:/i.test(mediaUrl)) mediaUrl = '';
    feedback('wait', 'Gönderiliyor…', 0);
    try {
      chrome.runtime.sendMessage(
        { type: 'download', pageUrl: location.href, mediaUrl, title: document.title, referer: location.href },
        (res) => {
          if (chrome.runtime.lastError || !res) { feedback('err', 'Eklentiyi yenile'); return; }
          if (res.ok) feedback('ok', res.launched ? 'Program açılıyor…' : res.quick ? 'Kuyruğa eklendi' : 'Programa gönderildi');
          else feedback('err', res.error || 'Gönderilemedi');
        },
      );
    } catch (_) {
      feedback('err', 'Sayfayı yenile');
    }
  }

  // ---------- events ----------
  document.addEventListener('mousemove', (e) => {
    mouseX = e.clientX; mouseY = e.clientY;
    if (drag) return;
    const now = performance.now();
    if (now - last < 90) return;
    last = now;
    const v = videoAt(e.clientX, e.clientY);
    if (v) show(v);
    else if (current) scheduleHide();
  }, { passive: true, capture: true });

  // Alt+D: download the video under the mouse
  window.addEventListener('keydown', (e) => {
    // only real key presses: a page must not be able to press Alt+D for the user
    if (!e.isTrusted || !e.altKey || e.ctrlKey || e.metaKey || e.shiftKey || e.code !== 'KeyD' || e.repeat) return;
    const v = videoAt(mouseX, mouseY) || current;
    if (!v) return;
    e.preventDefault();
    e.stopPropagation();
    show(v);
    download(v);
  }, true);

  // magnet links open in Hızlı İndir (when the program is running and the option is on)
  document.addEventListener('click', (e) => {
    // only real clicks; links a page "clicks" by script open the normal way
    if (!e.isTrusted || e.defaultPrevented || e.button !== 0 || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;
    const a = e.target && e.target.closest ? e.target.closest('a[href^="magnet:" i]') : null;
    if (!a) return;
    const href = a.getAttribute('href');
    e.preventDefault();
    e.stopPropagation();
    try {
      chrome.runtime.sendMessage({ type: 'magnet', url: href, title: a.textContent.trim() || document.title, referer: location.href }, (res) => {
        if (chrome.runtime.lastError || !res || res.fallback) location.href = href; // let the browser / Windows handle it
      });
    } catch (_) {
      location.href = href;
    }
  }, true);

  addEventListener('scroll', place, { passive: true, capture: true });
  addEventListener('resize', place, { passive: true });
  document.addEventListener('fullscreenchange', () => { attach(); setTimeout(place, 50); });
})();
