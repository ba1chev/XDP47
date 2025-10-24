# XDP47 — Edge Rollout Orchestrator (Enhanced Edition)

## Project Overview

**XDP47** is a lightweight control plane and agent system for orchestrating software updates and configuration changes across fleets of edge devices such as kiosks, POS terminals, gateways, or IoT nodes.  The project began as a minimal MVP with support for device registration, heartbeat reporting, and wave‑based rollouts.  It has since evolved to include rich deployment features, multi‑tenant management, and a polished user interface.  XDP47 is written in Go and uses PostgreSQL for persistent storage.

## Key Features

The current version of XDP47 extends the MVP with several new aggregates and capabilities:

- **Device registration and heartbeats:** Agents claim a unique `device_id` on first boot and cache it locally.  They post regular heartbeat messages with timestamps, synthetic CPU/memory metrics, and health status.
- **Wave‑based rollouts:** Operators can draft, start, retry, or abort rollouts.  Devices matching a label selector are distributed into waves.  Each wave records its result (`completed`, `partial`, `failed`, `aborted`).
- **Artifacts:** Rollouts reference an `artifact_id` that points to the deployable package.  Artifacts store the URI, type, version, checksum, optional signature, and metadata.
- **Deployment policies:** Policies customize rollout behaviour—requiring healthy devices (`require_ok`), skipping offline devices, setting a heartbeat grace period, enforcing minimum success ratios, capping failures per wave, and deciding whether to abort if no devices are eligible.
- **Tenants and API tokens:** A multi‑tenant model isolates data per tenant.  Each tenant can generate API tokens with scoped permissions.  The control plane checks the token against the `api_tokens` table before falling back to a shared dev token.
- **Scheduler controls:** Environment variables tune wave interval, heartbeat grace, health requirements and skip‑offline behaviour.  When a rollout references a policy, its settings override the defaults.
- **Authentication:** In development, a shared bearer token secures POST endpoints.  In multi‑tenant mode, per‑tenant tokens take precedence.
- **Rich HTML UI:** A single‑page UI lists devices, rollouts, policies, artifacts, tenants, tokens, and system metrics.  Forms allow creating and managing all aggregates.  Dynamic backgrounds and particle animations enhance the experience, and the JavaScript/CSS has been modularized for maintainability.
- **Persistent storage:** PostgreSQL tables store devices, rollouts, rollout runs, artifacts, policies, tenants and API tokens.
- **Structured logging:** All API requests and heartbeat events include a `request_id` and structured fields for easy correlation.

## Architecture

XDP47 follows a classic control plane / agent design:

- **Control plane:** A Go service built on Chi provides REST endpoints and an HTML UI.  Middleware injects request IDs, logs requests and responses in JSON, and recovers from panics.  The control plane manages rollouts through a scheduler that selects eligible devices by tenant and label selector, splits them into waves, applies deployment policies, and records per‑wave runs.  The control plane persists data in PostgreSQL.
- **Agent:** A lightweight Go binary installed on each device reads configuration from the environment.  It registers (claims) the device, caches the returned ID, sends periodic heartbeat messages, and applies version/channel updates when instructed by the scheduler.
- **Auth:** The API checks bearer tokens against the `api_tokens` table; if none match, it falls back to a global `XDP47_AGENT_TOKEN` for backwards compatibility.
- **UI:** Static HTML pages served from embedded assets display device lists, rollout forms, policy lists, artifact registries, tenant/token management, and system metrics.  Each page loads separate CSS and JavaScript modules to keep the markup clean.

## Domain Model

XDP47 defines several aggregates.  Each aggregate is a root entity with its own lifecycle and invariants:

### Device

| Field        | Description                               |
|--------------|-------------------------------------------|
| `id`         | Stable identifier returned at claim time   |
| `tenant`     | Tenant that owns the device                |
| `labels`     | JSONB of string key/value pairs            |
| `status`     | Health status (`ok`, `warn`, `crit`, `unknown`) |
| `last_seen`  | Timestamp of last heartbeat                |
| `location`   | Optional physical location                 |
| `version`    | Software version applied by last rollout   |
| `channel`    | Release channel (dev, canary, prod)        |
| `created_at` | When the device was initially claimed      |

Devices register via `POST /api/devices/claim` and update via `POST /api/devices/{id}/heartbeat`.  The control plane ensures the device exists and updates its `last_seen`, `status`, and metrics.

