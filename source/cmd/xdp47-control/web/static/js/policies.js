import { authHeaders, getJSON, postJSON } from './api.js';
import { getToken, bindTokenInput, saveToken } from './auth.js';
import { makeToast } from './toast.js';
import { attachParticles } from './particles.js';

export function initPoliciesPage() {
  attachParticles();
  const toast = makeToast();
  bindTokenInput('tok', toast);
  window.saveTok = () => {
    const v = document.getElementById('tok')?.value.trim();
    saveToken(v || '');
    toast(v ? 'Token saved' : 'Token cleared');
  };

  async function createPolicy(){
    const tenant = document.getElementById('tenant').value.trim();
    const name = document.getElementById('name').value.trim();
    const grace = parseInt(document.getElementById('grace').value, 10) || 0;
    const minRatio = parseFloat(document.getElementById('minRatio').value) || 0;
    const maxFail = parseInt(document.getElementById('maxFail').value, 10) || 0;
    const requireOk = document.getElementById('requireOk').checked;
    const skipOffline = document.getElementById('skipOffline').checked;
    const abortZero = document.getElementById('abortZero').checked;
    if(!tenant || !name){ toast('tenant and name are required'); return; }

    const id = 'pol-' + Date.now();
    const body = { id, tenant, name, require_ok: requireOk, skip_offline: skipOffline, grace_seconds: grace, min_success_ratio: minRatio, max_failures_per_wave: maxFail, abort_on_zero_eligible: abortZero };
    const $btn = document.getElementById('btnCreate');
    try{
      $btn.disabled = true; $btn.textContent = 'Creating…';
      await postJSON('/api/policies', body, authHeaders(getToken()));
      toast('Policy created');
      load();
    }catch(e){ toast('Error: '+e.message); }
    finally{ $btn.disabled = false; $btn.textContent = 'Create'; }
  }
  window.createPolicy = createPolicy;

  async function load(){
    const tenant = document.getElementById('tenant').value.trim();
    let url = '/api/policies';
    if(tenant) url += '?tenant=' + encodeURIComponent(tenant);
    const tbody = document.getElementById('tbody');
    tbody.innerHTML = '<tr><td colspan="10" style="color:#9aa0a6">Loading…</td></tr>';
    try{
      const arr = await getJSON(url);
      const list = Array.isArray(arr) ? arr : (arr && Array.isArray(arr.rows) ? arr.rows : []);
      tbody.innerHTML = list.map(p => (
        '<tr>'+
        '<td>'+p.id+'</td>'+ 
        '<td>'+p.tenant+'</td>'+ 
        '<td>'+p.name+'</td>'+ 
        '<td>'+(p.grace_seconds||0)+'</td>'+ 
        '<td>'+(p.min_success_ratio||'')+'</td>'+ 
        '<td>'+(p.max_failures_per_wave||'')+'</td>'+ 
        '<td>'+p.require_ok+'</td>'+ 
        '<td>'+p.skip_offline+'</td>'+ 
        '<td>'+p.abort_on_zero_eligible+'</td>'+ 
        '<td>'+new Date(p.created_at).toLocaleString()+'</td>'+ 
        '</tr>'
      )).join('') || '<tr><td colspan="10" style="color:#9aa0a6">No policies</td></tr>';
    }catch(e){ tbody.innerHTML = '<tr><td colspan="10" style="color:#f08c7e">Error: '+e.message+'</td></tr>'; }
  }
  window.load = load;

  document.addEventListener('DOMContentLoaded', () => {
    const t = getToken(); if(t) document.getElementById('tok').value = t;
    load();
  });
}
