package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// ControlClient abstracts HTTP calls to the control plane.
type ControlClient interface {
	Claim(ctx context.Context, tenant string, labels map[string]string) (string, error)
	Heartbeat(ctx context.Context, deviceID string, hb HeartbeatPayload) error
}

type HTTPClient struct {
	baseURL string
	token   string
	client  *http.Client
}

func NewHTTPClient(baseURL, token string) *HTTPClient {
	return &HTTPClient{
		baseURL: baseURL,
		token:   token,
		client:  &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *HTTPClient) Claim(ctx context.Context, tenant string, labels map[string]string) (string, error) {
	body := map[string]any{"tenant": tenant, "labels": labels}
	buf, _ := json.Marshal(body)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/devices/claim", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	c.addAuth(req)

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("claim error: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("claim failed: HTTP %d", resp.StatusCode)
	}
	var out map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("claim decode: %w", err)
	}
	id := out["device_id"]
	if id == "" {
		return "", fmt.Errorf("empty device_id after claim")
	}
	return id, nil
}

type HeartbeatPayload struct {
	TS    string                 `json:"ts"`
	CPU   float64                `json:"cpu"`
	MEM   float64                `json:"mem"`
	Stat  string                 `json:"status"`
	Tags  map[string]interface{} `json:"tags"`
}

func (c *HTTPClient) Heartbeat(ctx context.Context, deviceID string, hb HeartbeatPayload) error {
	buf, _ := json.Marshal(hb)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/devices/"+deviceID+"/heartbeat", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	c.addAuth(req)
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("heartbeat error: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("heartbeat failed: HTTP %d", resp.StatusCode)
	}
	return nil
}

func (c *HTTPClient) addAuth(req *http.Request) {
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
}
