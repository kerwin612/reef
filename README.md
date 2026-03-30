# Reef

<p align="center">
  <img src="assets/brand/reef-logo.svg" alt="Reef logo" width="420" />
</p>

<p align="center">
  Observability and operations for OpenClaw-based agent systems.
</p>

<p align="center">
  <a href="README.zh-CN.md">中文 README</a>
  ·
  <a href="DEVELOPMENT.md">Development Guide</a>
  ·
  <a href="CONTRIBUTING.md">Contributing</a>
  ·
  <a href="ROADMAP.md">Roadmap</a>
  ·
  <a href="SECURITY.md">Security</a>
</p>

## Why Reef

Reef exists for teams that already rely on OpenClaw agents in real workflows and need operational clarity:

- What happened in a session, including tool calls, parameters, results, and timestamps
- How much usage and model cost a workload created
- Which tools are failing or slowing down
- Whether a live session is stuck, looping, or otherwise unhealthy

Reef turns local OpenClaw runtime artifacts into a single operator-facing service. It reads session data close to where it is produced, fuses that data with optional runtime diagnostics, and exposes the result through a REST API and a built-in web console.

## What Reef Ships Today

Reef is a single binary with three practical pieces:

| Component | Role | Stack |
| --- | --- | --- |
| `reef` | Core service: scans local state, fuses data, serves REST APIs and the embedded UI | Go |
| `Reef Console` | Browser UI for operators | React + Vite |
| `Reef Probe` | Optional OpenClaw plugin for runtime events not present on disk | TypeScript |

Current capabilities, based on the source tree:

- Session inventory with pagination, status, type inference, participants, token usage, file size, and cost estimates
- Session detail replay with message timeline, tool calls, skills, archives, and kill-session action
- Dashboard with service health, recent logs, model distribution, tool statistics, and top skills
- Tool analytics across sessions
- System prompt extraction and section breakdown
- Pricing management with built-in model pricing plus custom overrides
- Gateway health checks, recent log fetches, and log streaming
- Optional runtime event intake through Reef Probe, including anomaly-oriented event views

## Architecture

```text
OpenClaw state dir
  ├─ agents/*/sessions/sessions.json
  ├─ agents/*/sessions/*.jsonl
  ├─ agents/*/sessions/*.jsonl.reset.*
  └─ extensions/reef-probe/            (optional)

                │
                │ local scan + incremental parsing
                ▼
         Reef observer module
  ├─ transcript scanner cache
  ├─ session fusion and pricing
  ├─ gateway health/log client
  ├─ optional probe event receiver
  └─ REST API under /api/observer/*

                │
                ├─ serves embedded React console on /
                └─ exposes machine-readable endpoints for integrations
```

Design choices visible in the code:

- Reef reads local state instead of depending on a remote transcript service.
- Probe data is optional. Reef still works from disk alone.
- The backend is modular. `observer` is the first production module.
- The shipping binary embeds both the console and probe distribution assets.

## Quick Start

### Prerequisites

- Go `1.22+`
- Node.js `22+`
- `pnpm` `10+`
- An OpenClaw state directory if you want to inspect real sessions

Clone the repository, then install workspace dependencies:

```bash
pnpm install
```

### Build the project

```bash
make build
```

This builds:

- `console/dist`
- `probe/dist`
- `bin/reef`

### Run Reef against a real OpenClaw state directory

Create a config file:

```yaml
server:
  host: "0.0.0.0"
  port: 9520

modules:
  observer:
    openclaw:
      stateDir: "/path/to/.openclaw"
    scan:
      intervalSeconds: 10
      headTailThreshold: 500
```

Start the service:

```bash
./bin/reef --config ./reef.yaml
```

Then open:

```text
http://localhost:9520
```

### Run a local demo with generated mock data

Terminal 1:

```bash
go run ./cmd/reef mock --dir /tmp/reef-mock-openclaw --sessions 5 --interval 3s
```

Create a temporary config:

```yaml
server:
  port: 9520

modules:
  observer:
    openclaw:
      stateDir: "/tmp/reef-mock-openclaw"
    scan:
      intervalSeconds: 5
      headTailThreshold: 500
```

Terminal 2:

```bash
go run ./cmd/reef --config /tmp/reef-dev.yaml
```

