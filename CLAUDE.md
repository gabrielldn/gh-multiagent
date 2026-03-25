<!-- agents-source-hash: f278985a5b63 -->
# CLAUDE

This file is derived from [AGENTS.md](./AGENTS.md). If there is a conflict,
AGENTS.md wins. Do not edit it manually; use gh multiagent sync.

## Canonical Policy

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

## Compatibility

- Use [AGENTS.md](./AGENTS.md) as the source of truth for rules, limits, DDD,
  Design Patterns, and TDD.
- Preserve the ubiquitous language and bounded contexts defined in the
  canonical file.
- Validate drift with gh multiagent doctor before accepting governance-layer
  changes.
