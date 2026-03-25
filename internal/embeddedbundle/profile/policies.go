package profile

import "github.com/gabrielldn/gh-multiagent/internal/sharedkernel"

func DefaultGuardrails(preset string) []string {
	if NormalizePreset(preset) == MinimalPreset {
		return []string{
			"Preserve external contracts, ownership, and observable behavior before optimizing for speed.",
			"Protect secrets and sensitive data with the least privilege necessary.",
			"Prefer small, reversible changes with explicit acceptance criteria.",
			"Keep tests and documentation aligned with the published behavior.",
		}
	}

	return []string{
		"Preserve external contracts, data integrity, traceability, and operational commitments before optimizing for speed.",
		"Protect secrets, sensitive data, and external integrations with least privilege and without temporary bypasses.",
		"Prefer small, reversible, observable changes with controlled feature rollout when operational risk exists.",
		"Keep documentation, tests, runbooks, telemetry, and ownership aligned with the delivered behavior.",
	}
}

func DefaultLanguageMap() []sharedkernel.LanguageMapEntry {
	return []sharedkernel.LanguageMapEntry{
		{Local: "catalogue", Canonical: "catalog"},
		{Local: "organisation", Canonical: "organization"},
		{Local: "workflow", Canonical: "flow"},
	}
}

func DefaultBoundedContexts(archetype string) []sharedkernel.BoundedContext {
	switch NormalizeArchetype(archetype) {
	case ArchetypeAPI:
		return []sharedkernel.BoundedContext{
			{Name: "Application", Description: "ownership, HTTP/API contracts, use-case orchestration, and inbound adapters."},
			{Name: "Domain", Description: "ownership, business rules, entities, value objects, and core policies."},
		}
	case ArchetypeDistributed:
		return []sharedkernel.BoundedContext{
			{Name: "Core Domain", Description: "ownership, business rules, and contracts of the primary context."},
			{Name: "Platform Integration", Description: "ownership, events, messaging, external integrations, and operational policies."},
		}
	default:
		return []sharedkernel.BoundedContext{
			{Name: "Core", Description: "ownership, rules, and interfaces of the primary product context."},
			{Name: "Enablement", Description: "ownership, integrations, operational support, and cross-cutting capabilities."},
		}
	}
}

func DefaultOperationalSteps(preset string, archetype string) []string {
	if NormalizePreset(preset) == MinimalPreset {
		return []string{
			"Align the goal, owning bounded context, and acceptance criteria before implementation.",
			"Start with the tests closest to the behavior being changed.",
			"Implement while respecting DDD, ownership, and the contracts of the responsible context.",
			"Run the canonical Quality Gates and `gh multiagent doctor` before accepting the change.",
		}
	}

	steps := []string{
		"Align the goal, impact, owning bounded context, rollout plan, and acceptance criteria before implementation.",
		"Start with unit or integration tests that protect the expected behavior, leaving E2E for smoke coverage of critical journeys only.",
		"Implement while respecting DDD, SOLID, Clean Code, DRY, YAGNI, and design patterns that fit the responsible context.",
		"Run the canonical Quality Gates, `gh multiagent doctor`, and finish with self-review before requesting code review.",
	}

	if NormalizeArchetype(archetype) == ArchetypeDistributed {
		steps[0] = "Align the goal, impact, owning bounded context, rollout plan, service-to-service contracts, and acceptance criteria before implementation."
	}

	return steps
}

func ReviewPolicy(preset string) string {
	if NormalizePreset(preset) == MinimalPreset {
		return "`Code Review` is required for risky changes, external contracts, or cross-cutting impact. Record self-review notes and residual risks before approval."
	}

	return "`Code Review` is mandatory. Every change must go through explicit self-review, a risk checklist, and review with subagents when the impact is cross-cutting, security-sensitive, architectural, or multi-context."
}

func TestingPolicy(preset string) string {
	if NormalizePreset(preset) == MinimalPreset {
		return "`Unit tests` remain mandatory. `Integration tests` are required whenever I/O, serialization, or service/database contracts are involved; `E2E` stays reserved for smoke coverage of the most critical flows."
	}

	return "`Unit tests` and `integration tests` are mandatory by default. `E2E` should exist only as smoke coverage for critical journeys, avoiding slow and brittle suites as the first line of defense."
}

func SecurityPolicy(preset string) string {
	if NormalizePreset(preset) == MinimalPreset {
		return "Adopt `shift-left security` as the baseline: secrets scanning, dependency review, and validation of sensitive configuration before merge."
	}

	return "Adopt `shift-left security` as the baseline: secrets scanning, `SAST`, `SCA`, dependency review, and threat modeling for sensitive changes, exposed contracts, or new attack surfaces."
}

func MicroservicesPolicy(archetype string) string {
	if NormalizeArchetype(archetype) == ArchetypeDistributed {
		return "Because this workspace operates in `distributed`, `microservices` are part of the default guidance, but only with stable bounded contexts, versioned contracts, observability, and safe rollout."
	}

	return "The default strategy is `monolith first`: do not adopt `microservices` prematurely. Extract services only when the bounded context is stable and the operational cost is justified."
}

func FeatureFlagsPolicy(archetype string) string {
	switch NormalizeArchetype(archetype) {
	case ArchetypeAPI, ArchetypeWebapp, ArchetypeDistributed:
		return "`Feature Flags` are part of the default guidance for this archetype to support progressive rollout, risk mitigation, and fast shutdown of new capabilities."
	case ArchetypeWorker:
		return "`Feature Flags` are optional in this archetype and should be used only when they help rollout, rollback, or controlled experimentation."
	default:
		return "`Feature Flags` are not part of the default guidance in this archetype. Avoid adding them without a clear operational need."
	}
}

func OpenAPIPolicy(archetype string) string {
	if NormalizeArchetype(archetype) == ArchetypeAPI {
		return "`Swagger/OpenAPI` and `living documentation` are part of the default guidance: HTTP contracts should stay versioned, validated, and aligned with the published implementation."
	}

	return "`Swagger/OpenAPI` is not a default outside APIs. Document contracts only when a real HTTP or external surface exists."
}

func CleanArchitecturePolicy(archetype string) string {
	switch NormalizeArchetype(archetype) {
	case ArchetypeAPI, ArchetypeWebapp, ArchetypeDistributed, ArchetypeLibrary:
		return "`Clean Architecture` is part of the default guidance in this archetype to keep domain rules protected from infrastructure and to support testing and evolution."
	default:
		return "`Clean Architecture` is optional in this archetype. Adopt it only when it reduces coupling or clarifies boundaries, not as bureaucracy."
	}
}
