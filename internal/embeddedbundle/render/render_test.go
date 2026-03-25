package render

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gabrielldn/gh-multiagent/internal/testsupport"
)

func TestRenderDerivedFilesIncludesManagedMetadata(t *testing.T) {
	agents, err := RenderAgents(testsupport.SampleScaffold())
	if err != nil {
		t.Fatalf("RenderAgents returned error: %v", err)
	}

	files, err := RenderDerivedFiles(agents)
	if err != nil {
		t.Fatalf("RenderDerivedFiles returned error: %v", err)
	}

	requiredFiles := []string{
		"CLAUDE.md",
		".claude/settings.json",
		".github/copilot-instructions.md",
		".github/instructions/code.instructions.md",
		".github/instructions/docs.instructions.md",
		".cursor/rules/00-core-policy.mdc",
		".cursor/rules/10-code-policy.mdc",
		".cursor/rules/20-docs-policy.mdc",
		".github/PULL_REQUEST_TEMPLATE.md",
	}
	for _, path := range requiredFiles {
		if _, ok := files[path]; !ok {
			t.Fatalf("expected rendered files to include %s", path)
		}
	}

	var claudeSettings struct {
		Permissions struct {
			Deny []string `json:"deny"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal([]byte(files[".claude/settings.json"]), &claudeSettings); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v", err)
	}
	for _, expected := range []string{
		"Read(.env)",
		"Read(.env.*)",
		"Read(secrets/**)",
	} {
		if !containsString(claudeSettings.Permissions.Deny, expected) {
			t.Fatalf("expected claude settings deny list to contain %q", expected)
		}
	}

	for _, path := range []string{
		"CLAUDE.md",
		".github/copilot-instructions.md",
		".github/instructions/code.instructions.md",
		".github/instructions/docs.instructions.md",
		".cursor/rules/00-core-policy.mdc",
		".cursor/rules/10-code-policy.mdc",
		".cursor/rules/20-docs-policy.mdc",
	} {
		if !strings.Contains(files[path], "AGENTS.md") {
			t.Fatalf("expected %s to reference AGENTS.md", path)
		}
	}

	if !strings.Contains(files[".github/instructions/code.instructions.md"], "applyTo:") {
		t.Fatalf("expected code instructions to contain frontmatter")
	}
	if !strings.Contains(files[".github/instructions/docs.instructions.md"], "applyTo:") {
		t.Fatalf("expected docs instructions to contain frontmatter")
	}
	if !strings.Contains(files[".cursor/rules/00-core-policy.mdc"], "alwaysApply: true") {
		t.Fatalf("expected cursor core policy to contain alwaysApply metadata")
	}
	if !strings.Contains(files[".cursor/rules/10-code-policy.mdc"], "globs:") {
		t.Fatalf("expected cursor code policy to contain globs metadata")
	}
	if !strings.Contains(files[".cursor/rules/20-docs-policy.mdc"], "globs:") {
		t.Fatalf("expected cursor docs policy to contain globs metadata")
	}

	policySurface := strings.Join([]string{
		agents,
		files["CLAUDE.md"],
		files[".github/copilot-instructions.md"],
		files[".cursor/rules/00-core-policy.mdc"],
	}, "\n")
	for _, expected := range []string{
		"DDD",
		"Design Patterns",
		"TDD",
		"## Quality Gates",
		"make setup",
		"make lint",
		"make test",
		"make build",
	} {
		if !strings.Contains(policySurface, expected) {
			t.Fatalf("expected policy surface to contain %q", expected)
		}
	}

	prTemplate := files[".github/PULL_REQUEST_TEMPLATE.md"]
	for _, expected := range []string{
		"gh multiagent doctor",
		"canonical setup command",
		"canonical lint command",
		"canonical test command",
		"canonical build command",
	} {
		if !strings.Contains(prTemplate, expected) {
			t.Fatalf("expected PR template to contain %q", expected)
		}
	}
}

func containsString(items []string, expected string) bool {
	for _, item := range items {
		if item == expected {
			return true
		}
	}

	return false
}
