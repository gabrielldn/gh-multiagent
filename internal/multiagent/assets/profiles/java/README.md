# Java Profile

Use this profile when the consumer repository is in Java and needs stable
contracts plus explicit ownership across packages, modules, or services.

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
src/main/java/
src/test/java/
docs/
build/
```

## DDD, bounded contexts, and ownership

- `DDD` stays mandatory even for APIs, workers, and internal libraries.
- Each bounded context can become a root package, a build module, or a separate service.
- Each bounded context should keep explicit ownership, clear ports, and tests inside the same context boundary.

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

The example in [`example/`](./example/) shows a simple `catalog` package with a
service and a `Test.java` file that demonstrates the minimum expected contract.
