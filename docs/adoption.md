# Adoption Guide

## Goal

Use `gh multiagent` to add a reusable AI-agent governance layer to a repository
without coupling the adopting project to this repository's maintenance flow.

## Recommended defaults

- Start with `gh multiagent init --preset strong`.
- Keep `allowPlaceholders=false` unless an incomplete bootstrap is intentional.
- Use `go` for Go repositories.
- Use `typescript` for TypeScript-first and plain JavaScript repositories.
- Let toolchains be auto-detected when possible; override only when the real
  stack differs from the default.
- Treat `Feature Flags`, `Clean Architecture`, `Swagger/OpenAPI`, and
  `microservices` as archetype-driven defaults rather than universal rules.

## Recommended steps

1. Install the extension with `gh extension install gabrielldn/gh-multiagent`.
2. Run `gh multiagent init --profile <profile> --archetype <archetype>`.
3. Review the generated `AGENTS.md` with a focus on domain language, ownership,
   bounded contexts, and real quality-gate commands.
4. Run `gh multiagent sync`.
5. Validate the managed layer with `gh multiagent doctor`.

## Adoption modes

- Use the standard bootstrap flow for a new repository.
- Use the retrofit flow when the repository already has code or an existing
  `AGENTS.md`.
- Use `gh multiagent profile use <name>` when the repository is already managed
  and you need to switch the active language profile.

## Migration notes

- If the stack cannot be inferred, pass `--toolchain` explicitly or opt into
  `--allow-placeholders`.
- The adopting repository should not copy this repository's own local
  maintenance commands, release workflow, or internal build assets.
