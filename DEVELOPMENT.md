# Development Guide

## Source-First Orientation

Reef should be understood from the implementation outward:

- `cmd/reef` is the executable entrypoint.
- `internal/core` provides module registration and HTTP serving.
- `internal/modules/observer` is the current product.
- `console` is the operator UI.
- `probe` is the optional OpenClaw extension.

The root `README.md` explains the product. This file explains how the repo actually works.

## Runtime Model

### Backend

`cmd/reef/main.go` supports two modes:

- normal server mode
- `mock` mode for generating demo data

The server:

- loads YAML config
- optionally serves the embedded console
- registers the observer module
- starts the HTTP server
- shuts down cleanly on `SIGINT` / `SIGTERM`

### Observer Module

The observer module is the current operational core.

It combines:

- OpenClaw `sessions.json` indexes
- transcript files (`*.jsonl`)
- archived transcripts (`*.jsonl.reset.*`)
- gateway health and logs
- optional Reef Probe events
- model pricing metadata

The fused output is exposed through `/api/observer/*`.

## Important Code Paths

### Boot and Embedding

- `cmd/reef/main.go`
- `cmd/reef/embed.go`
- `console/embed.go`
- `probe/embed.go`

Release builds embed the console and probe artifacts into the Go binary.

### Observer Internals

- `internal/modules/observer/module.go`
- `internal/modules/observer/api/`
- `internal/modules/observer/reader/`
- `internal/modules/observer/fusion/`
- `internal/modules/observer/pricing/`
- `internal/modules/observer/gateway/`
- `internal/modules/observer/enhancement/`

### Frontend

- `console/src/App.tsx`
- `console/src/components/`
- `console/src/pages/`
- `console/src/api.ts`

### Probe

- `probe/src/index.ts`
- `probe/src/service.ts`

## Local Development

### 1. Install dependencies

```bash
pnpm install
```

### 2. Optional helper tools

```bash
make install-tools
```

This installs:

- `golangci-lint`
- `air`

### 3. Build everything

```bash
make build
```

### 4. Run the all-in-one dev workflow

```bash
make dev
```

What it does:

- generates a temporary config that points Reef at `/tmp/reef-mock-openclaw`
- starts the mock OpenClaw data generator
- starts the Go server through `air`
- starts the Vite console dev server

### 5. Run pieces manually

Mock data:

```bash
go run ./cmd/reef mock --dir /tmp/reef-mock-openclaw --sessions 5 --interval 3s
```

Backend:

```bash
go run ./cmd/reef --config /tmp/reef-dev.yaml
```

Console only:

```bash
pnpm --dir console dev
```

## Build and Test Matrix

Workspace level:

```bash
pnpm build
pnpm lint
pnpm test
```

Make targets:

```bash
make build
make lint
make test
```

Direct package commands:

```bash
go test ./...
pnpm --dir console build
pnpm --dir probe build
```

Current reality in the repo:

- Go packages have real tests in parts of the reader and fusion layers.
- `console` and `probe` currently have placeholder `test` scripts.

## Configuration Model

Static config comes from YAML.

Runtime-updatable settings are persisted by the observer module into:

```text
<openclaw-state-dir>/reef-runtime.json
```

This currently stores:

- gateway URL / token / password
- state directory override
- access mode
- access token

Custom pricing overrides default to:

```text
configs/model-pricing.json
```

## Ports

Default ports used in code today:

- Reef HTTP server: `9520`
- Reef Probe receiver: `9521`
- OpenClaw gateway example URL in UI/config: `http://localhost:18789`

## API and UI Coupling

The Console uses the same observer APIs exposed to external clients. When changing:

- response shapes
- route names
- pagination / sorting behavior
- setup and settings behavior

check both:

- backend handlers in `internal/modules/observer/api`
- frontend consumers in `console/src/api.ts` and `console/src/pages/*`

## Probe Installation Model

The probe installer currently:

- writes embedded probe files into `<stateDir>/extensions/reef-probe`
- checks for the `openclaw` CLI
- attempts `openclaw plugins enable reef-probe`
- attempts disable on uninstall

That means packaging changes must be validated across:

- `probe/`
- `probe/embed.go`
- `internal/modules/observer/enhancement/installer.go`

## Documentation Standard

For this project, public docs should:

- describe the product from the implementation that exists today
- avoid promising behavior that is not visible in source
- prefer operator workflows, architecture, and setup clarity

If you add a new feature surface, update the relevant docs in the same change.
