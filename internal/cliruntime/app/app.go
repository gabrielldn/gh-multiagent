package app

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/cliruntime/workspace"
	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/profile"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

type stringSliceFlag []string

func (flagValue *stringSliceFlag) String() string {
	return strings.Join(*flagValue, ",")
}

func (flagValue *stringSliceFlag) Set(value string) error {
	*flagValue = append(*flagValue, value)
	return nil
}

type App struct {
	stdin   io.Reader
	stdout  io.Writer
	stderr  io.Writer
	version sharedkernel.VersionInfo
}

func NewApp(stdin io.Reader, stdout io.Writer, stderr io.Writer, version sharedkernel.VersionInfo) *App {
	return &App{
		stdin:   stdin,
		stdout:  stdout,
		stderr:  stderr,
		version: version,
	}
}

func (app *App) Run(args []string) int {
	if len(args) == 0 {
		app.printRootHelp()
		return 0
	}

	switch args[0] {
	case "--help", "-h":
		app.printRootHelp()
		return 0
	case "init":
		return app.runInit(args[1:])
	case "sync":
		return app.runSync(args[1:])
	case "doctor":
		return app.runDoctor(args[1:])
	case "profile":
		return app.runProfile(args[1:])
	case "help":
		return app.runHelp(args[1:])
	case "man":
		return app.runMan(args[1:])
	case "version":
		return app.runVersion(args[1:])
	default:
		fmt.Fprintf(
			app.stderr,
			"unknown command: %s\nRun `gh multiagent help` to see available commands.\n",
			args[0],
		)
		return 1
	}
}

func (app *App) runHelp(args []string) int {
	topic, err := resolveDocTopic(args)
	if err != nil {
		fmt.Fprintln(app.stderr, err)
		return 1
	}

	if topic == "" {
		app.printRootHelp()
		return 0
	}

	if err := app.printTopicHelp(app.stdout, topic); err != nil {
		fmt.Fprintln(app.stderr, err)
		return 1
	}

	return 0
}

func (app *App) runMan(args []string) int {
	topic, err := resolveDocTopic(args)
	if err != nil {
		fmt.Fprintln(app.stderr, err)
		return 1
	}

	if err := app.printManual(app.stdout, topic); err != nil {
		fmt.Fprintln(app.stderr, err)
		return 1
	}

	return 0
}

func (app *App) runVersion(args []string) int {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		if err := app.printTopicHelp(app.stdout, "version"); err != nil {
			fmt.Fprintln(app.stderr, err)
			return 1
		}
		return 0
	}
	if len(args) > 0 {
		fmt.Fprintf(app.stderr, "unexpected arguments for version: %s\n", strings.Join(args, " "))
		return 1
	}

	fmt.Fprintf(
		app.stdout,
		"gh-multiagent %s (commit %s, built %s)\n",
		app.version.Version,
		app.version.Commit,
		app.version.BuildDate,
	)
	return 0
}

func (app *App) runProfile(args []string) int {
	if len(args) == 0 {
		if err := app.printTopicHelp(app.stdout, "profile"); err != nil {
			fmt.Fprintln(app.stderr, err)
			return 1
		}
		return 0
	}

	if args[0] == "--help" || args[0] == "-h" {
		if err := app.printTopicHelp(app.stdout, "profile"); err != nil {
			fmt.Fprintln(app.stderr, err)
			return 1
		}
		return 0
	}

	if args[0] == "help" {
		return app.runHelp(append([]string{"profile"}, args[1:]...))
	}

	switch args[0] {
	case "list":
		if len(args) > 1 && (args[1] == "--help" || args[1] == "-h") {
			if err := app.printTopicHelp(app.stdout, "profile list"); err != nil {
				fmt.Fprintln(app.stderr, err)
				return 1
			}
			return 0
		}
		for _, availableProfile := range profile.AvailableProfiles() {
			fmt.Fprintf(app.stdout, "%s\t%s\n", availableProfile.Name, availableProfile.Description)
		}
		return 0
	case "use":
		return app.runProfileUse(args[1:])
	default:
		fmt.Fprintf(app.stderr, "unknown profile subcommand: %s\nRun `gh multiagent help profile` for guidance.\n", args[0])
		return 1
	}
}

func (app *App) runProfileUse(args []string) int {
	profileName := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		profileName = args[0]
		args = args[1:]
	}

	fs := app.newFlagSet("profile use")

	pathValue := fs.String("path", ".", "Path to the target repository")
	includeExample := fs.Bool("include-example", false, "Also manage the profile example files")
	force := fs.Bool("force", false, "Allow overwriting unmanaged compatibility files")

	if err := fs.Parse(args); err != nil {
		return app.handleFlagParseError("profile use", err)
	}

	if profileName == "" && fs.NArg() != 1 {
		_ = app.printTopicHelp(app.stderr, "profile use")
		return 1
	}
	if profileName == "" {
		profileName = fs.Arg(0)
	}
	if profileName == "" {
		_ = app.printTopicHelp(app.stderr, "profile use")
		return 1
	}
	profileName = profile.NormalizeProfile(profileName)

	var includeExampleValue *bool
	fs.Visit(func(item *flag.Flag) {
		if item.Name == "include-example" {
			value := *includeExample
			includeExampleValue = &value
		}
	})

	if err := workspace.UseProfile(workspace.ProfileUseOptions{
		Path:           *pathValue,
		Profile:        profileName,
		IncludeExample: includeExampleValue,
		Force:          *force,
		Prune:          true,
		Version:        app.version,
	}); err != nil {
		fmt.Fprintln(app.stderr, err)
		return 1
	}

	fmt.Fprintf(app.stdout, "Activated profile %s.\n", profileName)
	return 0
}

