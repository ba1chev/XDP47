package main

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"sort"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

type SystemStats struct {
	TimeUTC time.Time      `json:"time_utc"`
	Host    *host.InfoStat `json:"host"`
	Load    *load.AvgStat  `json:"load"`

	CPU struct {
		PercentTotal float64   `json:"percent_total"`
		PercentCore  []float64 `json:"percent_core"`
		MHzAvg       float64   `json:"mhz_avg"`
		MHzPerCore   []float64 `json:"mhz_per_core"`
	} `json:"cpu"`

	Memory struct {
		Total     uint64  `json:"total"`
		Used      uint64  `json:"used"`
		Free      uint64  `json:"free"`
		UsedP     float64 `json:"used_percent"`
		SwapTotal uint64  `json:"swap_total"`
		SwapUsed  uint64  `json:"swap_used"`
		SwapP     float64 `json:"swap_percent"`
	} `json:"memory"`

	Disk struct {
		Path       string  `json:"path"`
		Total      uint64  `json:"total"`
		Used       uint64  `json:"used"`
		Free       uint64  `json:"free"`
		UsedP      float64 `json:"used_percent"`
		Mountpoint string  `json:"mountpoint"`
	} `json:"disk"`

	Filesystems []FsUsage `json:"filesystems"`

	DiskIORates []DiskRate `json:"disk_io"`

	NetRates []NetRate `json:"net_rates"`

	Net []net.IOCountersStat `json:"net"`

	TopProcs []TopProc `json:"top_procs"`
}

type FsUsage struct {
	Mount string  `json:"mount"`
	Fs    string  `json:"fs"`
	Total uint64  `json:"total"`
	Used  uint64  `json:"used"`
	UsedP float64 `json:"used_percent"`
}

type DiskRate struct {
	Name      string  `json:"name"`
	ReadBps   float64 `json:"read_bps"`
	WriteBps  float64 `json:"write_bps"`
	ReadIOPS  float64 `json:"read_iops"`
	WriteIOPS float64 `json:"write_iops"`
	UtilPct   float64 `json:"util_pct"`
}

type NetRate struct {
	Name  string  `json:"name"`
	RxBps float64 `json:"rx_bps"`
	TxBps float64 `json:"tx_bps"`
	RxPps float64 `json:"rx_pps"`
	TxPps float64 `json:"tx_pps"`
}

type TopProc struct {
	PID  int32   `json:"pid"`
	Name string  `json:"name"`
	CPU  float64 `json:"cpu_percent"`
	Mem  float64 `json:"mem_percent"`
}

type prevSample struct {
	ts   time.Time
	net  map[string]net.IOCountersStat
	disk map[string]disk.IOCountersStat
}

var last prevSample

func diskUtilPercent(cur, pv disk.IOCountersStat, dt float64) float64 {
	if dt <= 0 {
		return 0
	}
	var deltaMS float64

	if cur.IoTime > 0 && cur.IoTime >= pv.IoTime {
		deltaMS = float64(cur.IoTime - pv.IoTime)
	} else if cur.WeightedIO > 0 && cur.WeightedIO >= pv.WeightedIO {
		deltaMS = float64(cur.WeightedIO - pv.WeightedIO)
	} else {
		if cur.ReadTime >= pv.ReadTime || cur.WriteTime >= pv.WriteTime {
			deltaMS = float64((cur.ReadTime - pv.ReadTime) + (cur.WriteTime - pv.WriteTime))
		}
	}

	util := (deltaMS / (dt * 1000.0)) * 100.0
	if util < 0 {
		util = 0
	}
	if util > 100 {
		util = 100
	}
	return util
}

