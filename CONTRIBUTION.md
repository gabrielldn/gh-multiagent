# Contribution Guide

Contributions are very welcome.

## How to contribute

- Fork this repository.
- Create your branch in your fork.
- Open a Pull Request from your fork into `main`.
- Run the local checks and refresh any generated or managed files before opening the PR.
- Use the docs under `docs/` when you need the adoption flow, maintainer
  workflow, or architecture of the embedded bundle.

## Local validation

- Run `go test ./...`.
- Run `make build-local`.
- If you changed CLI UX or generated output, install the extension locally and
  smoke-check `gh multiagent help`, `gh multiagent man`, or a local
  `init/sync/doctor` flow.

## Branching and maintenance

- `main` is protected and should not receive direct pushes.
- Official releases are cut from commits that are already present on `main`.
- Maintainers should create releases with the GitHub Actions `release` workflow, passing the version as `X.Y.Z`. The workflow creates the tag as `vX.Y.Z`.
- Release notes are generated from repository context, commit history, and the full diff against the previous stable release.
- This repository owns the embedded bundle directly; consumer repositories
  should not depend on any separate template workspace.
