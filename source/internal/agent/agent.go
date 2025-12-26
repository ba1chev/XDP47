package agent

import (
	"context"
	"log"
	"math/rand"
	"time"
)

// Agent orchestrates claim and heartbeat loops.
type Agent struct {
	cfg    Config
	state  StateStore
	client ControlClient
	clock  Clock
	rng    *rand.Rand
}

func New(cfg Config, state StateStore, client ControlClient, clock Clock, rng *rand.Rand) *Agent {
	return &Agent{cfg: cfg, state: state, client: client, clock: clock, rng: rng}
}

func (a *Agent) Run(ctx context.Context) error {
	deviceID := a.cfg.DeviceID
	if deviceID == "" {
		if cached, err := a.state.Load(); err == nil && cached != "" {
			deviceID = cached
			log.Printf("using cached device_id=%s", deviceID)
		}
	}
	if deviceID == "" {
		id, err := a.client.Claim(ctx, a.cfg.Tenant, a.cfg.Labels)
		if err != nil {
			return err
		}
		deviceID = id
		_ = a.state.Save(deviceID)
		log.Printf("claimed device_id=%s", deviceID)
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			hb := HeartbeatPayload{
				TS:   a.clock.Now().Format(time.RFC3339Nano),
				CPU:  5 + a.rng.Float64()*30,   // #nosec G404
				MEM:  50 + a.rng.Float64()*100, // #nosec G404
				Stat: "ok",
				Tags: map[string]interface{}{"agent": "xdp47"},
			}
			if err := a.client.Heartbeat(ctx, deviceID, hb); err != nil {
				log.Printf("heartbeat error: %v", err)
			}
		}
	}
}
