# gh-multiagent

`gh multiagent` is a GitHub CLI extension that helps you adopt and maintain an
`AGENTS.md`-based multi-agent governance layer in any repository.

It gives you a managed way to:

- bootstrap a repository with a canonical `AGENTS.md`
- keep Claude, GitHub Copilot, Cursor, and profile assets in sync
- validate drift, stale files, manifest issues, and placeholder policy
- switch language profiles without copying extra maintenance tooling

The extension is designed so the consumer repository does **not** need to
inherit a second maintenance repository, a Node workspace, or unrelated build
tooling just to keep its governance layer healthy.

## Repository ownership

`gh-multiagent` is the single source of truth for:

- the Go CLI runtime
- the embedded `AGENTS.md` template
- the bundled language profiles and examples
- the adoption and maintainer documentation
- the validation logic that keeps the managed layer consistent

Consumer repositories should only receive the managed output produced by the
extension, never the internal maintenance workflow of this repository.

## What gets created in the target repository

After `gh multiagent init`, the repository receives a small managed layer:

- `AGENTS.md`: the source of truth for policy, guardrails, and canonical commands
- derived compatibility files for Claude, GitHub Copilot, and Cursor
- `.multiagent/manifest.json`: the ownership and drift-tracking manifest
- `.multiagent/profile/README.md`: profile-specific guidance
- `.multiagent/profile/ci-snippet.yml`: a CI starter snippet for the active profile
- `.multiagent/profile/example/`: optional example files when you use `--include-example`

`AGENTS.md` is the canonical file. If it changes, run `gh multiagent sync` so
the derived files are regenerated from that source of truth.

## Install

### Install from GitHub

```bash
gh extension install gabrielldn/gh-multiagent
gh multiagent version
```

### Local development install

The local development flow expects a `gh-multiagent` binary in the repository
root so `gh extension install .` can use it.

```bash
make build-local
gh extension install . --force
gh multiagent version
```

## Quick start

### Greenfield example

Use this when the repository is new or does not yet contain an `AGENTS.md`.

```bash
mkdir trailops-cli
cd trailops-cli
go mod init example.com/trailops-cli

gh multiagent init --profile go --archetype cli --toolchain go
gh multiagent sync
gh multiagent doctor
```

What happens next:

1. `init` creates `AGENTS.md`, the manifest, and the derived compatibility files.
2. You edit `AGENTS.md` so the domain language, guardrails, and commands are real.
3. `sync` regenerates managed files from the updated `AGENTS.md`.
4. `doctor` confirms the managed layer is healthy.

### Retrofit example

Use this when the repository already has code and you want to adopt the managed
layer without losing the existing project layout.

```bash
cd /srv/trailops-cli

gh multiagent init \
  --profile go \
  --archetype cli \
  --toolchain go \
  --non-interactive \
  --path .

gh multiagent sync --path .
gh multiagent doctor --path .
```

For web apps or Node services, use the `typescript` profile and let the package
manager auto-detection pick `npm`, `pnpm`, `yarn`, or `bun` when possible.

### Profile switch example

Use this when the repository is already initialized and you want to replace the
active profile-owned assets.

```bash
gh multiagent profile use typescript --include-example
gh multiagent doctor
```

This refreshes the active profile metadata in `AGENTS.md`, updates
`.multiagent/profile/*`, and prunes stale managed profile files when needed.

## Documentation

- [Adoption guide](./docs/adoption.md)
- [Bundle architecture](./docs/architecture.md)
- [Maintainer getting started](./docs/maintainers/getting-started.md)
- [Maintainer workflow](./docs/maintainers/workflow.md)

## Command overview

| Command | Purpose |
| --- | --- |
| `gh multiagent init` | Bootstrap or retrofit a repository with the managed layer. |
| `gh multiagent sync` | Regenerate managed files from `AGENTS.md`. |
| `gh multiagent doctor` | Validate drift, manifest health, and policy completeness. |
| `gh multiagent profile list` | Show available language profiles. |
| `gh multiagent profile use` | Switch the active profile and refresh its assets. |
| `gh multiagent help` | Show friendly built-in help for the tool or a command. |
| `gh multiagent man` | Show the longer built-in manual. |
| `gh multiagent version` | Show installed version, commit, and build date. |

