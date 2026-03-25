# Maintainer Workflow

## Source of truth

- In consumer repositories, `AGENTS.md` is the source of truth.
- In this repository, the source of truth is the combination of:
  - CLI runtime under `internal/cliruntime/app` and `internal/cliruntime/workspace`
  - embedded bundle contexts under `internal/embeddedbundle/assets`,
    `internal/embeddedbundle/profile`, and `internal/embeddedbundle/render`
  - shared value types under `internal/sharedkernel`
  - repository documentation and tests

## Recommended cycle in adopting projects

1. Edit `AGENTS.md`.
2. Run `gh multiagent sync`.
3. Run `gh multiagent doctor`.
4. Revalidate that the project's real quality gates and ownership rules still
   match the generated layer.

## Recommended cycle in this repository

1. Start with a failing test that protects the intended runtime or bundle behavior.
2. Edit only the owning bounded context and keep cross-context contracts explicit.
3. Run `make setup`.
4. Run `make lint`.
5. Run `make test`.
6. Run `make build`.
7. Run `go run . doctor --json`.
8. Smoke-check the local extension install when behavior or help output changed.
9. Merge validated work into `dev` first; promote to `main` only after the integration branch is healthy.

## How to avoid drift

- Never treat a second repository as the canonical owner of bundled assets.
- Keep profile README files, CI snippets, and examples aligned with the
  renderer defaults and profile metadata.
- Update tests whenever bundle structure, generated file metadata, profile
  contents, or CLI routing changes.
