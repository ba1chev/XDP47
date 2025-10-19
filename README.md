# XDP47 — Minimal Edge Rollout Orchestrator (MVP)

**Status:** developer-friendly MVP  
**Components:** Go control plane (REST + lightweight HTML UI), Go agent, PostgreSQL

This MVP demonstrates a simple but realistic “device registry + rollout scheduler” for small fleets of kiosks/POS/edge nodes. It focuses on zero-touch device registration, periodic heartbeats, and wave-based rollouts with per-wave history. Security is simplified to a shared bearer token to keep local development fast.

---

## 1) What’s included (scope)

**Implemented now**
- Zero-touch claim: an agent registers and receives a stable `device_id`. The agent caches it on disk and reuses it across restarts.
- Heartbeats: devices post health and timestamps on an interval.
- Rollouts: create → start → execute in waves; each wave is recorded in `rollout_runs`; retry clones a rollout and starts it.
- Scheduler controls: wave interval, heartbeat “grace” window, require “ok” health, and skip-offline behavior (all via environment).
- Simple auth model for dev: public GETs; protected POSTs via a shared bearer token.
- HTML UI: devices view with auto-refresh; rollouts view with create/start/retry/details.
- Persistent storage: PostgreSQL tables for devices, rollouts, rollout_runs.
- Logging: JSON logs with `request_id`; heartbeat logs include `device_id`.

**Explicitly not included (by design, for this MVP)**
- OIDC/SSO/RBAC, artifact registry and signing, policy engine and auto-rollback on health breaches, eBPF collectors/metrics dashboards, mTLS, reports/webhooks/remote exec. These can be phased in later.

---

## 2) High-level architecture

**Control plane (Go):**
- Chi router with middleware for request IDs, structured logging, recovery
- REST endpoints for devices and rollouts
- Scheduler that selects devices by label selector, splits them into waves, and writes per-wave run results
- PostgreSQL store (migrations included)

**Agent (Go):**
- Reads env configuration
- Claims a device if no cached ID is found, else reuses the cached ID
- Sends heartbeats on a fixed interval with demo CPU/memory stats and health status

**Dev-friendly auth:**
- Shared token in env: `XDP47_AGENT_TOKEN`
- Control plane checks `Authorization: Bearer <token>` on protected POST endpoints
- Device/rollout listing endpoints remain public to simplify the UI during development

---

## 3) Aggregates and core entities

We model **two aggregates** in the MVP:

1. **Device aggregate**  
   - Identity: `device_id` (stable, cached by the agent)  
   - Attributes: tenant, labels, status (health), last_seen, optional location, version, channel  
   - Behaviors: claim, heartbeat update

2. **Rollout aggregate**  
   - Identity: `rollout_id`  
   - Attributes: tenant, artifact, channel, selector (labels), waves, status, created_at  
   - Behaviors: create (draft), start (schedules waves), retry (clone + start), list runs (history)

**Supporting record**  
- **RolloutRun**: the per-wave execution record (wave_index, status, started_at, finished_at)

---

## 4) Data model (current schema, in words)

**Devices**
- `id` (text, PK)
- `tenant` (text)
- `labels` (JSONB; key/value)
- `status` (text; “ok”, “warn”, “crit”, “unknown”)
- `last_seen` (timestamp)
- `location`, `version`, `channel` (text, optional)
- `created_at` (timestamp)

**Rollouts**
- `id` (text, PK)
- `tenant` (text)
- `artifact` (text; free form for MVP)
- `channel` (text; e.g., dev/canary/prod)
- `selector` (JSONB; label match)
- `waves` (int; number of waves)
- `status` (text; draft, running, completed, failed)
- `created_at` (timestamp)

**Rollout Runs**
- `id` (text, PK)
- `rollout_id` (text; FK → rollouts)
- `wave_index` (int; 1..N)
- `status` (text; running, completed, partial, failed)
- `started_at`, `finished_at` (timestamps)

---

## 5) API surface (described, not code)

**Public GET (no token required)**
- `GET /api/devices` — list all devices; sorted by latest heartbeat
- `GET /api/rollouts` — list rollouts
- `GET /api/rollouts/{id}/runs` — list per-wave execution history
- `GET /healthz` — liveness check

**Protected POST (bearer token required)**
- `POST /api/devices/claim` — an agent claims a device; returns `device_id`
- `POST /api/devices/{id}/heartbeat` — post heartbeat, update health and last_seen
- `POST /api/rollouts` — create a rollout (`status=draft`)
- `POST /api/rollouts/{id}:start` or `/api/rollouts/{id}/start` — start the scheduler for a rollout
- `POST /api/rollouts/{id}:retry` — clone a rollout to a new id and start it

**Notes**
- All JSON responses include `no-cache` headers to keep the UI “live.”
- Selector values are a JSON map; the UI can construct it from “key=value” lines.
- Protected endpoints require `Authorization: Bearer <XDP47_AGENT_TOKEN>`.

---

## 6) UI overview

**Devices page** (`/ui/devices`)
- Auto-refreshing table that shows ID, tenant, labels, last seen, health status as a pill, version, channel
- Independent live clock indicator so users see the page is active even if data is unchanged

