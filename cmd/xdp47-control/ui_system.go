package main

import (
	"net/http"
)

func uiSystem(w http.ResponseWriter, r *http.Request) {
	html := `<!doctype html><html><head><meta charset="utf-8">
<title>XDP47 — System</title>
<style>
body{font-family:system-ui;margin:24px;background:#0b0e14;color:#e6e6e6}
h1{margin:0 0 12px}
.grid{display:grid;grid-template-columns:repeat(2,minmax(260px,1fr));gap:12px}
.card{border:1px solid #334155;border-radius:10px;padding:12px;background:#0f172a}
.kv{display:grid;grid-template-columns:140px 1fr;row-gap:6px}
.bar{height:10px;background:#1f2937;border-radius:6px;overflow:hidden}
.fill{height:100%;background:#22c55e;width:0%}
.mono{font-family:ui-monospace,Consolas,monospace}
.small{font-size:12px;color:#9aa0a6}
a.btn{display:inline-block;background:#1f6feb;color:#fff;padding:6px 10px;border-radius:8px;text-decoration:none}
</style></head><body>
<div style="display:flex;justify-content:space-between;align-items:center">
  <h1>System</h1>
  <div style="display:flex;gap:8px">
    <a class="btn" href="/ui/devices">Devices</a>
    <a class="btn" href="/ui/rollouts">Rollouts</a>
  </div>
</div>
<div class="small">Auto-refresh: 2s &middot; UTC: <span id="now"></span></div>

<div class="grid" style="margin-top:12px">
  <div class="card">
    <b>CPU</b>
    <div class="kv mono" style="margin-top:8px">
      <div>Total</div><div><div class="bar"><div id="cpuTot" class="fill"></div></div> <span id="cpuTotTxt"></span></div>
      <div>Per core</div><div id="perCore" class="small"></div>
      <div>Load</div><div id="load" class="small"></div>
    </div>
  </div>

  <div class="card">
    <b>Memory</b>
    <div class="kv mono" style="margin-top:8px">
      <div>Used</div><div><div class="bar"><div id="memFill" class="fill"></div></div> <span id="memTxt"></span></div>
      <div>Total</div><div id="memTotal" class="small"></div>
    </div>
  </div>

  <div class="card">
    <b>Disk (/)</b>
    <div class="kv mono" style="margin-top:8px">
      <div>Used</div><div><div class="bar"><div id="dskFill" class="fill"></div></div> <span id="dskTxt"></span></div>
      <div>Total</div><div id="dskTotal" class="small"></div>
    </div>
  </div>

  <div class="card">
    <b>Host</b>
    <div class="kv mono small" style="margin-top:8px">
      <div>Hostname</div><div id="hn"></div>
      <div>Uptime</div><div id="up"></div>
      <div>Platform</div><div id="plat"></div>
      <div>Kernel</div><div id="kern"></div>
    </div>
  </div>

  <div class="card" style="grid-column:1/-1">
    <b>Network (per iface)</b>
    <div id="net" class="mono small" style="margin-top:8px"></div>
  </div>
</div>

<script>
const $ = s=>document.querySelector(s);
function fmtBytes(n){ if(!n&&n!==0) return ''; const u=['B','KB','MB','GB','TB']; let i=0; while(n>=1024&&i<u.length-1){n/=1024;i++;} return n.toFixed(1)+' '+u[i]; }
function setBar(id,p,txt){ const el=$(id); el.style.width=Math.max(0,Math.min(100,p)).toFixed(0)+'%'; if(txt) $(txt).textContent=p.toFixed(1)+'%'; }

async function load(){
  try{
    const r = await fetch('/api/system',{cache:'no-store'});
    const d = await r.json();
    $('#now').textContent = new Date(d.time_utc).toLocaleString();

    setBar('#cpuTot', d.cpu.percent_total, '#cpuTotTxt');
    $('#perCore').textContent = (d.cpu.percent_core||[]).map((v,i)=>'CPU'+i+': '+v.toFixed(1)+'%').join('  |  ');
    $('#load').textContent = d.load ? ('1m '+d.load.load1.toFixed(2)+'  5m '+d.load.load5.toFixed(2)+'  15m '+d.load.load15.toFixed(2)) : '';

    setBar('#memFill', d.memory.used_percent, '#memTxt');
    $('#memTotal').textContent = fmtBytes(d.memory.total);

    setBar('#dskFill', d.disk.used_percent, '#dskTxt');
    $('#dskTotal').textContent = fmtBytes(d.disk.total);

    if(d.host){
      $('#hn').textContent = d.host.hostname || '';
      const up = (d.host.uptime||0); // seconds
      const hrs = Math.floor(up/3600), mins = Math.floor((up%3600)/60);
      $('#up').textContent = hrs+'h '+mins+'m';
      $('#plat').textContent = (d.host.platform||'')+' '+(d.host.platformVersion||'');
      $('#kern').textContent = (d.host.kernelVersion||'')+' / '+(d.host.kernelArch||'');
    }

    $('#net').innerHTML = (d.net||[]).map(n => 
      n.name+': RX '+fmtBytes(n.bytesRecv)+' / TX '+fmtBytes(n.bytesSent)
    ).join('<br>');
  }catch(e){ console.error(e); }
}
load(); setInterval(load, 2000);
</script>
</body></html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(html))
}
