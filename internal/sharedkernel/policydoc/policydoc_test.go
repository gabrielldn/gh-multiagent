package policydoc

import (
	"strings"
	"testing"
)

func TestExtractSectionReturnsCanonicalBody(t *testing.T) {
	contents := strings.TrimSpace("" +
		"# Example AGENTS\n\n" +
		"## Guardrails\n\n" +
		"- Preserve contracts.\n\n" +
		"## Quality Gates\n\n" +
		"- `make setup`\n" +
		"- `make lint`\n" +
		"- `make test`\n" +
		"- `make build`\n")

	section, err := ExtractSection(contents, "Quality Gates")
	if err != nil {
		t.Fatalf("ExtractSection returned error: %v", err)
	}

	expected := strings.TrimSpace("" +
		"- `make setup`\n" +
		"- `make lint`\n" +
		"- `make test`\n" +
		"- `make build`\n")
	if section != expected {
		t.Fatalf("ExtractSection returned %q, want %q", section, expected)
	}
}

func TestExtractSectionFailsWhenMissing(t *testing.T) {
	if _, err := ExtractSection("## Guardrails\n\n- Preserve contracts.\n", "Quality Gates"); err == nil {
		t.Fatalf("expected ExtractSection to fail when section is missing")
	}
}

func TestParseGateCommandsReadsCanonicalOrder(t *testing.T) {
	commands, err := ParseGateCommands(strings.TrimSpace("" +
		"- `make setup`\n" +
		"- `make lint`\n" +
		"- `make test`\n" +
		"- `make build`\n"))
	if err != nil {
		t.Fatalf("ParseGateCommands returned error: %v", err)
	}

	if commands.Setup != "make setup" {
		t.Fatalf("expected setup command, got %q", commands.Setup)
	}
	if commands.Lint != "make lint" {
		t.Fatalf("expected lint command, got %q", commands.Lint)
	}
	if commands.Test != "make test" {
		t.Fatalf("expected test command, got %q", commands.Test)
	}
	if commands.Build != "make build" {
		t.Fatalf("expected build command, got %q", commands.Build)
	}
}

func TestParseGateCommandsRejectsIncompleteSection(t *testing.T) {
	if _, err := ParseGateCommands("- `make setup`\n- `make lint`\n"); err == nil {
		t.Fatalf("expected ParseGateCommands to fail for incomplete quality gates")
	}
}