## Profiles and defaults

### Supported profiles

- `python`
- `rust`
- `go`
- `java`
- `csharp`
- `typescript`

Go repositories should use the `go` profile. The CLI accepts `golang` as a
friendly alias, but the manifest and generated files always use the canonical
`go` profile name.

JavaScript repositories should also use the `typescript` profile. The CLI
accepts `js`, `javascript`, and `ts` as friendly aliases, but the manifest and
generated files always use the canonical `typescript` profile name.

### Default toolchains

- `typescript` -> `npm`
- `python` -> `uv`
- `rust` -> `cargo`
- `go` -> `go`
- `java` -> `maven`
- `csharp` -> `dotnet`

For the `typescript` profile, `gh multiagent` can auto-detect `npm`, `pnpm`,
`yarn`, and `bun`. The generic default is `npm`, but Backstage-style
repositories prefer `yarn` automatically.

### Presets

- `strong`: the default, more opinionated baseline
- `minimal`: a lighter baseline when you want fewer built-in assumptions

### Placeholder policy

By default, `gh multiagent init` runs with:

- `preset=strong`
- `allowPlaceholders=false`

That means the tool tries to keep the bootstrap concrete by default. Use
`--allow-placeholders` only when you intentionally want an incomplete scaffold.

### Archetype-driven defaults

Some defaults are conditional instead of universal:

- `Swagger/OpenAPI` is enabled by default only for `api`
- `Feature Flags` are enabled by default for `api`, `webapp`, and `distributed`
- `Clean Architecture` is enabled by default for `api`, `webapp`, `distributed`, and `library`
- `microservices` are only a default for `distributed`; other archetypes follow a `monolith first` stance

## Recommended adoption workflow

Use this as the standard operating flow after installation:

1. Run `gh multiagent init`.
2. Open `AGENTS.md` and make it real for your repository.
3. Run `gh multiagent sync`.
4. Run `gh multiagent doctor`.
5. Repeat that cycle whenever you update policy, commands, or the active profile.

In practice:

```bash
gh multiagent init --profile go --archetype cli --toolchain go
# edit AGENTS.md
gh multiagent sync
gh multiagent doctor
```

## Troubleshooting

### `refusing to overwrite unmanaged file`

The extension found a file that looks user-owned rather than extension-owned.

Recommended flow:

1. Run `gh multiagent doctor`.
2. Inspect the file and decide whether the extension should own it.
3. Retry with `--force` only if you want the extension to take ownership.

### Placeholder errors

If `doctor` reports placeholder issues, either:

- replace the placeholders with real commands or values
- or re-run initialization with `--allow-placeholders` if an incomplete scaffold is intentional

### Manifest drift

If the manifest or derived files drift from `AGENTS.md`, run:

```bash
gh multiagent sync --prune
gh multiagent doctor
```

### Profile mismatch or stale assets

If profile metadata and profile-owned files disagree, switch to the intended
profile again:

```bash
gh multiagent profile use <name>
gh multiagent doctor
```

## Local development workflow

When you are working on the extension itself:

```bash
make setup
make lint
make test
make build
```

Use the maintainer docs when you need the bundle lifecycle, architecture, or
adoption guidance instead of the end-user CLI walkthrough.

## Release model

Official releases are created with the GitHub Actions `release` workflow. The
workflow expects a version input in `X.Y.Z`, generates a tag named `vX.Y.Z`,
asks Gemini 2.5 Flash-Lite to draft the release notes from repository context
plus the full diff against the previous stable release, then publishes the
precompiled extension binaries. This keeps remote installation working with:

```bash
gh extension install gabrielldn/gh-multiagent
```

Maintainer flow:

```bash
# first promote validated changes from dev into main
gh workflow run release.yml -f version=0.1.5 -f target=main
```

## Where to go next

- Run `gh multiagent help` for the short command guide.
- Run `gh multiagent help init` or `gh multiagent help profile use` for focused help.
- Run `gh multiagent man` for the full built-in manual.
- Run `gh multiagent version` to confirm which binary is installed.
