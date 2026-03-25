# Go Profile

Use this profile when the consumer repository is in Go and you want packages,
cmd binaries, or services to keep explicit ownership and bounded contexts.

## Runtime defaults

- `Profile`: `[PROFILE]`
- `Archetype`: `[ARCHETYPE]`
- `Toolchain`: `[TOOLCHAIN]`
- `Preset`: `[PRESET]`
- `Allow Placeholders`: `[ALLOW_PLACEHOLDERS]`

## Quality Gates

- `[SETUP_COMMAND]`
- `[LINT_COMMAND]`
- `[TEST_COMMAND]`
- `[BUILD_COMMAND]`

## Recommended structure

```text
cmd/
internal/
pkg/
tests/
docs/
```

## DDD, bounded contexts, and ownership

- `DDD` stays mandatory even for CLIs, APIs, workers, and infrastructure-heavy services.
- Each bounded context can become a package, an internal module, or a separate binary under `cmd/`.
- Each bounded context should keep explicit ownership, stable interfaces, and tests that live with the same context.

## Conditional policies

- [CLEAN_ARCHITECTURE_POLICY]
- [FEATURE_FLAGS_POLICY]
- [OPENAPI_POLICY]
- [MICROSERVICES_POLICY]

## Suggested CI

The base snippet lives in [`ci-snippet.yml`](./ci-snippet.yml). The commands are
rendered from `AGENTS.md`; use `--allow-placeholders` only when you
intentionally want an incomplete bootstrap.

## Minimal example

The example in [`example/`](./example/) shows a small `catalog` package with a
service and a `_test.go` file that keeps a simple `red -> green -> refactor`
workflow in place.
