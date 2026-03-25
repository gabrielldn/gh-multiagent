package app

import (
	"fmt"
	"path/filepath"

	"github.com/gabrielldn/gh-multiagent/internal/cliruntime/workspace"
	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/profile"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

func (app *App) runInit(args []string) int {
	fs := app.newFlagSet("init")

	pathValue := fs.String("path", ".", "Path to the target repository")
	profileValue := fs.String("profile", "", "Profile to materialize")
	archetype := fs.String("archetype", "", "Target archetype: api|worker|library|cli|webapp|distributed|generic")
	toolchain := fs.String("toolchain", profile.ToolchainAuto, "Toolchain to render: auto|go|npm|pnpm|yarn|bun|uv|cargo|maven|dotnet|custom")
	preset := fs.String("preset", profile.DefaultPreset, "Policy preset: strong|minimal")
	force := fs.Bool("force", false, "Allow overwriting unmanaged compatibility files")
	nonInteractive := fs.Bool("non-interactive", false, "Disable interactive prompts")
	includeExample := fs.Bool("include-example", false, "Also manage the profile example files")
	allowPlaceholders := fs.Bool("allow-placeholders", false, "Keep placeholders when commands cannot be resolved automatically")
	projectName := fs.String("project-name", "", "Project name for AGENTS.md")
	productSummary := fs.String("product-summary", "", "Product summary for AGENTS.md")
	setupCommand := fs.String("setup-command", "", "Canonical setup command")
	lintCommand := fs.String("lint-command", "", "Canonical lint command")
	testCommand := fs.String("test-command", "", "Canonical test command")
	buildCommand := fs.String("build-command", "", "Canonical build command")

	var guardrails stringSliceFlag
	var languageMap stringSliceFlag
	var boundedContexts stringSliceFlag
	var steps stringSliceFlag
	fs.Var(&guardrails, "guardrail", "Repeatable product guardrail")
	fs.Var(&languageMap, "language-map", "Repeatable language map entry in local:canonical format")
	fs.Var(&boundedContexts, "bounded-context", "Repeatable bounded context in name:description format")
	fs.Var(&steps, "step", "Repeatable operational step")

	if err := fs.Parse(args); err != nil {
		return app.handleFlagParseError("init", err)
	}

	root, err := workspace.ResolveRoot(*pathValue)
	if err != nil {
		fmt.Fprintln(app.stderr, err)
		return 1
	}

	agentsPath := filepath.Join(root, "AGENTS.md")
	needsScaffold := !fileExists(agentsPath)

	selectedProfile := firstNonEmpty(*profileValue, profile.InferProfile(root))
	selectedProfile = profile.NormalizeProfile(selectedProfile)
	selectedArchetype := firstNonEmpty(*archetype, profile.InferArchetype(root, ""))
	selectedToolchain := *toolchain
	selectedPreset := profile.NormalizePreset(*preset)
	selectedAllowPlaceholders := *allowPlaceholders

	scaffold := sharedkernel.Scaffold{
		ProjectName:       *projectName,
		ProductSummary:    *productSummary,
		ProductGuardrails: []string(guardrails),
		SetupCommand:      *setupCommand,
		LintCommand:       *lintCommand,
		TestCommand:       *testCommand,
		BuildCommand:      *buildCommand,
		LanguageMap:       parseLanguageEntries(languageMap),
		BoundedContexts:   parseBoundedContexts(boundedContexts),
		OperationalSteps:  []string(steps),
	}

	customizationMode := "flags"

	if needsScaffold && !*nonInteractive {
		customizationMode = "wizard"
		selectedProfile = app.profileFromWizard(root, selectedProfile)
		if selectedProfile == "" {
			return 1
		}
		selectedArchetype = app.archetypeFromWizard(root, selectedArchetype)
		selectedToolchain = app.toolchainFromWizard(selectedProfile, selectedToolchain)
		selectedPreset = app.presetFromWizard(selectedPreset)
		selectedAllowPlaceholders = app.allowPlaceholdersFromWizard(selectedAllowPlaceholders)
		scaffold, err = app.collectScaffold(
			root,
			scaffold,
			selectedProfile,
			selectedArchetype,
			selectedToolchain,
			selectedPreset,
			selectedAllowPlaceholders,
		)
		if err != nil {
			fmt.Fprintln(app.stderr, err)
			return 1
		}
	}

	if selectedProfile == "" {
		if needsScaffold {
			fmt.Fprintln(app.stderr, "profile is required; pass --profile or use interactive mode")
		} else {
			fmt.Fprintln(app.stderr, "profile is required when retrofitting an existing AGENTS.md")
		}
		return 1
	}
	selectedProfile = profile.NormalizeProfile(selectedProfile)
	if !profile.IsSupportedArchetype(profile.NormalizeArchetype(selectedArchetype)) {
		fmt.Fprintln(app.stderr, "unsupported archetype")
		return 1
	}
	if !profile.IsSupportedToolchain(selectedToolchain) {
		fmt.Fprintln(app.stderr, "unsupported toolchain")
		return 1
	}

	if !needsScaffold {
		customizationMode = "retrofit"
	}

	if err := workspace.InitProject(workspace.InitOptions{
		Path:              root,
		Profile:           selectedProfile,
		Archetype:         selectedArchetype,
		Toolchain:         selectedToolchain,
		Preset:            selectedPreset,
		Force:             *force,
		NonInteractive:    *nonInteractive,
		IncludeExample:    *includeExample,
		AllowPlaceholders: selectedAllowPlaceholders,
		Scaffold:          scaffold,
		CustomizationMode: customizationMode,
		Version:           app.version,
	}); err != nil {
		fmt.Fprintln(app.stderr, err)
		return 1
	}

	fmt.Fprintf(app.stdout, "Initialized multi-agent layer with profile %s.\n", selectedProfile)
	return 0
}
