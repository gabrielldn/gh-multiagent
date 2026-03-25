package workspace

import (
	"testing"

	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/profile"
	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/render"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
	"github.com/gabrielldn/gh-multiagent/internal/testsupport"
)

func TestParseScaffoldFromAgentsReadsCanonicalSections(t *testing.T) {
	root := t.TempDir()

	scaffold, err := profile.PrepareScaffold(
		root,
		"go",
		profile.ArchetypeCLI,
		profile.ToolchainGo,
		profile.DefaultPreset,
		false,
		testsupport.SampleScaffold(),
	)
	if err != nil {
		t.Fatalf("PrepareScaffold returned error: %v", err)
	}

	agents, err := render.RenderAgents(scaffold)
	if err != nil {
		t.Fatalf("RenderAgents returned error: %v", err)
	}

	parsed, err := parseScaffoldFromAgents(root, agents, sharedkernel.Manifest{
		Profile:           scaffold.Profile,
		Archetype:         scaffold.Archetype,
		Toolchain:         scaffold.Toolchain,
		Preset:            scaffold.Preset,
		AllowPlaceholders: scaffold.AllowPlaceholders,
	})
	if err != nil {
		t.Fatalf("parseScaffoldFromAgents returned error: %v", err)
	}

	if parsed.ProjectName != scaffold.ProjectName {
		t.Fatalf("expected project name %q, got %q", scaffold.ProjectName, parsed.ProjectName)
	}
	if parsed.ProductSummary != scaffold.ProductSummary {
		t.Fatalf("expected product summary %q, got %q", scaffold.ProductSummary, parsed.ProductSummary)
	}
	if parsed.SetupCommand != scaffold.SetupCommand {
		t.Fatalf("expected setup command %q, got %q", scaffold.SetupCommand, parsed.SetupCommand)
	}
	if len(parsed.LanguageMap) != len(scaffold.LanguageMap) {
		t.Fatalf("expected %d language map entries, got %d", len(scaffold.LanguageMap), len(parsed.LanguageMap))
	}
	if len(parsed.BoundedContexts) != len(scaffold.BoundedContexts) {
		t.Fatalf("expected %d bounded contexts, got %d", len(scaffold.BoundedContexts), len(parsed.BoundedContexts))
	}
	if len(parsed.OperationalSteps) != len(scaffold.OperationalSteps) {
		t.Fatalf("expected %d operational steps, got %d", len(scaffold.OperationalSteps), len(parsed.OperationalSteps))
	}
}

func TestParseTechnicalDefaultsReadsCanonicalDefaults(t *testing.T) {
	defaults := parseTechnicalDefaults("" +
		"## Defaults Tecnicos\n\n" +
		"- `Profile`: `go`\n" +
		"- `Archetype`: `cli`\n" +
		"- `Toolchain`: `go`\n" +
		"- `Preset`: `strong`\n" +
		"- `Allow Placeholders`: `yes`\n")

	if defaults.Profile != "go" {
		t.Fatalf("expected profile go, got %q", defaults.Profile)
	}
	if defaults.Archetype != "cli" {
		t.Fatalf("expected archetype cli, got %q", defaults.Archetype)
	}
	if defaults.Toolchain != "go" {
		t.Fatalf("expected toolchain go, got %q", defaults.Toolchain)
	}
	if defaults.Preset != "strong" {
		t.Fatalf("expected preset strong, got %q", defaults.Preset)
	}
	if defaults.AllowPlaceholders == nil || !*defaults.AllowPlaceholders {
		t.Fatalf("expected allowPlaceholders to be true")
	}
}
