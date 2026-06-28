# Canary

A self-hosted uptime monitor built from scratch. Canary pings HTTP/HTTPS endpoints on a configurable schedule, tracks response times, maintains a status state machine (UP / DEGRADED / DOWN), and surfaces everything through a real-time dashboard.

<br/>

<p align="center">
  <img src="screenshots/01-dashboard-up.png" alt="Canary dashboard – all monitors up" width="100%"/>
</p>

---

## What it does

- **Schedules pings** on a per-URL interval (default 30 s, configurable down to seconds)
- **Classifies each result** into one of four states: `PENDING → UP / DEGRADED / DOWN`
- **DEGRADED** fires when a URL responds slowly — above a per-URL response-time threshold — before any full outage
- **DOWN** fires after N consecutive failures — configurable threshold per URL
- **Recovers automatically** — status flips back to UP as soon as the endpoint responds correctly again
- **Stores every ping** in an append-only `ping_results` table; draws a response-time chart from the history
- **Writes alert records** to an `alerts` table on every status transition, ready for a delivery layer (email, Slack, webhook) to consume via outbox pattern
- **Detects stuck workers** — in-flight pings older than a configurable threshold are automatically reclaimed by the next scheduler poll

---

## Screenshots

### Dashboard states

<table>
  <tr>
    <td align="center"><b>All monitors up</b></td>
    <td align="center"><b>Degraded (slow response)</b></td>
    <td align="center"><b>Down (repeated failures)</b></td>
  </tr>
  <tr>
    <td><img src="screenshots/01-dashboard-up.png" alt="Dashboard – UP"/></td>
    <td><img src="screenshots/02-dashboard-degraded.png" alt="Dashboard – DEGRADED"/></td>
    <td><img src="screenshots/03-dashboard-down.png" alt="Dashboard – DOWN"/></td>
  </tr>
</table>

### Monitor detail

<p align="center">
  <img src="screenshots/04-detail-up.png" alt="Detail page – UP with chart and ping history" width="80%"/>
</p>

The detail page shows the response-time chart (SVG, no charting library), per-ping status derived from the response-time threshold, and a full recent-ping table.

### DEGRADED detail — chart spike + per-row status

<p align="center">
  <img src="screenshots/06-detail-degraded.png" alt="Detail page – DEGRADED with amber rows" width="80%"/>
</p>

Individual pings are classified as **Up / Degraded / Down** by comparing `response_time_ms` against the URL's `response_time_threshold_ms`, so you can see exactly which requests triggered the state change.

### Adding a monitor

<table>
  <tr>
    <td><img src="screenshots/07-add-monitor-dialog.png" alt="Add monitor dialog"/></td>
    <td><img src="screenshots/08-add-monitor-advanced.png" alt="Add monitor – advanced options"/></td>
  </tr>
  <tr>
    <td align="center">Simple form — just a URL</td>
    <td align="center">Advanced options expanded</td>
  </tr>
</table>

---

## Architecture

### The monitoring engine

The core is a three-stage pipeline running entirely in-process:

```
┌─────────────┐   jobs chan   ┌─────────────┐  results chan  ┌──────────────────┐
│  Scheduler  │ ────────────► │ Worker Pool │ ─────────────► │ Result Processor │
└─────────────┘               └─────────────┘                └──────────────────┘
       │                             │                                │
  polls DB every 5s          10 goroutines,                  saves ping result,
  FetchAndMarkInFlight        one HTTP ping each              updates status,
  (atomic UPDATE...RETURNING)  per-URL timeout                writes alert record
```

**Scheduler** — polls `url_schedule` every 5 s with a single `UPDATE ... RETURNING` query that atomically claims all rows whose `next_ping_at ≤ now()`. This avoids a separate SELECT+UPDATE race. It also reclaims any in-flight pings stuck longer than 2 minutes (worker crash recovery). Jobs are dispatched to the channel with a non-blocking send — if the channel is full the ping is skipped and will be retried on the next poll.

**Worker Pool** — 10 goroutines each pull from the jobs channel. Each ping gets its own `context.WithTimeout` (per-URL `ping_timeout_ms`) against a shared `*http.Client` with a shared transport (connection reuse). Timeouts are detected via `urlErr.Timeout()` and recorded separately from hard failures.

**Result Processor** — receives each `PingResult` and runs a transaction that:
1. Inserts the ping result row
2. Advances the schedule (`next_ping_at = now() + interval`)
3. Evaluates the state machine → new status
4. Updates `urls.current_status`
5. Writes an `alerts` row if status changed (outbox pattern, ready for a delivery worker)

### State machine

