# TypeScript Profile

Use this profile for TypeScript-first repositories, including plain
JavaScript, Node services, web apps, CLIs, libraries, and monorepos such as
Backstage.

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
packages/
  app/
  backend/
plugins/
src/
tests/
docs/
```

## TypeScript-first, JavaScript-compatible

- Prefer `TypeScript` when the repository can support static contracts, but the
  same governance layer also applies to plain JavaScript repositories.
- Treat packages, plugins, services, or internal modules as bounded contexts
  with explicit ownership and contracts.
- For Backstage-style repositories, keep product boundaries visible across
  `packages/`, `plugins/`, and backend integration points instead of treating
  the monorepo as a single undifferentiated context.

## DDD, bounded contexts, and ownership

- `DDD` stays mandatory for Node services, CLIs, libraries, and monorepos.
- Each bounded context can become a package, plugin, workspace, or internal
  module with its own tests and contracts.
- Backstage adopters should map ownership clearly between app shell, backend,
  plugins, and platform integration capabilities.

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
TypeScript module and a test that works with any supported package manager:
`npm`, `pnpm`, `yarn`, or `bun`.
