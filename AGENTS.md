# gh-multiagent AGENTS

## Visao Geral

`gh-multiagent` is a GitHub CLI extension for bootstrapping and maintaining AGENTS.md-based multi-agent governance layers in any repository.

This repository uses a reusable multi-agent governance layer so AI agents can
operate under explicit guardrails across different stacks.
`AGENTS.md` is the canonical workspace policy; derived files for Claude,
GitHub Copilot, and Cursor must be regenerated with `gh multiagent sync`.

## Guardrails
- Preserve backward compatibility for the managed layer generated in consumer repositories.
- Keep bundled assets, renderer behavior, and documentation consistent with AGENTS.md-derived output.
- Do not force adopting repositories to inherit this repository's internal maintenance workflow.
- Keep release artifacts, installation flows, and version metadata reproducible.

## Guardrails de Implementacao

This section defines the official repository policy for agent-driven
implementation and for any change accepted into the workspace. Product rules
stay in `## Guardrails`; engineering and acceptance rules live here.

- Every change, tweak, new feature, or bug fix must respect the active `DDD`
  structure, the bounded contexts defined in this repository, the ownership of
  the responsible context, and the product organization's engineering practices.
- `SOLID`, `Clean Code`, `DRY`, and `YAGNI` are the default engineering
  baseline. Do not accept solutions that mix responsibilities, duplicate
  meaningful behavior, add complexity prematurely, or increase coupling across
  contexts.
- `Design Patterns` should be used together with `DDD`, but only when they
  reduce coupling, duplication, or operational risk. Do not accept ad hoc
  solutions that cross domain boundaries without justification or add patterns
  for fashion alone.
- Every change must follow `TDD` as the default workflow: write the test first,
  run the `red -> green -> refactor` cycle, and only then consolidate the
  implementation.
- `DDD` remains mandatory even in projects that are not classic business apps.
  When the domain is not institutional or transactional, treat bounded contexts
  as modules, components, or subsystems with explicit ownership.
- `Code Review` is mandatory. Every change must go through explicit self-review, a risk checklist, and review with subagents when the impact is cross-cutting, security-sensitive, architectural, or multi-context.
- `Unit tests` and `integration tests` are mandatory by default. `E2E` should exist only as smoke coverage for critical journeys, avoiding slow and brittle suites as the first line of defense.
- Adopt `shift-left security` as the baseline: secrets scanning, `SAST`, `SCA`, dependency review, and threat modeling for sensitive changes, exposed contracts, or new attack surfaces.
- `Clean Architecture` is optional in this archetype. Adopt it only when it reduces coupling or clarifies boundaries, not as bureaucracy.
- `Feature Flags` are not part of the default guidance in this archetype. Avoid adding them without a clear operational need.
- `Swagger/OpenAPI` is not a default outside APIs. Document contracts only when a real HTTP or external surface exists.
- The default strategy is `monolith first`: do not adopt `microservices` prematurely. Extract services only when the bounded context is stable and the operational cost is justified.
- The minimum acceptance bar requires a fully green `make test` run in
  the adopting project. A change cannot be accepted if it fails new tests,
  existing tests, or any regression discovered by the full suite.
- Do not accept a change without tests first, a change that violates the
  owning context's `DDD`, a change that introduces structure without coherent
  `Design Patterns`, or a change that breaks any existing `TDD` discipline in
  the workspace.

## Quality Gates

- `make setup`
- `make lint`
- `make test`
- `make build`
- Use these commands as the canonical contract of the adopting project.
- Run `gh multiagent doctor` whenever the governance layer or derived files are
  changed.

## Linguagem Ubiqua
- `bootstrap` -> `bootstrap`
- `sync` -> `sync`
- `doctor` -> `doctor`
- `bundle` -> `bundle`

## Bounded Contexts
- `CLI Runtime`: ownership of command parsing, init/sync/doctor/profile flows, and user-facing extension behavior.
- `Embedded Bundle`: ownership of templates, bundled profiles, derived-file rendering, and managed-file consistency.

## Fluxo Operacional
1. Align the change with the owning bounded context before implementation.
2. Start with tests that protect profile detection, rendering, or command behavior.
3. Implement without breaking consumer repository contracts or generated-file stability.
4. Run make setup, make lint, make test, make build, and gh multiagent doctor before requesting review.

## Mapa do Repositorio

- `AGENTS.md`: canonical workspace policy.
- `.multiagent/manifest.json`: ownership, bundle, profile, and managed-files
  manifest.
- `.multiagent/profile/*`: active profile, CI snippet, and optional example.
- `.github/`, `.cursor/`, and `.claude/`: derived files for the supported
  tools.

## Compatibilidade Multi-Agent

- `Codex` uses `AGENTS.md` directly as persistent context.
- `Claude` receives the same policy through `CLAUDE.md` and
  `.claude/settings.json`.
- `GitHub Copilot` and the GitHub ecosystem receive the same policy through
  `.github/copilot-instructions.md` and `.github/instructions/*.instructions.md`.
- `Cursor` receives the same policy through `.cursor/rules/*.mdc`.
- After editing `AGENTS.md`, the preferred workflow is `gh multiagent sync`.
- Validate drift, pending placeholders, and divergences with
  `gh multiagent doctor`.
- Whenever tool-specific files diverge, `AGENTS.md` wins.

## Defaults Tecnicos

- `Profile`: `go`
- `Archetype`: `cli`
- `Toolchain`: `go`
- `Preset`: `strong`
- `Allow Placeholders`: `no`
- The `gh multiagent` extension delivers the shared governance core and
  profiles without forcing extra maintenance tooling into the product runtime.
- First-wave profiles: `python`, `rust`, `go`, `java`, `csharp`, and `typescript`.
- The default baseline favors `monolith first`, `TDD`, `Code Review`,
  `shift-left security`, `DDD`, and concrete canonical commands per toolchain.

## Documentacao de Apoio

- [Profile Guide](./.multiagent/profile/README.md)
- [CI Snippet](./.multiagent/profile/ci-snippet.yml)
- [Manifest](./.multiagent/manifest.json)