```
           ┌──────────────────── recovered ─────────────────────┐
           │                                                     │
        PENDING ──► UP ──────────────────────────────────────► DOWN
                    │   response_time > threshold                ▲
                    ▼                                            │
                DEGRADED ── consecutive_failures ≥ threshold ───┘
                    │
                    └──── recovered ────► UP
```

- A URL starts as `PENDING` (no pings yet)
- Each result is classified: reachable + fast → UP, reachable + slow → DEGRADED, not reachable → failure
- DOWN requires N consecutive failures (default 3) to avoid flapping on transient errors
- Recovery is immediate — a single successful ping restores UP

### Database schema

```
urls                        url_schedule (1:1)
──────────────────────      ──────────────────────────────────
id UUID PK                  url_id UUID FK → urls.id UNIQUE
address TEXT UNIQUE         next_ping_at TIMESTAMPTZ  ← scheduler target
interval INT                in_flight BOOL
threshold_value INT         in_flight_since TIMESTAMPTZ
current_status TEXT         last_pinged_at TIMESTAMPTZ
response_time_threshold_ms  consecutive_failures INT
ping_timeout_ms             interval, threshold_value,
created_at TIMESTAMPTZ      response_time_threshold_ms,
                            ping_timeout_ms

ping_results                alerts (outbox)
──────────────────────      ──────────────────────────────────
id UUID PK                  id UUID PK
url_id UUID FK              url_id UUID FK
reachable BOOL              old_status TEXT
status_code INT             new_status TEXT
response_time_ms INT        sent_at TIMESTAMPTZ (NULL = pending)
timed_out BOOL              attempts INT
checked_at TIMESTAMPTZ      created_at TIMESTAMPTZ
```

`url_schedule` is denormalized — `interval`, `threshold_value`, etc. are copied from `urls` at creation so the worker pool receives a fully self-contained `URLSchedule` struct with no secondary lookup.

### Cross-package transaction

Creating a URL spans two packages (`url/infra` and `monitor/infra`). Both repositories implement against the same `pgx.Tx`, opened by a `PostgresCreateURLTxManager` that lives in `monitor/infra` (which may import `url/infra`, not the reverse). The use case receives a `TxManager` interface and never knows about `pgx` directly.

---

## Tech stack

| Layer | Choice | Why |
|---|---|---|
| Language | Go 1.25 | Goroutines fit the concurrent ping model naturally |
| Database | PostgreSQL 16 | `UPDATE...RETURNING` for atomic scheduler claims; `TIMESTAMPTZ` for ping scheduling |
| SQL | sqlc | Type-safe Go from SQL — no ORM magic, no runtime reflection |
| Migrations | golang-migrate | Plain SQL files, version-tracked |
| HTTP router | go-chi | Lightweight, idiomatic, middleware-friendly |
| Frontend | Next.js 16 (App Router) | Server components fetch directly from the Go API; no separate BFF needed |
| UI components | shadcn/ui + @base-ui/react | Unstyled primitives, full control |
| Styling | Tailwind CSS v4 | Dark grid theme, CSS variables for status colours |
| Charts | Hand-rolled SVG | No charting library; a `<polyline>` + gradient fill is enough |

---

## Getting started

### Prerequisites

- Go 1.25+
- Docker + Docker Compose (for Postgres)
- Node.js 20+ (for the frontend)
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI

### 1. Start the database

```bash
docker compose up -d db
```

### 2. Run migrations

```bash
migrate -path db/migrations \
        -database "postgres://canary:canary@localhost:5432/canary?sslmode=disable" \
        up
```

Or use the Makefile shortcut:

```bash
make migrate-up
```

### 3. Start the backend

```bash
DATABASE_URL="postgres://canary:canary@localhost:5432/canary?sslmode=disable" \
PORT=8080 \
go run ./cmd/canary
```

Or:

```bash
make dev   # starts DB + migrates + runs server
```

### 4. Start the frontend

```bash
cd web
npm install
npm run dev   # http://localhost:3000
```

The frontend talks to the Go API at `http://localhost:8080` by default. Override with:

```bash
API_URL=http://your-backend:8080 npm run dev
```

---

## REST API

| Method | Path | Description |
|---|---|---|
| `POST` | `/urls` | Add a new monitor |
| `GET` | `/urls` | List all monitors with current status |
| `GET` | `/urls/:id` | Get a single monitor |
| `GET` | `/urls/:id/ping-results?limit=N` | Recent ping history (default 50) |

### POST /urls

```json
{
  "address": "https://example.com",
  "interval": 30,
  "threshold_value": 3,
  "response_time_threshold_ms": 3000,
  "ping_timeout_ms": 10000
}
```

All fields except `address` are optional and default to the values shown above.

### GET /urls response shape

