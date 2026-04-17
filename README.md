# GOSIEM — GhostTech Security Intelligence & Event Management

A self-hosted, multi-tenant SIEM/SOAR platform built with Go and React.  
Ingest events from distributed agents, correlate them into alerts, and automate responses with SOAR playbooks.

---

## Table of Contents

1. [Architecture](#architecture)
2. [Prerequisites](#prerequisites)
3. [Quick Start — Development](#quick-start--development)
4. [Production Deployment](#production-deployment)
5. [Environment Variables](#environment-variables)
6. [TLS Certificates](#tls-certificates)
7. [First-Time Setup](#first-time-setup)
8. [User Guide](#user-guide)
   - [Dashboard](#dashboard)
   - [Alerts](#alerts)
   - [Agents](#agents)
   - [Events](#events)
   - [Playbooks](#playbooks)
9. [Agent Integration](#agent-integration)
10. [API Reference](#api-reference)
11. [GCP Integration](#gcp-integration)
12. [Security Model](#security-model)
13. [Troubleshooting](#troubleshooting)
14. [Development Guide](#development-guide)

---

## Architecture

```
┌──────────────────────────────────────────────────────────┐
│  Browser                                                  │
│  React 18 + TypeScript + Vite (SPA)                       │
└────────────────────────┬─────────────────────────────────┘
                         │ HTTPS :8443
┌────────────────────────▼─────────────────────────────────┐
│  Go Server  (chi router, TLS 1.3)                        │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────┐  │
│  │   Auth   │ │  Alerts  │ │  Agents  │ │ Playbooks  │  │
│  │  JWT/    │ │  CRUD +  │ │  Ingest  │ │ SOAR exec  │  │
│  │  CSRF    │ │  assign  │ │  /ingest │ │ (executor) │  │
│  └──────────┘ └──────────┘ └──────────┘ └────────────┘  │
└──────┬─────────────────────────────────────┬─────────────┘
       │                                     │
┌──────▼──────┐                    ┌─────────▼────────────┐
│  PostgreSQL  │                    │  Redis               │
│  tenants     │                    │  sessions            │
│  users       │                    │  CSRF tokens         │
│  agents      │                    │  rate-limit counters │
│  alerts      │                    └─────────────────────┘
│  playbooks   │
│  audit_logs  │         (optional GCP path)
└─────────────┘         ┌──────────────────────────────────┐
                         │  GCP Pub/Sub → Ingestion Pipeline│
                         │  GCP BigQuery  → Event storage   │
                         └──────────────────────────────────┘
```

**Key design decisions:**

| Concern | Decision |
|---------|----------|
| Auth | `gt_at` httpOnly access token (15 min) + `gt_rt` httpOnly refresh token (7 days) |
| CSRF | Double-submit cookie — JS reads `gt_csrf`, sends as `X-CSRF-Token` header |
| Multi-tenancy | Every DB query is scoped by `tenant_id` from JWT claims |
| Event storage | BigQuery in production, no-op in dev (GCP optional) |
| Frontend | Embedded in the Go binary at build time (`go:embed`, `prod` build tag) |
| TLS | Minimum TLS 1.3, enforced in the server config |

---

## Prerequisites

| Tool | Minimum version |
|------|----------------|
| Docker Desktop | 24+ |
| Docker Compose | v2 (bundled with Docker Desktop) |
| Go | 1.24 (only needed for local dev without Docker) |
| Node.js | 22 (only needed for local dev without Docker) |
| OpenSSL | Any (for generating TLS certificates) |

---

## Quick Start — Development

The dev stack runs four containers: **PostgreSQL**, **Redis**, a hot-reloading **Go server**, and the **Vite dev server** on port 3000.

### 1. Clone and enter the repo

```bash
git clone https://github.com/ghosttechconsulting/gosiem.git
cd gosiem
```

### 2. Generate a self-signed TLS certificate

```bash
mkdir -p certs
openssl req -x509 -newkey rsa:4096 -nodes -days 365 \
  -keyout certs/server.key \
  -out    certs/server.crt \
  -subj "//CN=localhost"
```

> On Git Bash (Windows) use `//CN=localhost` (double slash) to prevent path mangling.

### 3. Start the dev stack

```bash
docker compose -f docker-compose.dev.yml up
```

| Service | URL |
|---------|-----|
| Frontend (Vite) | http://localhost:3000 |
| Backend (Go) | https://localhost:8443 |

The Vite dev server proxies all `/api`, `/ingest`, `/health`, and `/ready` requests to the Go backend, so you only ever open **http://localhost:3000** in your browser.

### 4. Register your first account

Navigate to **http://localhost:3000** → click **Register** → fill in:
- Organization name (creates your tenant)
- First/last name
- Email address
- Password (minimum 12 characters)

The first account in a new organization is automatically assigned the **owner** role.

---

## Production Deployment

The production build compiles the React frontend into the Go binary — a single static executable.

### 1. Copy the example env file

```bash
cp .env.example .env
```

### 2. Edit `.env` — set every `CHANGE_ME` value

```bash
# Generate a strong JWT secret
JWT_SECRET=$(openssl rand -base64 48)

# Pick strong random passwords
POSTGRES_PASSWORD=$(openssl rand -base64 24)
REDIS_PASSWORD=$(openssl rand -base64 24)
```

See [Environment Variables](#environment-variables) for all available options.

### 3. Generate TLS certificates

**Self-signed (testing / internal use):**

```bash
mkdir -p certs
openssl req -x509 -newkey rsa:4096 -nodes -days 365 \
  -keyout certs/server.key \
  -out    certs/server.crt \
  -subj "//CN=your-server-hostname"
```

**Production (Let's Encrypt via Certbot):**

```bash
certbot certonly --standalone -d app.yourdomain.com
# Then copy/symlink:
cp /etc/letsencrypt/live/app.yourdomain.com/fullchain.pem certs/server.crt
cp /etc/letsencrypt/live/app.yourdomain.com/privkey.pem   certs/server.key
```

### 4. Build and start

```bash
# Build the production image (includes frontend compilation)
docker compose build

# Start all services
docker compose up -d
```

The application is available at **https://your-server-hostname:8443**.

### 5. Verify health

```bash
# From the host (ignore cert warning for self-signed)
curl -k https://localhost:8443/health
# → {"status":"ok"}

docker compose ps
# All services should show "healthy"
```

### Updating to a new version

```bash
git pull
docker compose build --no-cache
docker compose up -d --force-recreate
```

Data volumes (`postgres_data`, `redis_data`) are preserved across rebuilds.

---

## Environment Variables

All variables are read from the `.env` file (production) or from environment in the compose file (dev).

### Required

| Variable | Description |
|----------|-------------|
| `DATABASE_URL` | PostgreSQL connection string, e.g. `postgres://gosiem:pass@postgres:5432/gosiem?sslmode=disable` |
| `REDIS_URL` | Redis connection string, e.g. `redis://:pass@redis:6379/0` |
| `JWT_SECRET` | Random string, **minimum 32 characters**. Generate: `openssl rand -base64 48` |

### Server

| Variable | Default | Description |
|----------|---------|-------------|
| `ENV` | `development` | Set to `production` for hardened cookie settings |
| `PORT` | `8443` | HTTPS listening port |
| `HOST` | `0.0.0.0` | Listening interface |
| `READ_TIMEOUT` | `15s` | HTTP read timeout |
| `WRITE_TIMEOUT` | `15s` | HTTP write timeout |
| `SHUTDOWN_TIMEOUT` | `30s` | Graceful shutdown window |

### TLS

| Variable | Default | Description |
|----------|---------|-------------|
| `TLS_CERT_FILE` | (none) | Path to TLS certificate PEM |
| `TLS_KEY_FILE` | (none) | Path to TLS private key PEM |

If both are omitted the server falls back to plain HTTP (never use in production).

### Auth & Sessions

| Variable | Default | Description |
|----------|---------|-------------|
| `ACCESS_TOKEN_TTL` | `15m` | Access token lifetime |
| `REFRESH_TOKEN_TTL` | `168h` (7 days) | Refresh token lifetime |
| `MAX_LOGIN_ATTEMPTS` | `5` | Failed attempts before lockout |
| `LOCKOUT_DURATION` | `15m` | How long an account stays locked |
| `COOKIE_DOMAIN` | (none) | Set to your domain in production, e.g. `app.yourdomain.com` |

### GCP (optional — leave blank to disable)

| Variable | Default | Description |
|----------|---------|-------------|
| `GCP_PROJECT_ID` | (none) | GCP project ID. If empty, BigQuery and Pub/Sub are disabled |
| `GCP_REGION` | `us-east1` | GCP region |
| `PUBSUB_TOPIC` | `gosiem-events` | Pub/Sub topic name |
| `BIGQUERY_DATASET` | `gosiem_logs` | BigQuery dataset |
| `BIGQUERY_TABLE` | `events` | BigQuery table |

### Database tuning

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_MAX_OPEN_CONNS` | `25` | Max open PostgreSQL connections |
| `DB_MAX_IDLE_CONNS` | `5` | Max idle connections |
| `DB_CONN_MAX_LIFETIME` | `5m` | Max connection lifetime |

---

## TLS Certificates

The server enforces **TLS 1.3 minimum** with X25519 and P-256 curve preferences.

### Certificate options

| Scenario | Recommendation |
|----------|---------------|
| Local development | Self-signed (`openssl req -x509 ...`) |
| Internal network | Self-signed with your CA, or a wildcard from an internal PKI |
| Public production | Let's Encrypt via Certbot or a commercial CA |

### Certificate rotation (zero-downtime)

Replace the cert/key files in the `certs/` directory and restart the server container:

```bash
docker compose restart server
```

---

## First-Time Setup

### 1. Register an organization

Go to `https://your-server:8443` and click **Register**.

| Field | Notes |
|-------|-------|
| Organization name | Creates your tenant — must be unique across the platform |
| First / last name | Your display name |
| Email | Used for login — case-insensitive |
| Password | Minimum 12 characters |
| Confirm password | Must match |

The first user in an organization is automatically the **owner**.

### 2. Log in

Enter your email and password on the login screen. The server issues:
- `gt_at` — a 15-minute access token (httpOnly, Secure, SameSite=Strict)
- `gt_rt` — a 7-day refresh token (httpOnly, Secure, SameSite=Strict)
- `gt_csrf` — a CSRF token readable by JavaScript

The frontend automatically refreshes the access token using the refresh token cookie — you stay logged in for 7 days without re-entering your password.

### 3. User roles

| Role | Permissions |
|------|-------------|
| `owner` | Full access including deleting the tenant |
| `admin` | Full access, cannot delete the tenant |
| `analyst` | Read/write alerts and events; run playbooks; read agents |
| `viewer` | Read-only access to everything |

Only `owner` and `admin` can **create**, **update**, or **delete** playbooks.

---

## User Guide

### Dashboard

The dashboard gives a real-time overview of your security posture.

**Stat cards (top row):**
| Card | What it shows |
|------|--------------|
| Open Alerts | Alerts with status `new` or `in_progress` |
| Critical Alerts | Alerts with severity `critical` |
| Online Agents | Agents that checked in within the heartbeat window |
| Events (24h) | Total events ingested in the last 24 hours |

**Event & Alert Volume chart:** A 2-hour-bucketed area chart of the last 24 hours. Purple line = events, red line = alerts. Data comes from the live API — no synthetic data.

**Alert Severity Distribution:** A pie chart showing the proportion of open alerts by severity.

**Recent Alerts table:** The 5 most recent alerts with quick-glance severity and status badges.

---

### Alerts

The alerts page is your primary incident triage surface.

**Filters:**
- **Severity** — filter by `critical`, `high`, `medium`, `low`, or `info`
- **Status** — filter by `new`, `in_progress`, `resolved`, `false_positive`, or `closed`

**Per-row actions:**
- **Expand (▶)** — opens the detail panel showing description, Alert ID, Agent ID, Rule ID, assignee, last updated time, and any related event IDs
- **Status dropdown** — inline status change; applies immediately via `PATCH /api/v1/alerts/{id}/status` and shows a toast confirmation

**Alert statuses explained:**

| Status | Meaning |
|--------|---------|
| `new` | Unreviewed, just created by the correlation engine |
| `in_progress` | Actively being investigated |
| `resolved` | Confirmed real, remediated |
| `false_positive` | Confirmed not a real threat |
| `closed` | Done — no further action needed |

**Severity levels:**

| Badge | Meaning |
|-------|---------|
| `critical` | Immediate action required |
| `high` | Investigate within the hour |
| `medium` | Review within the day |
| `low` | Informational investigation |
| `info` | Purely informational |

---

### Agents

Agents are endpoint collectors that send security events to GOSIEM.

**Header stats:** Shows online / total agent count at a glance.

**Auto-refresh:** The agent list refreshes every 30 seconds automatically.

**Per-row actions:**

| Action | Effect |
|--------|--------|
| **Revoke** | Generates a new token hash for the agent, invalidating its current token. The agent must re-register before it can send events. |
| **Delete (Trash icon → Yes/No confirm)** | Permanently removes the agent record. Any events already stored are not deleted. |

**Status indicators:**
- Green WiFi icon = `online`
- Grey WiFi-off icon = `offline`

An agent goes offline when the heartbeat TTL expires (default 90 seconds after the last `POST /ingest/v1/heartbeat`).

---

### Events

Events are raw security telemetry from your agents.

**Filters:**
| Filter | Options |
|--------|---------|
| Source | `syslog`, `winlog`, `auditd`, `network`, `fileintegrity`, `process` |
| Severity | `critical`, `high`, `medium`, `low`, `info` |
| From / To | Datetime range picker |

Use **Clear** to reset all filters at once.

**Auto-refresh:** Events reload every 15 seconds.

**Expand (▶):** Shows the raw event payload in a monospace block. This is the original data as sent by the agent — useful for forensics and rule tuning.

> **Note:** When GCP is not configured (`GCP_PROJECT_ID` is empty), the event store is a no-op. Events submitted by agents are accepted (HTTP 202) but not stored. Configure BigQuery to persist events.

---

### Playbooks

Playbooks are automated response workflows (SOAR). Each playbook is a sequence of steps executed by the SOAR engine when triggered manually or by an alert correlation rule.

**Creating a playbook:**

1. Click **New Playbook**
2. Enter a name and optional description
3. Define steps as a JSON array (see [Playbook Step Schema](#playbook-step-schema))
4. Click **Create Playbook**

**Running a playbook:**

Click **Run** on any enabled playbook. This triggers an immediate manual run (`POST /api/v1/playbooks/{id}/run`). The run appears in the run history within seconds.

**Run history (▶ expand):**

Shows the last 50 runs for that playbook with status (running/success/failed), timestamp, and any error message.

**Playbook Step Schema:**

```json
[
  {
    "id": "step1",
    "action": "notify:log",
    "params": {
      "message": "Playbook triggered"
    },
    "timeout": 30,
    "on_failure": "stop"
  }
]
```

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique step identifier within this playbook |
| `action` | string | Action type (see action catalog below) |
| `params` | object | Action-specific parameters |
| `timeout` | integer | Maximum seconds to wait for this step |
| `on_failure` | string | `"stop"` (abort playbook) or `"continue"` (proceed to next step) |

**Action catalog:**

| Action | Description |
|--------|-------------|
| `notify:log` | Log a message to the server log |
| `notify:webhook` | POST a JSON payload to a URL (`params.url`, `params.payload`) |
| `agent:isolate` | Isolate an agent from the network (`params.agent_id`) |
| `alert:update_status` | Change an alert status (`params.alert_id`, `params.status`) |

> Additional actions can be registered in `internal/soar/executor/`.

---

## Agent Integration

GOSIEM agents authenticate via a per-agent bearer token obtained during registration. All ingest endpoints are at `/ingest/v1/`.

### Step 1 — Create an enrollment API key

An enrollment key is a one-time credential used to register new agents. It must have the `agent:register` permission.

Currently, API keys are created directly in the database:

```sql
-- Connect to your gosiem database
INSERT INTO api_keys (tenant_id, user_id, name, key_hash, permissions)
VALUES (
  '<your-tenant-uuid>',
  '<your-user-uuid>',
  'Agent Enrollment Key',
  encode(digest('<your-raw-key>', 'sha256'), 'hex'),
  ARRAY['agent:register']
);
```

Store the raw key securely — it is only meaningful before hashing.

### Step 2 — Register the agent

```bash
curl -X POST https://your-server:8443/ingest/v1/register \
  -H "X-Enrollment-Key: <your-raw-enrollment-key>" \
  -H "Content-Type: application/json" \
  -d '{
    "hostname":      "web-prod-01",
    "fqdn":          "web-prod-01.internal.example.com",
    "ip_address":    "10.0.1.5",
    "os":            "linux",
    "os_version":    "Ubuntu 22.04",
    "agent_version": "1.0.0"
  }'
```

**Response:**
```json
{
  "agent_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
  "token":    "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
}
```

**Store the token immediately** — it is returned exactly once and cannot be retrieved again. If lost, use the **Revoke** action in the UI to generate a new one and re-register.

### Step 3 — Send events

```bash
curl -X POST https://your-server:8443/ingest/v1/events \
  -H "X-Agent-Token: <agent-token>" \
  -H "Content-Type: application/json" \
  -d '[
    {
      "source":    "syslog",
      "category":  "authentication",
      "severity":  "high",
      "timestamp": "2026-04-17T13:00:00Z",
      "raw":       "Apr 17 13:00:00 web-prod-01 sshd[1234]: Failed password for root from 1.2.3.4",
      "tags":      ["ssh", "brute-force"]
    }
  ]'
```

Maximum batch size: **1000 events per request**.

### Step 4 — Send heartbeats

```bash
curl -X POST https://your-server:8443/ingest/v1/heartbeat \
  -H "X-Agent-Token: <agent-token>"
```

Send this every **30–60 seconds**. Agents that miss the heartbeat TTL (default 90 seconds) are marked `offline` in the UI.

### Event fields reference

| Field | Required | Type | Description |
|-------|----------|------|-------------|
| `source` | Yes | string | Collector type: `syslog`, `winlog`, `auditd`, `network`, `fileintegrity`, `process` |
| `category` | Yes | string | Event category, e.g. `authentication`, `process_creation`, `network_connection` |
| `severity` | Yes | string | `critical`, `high`, `medium`, `low`, `info` |
| `timestamp` | Yes | RFC3339 | When the event occurred on the endpoint |
| `raw` | Yes | string | The original log line or JSON blob |
| `tags` | No | string[] | Free-form tags for filtering and correlation |

---

## API Reference

All API endpoints require authentication unless noted. Authentication is via the `gt_at` httpOnly cookie set at login.

Mutating requests (`POST`, `PUT`, `PATCH`, `DELETE`) require the `X-CSRF-Token` header matching the `gt_csrf` cookie value.

### Auth

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/api/v1/auth/register` | Public | Register a new organization and owner account |
| POST | `/api/v1/auth/login` | Public | Log in, receive session cookies |
| POST | `/api/v1/auth/refresh` | Public (cookie) | Rotate access token using refresh token cookie |
| POST | `/api/v1/auth/logout` | Required | Revoke current session |
| GET  | `/api/v1/auth/me` | Required | Get current user info |

**Register request:**
```json
{
  "tenant_name": "Acme Corp",
  "email":       "admin@acme.com",
  "password":    "secretpassword1",
  "first_name":  "Alice",
  "last_name":   "Smith"
}
```

**Login request:**
```json
{
  "email":    "admin@acme.com",
  "password": "secretpassword1"
}
```

### Alerts

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/alerts` | List alerts. Query params: `severity`, `status` |
| GET | `/api/v1/alerts/{id}` | Get a single alert |
| PATCH | `/api/v1/alerts/{id}/status` | Update alert status |
| POST | `/api/v1/alerts/{id}/assign` | Assign alert to a user |

**Update status request:**
```json
{ "status": "in_progress" }
```

**Assign request:**
```json
{ "assignee_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" }
```

### Agents

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/agents` | List all agents |
| GET | `/api/v1/agents/{id}` | Get a single agent |
| DELETE | `/api/v1/agents/{id}` | Delete an agent |
| POST | `/api/v1/agents/{id}/revoke` | Revoke and rotate agent token |

### Events

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/events` | List events. Query params: `source`, `severity`, `from`, `to`, `agent_id` |
| GET | `/api/v1/events/{id}` | Get a single event |

Date params use RFC3339 format, e.g. `from=2026-04-17T00:00:00Z`.

### Playbooks

| Method | Path | Auth required | Description |
|--------|------|---------------|-------------|
| GET | `/api/v1/playbooks` | analyst+ | List playbooks |
| GET | `/api/v1/playbooks/{id}` | analyst+ | Get a playbook |
| POST | `/api/v1/playbooks` | admin/owner | Create a playbook |
| PUT | `/api/v1/playbooks/{id}` | admin/owner | Replace a playbook |
| DELETE | `/api/v1/playbooks/{id}` | admin/owner | Delete a playbook |
| POST | `/api/v1/playbooks/{id}/run` | analyst+ | Trigger a manual run |
| GET | `/api/v1/playbooks/{id}/runs` | analyst+ | List run history (last 50) |

### Agent Ingest (token auth, not user JWT)

| Method | Path | Header | Description |
|--------|------|--------|-------------|
| POST | `/ingest/v1/register` | `X-Enrollment-Key` | Register a new agent |
| POST | `/ingest/v1/events` | `X-Agent-Token` | Submit a batch of events (max 1000) |
| POST | `/ingest/v1/heartbeat` | `X-Agent-Token` | Update agent last-seen timestamp |

### Health

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/health` | Public | Liveness probe — returns 200 if the process is up |
| GET | `/ready` | Public | Readiness probe — returns 200 when DB and Redis are reachable |

---

## GCP Integration

GCP services are fully optional. When `GCP_PROJECT_ID` is empty the server starts in dev mode with a no-op event store.

### What GCP provides

| Service | Purpose |
|---------|---------|
| **Pub/Sub** | Agent events are published to a topic; a subscription feeds the ingestion pipeline |
| **BigQuery** | Long-term event storage and analytical queries |
| **KMS** | (Optional) at-rest encryption key management |
| **Secret Manager** | (Optional) pull sensitive config from Secret Manager instead of env vars |

### Setup

1. Create a GCP project and enable the BigQuery and Pub/Sub APIs
2. Create a service account with roles: `roles/bigquery.dataEditor`, `roles/pubsub.publisher`, `roles/pubsub.subscriber`
3. Download the key JSON file
4. Set `GOOGLE_APPLICATION_CREDENTIALS=/path/to/key.json` in your `.env`
5. Set `GCP_PROJECT_ID=your-project-id` in your `.env`

### BigQuery schema

The events table is created automatically with this schema:

| Column | Type | Description |
|--------|------|-------------|
| `id` | STRING | UUID |
| `tenant_id` | STRING | Tenant UUID |
| `agent_id` | STRING | Agent UUID |
| `source` | STRING | Collector type |
| `category` | STRING | Event category |
| `severity` | STRING | Severity level |
| `timestamp` | TIMESTAMP | Event time on endpoint |
| `received_at` | TIMESTAMP | When GOSIEM received it |
| `raw` | STRING | Original log payload |
| `tags` | ARRAY<STRING> | Free-form tags |

---

## Security Model

### Authentication flow

```
1. POST /api/v1/auth/login
   → Server sets gt_at (httpOnly, 15 min) + gt_rt (httpOnly, 7 days) + gt_csrf (JS-readable, 1 hr)

2. Subsequent API requests
   → Browser sends gt_at cookie automatically
   → JS reads gt_csrf and sends as X-CSRF-Token header

3. Access token expires
   → Frontend's apiFetch() detects 401
   → Automatically POSTs /api/v1/auth/refresh (sends gt_rt cookie)
   → Server rotates both tokens, returns new cookies
   → Original request retried transparently

4. Refresh token expires or is revoked
   → /refresh returns 401
   → User is redirected to /login
```

### Password hashing

Passwords are hashed with **Argon2id** (memory=64 MB, iterations=3, parallelism=4, salt=32 bytes, key=64 bytes). Bcrypt is available as a fallback.

### Rate limiting

| Route | Limit |
|-------|-------|
| All routes | 300 req/min per IP |
| `/api/v1/auth/login` and `/register` | Stricter per-IP limit (brute-force protection) |

Accounts are locked for 15 minutes after 5 consecutive failed login attempts.

### CSRF protection

All mutating API calls require `X-CSRF-Token` matching the `gt_csrf` cookie. Cross-site requests cannot read this cookie (SameSite=Strict) or replicate the header (CORS policy).

### CORS

In production (`ENV=production`), CORS only allows `https://app.ghosttechconsulting.com`.  
In development, `http://localhost:3000` and `https://localhost:3000` are allowed.

Override the allowed origin by modifying `allowedOrigins()` in [internal/api/router.go](internal/api/router.go).

### Security headers

Every response includes:
- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `X-XSS-Protection: 1; mode=block`
- `Referrer-Policy: strict-origin-when-cross-origin`
- `Content-Security-Policy` (restrictive default)
- `Strict-Transport-Security` (HSTS, 1 year, includeSubDomains)

---

## Troubleshooting

### Server won't start — "JWT_SECRET must be at least 32 characters"

Your `.env` file has the placeholder value. Generate a real secret:

```bash
echo "JWT_SECRET=$(openssl rand -base64 48)" >> .env
```

### "invalid enrollment key" when registering an agent

- Confirm the API key record exists in the database with `permissions` containing `agent:register`
- Confirm the key has not expired (`expires_at IS NULL OR expires_at > NOW()`)
- Confirm `active = TRUE`

### Agent shows as `offline` immediately

The agent heartbeat TTL is 90 seconds by default. If your agent is sending heartbeats but still shows offline, check:
- The agent is using the correct token (`X-Agent-Token` header)
- The server is reachable from the agent (firewall, DNS)
- Server logs: `docker compose logs server --follow`

### Events page is empty even after agents send events

Events require GCP BigQuery to be configured. Without `GCP_PROJECT_ID`, the event store is a no-op. The server returns HTTP 202 (accepted) but discards the data.

To confirm: look for `GCP_PROJECT_ID not set — BigQuery and Pub/Sub disabled` in the server logs.

### Dashboard chart shows all zeros

This is expected when no events have been ingested yet. The chart shows real-time data — once agents start sending events and they flow through the pipeline, the chart populates.

### "account temporarily locked" on login

Too many failed login attempts. Wait 15 minutes, or reset directly in the database:

```sql
UPDATE users SET login_attempts = 0, locked_until = NULL WHERE email = 'your@email.com';
```

### Docker healthcheck shows "unhealthy"

The production container runs on `scratch` (no shell, no wget). The healthcheck in `docker-compose.yml` uses `wget` which is not available in the scratch image. The container still runs correctly — the healthcheck failure is cosmetic for the production single-binary image. If you require a passing healthcheck, use a minimal base image (e.g. `distroless/static`) with `curl` or switch to a TCP check.

### Frontend returns blank page after login

This is the known dashboard flash bug. It means the `/api/v1/auth/me` response is missing the `email` field. Verify the `Me` handler in `internal/api/handlers/auth.go` queries the users table (not just the JWT claims).

---

## Development Guide

### Project structure

```
gosiem/
├── cmd/server/         Go server entrypoint
├── internal/
│   ├── api/
│   │   ├── handlers/   HTTP handlers (auth, agents, alerts, events, playbooks, health)
│   │   ├── middleware/ JWT auth, CSRF, rate limiter, security headers, request logger
│   │   └── router.go   chi router wiring
│   ├── auth/           JWT, sessions (Redis), password hashing
│   ├── config/         Env-based config loader
│   ├── crypto/         Token generation, SHA-256 hashing
│   ├── db/
│   │   └── migrations/ PostgreSQL schema (001_initial.sql)
│   ├── gcp/            Pub/Sub client wrapper
│   ├── models/         Go structs matching DB tables
│   ├── siem/
│   │   ├── correlation/ Alert correlation engine
│   │   ├── ingestion/   Pub/Sub → EventStore pipeline
│   │   └── storage/     EventStore interface + BigQuery + NopEventStore
│   ├── soar/
│   │   └── executor/   Playbook run executor
│   └── static/         Embedded frontend FS (prod/dev build tags)
├── pkg/
│   ├── logger/         zap logger init
│   └── version/        Version/commit strings
├── web/                React + TypeScript frontend
│   ├── src/
│   │   ├── components/ Layout, Toast, Skeleton, ErrorBoundary
│   │   ├── hooks/      useAuth
│   │   ├── lib/        api.ts (fetch wrapper with CSRF + auto-refresh)
│   │   ├── pages/      Dashboard, Alerts, Agents, Events, Playbooks, Login
│   │   └── types/      TypeScript interfaces matching Go models
│   └── vite.config.ts  Dev server + proxy config
├── Dockerfile          3-stage: node → golang → scratch
├── docker-compose.yml      Production (postgres + redis + server)
└── docker-compose.dev.yml  Development (+ Vite frontend)
```

### Running tests

```bash
# Go tests
go test ./...

# Frontend type check
cd web && npx tsc --noEmit

# Frontend lint
cd web && npx eslint src/
```

### Adding a new API endpoint

1. Add the handler method to the appropriate file in `internal/api/handlers/`
2. Register the route in `internal/api/router.go`
3. Add the corresponding TypeScript type in `web/src/types/index.ts`
4. Call the endpoint from a page component using `apiJSON` from `web/src/lib/api.ts`

### Building the production binary locally (without Docker)

```bash
# Build frontend first
cd web && npm ci && npm run build && cd ..

# Copy dist into the embed path
cp -r web/dist internal/static/dist/

# Build with prod tag
go build -tags prod -trimpath -ldflags="-w -s" -o gosiem-server ./cmd/server
```

### Resetting the database

```bash
# WARNING: destroys all data
docker compose down -v
docker compose up -d
```

The `docker-entrypoint-initdb.d` mount automatically re-runs `001_initial.sql` when the volume is empty.
