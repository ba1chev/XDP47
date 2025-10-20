package main

import "net/http"

func uiDevices(w http.ResponseWriter, r *http.Request) {
	html := `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>XDP47 • Devices</title>
<style>
  :root{
    --bg:#0b0e14; --panel:#0f172a; --muted:#9aa0a6; --line:#212735; --line2:#2a2f3a;
    --text:#e6e6e6; --text-soft:#cbd5e1; --brand:#7c9cff;
    --ok-bg:#063f30; --ok:#7ef0c1; --warn-bg:#3f2e06; --warn:#f8d27e; --crit-bg:#3f0606; --crit:#f08c7e; --unk-bg:#2a2f3a;
  }
  *{box-sizing:border-box}
  body{font-family:system-ui,-apple-system,Segoe UI,Roboto,Ubuntu,Helvetica,Arial,sans-serif;margin:24px;background:var(--bg);color:var(--text)}
  h1{font-weight:650;margin:0 0 4px;letter-spacing:.2px}
  .sub{color:var(--muted);margin:0 0 16px}
  .wrap{max-width:1200px;margin:0 auto}
  .toolbar{display:flex;gap:12px;align-items:center;flex-wrap:wrap;margin:12px 0}
  .chip{border:1px solid var(--line2);border-radius:10px;padding:6px 10px;color:var(--muted);display:flex;align-items:center;gap:8px;background:rgba(255,255,255,0.02)}
  .live{display:inline-flex;align-items:center;gap:6px}
  .dot{width:8px;height:8px;border-radius:50%;background:#2ee6a6;box-shadow:0 0 8px #2ee6a6;animation:pulse 1.8s infinite}
  @keyframes pulse{0%,100%{opacity:.6}50%{opacity:1}}
  .search{flex:1;min-width:220px;display:flex;align-items:center;gap:8px}
  .search input{width:100%;padding:10px 12px;border-radius:10px;border:1px solid var(--line2);background:var(--panel);color:var(--text)}
  .panel{border:1px solid var(--line2);background:linear-gradient(180deg,rgba(255,255,255,.02),rgba(255,255,255,.01)); border-radius:14px; overflow:hidden}
  table{border-collapse:separate;border-spacing:0;width:100%}
  thead th{position:sticky;top:0;background:rgba(15,23,42,.9);backdrop-filter:blur(4px);border-bottom:1px solid var(--line2);padding:12px 10px;text-align:left;font-weight:600;color:var(--text-soft);cursor:pointer;user-select:none}
  tbody td{border-bottom:1px solid var(--line);padding:12px 10px}
  tbody tr:nth-child(odd){background:rgba(255,255,255,.01)}
  tbody tr:hover{background:rgba(124,156,255,.06)}
  .muted{color:var(--muted)}
  .pill{display:inline-block;padding:2px 8px;border-radius:999px;font-size:12px;border:1px solid transparent}
  .ok{background:var(--ok-bg);color:var(--ok);border-color:#0e6a52}
  .warn{background:var(--warn-bg);color:var(--warn);border-color:#6a5a0e}
  .crit{background:var(--crit-bg);color:var(--crit);border-color:#6a0e0e}
  .unknown{background:var(--unk-bg);color:var(--text-soft);border-color:#3b4456}
  .labels{font-family:ui-monospace,Consolas,monospace;font-size:12px;color:var(--text-soft)}
  .legend{display:flex;gap:10px;align-items:center}
  .legend .pill{border:1px solid var(--line2)}
  .count{font-variant-numeric:tabular-nums}
  /* skeleton */
  .skeleton td{height:42px}
  .s{display:inline-block;height:12px;width:80%;border-radius:6px;background:linear-gradient(90deg,#1a2233,#232c41,#1a2233);background-size:200% 100%;animation:shine 1.2s linear infinite}
  @keyframes shine{0%{background-position:200% 0}100%{background-position:-200% 0}}
  .nowrap{white-space:nowrap}
</style>
</head>
<body>
<div class="wrap">
  <h1>XDP47 — Devices</h1>
  <p class="sub">Live inventory & status</p>

  <div class="toolbar">
    <div class="chip"><span class="live"><span class="dot"></span> live</span></div>
    <div class="chip">Auto-refresh: <b id="refint" class="nowrap">5s</b></div>
    <div class="chip">Now: <span id="now" class="nowrap"></span></div>
    <div class="chip">Total: <b id="count" class="count">0</b></div>
    <div class="search">
      <input id="q" placeholder="Filter by id, tenant, label, version, channel…">
    </div>
    <div class="legend">
      <span class="pill ok">ok</span>
      <span class="pill warn">warn</span>
      <span class="pill crit">crit</span>
      <span class="pill unknown">unknown</span>
    </div>
  </div>

  <div class="panel">
    <table id="tbl">
      <thead>
        <tr>
          <th data-k="id">ID ▾</th>
          <th data-k="tenant">Tenant</th>
          <th>Labels</th>
          <th data-k="last_seen">Last seen</th>
          <th data-k="health">Health</th>
          <th data-k="version">Version</th>
          <th data-k="channel">Channel</th>
        </tr>
      </thead>
      <tbody id="tbody" class="skeleton">
        ${SKELETON}
      </tbody>
    </table>
  </div>
</div>

<script>
  const $tbody = document.getElementById('tbody');
  const $now = document.getElementById('now');
  const $q = document.getElementById('q');
  const $count = document.getElementById('count');
  const REFRESH = 5000;

  // clock
  setInterval(() => { $now.textContent = new Date().toLocaleTimeString(); }, 1000);

  // skeleton rows (first paint)
  $tbody.innerHTML = Array.from({length:6}).map(()=>(
    '<tr class="skeleton"><td><span class="s"></span></td><td><span class="s"></span></td><td><span class="s" style="width:60%"></span></td><td><span class="s" style="width:50%"></span></td><td><span class="s" style="width:30%"></span></td><td><span class="s" style="width:30%"></span></td><td><span class="s" style="width:30%"></span></td></tr>'
  )).join('');

  let inFlight=null, cache=[], sortKey='id', sortDir= -1; // -1 desc, 1 asc

  function pill(h){ const cls=(h||'unknown').toLowerCase(); return '<span class="pill '+cls+'">'+(h||'unknown')+'</span>'; }
  function fmtLabels(labels){ if(!labels) return ''; return '<span class="labels">'+Object.entries(labels).map(([k,v])=>k+'='+v).join(' ')+'</span>'; }
  function fmtTime(s){ try{ const d=new Date(s); return d.toLocaleString(); }catch(e){ return s; } }

  function render(list){
    // filter
    const q = $q.value.trim().toLowerCase();
    const f = q ? list.filter(d => {
      const hay = (d.id+' '+d.tenant+' '+JSON.stringify(d.labels||{})+' '+(d.version||'')+' '+(d.channel||'')).toLowerCase();
      return hay.includes(q);
    }) : list;

    // sort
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
      if(inFlight) inFlight.abort();
      inFlight = new AbortController();
      const res = await fetch('/api/devices', { cache:'no-store', signal: inFlight.signal });
      if(!res.ok) throw new Error('HTTP '+res.status);
      cache = await res.json();
      render(cache);
    }catch(e){ console.error('load /api/devices failed:', e); }
  }

  // sort handlers
  document.querySelectorAll('thead th[data-k]').forEach(th=>{
    th.addEventListener('click', ()=>{
      const k = th.getAttribute('data-k');
      if(sortKey===k){ sortDir *= -1; } else { sortKey = k; sortDir = 1; }
      document.querySelectorAll('thead th[data-k]').forEach(x=>x.textContent = x.textContent.replace(/[\u25B2\u25BC]\s*$/,''));
      th.textContent = th.textContent.replace(/\s*[\u25B2\u25BC]?$/, sortDir>0?' ▲':' ▼');
      render(cache);
    });
  });

  // filter debounce
  let t; $q.addEventListener('input', ()=>{ clearTimeout(t); t=setTimeout(()=>render(cache),150); });

  load(); setInterval(load, REFRESH);
</script>
</body></html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(html))
}
