# Reef Roadmap

This roadmap is intentionally conservative. It reflects the direction suggested by the current codebase, not a marketing wishlist.

## Current Foundation

Reef already has:

- a modular Go backend with an `observer` module
- a built-in React Console
- transcript scanning, archive awareness, and session fusion
- gateway health and log access
- pricing management
- system prompt inspection
- an optional probe installation and event ingestion path

## Near Term

### Product

- make setup and deployment easier for first-time operators
- improve operator-facing error messages and recovery paths
- harden token-based access control and deployment defaults

### Observability

- expand anomaly and event workflows around sessions, tools, and runtime diagnostics
- improve log streaming behavior and historical log handling
- expose more source-backed metrics cleanly through the API

### Quality

- add frontend and probe test coverage
- tighten end-to-end validation for embedded assets and install flows
- document release and upgrade procedures more explicitly

## Medium Term

### Platform

- evolve the observer module into a stronger operational control plane
- improve multi-agent and multi-environment handling
- deepen configuration and lifecycle workflows exposed through the Console

### Integrations

- provide clearer API references and integration examples
- make external automation easier around sessions, health, and operations

## Longer Term

The module structure leaves room for additional product areas beyond observation. Longer-term work may include:

- deployment-oriented modules
- richer configuration management
- broader operational tooling around agent fleets

## What Will Not Change

These principles are stable:

- Reef should remain useful without Reef Probe.
- Local state remains a first-class data source.
- The Console should reflect the same APIs available to external clients.
- Documentation should stay source-backed and operationally clear.
