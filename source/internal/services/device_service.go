package services

import (
	"context"
	"encoding/json"

	domain "github.com/example/xdp47/internal/domain"
)

type DeviceService struct {
	Repo   domain.DeviceRepo
	Clock  domain.Clock
	IDGen  domain.IDGenerator
	Logger domain.Logger
}

func NewDeviceService(repo domain.DeviceRepo, clk domain.Clock, ids domain.IDGenerator, log domain.Logger) *DeviceService {
	return &DeviceService{Repo: repo, Clock: clk, IDGen: ids, Logger: log}
}

func (s *DeviceService) List(ctx context.Context) ([]domain.Device, error) {
	return s.Repo.ListDevices(ctx)
}

func (s *DeviceService) Claim(ctx context.Context, in domain.ClaimInput) (domain.Device, error) {
	id := in.Location
	if id == "" {
		id = s.IDGen.NewID("dev")
	}
	labels := map[string]string{}
	for k, v := range in.Labels {
		labels[k] = jsonValueToString(v)
	}
	now := s.Clock.Now()
	dev := domain.Device{
		ID:       id,
		Tenant:   in.Tenant,
		Labels:   labels,
		Location: in.Location,
		Version:  in.Version,
		Channel:  in.Channel,
		Status:   "unknown",
		LastSeen: now,
	}
	return dev, s.Repo.UpsertDevice(ctx, dev)
}

func (s *DeviceService) Heartbeat(ctx context.Context, in domain.HeartbeatInput) error {
	ts := in.TS
	if ts == nil {
		t := s.Clock.Now()
		ts = &t
	}
	status := in.Status
	if status == "" {
		status = "ok"
	}
	return s.Repo.UpdateHeartbeat(ctx, in.DeviceID, status, *ts)
}

func jsonValueToString(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	default:
		return toString(v)
	}
}

func toString(v interface{}) string {
	b, _ := json.Marshal(v)
	var s string
	_ = json.Unmarshal(b, &s)
	if s != "" {
		return s
	}
	return string(b)
}
