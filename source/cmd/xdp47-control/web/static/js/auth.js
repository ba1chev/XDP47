const TOKEN_KEY = 'xdp47_token';

export function getToken() {
  return localStorage.getItem(TOKEN_KEY) || '';
}

export function saveToken(val) {
  if(val) localStorage.setItem(TOKEN_KEY, val);
  else localStorage.removeItem(TOKEN_KEY);
}

export function bindTokenInput(inputId, toastFn) {
  const el = document.getElementById(inputId);
  if(!el) return;
  const existing = getToken();
  if(existing) el.value = existing;
  el.addEventListener('change', () => {
    const v = el.value.trim();
    saveToken(v);
    if(toastFn) toastFn(v ? 'Token saved' : 'Token cleared');
  });
}
