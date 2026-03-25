# Bundle Architecture

## Overview

`gh-multiagent` owns the full lifecycle of the managed governance layer in a
single repository.

## Main parts

- `internal/cliruntime/app` owns command parsing, help/man/version UX, and the
  interactive bootstrap wizard.
- `internal/cliruntime/workspace` owns repository I/O, manifest lifecycle,
  materialization, pruning, and `doctor`.
- `internal/embeddedbundle/assets` owns the embedded bundle filesystem and
  bundle hashing.
- `internal/embeddedbundle/profile` owns the profile catalog, aliases,
  defaults, inferred toolchains/archetypes, and policy defaults.
- `internal/embeddedbundle/render` owns `AGENTS.md` rendering, derived-file
  rendering, profile-file rendering, placeholders, and content hashing.
- `internal/sharedkernel` holds the shared value types that cross those
  bounded contexts without owning orchestration.

## Output contract

Adopting repositories receive:

- `AGENTS.md`
- derived compatibility files
- `.multiagent/manifest.json`
- `.multiagent/profile/README.md`
- `.multiagent/profile/ci-snippet.yml`
- `.multiagent/profile/example/` when `--include-example` is enabled

They do not inherit this repository's own contribution workflow or release
tooling.
