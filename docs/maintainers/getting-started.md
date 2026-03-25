# Maintainer Getting Started

## Goal

Keep the embedded bundle, CLI behavior, and documentation aligned inside
`gh-multiagent`.

## Recommended cycle

1. Update the Go runtime, embedded assets, or docs.
2. Run `go test ./...`.
3. Run `make build-local`.
4. Optionally reinstall the extension locally with `gh extension install . --force`.
5. Smoke-check the binary with commands such as `gh multiagent version`,
   `gh multiagent help`, or a local `init/sync/doctor` flow.

## Expected result

- `gh-multiagent` remains the only editable source of truth.
- Bundle assets and renderer behavior stay aligned.
- Consumer repositories continue using only `gh multiagent init`, `sync`, and
  `doctor`.
