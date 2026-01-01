package agent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"time"
)

// Agent orchestrates claim and heartbeat loops.
type Agent struct {
	cfg    Config
	state  StateStore
	client ControlClient
	clock  Clock
	rng    *rand.Rand

	appliedVersion string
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
		id, err := a.claimWithRetry(ctx)
		if err != nil {
			return err
		}
		deviceID = id
	}

	if v, err := a.state.LoadAppliedVersion(); err == nil {
		a.appliedVersion = v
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
				CPU:  5 + a.rng.Float64()*30,   // fallback: #nosec G404
				MEM:  50 + a.rng.Float64()*100, // fallback: #nosec G404
				Stat: "ok",
				Tags: map[string]interface{}{"agent": "xdp47"},
			}
			if a.cfg.MetricsURL != "" {
				if cpu, mem, st, err := a.client.GetAppMetrics(ctx, a.cfg.MetricsURL); err == nil {
					hb.CPU = cpu
					hb.MEM = mem
					if st != "" {
						hb.Stat = st
					}
				}
			}
			if err := a.client.Heartbeat(ctx, deviceID, hb); err != nil {
				log.Printf("heartbeat error: %v", err)
			}
			if err := a.applyIfNeeded(ctx, deviceID); err != nil {
				log.Printf("apply check error: %v", err)
			}
		}
	}
}

func (a *Agent) claimWithRetry(ctx context.Context) (string, error) {
	backoff := 3 * time.Second
	for {
		id, err := a.client.Claim(ctx, a.cfg.Tenant, a.cfg.Labels)
		if err == nil {
			_ = a.state.Save(id)
			log.Printf("claimed device_id=%s", id)
			return id, nil
		}
		log.Printf("claim error (will retry): %v", err)
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(backoff):
		}
		if backoff < 30*time.Second {
			backoff *= 2
			if backoff > 30*time.Second {
				backoff = 30 * time.Second
			}
		}
	}
}

func (a *Agent) applyIfNeeded(ctx context.Context, deviceID string) error {
	dev, err := a.client.GetDevice(ctx, deviceID)
	if err != nil {
		return err
	}
	if dev.Version == "" || dev.Version == a.appliedVersion {
		return nil
	}
	art, err := a.client.GetArtifact(ctx, dev.Version)
	if err != nil {
		return err
	}
	data, err := a.client.Download(ctx, art.URI)
	if err != nil {
		return err
	}
	if art.SHA256 != "" {
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != art.SHA256 {
			return fmt.Errorf("sha mismatch for %s", art.ID)
		}
	}
	if err := a.writeApplied(art.ID, data); err != nil {
		return err
	}
	a.appliedVersion = art.ID
	_ = a.state.SaveAppliedVersion(art.ID)
	log.Printf("applied artifact %s (channel=%s)", art.ID, dev.Channel)
	return nil
}

func (a *Agent) writeApplied(id string, data []byte) error {
	if a.cfg.StateDir == "" {
		return nil
	}
	if err := os.MkdirAll(a.cfg.StateDir, 0o750); err != nil {
		return err
	}
	path := filepath.Join(a.cfg.StateDir, "applied_"+id)
	return os.WriteFile(path, data, 0o600)
}
