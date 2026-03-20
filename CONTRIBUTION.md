# Contribution Guide

Contributions are very welcome.

## How to contribute

- Fork this repository.
- Create your branch in your fork.
- Open a Pull Request from your fork into `main`.
- Run the local checks and refresh any generated or managed files before opening the PR.

## Branching and maintenance

- `main` is protected and should not receive direct pushes.
- Official releases are cut from commits that are already present on `main`.
- Maintainers should create releases with the GitHub Actions `release` workflow, passing the version as `X.Y.Z`. The workflow creates the tag as `vX.Y.Z`.
- Release notes are generated from repository context, commit history, and the full diff against the previous stable release.
