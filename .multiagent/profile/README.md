<!-- multiagent-profile-hash: c3ce9a2b9a9d -->
# Go Profile

Use this profile when the consumer repository is in Go and you want packages,
cmd binaries, or services to keep explicit ownership and bounded contexts.

## Runtime defaults

- `Profile`: `go`
- `Archetype`: `cli`
- `Toolchain`: `go`
- `Preset`: `strong`
- `Allow Placeholders`: `no`

## Quality Gates

- `make setup`
- `make lint`
- `make test`
- `make build`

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

- `Clean Architecture` is optional in this archetype. Adopt it only when it reduces coupling or clarifies boundaries, not as bureaucracy.
- `Feature Flags` are not part of the default guidance in this archetype. Avoid adding them without a clear operational need.
- `Swagger/OpenAPI` is not a default outside APIs. Document contracts only when a real HTTP or external surface exists.
- The default strategy is `monolith first`: do not adopt `microservices` prematurely. Extract services only when the bounded context is stable and the operational cost is justified.

## Suggested CI

The base snippet lives in [`ci-snippet.yml`](./ci-snippet.yml). The commands are
rendered from `AGENTS.md`; use `--allow-placeholders` only when you
intentionally want an incomplete bootstrap.

## Minimal example

The example in [`example/`](./example/) shows a small `catalog` package with a
service and a `_test.go` file that keeps a simple `red -> green -> refactor`
workflow in place.
