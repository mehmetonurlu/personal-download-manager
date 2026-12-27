'use strict';
// Shared by the popup and the pairing window: texts in the browser's language, PDM's colours.

// Firefox answers with promises only in `browser`, Chrome in `chrome`.
const api = globalThis.browser && globalThis.browser.runtime ? globalThis.browser : chrome;
const t = (key) => api.i18n.getMessage(key);

document.documentElement.lang = t('lang');
for (const e of document.querySelectorAll('[data-t]')) e.textContent = t(e.dataset.t);
for (const e of document.querySelectorAll('[data-title]')) e.title = t(e.dataset.title);

api.storage.local.get('theme').then(({ theme }) => {
  if (theme && /^#[0-9a-f]{6}$/i.test(theme.a) && /^#[0-9a-f]{6}$/i.test(theme.b)) {
    document.documentElement.style.setProperty('--a', theme.a);
    document.documentElement.style.setProperty('--b', theme.b);
  }
}).catch(() => {});
