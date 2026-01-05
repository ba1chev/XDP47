package agent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type fakeState struct {
	loadID         string
	saveID         string
	saveApplied    string
	loadAppliedVal string
}

func (f *fakeState) Load() (string, error)                 { return f.loadID, nil }
func (f *fakeState) Save(id string) error                  { f.saveID = id; return nil }
func (f *fakeState) LoadAppliedVersion() (string, error)   { return f.loadAppliedVal, nil }
func (f *fakeState) SaveAppliedVersion(v string) error     { f.saveApplied = v; return nil }

type fakeClient struct {
	device          Device
	artifact        Artifact
	data            []byte
	claimID         string
	claimCalls      int
	getDeviceCalls  int
	downloadCalls   int
	heartbeatCalls  int
	getArtifactCall int
}

func (f *fakeClient) Claim(ctx context.Context, tenant string, labels map[string]string) (string, error) {
	_ = ctx
	_ = tenant
	_ = labels
	f.claimCalls++
	return f.claimID, nil
}

func (f *fakeClient) Heartbeat(ctx context.Context, deviceID string, hb HeartbeatPayload) error {
	_ = ctx
	_ = deviceID
	_ = hb
	f.heartbeatCalls++
	return nil
}

func (f *fakeClient) GetDevice(ctx context.Context, deviceID string) (Device, error) {
	_ = ctx
	_ = deviceID
	f.getDeviceCalls++
	return f.device, nil
}

func (f *fakeClient) GetArtifact(ctx context.Context, id string) (Artifact, error) {
	_ = ctx
	_ = id
	f.getArtifactCall++
	return f.artifact, nil
}

func (f *fakeClient) Download(ctx context.Context, url string) ([]byte, error) {
	_ = ctx
	_ = url
	f.downloadCalls++
	return f.data, nil
}

func (f *fakeClient) GetAppMetrics(ctx context.Context, url string) (float64, float64, string, error) {
	_ = ctx
	_ = url
	return 0, 0, "", nil
}

type fixedClock struct{ t time.Time }

func (f fixedClock) Now() time.Time { return f.t }

func TestApplyIfNeededDownloadsAndPersists(t *testing.T) {
	tmp := t.TempDir()
	data := []byte("payload")
	sum := sha256.Sum256(data)

	st := &fakeState{}
	client := &fakeClient{
		device: Device{ID: "dev1", Tenant: "t1", Version: "art1", Channel: "prod"},
		artifact: Artifact{
			ID:     "art1",
			Tenant: "t1",
			URI:    "http://example/art",
			SHA256: hex.EncodeToString(sum[:]),
		},
		data: data,
	}
	clk := fixedClock{t: time.Date(2024, 11, 12, 12, 0, 0, 0, time.UTC)}
	ag := New(Config{StateDir: tmp}, st, client, clk, rand.New(rand.NewSource(1)))

	if err := ag.applyIfNeeded(context.Background(), "dev1"); err != nil {
		t.Fatalf("applyIfNeeded error: %v", err)
	}
	if client.getDeviceCalls != 1 || client.getArtifactCall != 1 || client.downloadCalls != 1 {
		t.Fatalf("unexpected call counts: getDevice=%d getArtifact=%d download=%d", client.getDeviceCalls, client.getArtifactCall, client.downloadCalls)
	}
	if st.saveApplied != "art1" {
		t.Fatalf("expected SaveAppliedVersion art1, got %s", st.saveApplied)
	}
	path := filepath.Join(tmp, "applied_art1")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("expected applied file: %v", err)
	}
	if string(b) != string(data) {
		t.Fatalf("applied file contents mismatch: %q", string(b))
	}
	if ag.appliedVersion != "art1" {
		t.Fatalf("agent appliedVersion not updated: %s", ag.appliedVersion)
	}
}

func TestApplyIfNeededSkipsWhenVersionSameOrEmpty(t *testing.T) {
	st := &fakeState{}
	client := &fakeClient{
		device: Device{ID: "dev1", Tenant: "t1", Version: "", Channel: "prod"},
	}
	ag := New(Config{}, st, client, fixedClock{}, rand.New(rand.NewSource(1)))
	ag.appliedVersion = "art1"

	if err := ag.applyIfNeeded(context.Background(), "dev1"); err != nil {
		t.Fatalf("applyIfNeeded error: %v", err)
	}
	if client.getArtifactCall != 0 || client.downloadCalls != 0 {
		t.Fatalf("expected no artifact/download calls, got artifact=%d download=%d", client.getArtifactCall, client.downloadCalls)
	}
}

func TestClaimWithRetryCallsControlWhenNoCache(t *testing.T) {
	st := &fakeState{loadID: ""}
	client := &fakeClient{claimID: "from-server"}
	ag := New(Config{}, st, client, fixedClock{}, rand.New(rand.NewSource(1)))

	id, err := ag.claimWithRetry(context.Background())
	if err != nil {
		t.Fatalf("claimWithRetry error: %v", err)
	}
	if id != "from-server" || st.saveID != "from-server" {
		t.Fatalf("expected id saved from server, got id=%s saved=%s", id, st.saveID)
	}
	if client.claimCalls != 1 {
		t.Fatalf("expected one claim call, got %d", client.claimCalls)
	}
}