### Rollout

| Field        | Description                                              |
|--------------|----------------------------------------------------------|
| `id`         | Unique identifier for the rollout                        |
| `tenant`     | Tenant that owns the rollout                             |
| `artifact_id`| ID of the artifact to deploy                             |
| `channel`    | Target channel (dev/canary/prod)                         |
| `selector`   | JSONB map; devices whose labels include all entries are selected |
| `waves`      | Number of waves; devices are distributed evenly across waves |
| `policy_id`  | Optional policy controlling success/failure thresholds    |
| `status`     | Lifecycle status (`draft`, `running`, `completed`, `failed`, `aborted`) |
| `created_at` | Timestamp of creation                                    |

Rollouts are created in draft state.  Starting a rollout launches the scheduler, which iterates through waves and records results.  Operators can retry a rollout (cloning it to a new ID) or abort it mid‑execution.

### Rollout Run

Internal record of each wave execution:

| Field        | Description                           |
|--------------|---------------------------------------|
| `id`         | Unique run identifier                 |
| `rollout_id` | Parent rollout                        |
| `wave_index` | Wave number (starting at 1)           |
| `status`     | `running`, `completed`, `partial`, `failed`, `aborted` |
| `started_at` | Time when the wave began             |
| `finished_at`| Time when the wave ended             |

### Artifact

Artifacts represent software packages:

| Field      | Description                              |
|------------|------------------------------------------|
| `id`       | Artifact ID (string)                     |
| `tenant`   | Tenant that owns the artifact            |
| `uri`      | URI or path to the package               |
| `type`     | Package type (tar, zip, image, etc.)     |
| `version`  | Version string                           |
| `sha256`   | SHA‑256 checksum for integrity           |
| `signature`| Optional cryptographic signature         |
| `metadata` | JSONB for additional fields              |
| `created_at` | When the artifact was registered        |

### Deployment Policy

Policies encapsulate rollout rules:

| Field                       | Description                                      |
|----------------------------|--------------------------------------------------|
| `id`                        | Policy ID                                      |
| `tenant`                    | Tenant that owns the policy                    |
| `name`                      | Friendly name                                  |
| `require_ok`                | Only devices reporting `ok` are eligible      |
| `skip_offline`              | Skip offline devices instead of failing wave   |
| `grace_seconds`             | Allowable heartbeat age for online status      |
| `min_success_ratio`         | Minimum fraction of successes to continue      |
| `max_failures_per_wave`     | Maximum allowed failures before aborting       |
| `abort_on_zero_eligible`    | Abort if no devices are eligible in a wave    |
| `created_at`                | Creation timestamp                             |

### Tenant

| Field      | Description                                |
|------------|--------------------------------------------|
| `id`       | Tenant ID                                   |
| `name`     | Human‑friendly name                         |
| `settings` | JSONB of optional tenant settings           |
| `created_at`| Creation timestamp                          |

### API Token

| Field     | Description                                    |
|-----------|-------------------------------------------------|
| `id`      | Token ID                                       |
| `tenant`  | Associated tenant                              |
| `name`    | Name for the token (e.g., "CI/CD" or "Admin")  |
| `hash`    | Hashed token value                             |
| `scopes`  | Array of strings defining allowed operations   |
| `created_at` | Creation timestamp                            |

Tokens authenticate calls to protected endpoints.  The control plane compares the provided token hash to the stored `hash` and checks its scopes.

## API Endpoints

### Public GET Endpoints

| Endpoint                           | Purpose                                           |
|------------------------------------|---------------------------------------------------|
| `/api/devices`                     | List all devices for the requesting tenant        |
| `/api/rollouts`                    | List rollouts                                     |
| `/api/rollouts/{id}/runs`          | List per‑wave execution history                   |
| `/api/artifacts`                   | List artifacts (optionally filtered by tenant)    |
| `/api/artifacts/{id}`              | Retrieve an artifact                              |
| `/api/policies`                    | List policies (optionally filtered by tenant)     |
| `/api/policies/{id}`               | Retrieve a policy                                 |
| `/api/tenants`                     | List tenants                                      |
| `/api/tokens`                      | List API tokens (optionally filtered by tenant)   |
| `/healthz`                         | Control plane health check                        |

### Protected POST Endpoints

Authenticated with a bearer token.  Token must exist in `api_tokens` or match the shared dev token.

