package main

import (
	"context"
	"log"
	"math/rand"
	"time"

	"github.com/example/xdp47/internal/agent"
)

func main() {
	cfg := agent.FromEnv()
	state := agent.NewFileStateStore(cfg.StateDir)
	client := agent.NewHTTPClient(cfg.ControlURL, cfg.Token)
	clock := agent.RealClock{}
	rng := rand.New(rand.NewSource(time.Now().UnixNano())) // #nosec G404

	ag := agent.New(cfg, state, client, clock, rng)

	if err := ag.Run(context.Background()); err != nil {
		log.Fatalf("agent stopped: %v", err)
	}
}
