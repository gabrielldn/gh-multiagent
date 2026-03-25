package multiagent

import (
	"bytes"
	"strings"
	"testing"
)

func runAppForTest(args ...string) (int, string, string) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	app := NewApp(strings.NewReader(""), &stdout, &stderr, testVersion)
	code := app.Run(args)

	return code, stdout.String(), stderr.String()
}

func TestRootHelpMatchesHelpCommand(t *testing.T) {
	code, stdout, stderr := runAppForTest()
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}
	if !strings.Contains(stdout, "Most common workflow:") {
		t.Fatalf("expected root help to contain workflow guidance")
	}
	if !strings.Contains(stdout, "gh multiagent man") {
		t.Fatalf("expected root help to mention the built-in manual")
	}

	helpCode, helpStdout, helpStderr := runAppForTest("help")
	if helpCode != 0 {
		t.Fatalf("expected help exit code 0, got %d", helpCode)
	}
	if helpStderr != "" {
		t.Fatalf("expected empty help stderr, got %q", helpStderr)
	}
	if helpStdout != stdout {
		t.Fatalf("expected `gh multiagent` and `gh multiagent help` to print the same root help")
	}
}

func TestCommandHelpTopics(t *testing.T) {
	testCases := []struct {
		name     string
		args     []string
		contains []string
	}{
		{
			name: "help init",
			args: []string{"help", "init"},
			contains: []string{
				"gh multiagent init",
				"Bootstrap or retrofit a repository",
				"gh multiagent init --profile typescript --archetype webapp --toolchain yarn",
			},
		},
		{
			name: "init --help",
			args: []string{"init", "--help"},
			contains: []string{
				"gh multiagent init",
				"Flags:",
				"--profile <name>",
				"`go`",
				"`typescript`",
			},
		},
		{
			name: "sync --help",
			args: []string{"sync", "--help"},
			contains: []string{
				"gh multiagent sync",
				"Regenerate managed files",
			},
		},
		{
			name: "doctor --help",
			args: []string{"doctor", "--help"},
			contains: []string{
				"gh multiagent doctor",
				"Exit code `0` means healthy",
			},
		},
		{
			name: "profile use --help",
			args: []string{"profile", "use", "--help"},
			contains: []string{
				"gh multiagent profile use",
				"Switch the active profile",
				"--include-example",
				"typescript",
			},
		},
		{
			name: "help profile use",
			args: []string{"help", "profile", "use"},
			contains: []string{
				"gh multiagent profile use",
				"Change the active profile",
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			code, stdout, stderr := runAppForTest(testCase.args...)
			if code != 0 {
				t.Fatalf("expected exit code 0, got %d", code)
			}
			if stderr != "" {
				t.Fatalf("expected empty stderr, got %q", stderr)
			}
			for _, expected := range testCase.contains {
				if !strings.Contains(stdout, expected) {
					t.Fatalf("expected output to contain %q\nOutput:\n%s", expected, stdout)
				}
			}
		})
	}
}

func TestManualCommands(t *testing.T) {
	code, stdout, stderr := runAppForTest("man")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}
	for _, expected := range []string{
		"gh multiagent manual",
		"MENTAL MODEL",
		"COMMAND REFERENCE",
		"gh multiagent help <command>",
	} {
		if !strings.Contains(stdout, expected) {
			t.Fatalf("expected manual to contain %q", expected)
		}
	}

	topicCode, topicStdout, topicStderr := runAppForTest("man", "doctor")
	if topicCode != 0 {
		t.Fatalf("expected exit code 0, got %d", topicCode)
	}
	if topicStderr != "" {
		t.Fatalf("expected empty stderr, got %q", topicStderr)
	}
	for _, expected := range []string{
		"gh multiagent manual: doctor",
		"USAGE",
		"gh multiagent doctor [flags]",
	} {
		if !strings.Contains(topicStdout, expected) {
			t.Fatalf("expected doctor manual to contain %q", expected)
		}
	}
}

func TestUnknownCommandShowsGuidance(t *testing.T) {
	code, stdout, stderr := runAppForTest("unknown")
	if code == 0 {
		t.Fatalf("expected non-zero exit code for unknown command")
	}
	if stdout != "" {
		t.Fatalf("expected empty stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "Run `gh multiagent help` to see available commands.") {
		t.Fatalf("expected guidance hint in stderr, got %q", stderr)
	}
}

func TestProfileListUsesEnglishDescriptions(t *testing.T) {
	code, stdout, stderr := runAppForTest("profile", "list")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}

	for _, expected := range []string{
		"Go projects organized around packages",
		"Python projects with bounded contexts",
		"Rust projects organized around crates",
		"Java projects with domain-oriented packages",
		"C# projects that map bounded contexts",
		"TypeScript-first repositories",
	} {
		if !strings.Contains(stdout, expected) {
			t.Fatalf("expected profile list output to contain %q\nOutput:\n%s", expected, stdout)
		}
	}
}