**Devices**

| Endpoint                                  | Purpose                                           |
|-------------------------------------------|---------------------------------------------------|
| `POST /api/devices/claim`                 | Register a device and return its `device_id`      |
| `POST /api/devices/{id}/heartbeat`        | Update heartbeat, status and metrics              |

**Rollouts**

| Endpoint                                      | Purpose                                             |
|-----------------------------------------------|-----------------------------------------------------|
| `POST /api/rollouts`                           | Create a draft rollout (specify `artifact_id`, `selector`, `waves`, `channel`, optional `policy_id`) |
| `POST /api/rollouts/{id}:start`                | Start a rollout; scheduler uses policy or defaults  |
| `POST /api/rollouts/{id}:retry`                | Clone and restart a rollout                         |
| `POST /api/rollouts/{id}:abort`                | Abort an active rollout                            |

**Artifacts**

| Endpoint            | Purpose                                      |
|---------------------|----------------------------------------------|
| `POST /api/artifacts` | Create an artifact (specify `tenant`, `uri`, `type`, `version`, `sha256`, `signature`, `metadata`) |

**Deployment Policies**

| Endpoint           | Purpose                                     |
|--------------------|---------------------------------------------|
| `POST /api/policies` | Create a policy (specify `tenant`, `name`, `require_ok`, `skip_offline`, `grace_seconds`, `min_success_ratio`, `max_failures_per_wave`, `abort_on_zero_eligible`) |

**Tenants & Tokens**

| Endpoint           | Purpose                                     |
|--------------------|---------------------------------------------|
| `POST /api/tenants` | Create a new tenant (specify `name`)           |
| `POST /api/tokens`  | Create a new API token (specify `tenant`, `name`, `scopes`) |

## User Interface

The web UI is divided into several pages.  Each page auto‑refreshes and provides interactive forms.

**Devices:** Shows a sortable, searchable list of devices.  A pill indicates health.  The page displays the current time to show that it is actively refreshing.

**Rollouts:** A form lets operators choose a tenant, select an artifact and a deployment policy, set the target channel, specify the number of waves, and enter a label selector.  Each rollout row displays Start, Retry, Abort, and Details buttons.  The Details modal shows wave history.

**Policies:** Lists all deployment policies with their parameters.  Includes a form to create new policies.

**Artifacts:** Lists artifacts with ID, URI, type, version, checksum and creation time.  Includes a form to register new artifacts.

**Tenants & Tokens:** Lists tenants and their API tokens.  Operators can add tenants and issue tokens with specific scopes.

**System:** Displays system metrics for the control plane host—CPU, memory, swap, load, disk usage, network I/O, top processes, and more.

## Configuration & Deployment

The included `docker-compose.dev.yml` spins up PostgreSQL, the control plane, and two agents.  The control plane reads these environment variables:

| Variable                  | Description                                                        |
|---------------------------|--------------------------------------------------------------------|
| `XDP47_DB_URL`           | PostgreSQL DSN                                                     |
| `XDP47_LISTEN_ADDR`      | Address and port for the control plane (default `:8080`)           |
| `XDP47_AGENT_TOKEN`      | Shared bearer token for dev mode                                   |
| `XDP47_SCHED_INTERVAL`   | Delay between waves (e.g., `10s`)                                  |
| `XDP47_SCHED_GRACE`      | Heartbeat grace period (e.g., `90s`)                               |
| `XDP47_SCHED_REQUIRE_OK` | Require devices to report `ok` to participate in a wave (`true`/`false`) |
| `XDP47_SCHED_SKIP_OFFLINE`| Skip offline devices instead of failing the wave (`true`/`false`)  |

Agents read:

| Variable              | Description                                                        |
|-----------------------|--------------------------------------------------------------------|
| `XDP47_CONTROL_URL`   | URL of the control plane (e.g., `http://control:8080`)             |
| `XDP47_TENANT`        | Tenant string to claim and report                                  |
| `XDP47_DEVICE_LABELS` | Comma‑separated key=value pairs for label selectors (e.g., `role=kiosk,store=sofia-01`) |
| `XDP47_AGENT_TOKEN`   | Bearer token matching the control plane                            |
| `XDP47_STATE_DIR`     | Directory to cache the device ID (default `/var/lib/xdp47`)        |

To run locally:

```bash
docker compose -f docker/docker-compose.dev.yml up --build
