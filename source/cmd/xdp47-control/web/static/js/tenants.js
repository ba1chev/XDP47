import { authHeaders, getJSON, postJSON } from './api.js';
import { getToken, bindTokenInput, saveToken } from './auth.js';
import { makeToast } from './toast.js';
import { attachParticles } from './particles.js';

export function initTenantsPage() {
  attachParticles();
  const toast = makeToast();
  bindTokenInput('tok', toast);
  window.saveTok = () => {
    const v = document.getElementById('tok')?.value.trim();
    saveToken(v || '');
    toast(v ? 'Token saved' : 'Token cleared');
  };

  async function createTenant(){
    const name = document.getElementById('tenantName').value.trim();
    if(!name){ toast('name required'); return; }
    const id = 'tenant-' + Date.now();
    const body = { id, name };
    const btn = document.getElementById('btnCreateTenant');
    try{
      btn.disabled = true; btn.textContent = 'Creating…';
      await postJSON('/api/tenants', body, authHeaders(getToken()));
      toast('Tenant created');
      document.getElementById('tenantName').value = '';
      await loadTenants();
      await loadTenantOptions();
      await loadTokens();
    }catch(e){ toast('Error: '+e.message); }
    finally{ btn.disabled = false; btn.textContent = 'Create'; }
  }
  window.createTenant = createTenant;

  async function createToken(){
    const tenant = document.getElementById('tokenTenant').value.trim();
    const name = document.getElementById('tokenName').value.trim();
    const scopesStr = document.getElementById('tokenScopes').value.trim();
    const scopes = scopesStr ? scopesStr.split(/[,\s]+/).filter(Boolean) : [];
    if(!tenant || !name){ toast('tenant and name are required'); return; }
    const id = 'tok-' + Date.now();
    const body = { id, tenant, name, scopes };
    const btn = document.getElementById('btnCreateToken');
    try{
      btn.disabled = true; btn.textContent = 'Creating…';
      await postJSON('/api/tokens', body, authHeaders(getToken()));
      toast('Token created');
      document.getElementById('tokenName').value = '';
      document.getElementById('tokenScopes').value = '';
      await loadTokens();
    }catch(e){ toast('Error: '+e.message); }
    finally{ btn.disabled = false; btn.textContent = 'Create'; }
  }
  window.createToken = createToken;

  async function loadTenants(){
    const tbody = document.getElementById('tenantsBody');
    tbody.innerHTML = '<tr><td colspan="3" style="color:#9aa0a6">Loading…</td></tr>';
    try{
      const arr = await getJSON('/api/tenants');
      const list = Array.isArray(arr) ? arr : (arr && Array.isArray(arr.rows) ? arr.rows : []);
      tbody.innerHTML = list.map(t => (
        '<tr>'+ 
        '<td>'+t.id+'</td>'+
        '<td>'+t.name+'</td>'+
        '<td>'+new Date(t.created_at).toLocaleString()+'</td>'+
        '</tr>'
      )).join('') || '<tr><td colspan="3" style="color:#9aa0a6">No tenants</td></tr>';
    }catch(e){ tbody.innerHTML = '<tr><td colspan="3" style="color:#f08c7e">Error: '+e.message+'</td></tr>'; }
  }
  window.loadTenants = loadTenants;

  async function loadTenantOptions(){
    const sel = document.getElementById('tokenTenant');
    const filterSel = document.getElementById('filterTenant');
    if(sel) sel.innerHTML = '<option value="">(select tenant)</option>';
    if(filterSel) filterSel.innerHTML = '<option value="">(all)</option>';
    const arr = await getJSON('/api/tenants');
    const list = Array.isArray(arr) ? arr : (arr && Array.isArray(arr.rows) ? arr.rows : []);
    list.forEach(t => {
      if(sel){
        const opt = document.createElement('option');
        opt.value = t.id; opt.textContent = t.name;
        sel.appendChild(opt);
      }
      if(filterSel){
        const opt2 = document.createElement('option');
        opt2.value = t.id; opt2.textContent = t.name;
        filterSel.appendChild(opt2);
      }
    });
  }
  window.loadTenantOptions = loadTenantOptions;

  async function loadTokens(){
    const tbody = document.getElementById('tokensBody');
    const tenant = document.getElementById('filterTenant').value.trim();
    tbody.innerHTML = '<tr><td colspan="5" style="color:#9aa0a6">Loading…</td></tr>';
    try{
      const arr = await getJSON('/api/tokens'+(tenant?('?tenant='+encodeURIComponent(tenant)):''));
      const list = Array.isArray(arr) ? arr : (arr && Array.isArray(arr.rows) ? arr.rows : []);
      tbody.innerHTML = list.map(t => (
        '<tr>'+
        '<td>'+t.id+'</td>'+
        '<td>'+t.tenant+'</td>'+
        '<td>'+t.name+'</td>'+
        '<td>'+renderScopes(t.scopes||[])+'</td>'+
        '<td>'+new Date(t.created_at).toLocaleString()+'</td>'+
        '</tr>'
      )).join('') || '<tr><td colspan="5" style="color:#9aa0a6">No tokens</td></tr>';
    }catch(e){ tbody.innerHTML = '<tr><td colspan="5" style="color:#f08c7e">Error: '+e.message+'</td></tr>'; }
  }
  window.loadTokens = loadTokens;

  function renderScopes(scopes){
    if(!scopes || !scopes.length) return '<span class="muted">none</span>';
    return scopes.map(s => '<span class="pill">'+s+'</span>').join('');
  }

  document.addEventListener('DOMContentLoaded', async () => {
    const t = getToken(); if(t) document.getElementById('tok').value = t;
    await loadTenants();
    await loadTenantOptions();
    await loadTokens();
  });
}
