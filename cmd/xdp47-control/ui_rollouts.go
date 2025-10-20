package main

import "net/http"

func uiRollouts(w http.ResponseWriter, r *http.Request) {
	html := `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>XDP47 • Rollouts</title>
<style>
  :root{ --bg:#0b0e14; --panel:#0f172a; --line:#334155; --line2:#2a2f3a; --muted:#9aa0a6; --text:#e6e6e6; --brand:#1f6feb; }
  *{box-sizing:border-box}
  body{font-family:system-ui;margin:24px;background:var(--bg);color:var(--text)}
  h1{margin:0 0 6px}
  .sub{color:var(--muted);margin:0 0 16px}
  .wrap{max-width:1100px;margin:0 auto}
  .card{border:1px solid var(--line);border-radius:14px;padding:14px;background:var(--panel)}
  .row{display:grid;grid-template-columns:repeat(4,minmax(160px,1fr));gap:10px;margin:8px 0}
  .row.full{grid-template-columns:1fr}
  input,select,textarea{padding:10px 12px;border-radius:10px;border:1px solid var(--line);background:#0b1428;color:var(--text)}
  textarea{min-height:86px}
  .actions{display:flex;gap:8px;flex-wrap:wrap}
  button{background:var(--brand);color:#fff;border:0;border-radius:10px;padding:10px 12px;cursor:pointer;box-shadow:0 6px 14px rgba(31,111,235,.24)}
  button.ghost{background:transparent;border:1px solid var(--line);color:#cbd5e1}
  button[disabled]{opacity:.6;cursor:not-allowed}
  table{width:100%;border-collapse:separate;border-spacing:0;margin-top:12px}
  thead th{position:sticky;top:0;background:#0f172a;border-bottom:1px solid var(--line2);padding:10px;text-align:left}
  tbody td{border-bottom:1px solid var(--line2);padding:10px}
  tbody tr:nth-child(odd){background:rgba(255,255,255,.02)}
  tbody tr:hover{background:rgba(124,156,255,.06)}
  .pill{display:inline-block;background:#2a2f3a;color:#cbd5e1;border:1px solid var(--line);padding:2px 8px;border-radius:999px;font-size:12px}
  .toast{position:fixed;right:16px;bottom:16px;background:#111827;color:#e5e7eb;padding:10px 14px;border-radius:10px;box-shadow:0 10px 25px rgba(0,0,0,.3);opacity:0;transform:translateY(10px);transition:.2s}
  .toast.show{opacity:1;transform:translateY(0)}
  .topbar{display:flex;align-items:center;gap:10px;margin-bottom:10px}
</style>
</head>
<body><div class="wrap">
  <h1>Rollouts</h1>
  <p class="sub">Create → Start → Observe status</p>

  <div class="topbar">
    <input id="tok" placeholder="Bearer token" style="flex:1">
    <button class="ghost" onclick="saveTok()">Save token</button>
  </div>

  <div class="card">
    <b style="display:block;margin-bottom:6px">Create rollout</b>
    <div class="row">
      <input id="tenant" placeholder="tenant" value="demo-tenant" title="Tenant (required)">
      <input id="artifact" placeholder="artifact (e.g. app:v2.1.2)" title="Artifact ref (optional)">
      <select id="channel" title="Target channel">
        <option value="">(no channel)</option>
        <option value="dev">dev</option>
        <option value="canary" selected>canary</option>
        <option value="prod">prod</option>
      </select>
      <input id="waves" type="number" min="1" step="1" value="2" placeholder="waves" title="Number of waves (≥1)">
    </div>
    <div class="row full">
      <textarea id="selector" placeholder="selector (key=value, one per line or comma-separated)
role=kiosk
store=sofia-01"></textarea>
    </div>
    <div class="actions">
      <button id="btnCreate" onclick="createRollout()">Create</button>
      <button class="ghost" onclick="load()">Refresh</button>
    </div>
  </div>

  <div class="card" style="margin-top:14px">
    <table>
      <thead><tr><th>ID</th><th>Tenant</th><th>Artifact</th><th>Channel</th><th>Waves</th><th>Status</th><th>Created</th><th>Actions</th></tr></thead>
      <tbody id="tbody"><tr><td colspan="8" style="color:#9aa0a6">Loading…</td></tr></tbody>
    </table>
  </div>

  <div id="toast" class="toast"></div>
</div>

<script>
var $tbody = document.getElementById('tbody');
var $toast = document.getElementById('toast');

function toast(msg){ $toast.textContent = msg; $toast.classList.add('show'); setTimeout(()=>{$toast.classList.remove('show');}, 1800); }

function getTok(){ return localStorage.getItem('xdp47_token') || ''; }
function authHeaders(){
  const t = getTok();
  return t ? { 'Authorization': 'Bearer '+t, 'Content-Type': 'application/json' } : { 'Content-Type': 'application/json' };
}
function saveTok(){
  const v = document.getElementById('tok').value.trim();
  if(v){ localStorage.setItem('xdp47_token', v); toast('Token saved'); }
  else { localStorage.removeItem('xdp47_token'); toast('Token cleared'); }
}
(function restoreForm(){
  const t = localStorage.getItem('xdp47_tenant'); if(t) document.getElementById('tenant').value = t;
  const c = localStorage.getItem('xdp47_channel'); if(c) document.getElementById('channel').value = c;
})();

function parseSelector(s){
  const out = {};
  if(!s) return out;
  s.split(/[\n,]+/).map(x => x.trim()).filter(Boolean).forEach(pair => {
    const i = pair.indexOf('=');
    if(i > 0){
      const k = pair.slice(0,i).trim();
      const v = pair.slice(i+1).trim();
      if(k) out[k] = v;
    }
  });
  return out;
}

async function createRollout(){
  const $btn = document.getElementById('btnCreate');
  const tenant = document.getElementById('tenant').value.trim();
  const artifact = document.getElementById('artifact').value.trim();
  const channel = document.getElementById('channel').value.trim();
  const waves = Math.max(1, parseInt(document.getElementById('waves').value || "1", 10));
  const selector = parseSelector(document.getElementById('selector').value);
  if(!tenant){ toast('tenant is required'); return; }

  localStorage.setItem('xdp47_tenant', tenant);
  localStorage.setItem('xdp47_channel', channel);

  const body = JSON.stringify({ tenant, artifact, channel, selector, waves });

  try{
    $btn.disabled = true; $btn.textContent = 'Creating…';
    const res = await fetch('/api/rollouts', { method:'POST', headers: authHeaders(), body });
    if(!res.ok){ throw new Error(await res.text() || ('HTTP '+res.status)); }
    const data = await res.json();
    toast('Created: '+(data.id||'ok')); load();
  }catch(e){ toast('Error: '+e.message); }
  finally{ $btn.disabled = false; $btn.textContent = 'Create'; }
}

async function httpStart(id, btn){
  try{
    if(!confirm('Start rollout '+id+'?')) return;
    btn.disabled = true; btn.textContent = 'Starting…';
    let res = await fetch('/api/rollouts/'+id+'/start', { method:'POST', headers: authHeaders() });
    if(!res.ok){ res = await fetch('/api/rollouts/'+id+':start', { method:'POST', headers: authHeaders(), cache: 'no-store' }); }
    if(!res.ok){ throw new Error(await res.text() || ('HTTP '+res.status)); }
    toast('Rollout '+id+' started'); load();
  }catch(e){ toast('Error: '+e.message); }
  finally{ btn.disabled=false; btn.textContent='Start'; }
}

async function httpRetry(id, btn){
  try{
    if(!confirm('Create retry from '+id+'?')) return;
    btn.disabled = true; btn.textContent = 'Retrying…';
    const res = await fetch('/api/rollouts/'+id+':retry', { method:'POST', headers: authHeaders() });
    if(!res.ok){ throw new Error(await res.text() || ('HTTP '+res.status)); }
    const data = await res.json();
    toast('Retry created: '+data.id); load();
  }catch(e){ toast('Error: '+e.message); }
  finally{ btn.disabled=false; btn.textContent='Retry'; }
}

function details(id){
  fetch('/api/rollouts/'+id+'/runs').then(res=>res.json()).then(arr=>{
    var rows = arr.map(r =>
      '<tr><td style="width:80px">'+r.wave_index+'</td><td style="width:120px">'+r.status+'</td><td>'+new Date(r.started_at).toLocaleString()+'</td><td>'+(r.finished_at?new Date(r.finished_at).toLocaleString():'')+'</td></tr>'
    ).join('');
    var modal =
      '<div id="dlg" style="position:fixed;inset:0;background:rgba(0,0,0,.45);display:flex;align-items:center;justify-content:center;" onclick="if(event.target.id===\'dlg\')this.remove()">'+
      '  <div style="background:#0f172a;border:1px solid #334155;border-radius:12px;padding:16px;min-width:520px;max-width:80%;max-height:80%;overflow:auto;box-shadow:0 20px 60px rgba(0,0,0,.5)">'+
      '    <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:8px">'+
      '      <b>Rollout '+id+' — Waves</b>'+
      '      <button class="ghost" onclick="document.getElementById(\'dlg\').remove()">Close</button>'+
      '    </div>'+
      '    <table style="width:100%;border-collapse:separate;border-spacing:0">'+
      '      <thead><tr><th style="text-align:left">Wave</th><th>Status</th><th>Started</th><th>Finished</th></tr></thead>'+
      '      <tbody>'+(rows || '<tr><td colspan="4" style="color:#9aa0a6">No runs yet</td></tr>')+'</tbody>'+
      '    </table>'+
      '  </div>'+
      '</div>';
    document.body.insertAdjacentHTML('beforeend', modal);
    document.addEventListener('keydown', escOnce);
    function escOnce(e){ if(e.key==='Escape'){ const m=document.getElementById('dlg'); if(m) m.remove(); document.removeEventListener('keydown', escOnce);} }
  }).catch(e=>toast('Error: '+e.message));
}

function pill(s){ return '<span class="pill">'+(s||'draft')+'</span>'; }
function row(x){
  var id = x.id;
  return '<tr>'+
    '<td class="nowrap">'+id+'</td>'+
    '<td>'+x.tenant+'</td>'+
    '<td>'+(x.artifact||'')+'</td>'+
    '<td>'+(x.channel||'')+'</td>'+
    '<td>'+x.waves+'</td>'+
    '<td>'+pill(x.status)+'</td>'+
    '<td>'+new Date(x.created_at).toLocaleString()+'</td>'+
    '<td class="nowrap">'+
      '<button onclick="httpStart(\''+id+'\', this)">Start</button> '+
      '<button class="ghost" onclick="httpRetry(\''+id+'\', this)">Retry</button> '+
      '<button class="ghost" onclick="details(\''+id+'\')">Details</button>'+
    '</td>'+
  '</tr>';
}
function load(){
  fetch('/api/rollouts').then(r=>r.json()).then(arr=>{
    $tbody.innerHTML = arr.map(row).join('') || '<tr><td colspan="8" style="color:#9aa0a6">No rollouts yet</td></tr>';
  }).catch(e=>{
    $tbody.innerHTML = '<tr><td colspan="8" style="color:#f08c7e">Error: '+e.message+'</td></tr>';
  });
}
document.addEventListener('DOMContentLoaded', () => {
  const t = getTok(); if(t) document.getElementById('tok').value = t;
});
load(); setInterval(load, 5000);
</script></body></html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(html))
}
