export function authHeaders(token) {
  return token ? { 'Authorization': 'Bearer '+token, 'Content-Type': 'application/json' }
               : { 'Content-Type': 'application/json' };
}

export async function getJSON(url, opts={}) {
  const res = await fetch(url, { cache:'no-store', ...opts });
  if(!res.ok) throw new Error(await res.text() || ('HTTP '+res.status));
  return res.json();
}

export async function postJSON(url, body, headers={}) {
  const res = await fetch(url, { method:'POST', headers, body: JSON.stringify(body) });
  if(!res.ok) throw new Error(await res.text() || ('HTTP '+res.status));
  return res.json();
}
