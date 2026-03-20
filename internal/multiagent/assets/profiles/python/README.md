# Python Profile

Use this profile when the consumer repository runs on Python and you want to
keep the shared governance core while specializing the real project commands.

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
docs/
```

## DDD, bounded contexts, and ownership

- `DDD` stays mandatory even for automation apps, CLIs, and integration-heavy services.
- Each bounded context can become a package, module, or internal service.
- Each bounded context should have explicit ownership, clear contracts, and tests that live with the context itself.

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

The example in [`example/`](./example/) shows a small `catalog` context with a
simple service and a `_test.py` file that supports a `red -> green -> refactor`
workflow.
