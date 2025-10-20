package main

import "net/http"

func uiRollouts(w http.ResponseWriter, r *http.Request) {
	html := `<!doctype html><html><head><meta charset="utf-8"><title>XDP47 Rollouts</title>
<style>
  body{font-family:system-ui;margin:24px;background:#0b0e14;color:#e6e6e6}
  table{border-collapse:collapse;width:100%;margin-top:12px}
  th,td{border-bottom:1px solid #2a2f3a;padding:8px;text-align:left}
  .muted{color:#9aa0a6}.pill{display:inline-block;padding:2px 8px;border-radius:999px;font-size:12px;background:#2a2f3a}
  button{background:#1f6feb;color:#fff;border:0;border-radius:8px;padding:6px 10px;cursor:pointer}
  button[disabled]{opacity:.6;cursor:not-allowed}
  input,select,textarea{padding:6px 8px;border-radius:6px;border:1px solid #334155;background:#0f172a;color:#e5e7eb}
  .row{display:flex;gap:8px;flex-wrap:wrap;margin:8px 0}
  .row > *{min-width:160px}
  .row-actions{display:flex;gap:8px}
  .card{border:1px solid #334155;border-radius:10px;padding:12px;margin:12px 0;background:#0f172a}
  .toast{position:fixed;right:16px;bottom:16px;background:#1f2937;color:#e5e7eb;padding:10px 14px;border-radius:8px;box-shadow:0 10px 25px rgba(0,0,0,.3);opacity:0;transform:translateY(10px);transition:.2s}
  .toast.show{opacity:1;transform:translateY(0)}
</style>
</head><body><h1>Rollouts</h1>
<div class="muted">Create -> Start -> observe status.</div>

<!-- Token -->
<div class="row" style="align-items:center">
  <input id="tok" placeholder="Bearer token">
  <button onclick="saveTok()">Save token</button>
</div>

<!-- Create Rollout -->
<div class="card">
  <b>Create rollout</b>
  <div class="row">
    <input id="tenant" placeholder="tenant" value="demo-tenant">
    <input id="artifact" placeholder="artifact (e.g. app:v2.1.2)">
    <select id="channel">
      <option value="">(no channel)</option>
      <option value="dev">dev</option>
      <option value="canary" selected>canary</option>
      <option value="prod">prod</option>
    </select>
    <input id="waves" type="number" min="1" step="1" value="2" placeholder="waves">
  </div>
  <div class="row" style="width:100%">
    <textarea id="selector" rows="3" style="flex:1" placeholder="selector (key=value, по ред или със запетаи)
role=kiosk
store=sofia-01"></textarea>
  </div>
  <div class="row">
    <button onclick="createRollout()">Create</button>
  </div>
</div>

<table><thead><tr><th>ID</th><th>Tenant</th><th>Artifact</th><th>Channel</th><th>Waves</th><th>Status</th><th>Created</th><th>Actions</th></tr></thead>
<tbody id="tbody"></tbody></table>

<div id="toast" class="toast"></div>
<script>
var $tbody = document.getElementById('tbody');
var $toast = document.getElementById('toast');

function toast(msg){ $toast.textContent = msg; $toast.classList.add('show'); setTimeout(function(){ $toast.classList.remove('show'); }, 1800); }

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

function createRollout(){
  const tenant = document.getElementById('tenant').value.trim();
  const artifact = document.getElementById('artifact').value.trim();
  const channel = document.getElementById('channel').value.trim();
  const waves = Math.max(1, parseInt(document.getElementById('waves').value || "1", 10));
  const selector = parseSelector(document.getElementById('selector').value);

  if(!tenant){ toast('tenant is required'); return; }

  const body = JSON.stringify({ tenant, artifact, channel, selector, waves });

  fetch('/api/rollouts', { method:'POST', headers: authHeaders(), body })
    .then(res => {
      if(!res.ok) return res.text().then(t => { throw new Error(t || ('HTTP '+res.status)); });
      return res.json();
    })
    .then(data => {
      toast('Created: '+(data.id||'ok'));
      load();
    })
    .catch(e => toast('Error: '+e.message));
}

function httpStart(id, btn){
  btn.disabled = true;
  fetch('/api/rollouts/'+id+'/start', { method:'POST', headers: authHeaders() })
  .then(function(res){
    if(!res.ok){
      return fetch('/api/rollouts/'+id+':start', { method:'POST', headers: authHeaders(), cache: 'no-store' });
    }
    return res;
  }).then(function(res){
    if(!res.ok){ return res.text().then(function(t){ throw new Error(t || ('HTTP '+res.status)); }); }
    toast('Rollout '+id+' started'); load();
  }).catch(function(e){
    toast('Error: '+e.message);
  }).finally(function(){ btn.disabled = false; });
}

function httpRetry(id, btn){
  btn.disabled = true;
  fetch('/api/rollouts/'+id+':retry', { method:'POST', headers: authHeaders() })
  .then(function(res){
    if(!res.ok){ return res.text().then(function(t){ throw new Error(t || ('HTTP '+res.status)); }); }
    return res.json();
  }).then(function(data){
    toast('Retry created: '+data.id); load();
  }).catch(function(e){
    toast('Error: '+e.message);
  }).finally(function(){ btn.disabled = false; });
}

function details(id){
  fetch('/api/rollouts/'+id+'/runs').then(function(res){ return res.json(); }).then(function(arr){
    var rows = arr.map(function(r){
      return '<tr><td>'+r.wave_index+'</td><td>'+r.status+'</td><td>'+new Date(r.started_at).toLocaleString()+'</td><td>'+(r.finished_at?new Date(r.finished_at).toLocaleString():'')+'</td></tr>';
    }).join('');
    var modal = ''
      + '<div id="dlg" style="position:fixed;left:0;top:0;right:0;bottom:0;background:rgba(0,0,0,.4);display:flex;align-items:center;justify-content:center;">'
      + '  <div style="background:#0f172a;border:1px solid #334155;border-radius:10px;padding:16px;min-width:520px;max-width:80%;">'
      + '    <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:8px;">'
      + '      <b>Rollout '+id+' - Waves</b>'
      + '      <button onclick="document.getElementById(\'dlg\').remove()">X</button>'
      + '    </div>'
      + '    <table style="width:100%;border-collapse:collapse">'
      + '      <thead><tr><th style="text-align:left">Wave</th><th>Status</th><th>Started</th><th>Finished</th></tr></thead>'
      + '      <tbody>'+(rows || '<tr><td colspan="4">No runs yet</td></tr>')+'</tbody>'
      + '    </table>'
      + '  </div>'
      + '</div>';
    document.body.insertAdjacentHTML('beforeend', modal);
  }).catch(function(e){ toast('Error: '+e.message); });
}

function pill(s){return '<span class="pill">'+(s||'draft')+'</span>'}
function row(x){
  var id = x.id;
  return '<tr>'
    + '<td>'+id+'</td>'
    + '<td>'+x.tenant+'</td>'
    + '<td>'+(x.artifact||'')+'</td>'
    + '<td>'+(x.channel||'')+'</td>'
    + '<td>'+x.waves+'</td>'
    + '<td>'+pill(x.status)+'</td>'
    + '<td>'+new Date(x.created_at).toLocaleString()+'</td>'
    + '<td class="row-actions">'
      + '<button onclick="httpStart(\''+id+'\', this)">Start</button> '
      + '<button onclick="httpRetry(\''+id+'\', this)">Retry</button> '
      + '<button onclick="details(\''+id+'\')">Details</button>'
    + '</td>'
  + '</tr>';
}
function load(){
  fetch('/api/rollouts').then(function(r){ return r.json(); }).then(function(arr){
    $tbody.innerHTML = arr.map(row).join('');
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
