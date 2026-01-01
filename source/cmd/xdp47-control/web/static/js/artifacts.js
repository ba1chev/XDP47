import { authHeaders, getJSON, postJSON } from './api.js';
import { getToken, bindTokenInput, saveToken } from './auth.js';
import { makeToast } from './toast.js';
import { attachParticles } from './particles.js';

export function initArtifactsPage() {
  attachParticles();
  const toast = makeToast();
  bindTokenInput('tok', toast);
  window.saveTok = () => {
    const v = document.getElementById('tok')?.value.trim();
    saveToken(v || '');
    toast(v ? 'Token saved' : 'Token cleared');
  };

  function parseMetadata(raw){
    const txt = (raw || '').trim();
    if(!txt) return null;
    try{
      const val = JSON.parse(txt);
      return val;
    }catch(e){
      throw new Error('metadata must be valid JSON');
    }
  }

  async function createArtifact(){
    const tenant = document.getElementById('tenant').value.trim();
    const uri = document.getElementById('uri').value.trim();
    const sha = document.getElementById('sha').value.trim();
    const type = document.getElementById('type').value.trim();
    const version = document.getElementById('version').value.trim();
    const signature = document.getElementById('signature').value.trim();
    let metadata = null;
    try{
      metadata = parseMetadata(document.getElementById('metadata').value);
    }catch(e){
      toast(e.message); return;
    }
    if(!tenant || !uri || !sha){ toast('tenant, uri and sha256 are required'); return; }

    const body = {
      tenant,
      uri,
      sha256: sha,
      type: type || undefined,
      version: version || undefined,
      signature: signature || undefined,
      metadata: metadata || undefined,
    };
    const $btn = document.getElementById('btnCreate');
    try{
      $btn.disabled = true; $btn.textContent = 'Creating…';
      await postJSON('/api/artifacts', body, authHeaders(getToken()));
      toast('Artifact created');
      load();
    }catch(e){ toast('Error: '+e.message); }
    finally{ $btn.disabled = false; $btn.textContent = 'Create'; }
  }
  window.createArtifact = createArtifact;

  async function load(){
    const tbody = document.getElementById('tbody');
    tbody.innerHTML = '<tr><td colspan="7" style="color:#9aa0a6">Loading…</td></tr>';
    try{
      const arr = await getJSON('/api/artifacts');
      const list = Array.isArray(arr) ? arr : [];
      tbody.innerHTML = list.map(a => (
        '<tr>'+
        '<td>'+a.id+'</td>'+
        '<td>'+a.tenant+'</td>'+
        '<td>'+(a.version||'')+'</td>'+
        '<td>'+(a.type||'')+'</td>'+
        '<td class="truncate" title="'+(a.uri||'')+'">'+(a.uri||'')+'</td>'+
        '<td class="mono truncate" title="'+(a.sha256||'')+'">'+(a.sha256||'')+'</td>'+
        '<td>'+(a.created_at ? new Date(a.created_at).toLocaleString() : '')+'</td>'+
        '</tr>'
      )).join('') || '<tr><td colspan="7" style="color:#9aa0a6">No artifacts</td></tr>';
    }catch(e){ tbody.innerHTML = '<tr><td colspan="7" style="color:#f08c7e">Error: '+e.message+'</td></tr>'; }
  }
  window.load = load;

  document.addEventListener('DOMContentLoaded', () => {
    const t = getToken(); if(t) document.getElementById('tok').value = t;
    load();
  });
}
