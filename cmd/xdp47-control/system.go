package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

type SystemStats struct {
	TimeUTC time.Time `json:"time_utc"`

	Host *host.InfoStat `json:"host"`
	Load *load.AvgStat  `json:"load"`
	CPU  struct {
		PercentTotal float64   `json:"percent_total"`
		PercentCore  []float64 `json:"percent_core"`
	} `json:"cpu"`
	Memory struct {
		Total uint64  `json:"total"`
		Used  uint64  `json:"used"`
		Free  uint64  `json:"free"`
		UsedP float64 `json:"used_percent"`
	} `json:"memory"`
	Disk struct {
		Path       string  `json:"path"`
		Total      uint64  `json:"total"`
		Used       uint64  `json:"used"`
		Free       uint64  `json:"free"`
		UsedP      float64 `json:"used_percent"`
		Mountpoint string  `json:"mountpoint"`
	} `json:"disk"`
	Net []net.IOCountersStat `json:"net"`
}

func apiSystem(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	st := SystemStats{TimeUTC: time.Now().UTC()}

	// host + load
	if hi, err := host.InfoWithContext(ctx); err == nil {
		st.Host = hi
	}
	if la, err := load.AvgWithContext(ctx); err == nil {
		st.Load = la
	}

	// cpu
	if p, err := cpu.PercentWithContext(ctx, 200*time.Millisecond, false); err == nil && len(p) > 0 {
		st.CPU.PercentTotal = p[0]
	}
	if pc, err := cpu.PercentWithContext(ctx, 200*time.Millisecond, true); err == nil {
		st.CPU.PercentCore = pc
	}

	// memory
	if vm, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		st.Memory.Total = vm.Total
		st.Memory.Used = vm.Used
		st.Memory.Free = vm.Free
		st.Memory.UsedP = vm.UsedPercent
	}

	// disk (root)
	if du, err := disk.UsageWithContext(ctx, "/"); err == nil {
		st.Disk.Path = du.Path
		st.Disk.Total = du.Total
		st.Disk.Used = du.Used
		st.Disk.Free = du.Free
		st.Disk.UsedP = du.UsedPercent
		st.Disk.Mountpoint = du.Path
	}

	// network
	if n, err := net.IOCountersWithContext(ctx, true); err == nil {
		st.Net = n
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	_ = json.NewEncoder(w).Encode(st)
}
