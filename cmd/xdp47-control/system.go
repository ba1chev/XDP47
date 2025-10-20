package main

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

//
// ---------- Типове за отговора ----------
//

type ProcLite struct {
	PID  int32   `json:"pid"`
	Name string  `json:"name"`
	CPU  float64 `json:"cpu_percent"`
	MemP float64 `json:"mem_percent"`
}

type NetRate struct {
	Name  string  `json:"name"`
	RXBps float64 `json:"rx_bytes_per_sec"`
	TXBps float64 `json:"tx_bytes_per_sec"`
	RXPps float64 `json:"rx_pkts_per_sec"`
	TXPps float64 `json:"tx_pkts_per_sec"`
}

type DiskRate struct {
	Name       string  `json:"name"`
	ReadBps    float64 `json:"read_bytes_per_sec"`
	WriteBps   float64 `json:"write_bytes_per_sec"`
	ReadOpsPs  float64 `json:"read_ops_per_sec"`
	WriteOpsPs float64 `json:"write_ops_per_sec"`
}

type SystemStats struct {
	TimeUTC time.Time `json:"time_utc"`

	Host *host.InfoStat `json:"host"`
	Load *load.AvgStat  `json:"load"`

	CPU struct {
		PercentTotal float64   `json:"percent_total"`
		PercentCore  []float64 `json:"percent_core"`
	} `json:"cpu"`

	Memory struct {
		Total    uint64  `json:"total"`
		Used     uint64  `json:"used"`
		Free     uint64  `json:"free"`
		UsedP    float64 `json:"used_percent"`
		SwapUsed uint64  `json:"swap_used"`
		SwapTot  uint64  `json:"swap_total"`
	} `json:"memory"`

	Disk struct {
		Path       string  `json:"path"`
		Total      uint64  `json:"total"`
		Used       uint64  `json:"used"`
		Free       uint64  `json:"free"`
		UsedP      float64 `json:"used_percent"`
		Mountpoint string  `json:"mountpoint"`
	} `json:"disk"`

	// моментни ниско-ниво броячи (както преди)
	Net []net.IOCountersStat `json:"net"`

	// ново: изчислени rate-ове спрямо предишна проба
	NetRates  []NetRate  `json:"net_rates"`
	DiskRates []DiskRate `json:"disk_rates"`

	// ново: процеси
	ProcsTotal int        `json:"procs_total"`
	TopProcs   []ProcLite `json:"top_procs"`
}

//
// ---------- Състояние за диференциали (rates) ----------
//

var (
	prevMu     sync.Mutex
	prevSample struct {
		At   time.Time
		Net  map[string]net.IOCountersStat
		Disk map[string]disk.IOCountersStat
	}
)

//
// ---------- HTTP Handler: GET /api/system ----------
//

