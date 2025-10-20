package main

import "time"

type Device struct {
	ID       string            `json:"id"`
	Tenant   string            `json:"tenant"`
	Labels   map[string]string `json:"labels"`
	LastSeen time.Time         `json:"last_seen"`
	Health   string            `json:"health"`
	Location string            `json:"location"`
	Version  string            `json:"version"`
	Channel  string            `json:"channel"`
}

type rolloutReq struct {
	Tenant   string            `json:"tenant"`
	Artifact string            `json:"artifact"`
	Channel  string            `json:"channel"`
	Selector map[string]string `json:"selector"`
	Waves    int               `json:"waves"`
}

type jlog map[string]any
