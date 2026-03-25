# Maintainer Getting Started

## Goal

Keep the embedded bundle, CLI behavior, and documentation aligned inside
`gh-multiagent`.

## Bounded contexts

- `CLI Runtime`: `internal/cliruntime/app` and `internal/cliruntime/workspace`
- `Embedded Bundle`: `internal/embeddedbundle/assets`,
  `internal/embeddedbundle/profile`, and `internal/embeddedbundle/render`
- `Shared Kernel`: `internal/sharedkernel`

## Recommended cycle

1. Start with tests that freeze the intended behavior before changing runtime,
   bundle, or docs.
2. Update the owning bounded context only after the failing test exists.
3. Run `make setup`.
4. Run `make lint`.
5. Run `make test`.
6. Run `make build`.
7. Run `go run . doctor --json`.
8. Optionally reinstall the extension locally with `make build-local` followed by `gh extension install . --force`.
9. Smoke-check the binary with commands such as `gh multiagent version`,
   `gh multiagent help`, or a local `init/sync/doctor` flow.

## Expected result

- `gh-multiagent` remains the only editable source of truth.
- Bundle assets and renderer behavior stay aligned.
- Consumer repositories continue using only `gh multiagent init`, `sync`, and
  `doctor`.
- Every accepted change follows `TDD -> make setup/lint/test/build -> doctor`.
- Feature work is integrated through `dev` before any promotion to `main`.