func apiSystem(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 1200*time.Millisecond)
	defer cancel()

	now := time.Now()
	st := SystemStats{TimeUTC: now.UTC()}

	if hi, err := host.InfoWithContext(ctx); err == nil {
		st.Host = hi
	}
	if la, err := load.AvgWithContext(ctx); err == nil {
		st.Load = la
	}

	if p, err := cpu.PercentWithContext(ctx, 200*time.Millisecond, false); err == nil && len(p) > 0 {
		st.CPU.PercentTotal = p[0]
	}
	if pc, err := cpu.PercentWithContext(ctx, 0, true); err == nil {
		st.CPU.PercentCore = pc
	}

	if infos, err := cpu.InfoWithContext(ctx); err == nil && len(infos) > 0 {
		mhz := make([]float64, 0, len(infos))
		var sum float64
		for _, inf := range infos {
			mhz = append(mhz, inf.Mhz)
			sum += inf.Mhz
		}
		st.CPU.MHzPerCore = mhz
		if len(mhz) > 0 {
			st.CPU.MHzAvg = sum / float64(len(mhz))
		}
	}

	if vm, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		st.Memory.Total = vm.Total
		st.Memory.Used = vm.Used
		st.Memory.Free = vm.Free
		st.Memory.UsedP = vm.UsedPercent
	}
	if sm, err := mem.SwapMemoryWithContext(ctx); err == nil {
		st.Memory.SwapTotal = sm.Total
		st.Memory.SwapUsed = sm.Used
		if sm.Total > 0 {
			st.Memory.SwapP = (float64(sm.Used) / float64(sm.Total)) * 100
		}
	}

	if du, err := disk.UsageWithContext(ctx, "/"); err == nil {
		st.Disk.Path = du.Path
		st.Disk.Total = du.Total
		st.Disk.Used = du.Used
		st.Disk.Free = du.Free
		st.Disk.UsedP = du.UsedPercent
		st.Disk.Mountpoint = du.Path
	}

	if parts, err := disk.PartitionsWithContext(ctx, true); err == nil {
		fses := make([]FsUsage, 0, len(parts))
		for _, p := range parts {

			if u, err := disk.UsageWithContext(ctx, p.Mountpoint); err == nil && u.Total > 0 {
				fses = append(fses, FsUsage{
					Mount: p.Mountpoint,
					Fs:    p.Fstype,
					Total: u.Total,
					Used:  u.Used,
					UsedP: u.UsedPercent,
				})
			}
		}

		sort.Slice(fses, func(i, j int) bool { return fses[i].Mount < fses[j].Mount })
		st.Filesystems = fses
	}

	var nowNet []net.IOCountersStat
	if n, err := net.IOCountersWithContext(ctx, true); err == nil {
		nowNet = n
		st.Net = n
	}
	nowDisk, _ := disk.IOCountersWithContext(ctx)

	dt := 1.0
	if !last.ts.IsZero() {
		dt = now.Sub(last.ts).Seconds()
		if dt <= 0 {
			dt = 1.0
		}
	}

	if len(nowNet) > 0 {
		prevMap := last.net
		st.NetRates = make([]NetRate, 0, len(nowNet))
		for _, cur := range nowNet {
			var rxBps, txBps, rxPps, txPps float64
			if prevMap != nil {
				if pv, ok := prevMap[cur.Name]; ok {
					rxBps = float64(cur.BytesRecv-pv.BytesRecv) / dt
					txBps = float64(cur.BytesSent-pv.BytesSent) / dt
					rxPps = float64(cur.PacketsRecv-pv.PacketsRecv) / dt
					txPps = float64(cur.PacketsSent-pv.PacketsSent) / dt
				}
			}
			st.NetRates = append(st.NetRates, NetRate{
				Name:  cur.Name,
				RxBps: safePos(rxBps),
				TxBps: safePos(txBps),
				RxPps: safePos(rxPps),
				TxPps: safePos(txPps),
			})
		}
		sort.Slice(st.NetRates, func(i, j int) bool { return st.NetRates[i].Name < st.NetRates[j].Name })
	}

	if len(nowDisk) > 0 {
		prevMap := last.disk
		st.DiskIORates = make([]DiskRate, 0, len(nowDisk))
		for name, cur := range nowDisk {
			var rbps, wbps, riops, wiops, util float64
			if prevMap != nil {
				if pv, ok := prevMap[name]; ok {
					rbps = float64(cur.ReadBytes-pv.ReadBytes) / dt
					wbps = float64(cur.WriteBytes-pv.WriteBytes) / dt
					riops = float64(cur.ReadCount-pv.ReadCount) / dt
					wiops = float64(cur.WriteCount-pv.WriteCount) / dt
					util = diskUtilPercent(cur, pv, dt)
				}
			}
			st.DiskIORates = append(st.DiskIORates, DiskRate{
				Name:      name,
				ReadBps:   safePos(rbps),
				WriteBps:  safePos(wbps),
				ReadIOPS:  safePos(riops),
				WriteIOPS: safePos(wiops),
				UtilPct:   clamp(util, 0, 100),
			})
		}
		sort.Slice(st.DiskIORates, func(i, j int) bool { return st.DiskIORates[i].Name < st.DiskIORates[j].Name })
	}

	const topN = 6
	if procs, err := process.ProcessesWithContext(ctx); err == nil {
		type row struct {
			P *process.Process
			C float64
			M float64
		}
		rows := make([]row, 0, len(procs))

		deadline, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
		defer cancel()
		for _, p := range procs {
			cpuP, _ := p.CPUPercentWithContext(deadline)
			if cpuP <= 0 {
				continue
			}
			memP, _ := p.MemoryPercentWithContext(deadline)
			rows = append(rows, row{P: p, C: cpuP, M: float64(memP)})
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].C > rows[j].C })
		if len(rows) > topN {
			rows = rows[:topN]
		}
		out := make([]TopProc, 0, len(rows))
		for _, r := range rows {
			name, _ := r.P.NameWithContext(ctx)
			out = append(out, TopProc{
				PID:  r.P.Pid,
				Name: name,
				CPU:  r.C,
				Mem:  r.M,
			})
		}
		st.TopProcs = out
	}

	last = prevSample{
		ts:   now,
		net:  toNetMap(st.Net),
		disk: nowDisk,
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	_ = json.NewEncoder(w).Encode(st)
}

func toNetMap(arr []net.IOCountersStat) map[string]net.IOCountersStat {
	m := make(map[string]net.IOCountersStat, len(arr))
	for _, x := range arr {
		m[x.Name] = x
	}
	return m
}

func safePos(x float64) float64 {
	if x < 0 || math.IsNaN(x) || math.IsInf(x, 0) {
		return 0
	}
	return x
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