```json
[
  {
    "id": "3d84f719-...",
    "address": "https://example.com",
    "status": "UP",
    "interval": 30,
    "threshold_value": 3,
    "response_time_threshold_ms": 3000,
    "last_pinged_at": "2026-06-28T14:49:31Z",
    "latest_response_time_ms": 142,
    "created_at": "2026-06-28T14:46:32Z"
  }
]
```

---

## Project structure

```
01-canary/
├── cmd/canary/          # main, wiring (monitor engine, URL domain, HTTP server)
├── db/
│   ├── migrations/      # golang-migrate SQL files
│   └── queries/         # sqlc input SQL
├── internal/
│   ├── api/rest/        # chi router, handlers, request/response types
│   ├── monitor/
│   │   ├── domain/      # URLSchedule, PingResult
│   │   ├── engine/      # Scheduler, WorkerPool, ResultProcessor, Engine
│   │   ├── infra/       # sqlc-generated code, repository impls, pinger, tx managers
│   │   └── usecases/    # get_due_urls, process_result, get_ping_results
│   └── url/
│       ├── domain/      # URL, URLSummary, Status
│       ├── infra/       # sqlc-generated code, PostgresURLRepository
│       └── usecases/    # create_url, list_urls, get_url
├── pkg/
│   ├── config/          # env-based config
│   └── result/          # Result[T] type for explicit error handling
├── testserver/          # Controllable Python test server (port 9090)
│   ├── main.py          # HTTP server — reads /tmp/canary-test-mode
│   └── cycle.py         # Automated state cycler for demo/testing
├── screenshots/         # UI screenshots for documentation
└── web/                 # Next.js 16 frontend
    ├── app/
    │   ├── page.tsx           # Dashboard (server component)
    │   ├── actions.ts         # Server action: create monitor
    │   └── urls/[id]/page.tsx # Monitor detail (server component)
    ├── components/
    │   ├── status-badge.tsx   # UP/DEGRADED/DOWN/PENDING badge
    │   ├── response-chart.tsx # SVG line chart
    │   ├── add-url-dialog.tsx # @base-ui Dialog + useActionState
    │   └── auto-refresh.tsx   # router.refresh() on interval
    └── lib/
        ├── api.ts             # Typed fetch helpers
        └── utils.ts           # cn, timeAgo, fmtDate
```

---

## Design notes

**Why `UPDATE...RETURNING` for scheduling?**
A naive `SELECT ... WHERE next_ping_at <= now()` followed by an `UPDATE` has a race window where two scheduler instances (or two polls) can claim the same row. The single-statement form is atomic — the database resolves the race, not the application.

**Why copy config fields into `url_schedule`?**
The worker pool needs `ping_timeout_ms`, `response_time_threshold_ms`, etc. to do its job. Joining back to `urls` for every ping adds a round-trip. Denormalizing into `url_schedule` means the scheduler's fetch returns a fully self-contained work item.

**Why is DEGRADED a status rather than just a slow response label?**
Because it affects alerting. A site that responds in 5 s every ping is a different operational concern than one that doesn't respond at all, and on-call teams need to be able to route them differently. The state machine treats DEGRADED as a first-class status with its own threshold.

**Why the outbox pattern for alerts?**
Writing the alert record inside the same transaction as the status update makes the two inseparable — if the transaction commits, the alert exists; if it rolls back, neither change persists. A separate delivery goroutine can then pick up unsent alerts without any risk of sending an alert for a status change that was never actually saved.

---

## What's not built yet

- **Alert delivery** — the `alerts` table and outbox pattern are wired up; a delivery worker that sends email/Slack/webhook is the natural next step
- **Authentication** — the API and dashboard are unauthenticated; add a middleware layer before exposing publicly
- **Multi-region** — the scheduler and workers run in a single process; sharding by region would require distributed locking or a work-queue

---

## Running the test server

A small Python server at `testserver/` lets you observe status transitions in the dashboard without needing to take a real service down:

```bash
# Start it (port 9090)
python3 testserver/main.py

# Control its behaviour at runtime
echo normal   > /tmp/canary-test-mode   # 200 OK — UP
echo slow     > /tmp/canary-test-mode   # 4s delay — DEGRADED
echo veryslow > /tmp/canary-test-mode   # 8s delay — DEGRADED
echo error    > /tmp/canary-test-mode   # 500 — DOWN (after threshold failures)
echo timeout  > /tmp/canary-test-mode   # hangs — DOWN (ping timeout)

# Or run the automated cycle (UP → DEGRADED → DOWN → UP...)
python3 testserver/cycle.py
```

Add `http://localhost:9090` as a monitor via the dashboard and watch the state machine react in real time.
