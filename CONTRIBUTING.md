# Contributing to Reef

## Principles

Reef is an operational product. Contributions should optimize for:

- correctness over novelty
- operator clarity over hidden magic
- source-backed documentation over aspirational wording
- incremental changes that keep the system runnable end to end

If docs and code disagree, the code wins. Update the docs in the same change.

## Before You Start

Recommended local environment:

- Go `1.22+`
- Node.js `22+`
- `pnpm` `10+`

Install dependencies:

```bash
pnpm install
```

Optional helper tools:

```bash
make install-tools
```

## Common Workflows

Build everything:

```bash
make build
```

Run checks:

```bash
make lint
make test
```

Local development with mock data, backend hot reload, and Vite:

```bash
make dev
```

## Contribution Expectations

- Keep changes focused. Split unrelated work into separate commits.
- Preserve the optional nature of Reef Probe. Reef must remain useful without it.
- When changing APIs or UI behavior, update the relevant docs in the same PR.
- Prefer explicit error handling and stable data contracts over convenience shortcuts.
- Avoid introducing documentation claims that are not visible in the codebase today.

## Backend Notes

- Backend modules implement a common lifecycle and route registration model.
- `internal/modules/observer` is the current production module. Treat it as the source of truth for runtime behavior.
- Changes that affect session fusion, reader logic, or pricing should come with tests when practical.

## Frontend Notes

- The Console is a real operator surface, not a demo shell.
- Favor clarity, stable layout, and dense but readable information display.
- Keep visual changes consistent with the existing UI system.

## Probe Notes

- Probe changes affect installation, embedding, and runtime diagnostics.
- If a probe-facing change alters the API contract or setup steps, update `README.md` and `DEVELOPMENT.md`.

## Pull Request Checklist

- The branch builds successfully.
- Relevant tests or checks were run locally.
- User-facing behavior changes are documented.
- New config keys, ports, or files are called out explicitly.
- The change avoids unrelated cleanup unless that cleanup is required to make the diff understandable.

## Reporting Security Issues

Do not open public issues for security-sensitive problems. Use the process in [SECURITY.md](SECURITY.md).