func apiSystem(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	st := SystemStats{TimeUTC: time.Now().UTC()}

	// host + load
	if hi, err := host.InfoWithContext(ctx); err == nil {
		st.Host = hi
	}
	if la, err := load.AvgWithContext(ctx); err == nil {
		st.Load = la // UI-то ти вече го ползва (Load1, Load5, Load15)
	}

	// cpu
	if p, err := cpu.PercentWithContext(ctx, 200*time.Millisecond, false); err == nil && len(p) > 0 {
		st.CPU.PercentTotal = p[0]
	}
	if pc, err := cpu.PercentWithContext(ctx, 200*time.Millisecond, true); err == nil {
		st.CPU.PercentCore = pc
	}

	// memory + swap
	if vm, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		st.Memory.Total = vm.Total
		st.Memory.Used = vm.Used
		st.Memory.Free = vm.Free
		st.Memory.UsedP = vm.UsedPercent
	}
	if sm, err := mem.SwapMemoryWithContext(ctx); err == nil {
		st.Memory.SwapUsed = sm.Used
		st.Memory.SwapTot = sm.Total
	}

	// disk (usage за /)
	if du, err := disk.UsageWithContext(ctx, "/"); err == nil {
		st.Disk.Path = du.Path
		st.Disk.Total = du.Total
		st.Disk.Used = du.Used
		st.Disk.Free = du.Free
		st.Disk.UsedP = du.UsedPercent
		st.Disk.Mountpoint = du.Path
	}

	// network – моментни броячи
	var curNet []net.IOCountersStat
	if n, err := net.IOCountersWithContext(ctx, true); err == nil {
		curNet = n
		st.Net = n
	}

	// disk IO – моментни броячи (за rates)
	var curDisk map[string]disk.IOCountersStat
	if d, err := disk.IOCountersWithContext(ctx); err == nil {
		curDisk = d
	}

	// изчисли rates според предишната проба (ако има)
	prevMu.Lock()
	{
		now := time.Now()
		dt := now.Sub(prevSample.At).Seconds()
		if dt <= 0 {
			dt = 1
		}

		// Net rates
		if curNet != nil {
			st.NetRates = make([]NetRate, 0, len(curNet))
			for _, n := range curNet {
				var r NetRate
				r.Name = n.Name
				if p, ok := prevSample.Net[n.Name]; ok && !prevSample.At.IsZero() {
					r.RXBps = float64(n.BytesRecv-p.BytesRecv) / dt
					r.TXBps = float64(n.BytesSent-p.BytesSent) / dt
					r.RXPps = float64(n.PacketsRecv-p.PacketsRecv) / dt
					r.TXPps = float64(n.PacketsSent-p.PacketsSent) / dt
				}
				st.NetRates = append(st.NetRates, r)
			}
		}

		// Disk rates
		if curDisk != nil {
			st.DiskRates = st.DiskRates[:0]
			for name, d := range curDisk {
				var r DiskRate
				r.Name = name
				if p, ok := prevSample.Disk[name]; ok && !prevSample.At.IsZero() {
					r.ReadBps = float64(d.ReadBytes-p.ReadBytes) / dt
					r.WriteBps = float64(d.WriteBytes-p.WriteBytes) / dt
					r.ReadOpsPs = float64(d.ReadCount-p.ReadCount) / dt
					r.WriteOpsPs = float64(d.WriteCount-p.WriteCount) / dt
				}
				st.DiskRates = append(st.DiskRates, r)
			}
		}

		// запази текущата проба
		if prevSample.Net == nil {
			prevSample.Net = map[string]net.IOCountersStat{}
		}
		for _, n := range curNet {
			prevSample.Net[n.Name] = n
		}
		if prevSample.Disk == nil {
			prevSample.Disk = map[string]disk.IOCountersStat{}
		}
		for k, v := range curDisk {
			prevSample.Disk[k] = v
		}
		prevSample.At = now
	}
	prevMu.Unlock()

	// processes (top N)
	if procs, err := process.ProcessesWithContext(ctx); err == nil {
		st.ProcsTotal = len(procs)

		type pair struct {
			P   *process.Process
			CPU float64
			Mem float32
		}

		ps := make([]pair, 0, len(procs))
		for _, p := range procs {
			c, _ := p.CPUPercentWithContext(ctx) // при първо извикване може да върне 0
			m, _ := p.MemoryPercentWithContext(ctx)
			ps = append(ps, pair{P: p, CPU: c, Mem: m})
		}
		sort.Slice(ps, func(i, j int) bool { return ps[i].CPU > ps[j].CPU })

		top := 8
		if len(ps) < top {
			top = len(ps)
		}
		st.TopProcs = make([]ProcLite, 0, top)
		for _, it := range ps[:top] {
			name, _ := it.P.NameWithContext(ctx)
			st.TopProcs = append(st.TopProcs, ProcLite{
				PID: it.P.Pid, Name: name, CPU: it.CPU, MemP: float64(it.Mem),
			})
		}
	}

	// headers (no-cache за живо усещане в UI)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	_ = json.NewEncoder(w).Encode(st)
}