func (app *App) runSync(args []string) int {
	fs := app.newFlagSet("sync")

	pathValue := fs.String("path", ".", "Path to the target repository")
	prune := fs.Bool("prune", false, "Remove stale managed files from old profiles or options")
	force := fs.Bool("force", false, "Allow overwriting unmanaged compatibility files")

	if err := fs.Parse(args); err != nil {
		return app.handleFlagParseError("sync", err)
	}

	if err := workspace.SyncProject(workspace.SyncOptions{
		Path:    *pathValue,
		Prune:   *prune,
		Force:   *force,
		Version: app.version,
	}); err != nil {
		fmt.Fprintln(app.stderr, err)
		return 1
	}

	fmt.Fprintln(app.stdout, "Synced multi-agent files from AGENTS.md.")
	return 0
}

func (app *App) runDoctor(args []string) int {
	fs := app.newFlagSet("doctor")

	pathValue := fs.String("path", ".", "Path to the target repository")
	asJSON := fs.Bool("json", false, "Emit machine-readable JSON")

	if err := fs.Parse(args); err != nil {
		return app.handleFlagParseError("doctor", err)
	}

	report, err := workspace.Doctor(workspace.SyncOptions{
		Path:    *pathValue,
		Version: app.version,
	})
	if err != nil {
		fmt.Fprintln(app.stderr, err)
		return 1
	}

	output, err := workspace.FormatDoctorReport(report, *asJSON)
	if err != nil {
		fmt.Fprintln(app.stderr, err)
		return 1
	}

	fmt.Fprint(app.stdout, output)
	return workspace.DoctorExitCode(report)
}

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

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}

	return ""
}

func parseLanguageEntries(values []string) []sharedkernel.LanguageMapEntry {
	result := []sharedkernel.LanguageMapEntry{}
	for _, value := range values {
		parts := strings.SplitN(value, ":", 2)
		if len(parts) != 2 {
			continue
		}

		result = append(result, sharedkernel.LanguageMapEntry{
			Local:     strings.TrimSpace(parts[0]),
			Canonical: strings.TrimSpace(parts[1]),
		})
	}

	return result
}

func parseBoundedContexts(values []string) []sharedkernel.BoundedContext {
	result := []sharedkernel.BoundedContext{}
	for _, value := range values {
		parts := strings.SplitN(value, ":", 2)
		if len(parts) != 2 {
			continue
		}

		result = append(result, sharedkernel.BoundedContext{
			Name:        strings.TrimSpace(parts[0]),
			Description: strings.TrimSpace(parts[1]),
		})
	}

	return result
}

func (app *App) collectScaffold(root string, seed sharedkernel.Scaffold, selectedProfile string, archetype string, toolchain string, preset string, allowPlaceholders bool) (sharedkernel.Scaffold, error) {
	reader := bufio.NewReader(app.stdin)
	scaffold := seed
	selectedProfile = profile.NormalizeProfile(selectedProfile)

	scaffold.ProjectName = app.promptRequired(reader, "Project name", firstNonEmpty(scaffold.ProjectName, filepath.Base(root)))
	scaffold.ProductSummary = app.promptRequired(reader, "Product summary", firstNonEmpty(scaffold.ProductSummary, "a product with reusable multi-agent governance, high-standard guardrails, and explicit ownership"))

	recommendedCommands, hasRecommended := profile.DefaultGateCommands(selectedProfile, toolchain)
	if allowPlaceholders && !hasRecommended {
		recommendedCommands = profile.PlaceholderGateCommands()
	}

	scaffold.SetupCommand = app.promptRequired(reader, "Setup command", firstNonEmpty(scaffold.SetupCommand, recommendedCommands.Setup))
	scaffold.LintCommand = app.promptRequired(reader, "Lint command", firstNonEmpty(scaffold.LintCommand, recommendedCommands.Lint))
	scaffold.TestCommand = app.promptRequired(reader, "Test command", firstNonEmpty(scaffold.TestCommand, recommendedCommands.Test))
	scaffold.BuildCommand = app.promptRequired(reader, "Build command", firstNonEmpty(scaffold.BuildCommand, recommendedCommands.Build))

	guardrails := []string{}
	for index, fallback := range profile.DefaultGuardrails(preset) {
		guardrails = append(guardrails, app.promptRequired(
			reader,
			fmt.Sprintf("Guardrail %d", index+1),
			firstNonEmpty(valueAt(scaffold.ProductGuardrails, index), fallback),
		))
	}
	scaffold.ProductGuardrails = guardrails

	languageInput := app.promptRequired(
		reader,
		"Language map entries (local:canonical; separate multiple items with ';')",
		serializeLanguageMap(scaffold.LanguageMap),
	)
	scaffold.LanguageMap = parseLanguageEntries(strings.Split(languageInput, ";"))

	contextInput := app.promptRequired(
		reader,
		"Bounded contexts (name:description; separate multiple items with ';')",
		serializeBoundedContexts(profile.DefaultBoundedContexts(archetype), scaffold.BoundedContexts),
	)
	scaffold.BoundedContexts = parseBoundedContexts(strings.Split(contextInput, ";"))

	steps := []string{}
	for index, fallback := range profile.DefaultOperationalSteps(preset, archetype) {
		steps = append(steps, app.promptRequired(
			reader,
			fmt.Sprintf("Operational step %d", index+1),
			firstNonEmpty(valueAt(scaffold.OperationalSteps, index), fallback),
		))
	}
	scaffold.OperationalSteps = steps

	return profile.PrepareScaffold(root, selectedProfile, archetype, toolchain, preset, allowPlaceholders, scaffold)
}

