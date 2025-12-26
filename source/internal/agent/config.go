package agent

import (
	"os"
	"strings"
)

// Config holds runtime settings for the agent.
type Config struct {
	ControlURL string
	Tenant     string
	DeviceID   string
	Token      string
	StateDir   string
	Labels     map[string]string
	MetricsURL string
}

// FromEnv builds Config using the legacy environment variables, preserving
// existing defaults.
func FromEnv() Config {
	labelStr := getenv("XDP47_DEVICE_LABELS", "store=demo,role=kiosk")
	return Config{
		ControlURL: getenv("XDP47_CONTROL_URL", "http://127.0.0.1:8080"),
		Tenant:     getenv("XDP47_TENANT", "demo-tenant"),
		DeviceID:   getenv("XDP47_DEVICE_ID", ""),
		Token:      os.Getenv("XDP47_AGENT_TOKEN"),
		StateDir:   getenv("XDP47_STATE_DIR", "/var/lib/xdp47"),
		Labels:     parseLabels(labelStr),
		MetricsURL: getenv("XDP47_METRICS_URL", ""),
	}
}

func parseLabels(s string) map[string]string {
	out := map[string]string{}
	for _, kv := range strings.Split(s, ",") {
		if kv == "" {
			continue
		}
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) == 2 {
			out[parts[0]] = parts[1]
		}
	}
	return out
}

func getenv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}
