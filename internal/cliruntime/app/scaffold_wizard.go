package app

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/profile"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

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
