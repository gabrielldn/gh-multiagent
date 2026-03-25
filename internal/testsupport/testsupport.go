package testsupport

import "github.com/gabrielldn/gh-multiagent/internal/sharedkernel"

var TestVersion = sharedkernel.VersionInfo{
	Version:   "test",
	Commit:    "test",
	BuildDate: "test",
}

func SampleScaffold() sharedkernel.Scaffold {
	return sharedkernel.Scaffold{
		ProjectName:    "TrailOps",
		ProductSummary: "a product for operating trails, checkpoints, and catalogs with explicit governance",
		ProductGuardrails: []string{
			"Preserve the integrity of published catalogs.",
			"Avoid leaking credentials and sensitive data.",
			"Deliver small and reversible changes.",
			"Keep docs, tests, and runbooks aligned.",
		},
		SetupCommand: "make setup",
		LintCommand:  "make lint",
		TestCommand:  "make test",
		BuildCommand: "make build",
		LanguageMap: []sharedkernel.LanguageMapEntry{
			{Local: "trailhead", Canonical: "trail"},
			{Local: "checkpoint", Canonical: "checkpoint"},
		},
		BoundedContexts: []sharedkernel.BoundedContext{
			{Name: "Catalog", Description: "ownership, regras e interfaces do catalogo de trilhas."},
			{Name: "Issuance", Description: "ownership, regras e interfaces da emissao de jornadas."},
		},
		OperationalSteps: []string{
			"Align the owning bounded context before coding.",
			"Start with tests for the changed behavior.",
			"Implement while respecting DDD, TDD, and ownership.",
			"Run the canonical quality gates and gh multiagent doctor.",
		},
	}
}
