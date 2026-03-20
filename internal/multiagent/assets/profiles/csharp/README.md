# CSharp Profile

Use this profile when the consumer repository is in C# and you want bounded
contexts to map cleanly to namespaces, projects, or solutions.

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
src/
  Catalog/
  Issuance/
tests/
docs/
```

## DDD, bounded contexts, and ownership

- `DDD` stays mandatory even for APIs, workers, desktop apps, and libraries.
- Each bounded context can become a project, a namespace, or a subsystem with clear boundaries.
- Each bounded context should keep explicit ownership, stable contracts, and tests that belong to the same context.

## Conditional policies

- `[CLEAN_ARCHITECTURE_POLICY]`
- `[FEATURE_FLAGS_POLICY]`
- `[OPENAPI_POLICY]`
- `[MICROSERVICES_POLICY]`

## Suggested CI

The base snippet lives in [`ci-snippet.yml`](./ci-snippet.yml). The commands are
rendered from `AGENTS.md`; use `--allow-placeholders` only when you
intentionally want an incomplete bootstrap.

## Minimal example

The example in [`example/`](./example/) shows a small `Catalog` namespace, a
simple service, and a `Tests.cs` file that keeps minimum regression coverage in place.
