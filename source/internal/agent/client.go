package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ControlClient abstracts HTTP calls to the control plane.
type ControlClient interface {
	Claim(ctx context.Context, tenant string, labels map[string]string) (string, error)
	Heartbeat(ctx context.Context, deviceID string, hb HeartbeatPayload) error
	GetDevice(ctx context.Context, deviceID string) (Device, error)
	GetArtifact(ctx context.Context, id string) (Artifact, error)
	Download(ctx context.Context, url string) ([]byte, error)
	GetAppMetrics(ctx context.Context, url string) (float64, float64, string, error)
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
	TS   string                 `json:"ts"`
	CPU  float64                `json:"cpu"`
	MEM  float64                `json:"mem"`
	Stat string                 `json:"status"`
	Tags map[string]interface{} `json:"tags"`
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

type Device struct {
	ID      string            `json:"id"`
	Tenant  string            `json:"tenant"`
	Version string            `json:"version"`
	Channel string            `json:"channel"`
	Labels  map[string]string `json:"labels"`
}

func (c *HTTPClient) GetDevice(ctx context.Context, deviceID string) (Device, error) {
	var zero Device
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/devices", nil)
	res, err := c.client.Do(req)
	if err != nil {
		return zero, fmt.Errorf("list devices: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return zero, fmt.Errorf("list devices: HTTP %d", res.StatusCode)
	}
	var arr []Device
	if err := json.NewDecoder(res.Body).Decode(&arr); err != nil {
		return zero, err
	}
	for _, d := range arr {
		if d.ID == deviceID {
			return d, nil
		}
	}
	return zero, fmt.Errorf("device not found")
}

type Artifact struct {
	ID        string                 `json:"id"`
	Tenant    string                 `json:"tenant"`
	URI       string                 `json:"uri"`
	Type      string                 `json:"type"`
	Version   string                 `json:"version"`
	SHA256    string                 `json:"sha256"`
	Signature string                 `json:"signature"`
	Metadata  map[string]interface{} `json:"metadata"`
}

func (c *HTTPClient) GetArtifact(ctx context.Context, id string) (Artifact, error) {
	var a Artifact
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/artifacts/"+id, nil)
	res, err := c.client.Do(req)
	if err != nil {
		return a, fmt.Errorf("get artifact: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return a, fmt.Errorf("get artifact: HTTP %d", res.StatusCode)
	}
	if err := json.NewDecoder(res.Body).Decode(&a); err != nil {
		return a, err
	}
	return a, nil
}

func (c *HTTPClient) Download(ctx context.Context, url string) ([]byte, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	res, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", url, err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("download %s: HTTP %d", url, res.StatusCode)
	}
	return io.ReadAll(res.Body)
}

func (c *HTTPClient) GetAppMetrics(ctx context.Context, url string) (float64, float64, string, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	res, err := c.client.Do(req)
	if err != nil {
		return 0, 0, "", fmt.Errorf("app metrics: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 0, 0, "", fmt.Errorf("app metrics HTTP %d", res.StatusCode)
	}
	var payload struct {
		CPU    float64 `json:"cpu"`
		MEM    float64 `json:"mem"`
		Status string  `json:"status"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return 0, 0, "", err
	}
	return payload.CPU, payload.MEM, payload.Status, nil
}

func (c *HTTPClient) addAuth(req *http.Request) {
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
}
