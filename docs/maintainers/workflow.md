# Maintainer Workflow

## Source of truth

- In consumer repositories, `AGENTS.md` is the source of truth.
- In this repository, the source of truth is the combination of:
  - Go runtime and renderer logic
  - embedded assets under `internal/multiagent/assets/`
  - repository documentation and tests

## Recommended cycle in adopting projects

1. Edit `AGENTS.md`.
2. Run `gh multiagent sync`.
3. Run `gh multiagent doctor`.
4. Revalidate that the project's real quality gates and ownership rules still
   match the generated layer.

## Recommended cycle in this repository

1. Edit the Go runtime, embedded assets, or docs.
2. Run `make setup`.
3. Run `make lint`.
4. Run `make test`.
5. Run `make build`.
6. Smoke-check the local extension install when behavior or help output changed.
7. Merge validated work into `dev` first; promote to `main` only after the integration branch is healthy.

## How to avoid drift

- Never treat a second repository as the canonical owner of bundled assets.
- Keep profile README files, CI snippets, and examples aligned with the
  renderer defaults and profile metadata.
- Update tests whenever bundle structure, generated file metadata, or profile
  contents change.
