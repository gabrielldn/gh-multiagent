# Contribution Guide

Contributions are very welcome.

## How to contribute

- Fork this repository.
- Create your branch in your fork.
- Open a Pull Request from your fork into `dev`.
- Run the local checks and refresh any generated or managed files before opening the PR.
- Use the docs under `docs/` when you need the adoption flow, maintainer
  workflow, or architecture of the embedded bundle.
- Keep ownership explicit:
  `internal/cliruntime/*` for runtime orchestration,
  `internal/embeddedbundle/*` for bundled policy/rendering concerns, and
  `internal/sharedkernel` for shared value types only.

## Local validation

- Start with tests before implementation when changing behavior.
- Run `make setup`.
- Run `make lint`.
- Run `make test`.
- Run `make build`.
- Run `go run . doctor --json`.
- If you changed CLI UX or generated output, install the extension locally and
  smoke-check `gh multiagent help`, `gh multiagent man`, or a local
  `init/sync/doctor` flow.

## Branching and maintenance

- `dev` is the integration branch for feature work, bundle changes, and self-dogfooding.
- `main` is protected and should only receive validated changes that already passed through `dev`.
- Official releases are cut from commits that are already present on `main`.
- Maintainers should create releases with the GitHub Actions `release` workflow, passing the version as `X.Y.Z`. The workflow creates the tag as `vX.Y.Z`.
- Release notes are generated from repository context, commit history, and the full diff against the previous stable release.
- This repository owns the embedded bundle directly; consumer repositories
  should not depend on any separate template workspace.
