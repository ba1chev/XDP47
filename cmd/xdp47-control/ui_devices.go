package main

import "net/http"

func uiDevices(w http.ResponseWriter, r *http.Request) {
	html := `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>XDP47 Devices</title>
  <style>
    body{font-family:system-ui,-apple-system,Segoe UI,Roboto,Ubuntu,Helvetica,Arial,sans-serif;margin:24px;background:#0b0e14;color:#e6e6e6}
    h1{font-weight:600;margin:0 0 12px}
    .muted{color:#9aa0a6}
    table{border-collapse:collapse;width:100%;margin-top:12px}
    th,td{border-bottom:1px solid #2a2f3a;padding:10px 8px;text-align:left}
    th{font-weight:600;color:#cbd5e1}
    .pill{display:inline-block;padding:2px 8px;border-radius:999px;font-size:12px}
    .ok{background:#063f30;color:#7ef0c1}
    .warn{background:#3f2e06;color:#f8d27e}
    .crit{background:#3f0606;color:#f08c7e}
    .unknown{background:#2a2f3a;color:#cbd5e1}
    .labels{font-family:ui-monospace,Consolas,monospace;font-size:12px;color:#cbd5e1}
    .toolbar{display:flex;gap:12px;align-items:center;margin-top:8px}
    .chip{border:1px solid #2a2f3a;border-radius:8px;padding:6px 10px}
  </style>
</head>
<body>
  <h1>XDP47 — Devices</h1>
  <div class="toolbar">
    <div class="chip muted">Auto-refresh: <span id="refint">5s</span></div>
    <div class="chip muted">Now: <span id="now"></span></div>
  </div>
  <table>
    <thead>
      <tr>
        <th>ID</th>
        <th>Tenant</th>
        <th>Labels</th>
        <th>Last seen</th>
        <th>Health</th>
        <th>Version</th>
        <th>Channel</th>
      </tr>
    </thead>
    <tbody id="tbody"></tbody>
  </table>
<script>
  const $tbody = document.getElementById('tbody');
  const $now = document.getElementById('now');
  const REFRESH = 5000; // можеш да намалиш на 2000 за по-живо

  // тикър за часовника – независим от fetch-а
  setInterval(() => {
    $now.textContent = new Date().toLocaleTimeString();
  }, 1000);

  let inFlight = null;

  async function load(){
    try{
      if (inFlight) { inFlight.abort(); }
      inFlight = new AbortController();

      const res = await fetch('/api/devices', { cache: 'no-store', signal: inFlight.signal });
      if(!res.ok){ throw new Error('HTTP '+res.status); }
      const arr = await res.json();

      $tbody.innerHTML = arr.map(d => (
        '<tr>'+
          '<td>'+d.id+'</td>'+
          '<td>'+d.tenant+'</td>'+
          '<td>'+fmtLabels(d.labels)+'</td>'+
          '<td>'+fmtTime(d.last_seen)+'</td>'+
          '<td>'+pill(d.health||d.status)+'</td>'+
          '<td>'+(d.version||'')+'</td>'+
          '<td>'+(d.channel||'')+'</td>'+
        '</tr>'
      )).join('');
    }catch(e){
      console.error('load /api/devices failed:', e);
    }
  }

  function pill(h){
    const cls = (h||'unknown').toLowerCase();
    return '<span class="pill '+cls+'">'+(h||'unknown')+'</span>';
  }
  function fmtLabels(labels){
    if(!labels) return '';
    return '<span class="labels">'+Object.entries(labels).map(([k,v])=>k+'='+v).join(' ')+'</span>';
  }
  function fmtTime(s){
    try{ const d = new Date(s); return d.toLocaleString(); }catch(e){ return s; }
  }

  load();
  setInterval(load, REFRESH);
</script>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(html))
}