func serializeLanguageMap(values []sharedkernel.LanguageMapEntry) string {
	if len(values) == 0 {
		values = profile.DefaultLanguageMap()
	}

	items := make([]string, 0, len(values))
	for _, entry := range values {
		items = append(items, strings.TrimSpace(entry.Local)+":"+strings.TrimSpace(entry.Canonical))
	}

	return strings.Join(items, ";")
}

func serializeBoundedContexts(fallback []sharedkernel.BoundedContext, values []sharedkernel.BoundedContext) string {
	if len(values) == 0 {
		values = fallback
	}

	items := make([]string, 0, len(values))
	for _, entry := range values {
		items = append(items, strings.TrimSpace(entry.Name)+":"+strings.TrimSpace(entry.Description))
	}

	return strings.Join(items, ";")
}

func valueAt(values []string, index int) string {
	if index >= 0 && index < len(values) {
		return values[index]
	}

	return ""
}

func (app *App) profileFromWizard(root string, current string) string {
	if current != "" {
		return current
	}

	reader := bufio.NewReader(app.stdin)
	profiles := profile.AvailableProfiles()

	fmt.Fprintf(app.stdout, "Select a profile for %s:\n", filepath.Base(root))
	for index, profile := range profiles {
		fmt.Fprintf(app.stdout, "  %d. %s - %s\n", index+1, profile.Name, profile.Description)
	}

	for {
		fmt.Fprint(app.stdout, "Profile number [1]: ")
		raw, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return ""
		}

		raw = strings.TrimSpace(raw)
		if raw == "" {
			return profiles[0].Name
		}

		value, convErr := strconv.Atoi(raw)
		if convErr == nil && value >= 1 && value <= len(profiles) {
			return profiles[value-1].Name
		}

		fmt.Fprintln(app.stdout, "Choose one of the listed profile numbers.")
	}
}

func (app *App) archetypeFromWizard(root string, current string) string {
	reader := bufio.NewReader(app.stdin)
	fallback := firstNonEmpty(current, profile.InferArchetype(root, ""))
	return app.promptRequired(
		reader,
		"Archetype (api|worker|library|cli|webapp|distributed|generic)",
		fallback,
	)
}

func (app *App) toolchainFromWizard(profileName string, current string) string {
	reader := bufio.NewReader(app.stdin)
	fallback := current
	if fallback == "" || fallback == profile.ToolchainAuto {
		fallback = profile.DefaultToolchainForProfile(profileName)
	}
	return app.promptRequired(
		reader,
		"Toolchain (go|npm|pnpm|yarn|bun|uv|cargo|maven|dotnet|custom)",
		fallback,
	)
}

func (app *App) presetFromWizard(current string) string {
	reader := bufio.NewReader(app.stdin)
	return app.promptRequired(reader, "Preset (strong|minimal)", firstNonEmpty(current, profile.DefaultPreset))
}

func fileExists(pathValue string) bool {
	_, err := os.Stat(pathValue)
	return err == nil
}

func (app *App) allowPlaceholdersFromWizard(current bool) bool {
	reader := bufio.NewReader(app.stdin)
	fallback := "n"
	if current {
		fallback = "y"
	}

	for {
		value := strings.ToLower(app.promptRequired(reader, "Allow placeholders? (y/n)", fallback))
		switch value {
		case "y", "yes":
			return true
		case "n", "no":
			return false
		}
	}
}

func (app *App) promptRequired(reader *bufio.Reader, label string, fallback string) string {
	for {
		if fallback != "" {
			fmt.Fprintf(app.stdout, "%s [%s]: ", label, fallback)
		} else {
			fmt.Fprintf(app.stdout, "%s: ", label)
		}

		raw, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return fallback
		}

		value := strings.TrimSpace(raw)
		if value == "" {
			value = fallback
		}
		if value != "" {
			return value
		}
	}
}
