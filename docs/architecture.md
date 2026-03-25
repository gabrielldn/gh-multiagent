# Bundle Architecture

## Overview

`gh-multiagent` owns the full lifecycle of the managed governance layer in a
single repository.

## Main parts

- The Go CLI runtime handles `init`, `sync`, `doctor`, and profile switching.
- Embedded assets under `internal/multiagent/assets/` provide the canonical
  `AGENTS.md` template, profile guides, CI snippets, and optional examples.
- Rendering and validation logic translate `AGENTS.md` into the compatibility
  files used by Claude, GitHub Copilot, Cursor, and the `.multiagent/`
  manifest/profile area.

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
