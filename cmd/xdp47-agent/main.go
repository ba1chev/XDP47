package main

import (
    "bytes"
    "encoding/json"
    "log"
    "io"
    "math/rand"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    "time"
)

func stateDir() string {
    if v := os.Getenv("XDP47_STATE_DIR"); v != "" { return v }
    return "/var/lib/xdp47"
}
func deviceIDPath() string { return filepath.Join(stateDir(), "device_id") }

func readDeviceIDFromDisk() string {
    b, err := os.ReadFile(deviceIDPath())
    if err != nil { return "" }
    return strings.TrimSpace(string(b))
}
func writeDeviceIDToDisk(id string) {
    if id == "" { return }
    _ = os.MkdirAll(stateDir(), 0o755)
    _ = os.WriteFile(deviceIDPath(), []byte(id+"\n"), 0o644)
}

func getenv(k, def string) string {
    v := os.Getenv(k)
    if v == "" { return def }
    return v
}

func addAuth(req *http.Request, token string) {
    if token != "" {
        req.Header.Set("Authorization", "Bearer "+token)
    }
}

func main() {
    control := getenv("XDP47_CONTROL_URL", "http://127.0.0.1:8080")
    tenant := getenv("XDP47_TENANT", "demo-tenant")
    deviceID := getenv("XDP47_DEVICE_ID", "")
    if deviceID == "" {
        // 1) пробвай кеша от диск
        deviceID = readDeviceIDFromDisk()
    }
    labelStr := getenv("XDP47_DEVICE_LABELS", "store=demo,role=kiosk")
    agentToken := os.Getenv("XDP47_AGENT_TOKEN")

    labels := map[string]string{}
    for _, kv := range strings.Split(labelStr, ",") {
        if kv == "" { continue }
        parts := strings.SplitN(kv, "=", 2)
        if len(parts) == 2 {
            labels[parts[0]] = parts[1]
        }
    }

    client := &http.Client{ Timeout: 5 * time.Second }

    if deviceID == "" {
        // claim
        body := map[string]interface{}{"tenant": tenant, "labels": labels}
        buf, _ := json.Marshal(body)

        req, _ := http.NewRequest("POST", control+"/api/devices/claim", bytes.NewReader(buf))
        req.Header.Set("Content-Type", "application/json")
        addAuth(req, agentToken)

        resp, err := client.Do(req)
        if err != nil { log.Fatalf("claim error: %v", err) }
        defer resp.Body.Close()

        if resp.StatusCode != http.StatusOK {
            // логни целия response за по-лесен дебъг
            b, _ := io.ReadAll(resp.Body)
            log.Fatalf("claim failed: HTTP %d: %s", resp.StatusCode, string(b))
        }

        var out map[string]string
        if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
            log.Fatalf("claim decode: %v", err)
        }
        deviceID = out["device_id"]
        if deviceID == "" { log.Fatal("empty device_id after claim") }

        // 2) запази device_id на диск
        writeDeviceIDToDisk(deviceID)

        log.Printf("claimed device_id=%s", deviceID)
    } else {
        log.Printf("using cached device_id=%s", deviceID)
    }

    // heartbeat loop (every 5s)
    for {
        hb := map[string]interface{}{
            "ts":     time.Now().UTC().Format(time.RFC3339Nano),
            "cpu":    5 + rand.Float64()*30,
            "mem":    50 + rand.Float64()*100,
            "status": "ok", // съвпада с json:"status" в сървъра
            "tags":   map[string]string{"agent":"xdp47"},
        }
        buf, _ := json.Marshal(hb)

        req, _ := http.NewRequest("POST", control+"/api/devices/"+deviceID+"/heartbeat", bytes.NewReader(buf))
        req.Header.Set("Content-Type", "application/json")
        addAuth(req, agentToken)

        resp, err := client.Do(req)
        if err != nil {
            log.Printf("heartbeat error: %v", err)
        } else {
            _ = resp.Body.Close()
        }

        time.Sleep(5 * time.Second)
    }
}
