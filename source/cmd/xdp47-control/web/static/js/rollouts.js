import { authHeaders, getJSON, postJSON } from './api.js';
import { getToken, bindTokenInput } from './auth.js';
import { makeToast } from './toast.js';
import { attachParticles } from './particles.js';

export function initRolloutsPage() {
  attachParticles();
  const toast = makeToast();
  const $tbody = document.getElementById('tbody');
  const tokenInput = 'tok';
  bindTokenInput(tokenInput, toast);

  function saveTok(){ const v=document.getElementById(tokenInput)?.value.trim(); if(v!==undefined){ localStorage.setItem('xdp47_token',v); toast(v?'Token saved':'Token cleared'); } }
  window.saveTok = saveTok;

  async function loadPolicies(){
    const tenant = document.getElementById('tenant').value.trim();
    const sel = document.getElementById('policy_id');
    sel.innerHTML = '<option value="">(no policy)</option>';
    if(!tenant){ return; }
    try{
      const arr = await getJSON('/api/policies?tenant=' + encodeURIComponent(tenant));
      const list = Array.isArray(arr) ? arr : (arr && Array.isArray(arr.rows) ? arr.rows : []);
      list.forEach(p => {
        const opt = document.createElement('option');
        opt.value = p.id;
        opt.textContent = p.name + ' (' + p.id + ')';
        sel.appendChild(opt);
      });
    }catch(e){ console.error('loadPolicies:', e); }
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

  async function createRollout(){
    const $btn = document.getElementById('btnCreate');
    const tenant = document.getElementById('tenant').value.trim();
    const artifact = document.getElementById('artifact').value.trim();
    const channel = document.getElementById('channel').value.trim();
    const waves = Math.max(1, parseInt(document.getElementById('waves').value || "1", 10));
    const selector = parseSelector(document.getElementById('selector').value);
    const policy_id = document.getElementById('policy_id').value.trim();
    if(!tenant){ toast('tenant is required'); return; }

    localStorage.setItem('xdp47_tenant', tenant);
    localStorage.setItem('xdp47_channel', channel);

    const payload = { tenant, artifact, channel, selector, waves };
    if(policy_id){ payload.policy_id = policy_id; }

    try{
      $btn.disabled = true; $btn.textContent = 'Creating…';
      const data = await postJSON('/api/rollouts', payload, authHeaders(getToken()));
      toast('Created: '+(data.id||'ok')); load();
    }catch(e){ toast('Error: '+e.message); }
    finally{ $btn.disabled = false; $btn.textContent = 'Create'; }
  }
  window.createRollout = createRollout;

  async function httpStart(id, btn){
    try{
      btn.disabled = true; btn.textContent = 'Starting…';
      let res = await fetch('/api/rollouts/'+id+'/start', { method:'POST', headers: authHeaders(getToken()) });
      if(!res.ok){
        res = await fetch('/api/rollouts/'+id+':start', { method:'POST', headers: authHeaders(getToken()), cache: 'no-store' });
      }
      if(!res.ok) throw new Error((await res.text()) || ('HTTP '+res.status));
      toast('Rollout '+id+' started');
      load();
    }catch(e){
      toast('Error: '+e.message);
    }finally{
      btn.disabled = false; btn.textContent = 'Start';
    }
  }
  window.httpStart = httpStart;

  async function httpRetry(id, btn){
    try{
      btn.disabled = true; btn.textContent = 'Retrying…';
      const res = await fetch('/api/rollouts/'+id+':retry', { method:'POST', headers: authHeaders(getToken()) });
      if(!res.ok) throw new Error((await res.text()) || ('HTTP '+res.status));
      const data = await res.json();
      toast('Retry created: '+data.id);
      load();
    }catch(e){
      toast('Error: '+e.message);
    }finally{
      btn.disabled = false; btn.textContent = 'Retry';
    }
  }
  window.httpRetry = httpRetry;

  async function httpAbort(id, btn){
    try{
      btn.disabled = true; btn.textContent = 'Aborting…';
      const res = await fetch('/api/rollouts/'+id+':abort', { method:'POST', headers: authHeaders(getToken()) });
      if(!res.ok) throw new Error((await res.text()) || ('HTTP '+res.status));
      toast('Rollout '+id+' aborted');
      load();
    }catch(e){ toast('Error: '+e.message); }
    finally{
      btn.disabled = false; btn.textContent = 'Abort';
    }
  }
  window.httpAbort = httpAbort;

  function details(id){
    fetch('/api/rollouts/'+id+'/runs')
      .then(res => res.json())
      .then(arr => {
        const rows = arr.map(r =>
          `<tr><td style="width:80px">${r.wave_index}</td><td style="width:120px">${r.status}</td><td>${new Date(r.started_at).toLocaleString()}</td><td>${r.finished_at?new Date(r.finished_at).toLocaleString():''}</td></tr>`
        ).join('');

        const modal = `
          <div id="dlg" role="dialog" aria-modal="true"
               style="position:fixed;inset:0;z-index:9999;background:rgba(0,0,0,.45);display:flex;align-items:center;justify-content:center;"
               onclick="if(event.target.id==='dlg') closeDlg()">
            <div style="background:#0f172a;border:1px solid #334155;border-radius:12px;padding:16px;min-width:520px;max-width:80%;max-height:80%;overflow:auto;box-shadow:0 20px 60px rgba(0,0,0,.5)">
              <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:8px">
                <b>Rollout ${id} — Waves</b>
                <button class="ghost" onclick="closeDlg()">Close</button>
              </div>
              <table style="width:100%;border-collapse:separate;border-spacing:0">
                <thead><tr><th style="text-align:left">Wave</th><th>Status</th><th>Started</th><th>Finished</th></tr></thead>
                <tbody>${rows || '<tr><td colspan="4" style="color:#9aa0a6">No runs yet</td></tr>'}</tbody>
              </table>
            </div>
          </div>`;
        document.body.insertAdjacentHTML('beforeend', modal);

        document.body.style.overflow = 'hidden';

        function onEsc(e){ if(e.key==='Escape') closeDlg(); }
        document.addEventListener('keydown', onEsc);

        window.closeDlg = function(){
          const m = document.getElementById('dlg');
          if(m) m.remove();
          document.removeEventListener('keydown', onEsc);
          document.body.style.overflow = '';
          delete window.closeDlg;
        };
      })
      .catch(e => toast('Error: ' + e.message));
  }
  window.details = details;

  function pill(s){
    const v = (s||'draft').toLowerCase();
    return '<span class="pill '+v+'">'+v+'</span>';
  }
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
        '<button class="ghost" onclick="httpAbort(\''+id+'\', this)">Abort</button> '+
        '<button class="ghost" onclick="details(\''+id+'\')">Details</button>'+ 
      '</td>'+ 
    '</tr>';
  }

  function load(){
    fetch('/api/rollouts')
      .then(r => r.json())
      .then(arr => {
        const list =
          Array.isArray(arr) ? arr :
          (arr && Array.isArray(arr.rows) ? arr.rows : []);
        $tbody.innerHTML = list.map(row).join('') ||
          '<tr><td colspan="8" style="color:#9aa0a6">No rollouts yet</td></tr>';
      })
      .catch(e => {
        $tbody.innerHTML = '<tr><td colspan="8" style="color:#f08c7e">Error: ' + e.message + '</td></tr>';
      });
  }

  document.addEventListener('DOMContentLoaded', () => {
    const t = getToken(); if(t) document.getElementById(tokenInput).value = t;
    loadPolicies();
    load();
    setInterval(load, 5000);
  });

  document.getElementById('tenant').addEventListener('input', () => {
    loadPolicies();
  });
}
