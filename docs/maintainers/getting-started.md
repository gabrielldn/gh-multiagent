# Maintainer Getting Started

## Goal

Keep the embedded bundle, CLI behavior, and documentation aligned inside
`gh-multiagent`.

## Recommended cycle

1. Update the Go runtime, embedded assets, or docs.
2. Run `make setup`.
3. Run `make lint`.
4. Run `make test`.
5. Run `make build`.
6. Optionally reinstall the extension locally with `make build-local` followed by `gh extension install . --force`.
7. Smoke-check the binary with commands such as `gh multiagent version`,
   `gh multiagent help`, or a local `init/sync/doctor` flow.

## Expected result

- `gh-multiagent` remains the only editable source of truth.
- Bundle assets and renderer behavior stay aligned.
- Consumer repositories continue using only `gh multiagent init`, `sync`, and
  `doctor`.
- Feature work is integrated through `dev` before any promotion to `main`.
