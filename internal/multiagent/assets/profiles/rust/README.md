# Rust Profile

Use this profile when the consumer repository is organized around Rust crates,
libraries, or binaries with strong module ownership and explicit boundaries.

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
  catalog/
  issuance/
tests/
crates/
```

## DDD, bounded contexts, and ownership

- `DDD` stays mandatory even for libraries, CLIs, and infrastructure services.
- Each bounded context can become a crate, an internal module, or a published subsystem.
- Each bounded context should have clear ownership, explicit traits or ports, and tests that live with the context.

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

The example in [`example/`](./example/) shows a small `catalog` module with a
library and a `test.rs` file to keep TDD and minimum regression coverage in place.
