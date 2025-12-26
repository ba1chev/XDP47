import { attachParticles } from './particles.js';

export function initSystemPage() {
  attachParticles();
  const $now = document.getElementById('now');
  setInterval(()=>{$now.textContent = new Date().toUTCString();},1000);

  function humanBytes(n){
    const u=['B','KB','MB','GB','TB','PB']; let i=0, x=Number(n);
    while(x>=1024 && i<u.length-1){ x/=1024; i++; }
    return x.toFixed(x<10?2:1)+' '+u[i];
  }
  function pct(p){ return (p||0).toFixed(1)+'%'; }
  function setBar(el, p){ el.style.width = Math.max(0, Math.min(100, p||0)) + '%'; }
  function Q(id){ return document.getElementById(id); }
  function fmtMhz(arr){ return arr && arr.length ? arr.map((v,i)=>`CPU${i}: ${v.toFixed(0)} MHz`).join(' | ') : ''; }
  function round1(x){ return (x||0).toFixed(1); }

  function render(s){
    // CPU
    Q('cpuTotal').textContent = `Total — ${round1(s.cpu.percent_total)}%`;
    setBar(Q('cpuTotalBar'), s.cpu.percent_total);
    Q('cpuPerCore').textContent = (s.cpu.percent_core||[]).map((v,i)=>`CPU${i}: ${round1(v)}%`).join(' | ');
    Q('cpuMhz').textContent = `Avg: ${round1(s.cpu.mhz_avg)} MHz  ·  ${fmtMhz(s.cpu.mhz_per_core)}`;
    Q('load').textContent = s.load ? `Load: ${s.load.load1.toFixed(2)} ${s.load.load5.toFixed(2)} ${s.load.load15.toFixed(2)}` : '';

    // Memory
    const memP = s.memory.used_percent||0;
    Q('memUsed').textContent = `Used — ${round1(memP)}%`;
    setBar(Q('memBar'), memP);
    Q('memTotal').textContent = `Total ${humanBytes(s.memory.total)}  ·  Used ${humanBytes(s.memory.used)}  ·  Free ${humanBytes(s.memory.free)}`;
    Q('swap').textContent = `Swap  Used ${humanBytes(s.memory.swap_used)} / ${humanBytes(s.memory.swap_total)}  (${round1(s.memory.swap_percent||0)}%)`;

    // Disk root
    Q('diskUsed').textContent = `Used — ${round1(s.disk.used_percent)}%`;
    setBar(Q('diskBar'), s.disk.used_percent||0);
    Q('diskTotal').textContent = `Total ${humanBytes(s.disk.total)}  ·  Used ${humanBytes(s.disk.used)}  ·  Free ${humanBytes(s.disk.free)}`;

    // Host
    const h=s.host||{};
    const up = h.uptime ? `${Math.floor(h.uptime/3600)}h ${(Math.floor(h.uptime/60)%60)}m` : '';
    Q('hostInfo').textContent =
      `Hostname  ${h.hostname||''}\nUptime    ${up}\nPlatform  ${h.platform||''} ${h.platform_version||''}\nKernel    ${h.kernel_version||''} / ${h.kernel_arch||h.kernel_architecture||''}`;

    // Net rates
    const nbody = document.querySelector('#tblNet tbody');
    nbody.innerHTML = (s.net_rates||[]).map(x =>
      `<tr><td class="mono">${x.name}</td>
        <td class="right mono">${humanBytes(x.rx_bps)}/s</td>
        <td class="right mono">${humanBytes(x.tx_bps)}/s</td>
        <td class="right mono">${round1(x.rx_pps)}</td>
        <td class="right mono">${round1(x.tx_pps)}</td></tr>`
    ).join('') || `<tr><td class="muted" colspan="5">No interfaces</td></tr>`;

    // Disk I/O
    const dbody = document.querySelector('#tblDisk tbody');
    dbody.innerHTML = (s.disk_io||[]).map(x =>
      `<tr><td class="mono">${x.name}</td>
        <td class="right mono">${humanBytes(x.read_bps)}/s</td>
        <td class="right mono">${humanBytes(x.write_bps)}/s</td>
        <td class="right mono">${round1(x.read_iops)}</td>
        <td class="right mono">${round1(x.write_iops)}</td>
        <td class="right mono">${round1(x.util_pct)}</td></tr>`
    ).join('') || `<tr><td class="muted" colspan="6">No devices</td></tr>`;

    // Filesystems
    const fsBody = document.querySelector('#tblFs tbody');
    fsBody.innerHTML = (s.filesystems||[]).map(f =>
      `<tr><td class="mono">${f.mount}</td><td class="mono">${f.fs}</td>
        <td class="right mono">${round1(f.used_percent)}</td>
        <td class="right mono">${humanBytes(f.used)}</td>
        <td class="right mono">${humanBytes(f.total)}</td></tr>`
    ).join('') || `<tr><td class="muted" colspan="5">No filesystems</td></tr>`;

    // Top procs
    const pBody = document.querySelector('#tblProcs tbody');
    pBody.innerHTML = (s.top_procs||[]).map(p =>
      `<tr><td class="mono">${p.pid}</td><td class="mono">${p.name}</td>
        <td class="right mono">${round1(p.cpu_percent)}</td>
        <td class="right mono">${round1(p.mem_percent)}</td></tr>`
    ).join('') || `<tr><td class="muted" colspan="4">No data</td></tr>`;
  }

  async function tick(){
    try{
      const res = await fetch('/api/system', {cache:'no-store'});
      const s = await res.json();
      render(s);
    }catch(e){
      console.error(e);
    }
  }

  tick();
  setInterval(tick, 2000);
}