**Rollouts page** (`/ui/rollouts`)
- Token input stored in the browser (localStorage) so protected actions can be called from the page
- Create rollout form: tenant, artifact, channel, waves, selector textarea (key=value per line)
- Actions per rollout: **Start**, **Retry**, **Details**
- **Details** opens a modal listing wave runs (index, status, started, finished)

---

## 7) Configuration and deployment (local dev)

**Docker Compose (dev)**
- Services: `db` (PostgreSQL), `control`, `agent1`, `agent2`
- The control plane reads `XDP47_DB_URL`, `XDP47_LISTEN_ADDR`, and scheduler knobs
- Agents read `XDP47_CONTROL_URL`, `XDP47_TENANT`, `XDP47_DEVICE_LABELS`, `XDP47_AGENT_TOKEN`

**Agent identity persistence**
- The agent writes the claimed device_id into `/var/lib/xdp47/device_id` (configurable via `XDP47_STATE_DIR`)
- In the compose file, each agent service mounts its own named volume at `/var/lib/xdp47` so IDs persist across restarts

**Scheduler tuning** (environment on the control service)
- `XDP47_SCHED_INTERVAL` — delay between waves (e.g., `10s`)
- `XDP47_SCHED_GRACE` — consider a device offline if `last_seen` is older than this (e.g., `90s`)
- `XDP47_SCHED_REQUIRE_OK` — when true, only devices reporting status “ok” participate
- `XDP47_SCHED_SKIP_OFFLINE` — when true, offline devices are skipped instead of failing the entire wave

**Auth token**
- Control and agents share the same token value via `XDP47_AGENT_TOKEN`
- The UI uses a token field on the rollouts page for protected actions (create/start/retry)

---

## 8) Operational behavior

**Rollout execution**
- Devices matched by selector are split round-robin into N waves
- For each wave, the scheduler applies the artifact/channel to eligible devices
- A wave is marked *completed/partial/failed* based on apply outcomes; run history is recorded
- If a wave has zero successful applies, the rollout is marked **failed** and stops; otherwise it proceeds after the configured interval
- Final rollout status becomes **completed** if all waves succeed or **failed** if an unrecoverable condition is met

**Device heartbeats**
- Agents send a heartbeat every few seconds with a timestamp, demo CPU and memory numbers, and a status string
- The control plane updates device status and `last_seen` and logs a JSON record including the `device_id` and `request_id`

---

## 9) Logging and troubleshooting

**Structured logs**
- Each HTTP request has a `request_id` for correlation
- Heartbeat logs include `device_id`, status, CPU/mem samples, and tags

**Quick checks**
- `/healthz` should return “ok”
- `/api/devices` and `/api/rollouts` should return JSON arrays
- If POSTs return “unauthorized,” verify the token in the request matches `XDP47_AGENT_TOKEN` configured on the control service
- If rollouts fail immediately, check `XDP47_SCHED_GRACE` and whether RequireOK/SkipOffline are set too strictly for your demo data

---

## 10) Known limitations and next steps

**Current limitations**
- No OIDC/SSO/RBAC; a single shared bearer token is used for dev convenience
- No artifact registry or signature verification; “apply” is simulated by updating device version/channel
- No policy engine or automated rollback on health breaches
- No eBPF collectors, time-series metrics, dashboards, webhooks, or reports
- No mTLS; transport is plain HTTP inside the dev network

**Recommended next steps**
- Introduce artifact management and signed deployments
- Add a basic policy engine and health-based rollback gates
- Switch the dev token to per-tenant tokens; add user/RBAC and OIDC for the UI
- Expand observability (OTel metrics/traces/logs, basic dashboards)
- Add WebSocket/SSE bus for real-time UI updates beyond polling

---

## 11) How to validate the MVP (manual test plan)

**Initial bring-up**
1. Start docker compose for db, control, and two agents.  
2. Confirm the control logs show DB migrations and both agents claiming device IDs.

**Devices**
1. Open the Devices page and verify both devices appear with labels and last-seen values.  
2. Ensure the list auto-refreshes and the “Now” indicator advances each second.

**Rollouts (via UI)**
1. Open the Rollouts page and enter your bearer token in the token field.  
2. Create a rollout with tenant “demo-tenant”, selector `role=kiosk`, 2 waves.  
3. Start the rollout and open Details to see wave run entries change from running to completed.  
4. Use **Retry** to clone and re-run the rollout; verify a new rollout id appears.

**Rollouts (via API)**
1. Create a rollout with a POST using the bearer token.  
2. Start it with POST to `:start` or `/start`.  
3. List runs and confirm two waves completed.

If any step fails, check: token value, scheduler knobs, and control logs for errors.

---

## 12) Why this MVP matters

Although intentionally small, the MVP exercises the core lifecycle of an edge orchestrator:
- reliable identity per device  
- regular liveness signals  
- safe, paced rollouts across a dynamic fleet  
- auditability via per-wave run history

It gives a solid, extensible foundation to add artifacts, policies, security, and observability without rewriting the basics.
