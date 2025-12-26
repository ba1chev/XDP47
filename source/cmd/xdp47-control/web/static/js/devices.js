import { getJSON } from './api.js';
import { attachParticles } from './particles.js';

const REFRESH = 5000;

export function initDevicesPage() {
  attachParticles();
  const $tbody = document.getElementById('tbody');
  const $now = document.getElementById('now');
  const $q = document.getElementById('q');
  const $count = document.getElementById('count');

  setInterval(() => { $now.textContent = new Date().toLocaleTimeString(); }, 1000);

  $tbody.innerHTML = Array.from({length:6}).map(()=>(
    '<tr class="skeleton"><td><span class="s"></span></td><td><span class="s"></span></td><td><span class="s" style="width:60%"></span></td><td><span class="s" style="width:50%"></span></td><td><span class="s" style="width:30%"></span></td><td><span class="s" style="width:30%"></span></td><td><span class="s" style="width:30%"></span></td></tr>'
  )).join('');

  let cache = [], sortKey='id', sortDir=-1;

  function pill(h){ const cls=(h||'unknown').toLowerCase(); return '<span class="pill '+cls+'">'+(h||'unknown')+'</span>'; }
  function fmtLabels(labels){ if(!labels) return ''; return '<span class="labels">'+Object.entries(labels).map(([k,v])=>k+'='+v).join(' ')+'</span>'; }
  function fmtTime(s){ try{ const d=new Date(s); return d.toLocaleString(); }catch(e){ return s; } }

  function render(list){
    const q = $q.value.trim().toLowerCase();
    const f = q ? list.filter(d => {
      const hay = (d.id+' '+d.tenant+' '+JSON.stringify(d.labels||{})+' '+(d.version||'')+' '+(d.channel||'')).toLowerCase();
      return hay.includes(q);
    }) : list;

    f.sort((a,b) => {
      const ka = (a[sortKey] ?? '')+''; const kb = (b[sortKey] ?? '')+'';
      if(ka===kb) return 0; return (ka>kb?1:-1)*sortDir;
    });

    $count.textContent = f.length;
    $tbody.classList.remove('skeleton');
    $tbody.innerHTML = f.map(d => (
      '<tr>'+
        '<td>'+d.id+'</td>'+
        '<td>'+d.tenant+'</td>'+
        '<td>'+fmtLabels(d.labels)+'</td>'+
        '<td>'+fmtTime(d.last_seen)+'</td>'+
        '<td>'+pill(d.health||d.status)+'</td>'+
        '<td>'+(d.version||'')+'</td>'+
        '<td>'+(d.channel||'')+'</td>'+
      '</tr>'
    )).join('') || '<tr><td colspan="7" class="muted">No devices match your filter.</td></tr>';
  }

  async function load(){
    try{
      cache = await getJSON('/api/devices');
      render(cache);
    }catch(e){ console.error('load /api/devices failed:', e); }
  }

  document.querySelectorAll('thead th[data-k]').forEach(th=>{
    th.addEventListener('click', ()=>{
      const k = th.getAttribute('data-k');
      if(sortKey===k){ sortDir *= -1; } else { sortKey = k; sortDir = 1; }
      document.querySelectorAll('thead th[data-k]').forEach(x=>x.textContent = x.textContent.replace(/[\u25B2\u25BC]\s*$/,''));
      th.textContent = th.textContent.replace(/\s*[\u25B2\u25BC]?$/, sortDir>0?' ▲':' ▼');
      render(cache);
    });
  });

  let t; $q.addEventListener('input', ()=>{ clearTimeout(t); t=setTimeout(()=>render(cache),150); });

  load(); setInterval(load, REFRESH);
}