Open `http://localhost:9520` and watch the mock sessions evolve.

### Frontend and hot-reload development

The repo already includes a multi-process development shortcut:

```bash
make dev
```

It starts:

- a mock session generator
- the Go backend through `air`
- the Vite console dev server

Install helper tooling first if needed:

```bash
make install-tools
```

## Configuration

Use [`configs/reef.example.yaml`](configs/reef.example.yaml) as the starting point.

Important configuration knobs reflected in code today:

| Key | Meaning |
| --- | --- |
| `server.host` | Bind address for the Reef HTTP server |
| `server.port` | Reef HTTP port, default `9520` |
| `server.token` | Optional Bearer token for API access |
| `modules.observer.openclaw.stateDir` | OpenClaw state directory; defaults to `~/.openclaw` when empty |
| `modules.observer.openclaw.gateway.*` | Gateway connection settings |
| `modules.observer.scan.intervalSeconds` | Refresh interval for session rescans |
| `modules.observer.scan.headTailThreshold` | File-size threshold that switches transcript parsing into head-tail mode |
| `modules.observer.enhancement.listenPort` | Reef Probe receiver port, default `9521` |
| `modules.observer.pricing.configPath` | JSON file for custom model pricing overrides |

Runtime settings edited from the Console are persisted in `<stateDir>/reef-runtime.json`.

When token auth is enabled, send:

```http
Authorization: Bearer <token>
```

## Reef Probe

Reef Probe is optional. It exists to capture runtime signals that are not present in the transcript files.

What Probe adds today:

- runtime diagnostic event intake
- message-oriented enhancement events
- richer session metadata when available
- event views for operator investigation

How installation works in the current implementation:

- Reef copies the embedded probe package into `<openclaw-state-dir>/extensions/reef-probe`
- Reef tries to enable the plugin through the `openclaw` CLI when that binary is available in `PATH`
- the Settings page can install or remove the probe through the API

Probe-related endpoints listen through the observer enhancement receiver, default port `9521`.

## API Surface

Reef currently exposes:

- `GET /healthz`
- `GET /api/observer/dashboard/overview`
- `GET /api/observer/sessions`
- `GET /api/observer/sessions/{key}`
- `GET /api/observer/sessions/{key}/archives`
- `GET /api/observer/sessions/{key}/system-prompt`
- `GET /api/observer/metrics/tools`
- `GET /api/observer/logs`
- `GET /api/observer/logs/stream`
- `GET /api/observer/pricing`
- `GET /api/observer/enhancement/status`

The embedded Console uses the same APIs that external integrations can use.

## Repository Layout

```text
cmd/reef/                         main entrypoint and mock runner
internal/core/                    server and module infrastructure
internal/modules/observer/        current production module
console/                          React console
probe/                            OpenClaw plugin source
configs/                          example config and pricing file
scripts/                          developer helper scripts
testdata/                         fixtures for reader and fusion tests
```

## Development Notes

Source-first facts worth knowing before changing the project:

- The backend module boundary is explicit: each module registers routes and has `Start` / `Stop`.
- The observer module fuses `sessions.json`, live transcripts, archive files, gateway state, and optional probe events.
- Transcript scanning is incremental and falls back to head-tail parsing for larger files.
- Model pricing is fuzzy-matched and supports custom overrides on top of built-in defaults.
- The shipped Go binary embeds the console and probe artifacts. Release builds are not just backend builds.

More detail lives in [DEVELOPMENT.md](DEVELOPMENT.md).

## Roadmap

Reef is already useful as an operator console, but the code structure points to a larger platform direction.

Near-term priorities:

- stronger packaging and release workflows
- sharper operational alerting and event handling
- better test coverage for the frontend and probe packages
- more polished API documentation and deployment guidance

Longer-term direction:

- additional operational modules beyond `observer`
- richer automation around configuration and lifecycle management
- tighter multi-environment and team-oriented workflows

See [ROADMAP.md](ROADMAP.md) for the maintained version.

## Contributing

Contributions are welcome. Start here:

- [CONTRIBUTING.md](CONTRIBUTING.md)
- [DEVELOPMENT.md](DEVELOPMENT.md)
- [SECURITY.md](SECURITY.md)
- [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)

## License

Reef is released under the [Apache License 2.0](LICENSE).
