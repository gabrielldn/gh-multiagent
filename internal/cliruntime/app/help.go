package app

import (
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/profile"
)

type helpFlag struct {
	Name        string
	Description string
	Default     string
}

type helpTopic struct {
	Path        string
	Summary     string
	Usage       string
	Description string
	Flags       []helpFlag
	Examples    []string
	Notes       []string
	SeeAlso     []string
}

type commandGroup struct {
	Title  string
	Topics []string
}

var rootHelpGroups = []commandGroup{
	{
		Title:  "Getting Started",
		Topics: []string{"init", "profile list"},
	},
	{
		Title:  "Day-to-Day Maintenance",
		Topics: []string{"sync", "doctor", "profile use"},
	},
	{
		Title:  "Reference",
		Topics: []string{"help", "man", "version"},
	},
}

var commandHelpOrder = []string{
	"init",
	"sync",
	"doctor",
	"profile",
	"profile list",
	"profile use",
	"help",
	"man",
	"version",
}

func commandHelpTopics() map[string]helpTopic {
	return map[string]helpTopic{
		"init": {
			Path:    "init",
			Summary: "Bootstrap or retrofit a repository with a managed multi-agent layer.",
			Usage:   "gh multiagent init [flags]",
			Description: "Create the AGENTS.md-based governance layer in a repository. " +
				"If AGENTS.md does not exist, the command can guide you through an interactive wizard. " +
				"If AGENTS.md already exists, init retrofits the repository and connects it to the managed compatibility files under .multiagent/.",
			Flags: []helpFlag{
				{Name: "--path <dir>", Description: "Target repository. Use `.` for the current directory.", Default: "."},
				{Name: "--profile <name>", Description: "Language profile to materialize. Supported values are `python`, `rust`, `go`, `java`, `csharp`, and `typescript`. Friendly aliases `golang`, `js`, `javascript`, and `ts` map to `go` or `typescript` as appropriate."},
				{Name: "--archetype <name>", Description: "Repository shape. Supported values are `api`, `worker`, `library`, `cli`, `webapp`, `distributed`, and `generic`."},
				{Name: "--toolchain <name>", Description: "Command family used for setup, lint, test, and build. Supported values are `auto`, `go`, `npm`, `pnpm`, `yarn`, `bun`, `uv`, `cargo`, `maven`, `dotnet`, and `custom`.", Default: "auto"},
				{Name: "--preset <name>", Description: "Policy strength preset. Use `strong` for opinionated defaults and `minimal` for a lighter baseline.", Default: "strong"},
				{Name: "--include-example", Description: "Also materialize the example project shipped with the chosen profile.", Default: "false"},
				{Name: "--non-interactive", Description: "Disable the wizard and rely only on flags and auto-detection.", Default: "false"},
				{Name: "--allow-placeholders", Description: "Keep explicit placeholders when the tool cannot infer real commands automatically.", Default: "false"},
				{Name: "--force", Description: "Allow overwriting compatibility files that are not currently tracked as managed.", Default: "false"},
				{Name: "--project-name <name>", Description: "Project name written into AGENTS.md."},
				{Name: "--product-summary <text>", Description: "Short summary used in the AGENTS.md overview."},
				{Name: "--setup-command <cmd>", Description: "Canonical setup command to persist in Quality Gates."},
				{Name: "--lint-command <cmd>", Description: "Canonical lint command to persist in Quality Gates."},
				{Name: "--test-command <cmd>", Description: "Canonical test command to persist in Quality Gates."},
				{Name: "--build-command <cmd>", Description: "Canonical build command to persist in Quality Gates."},
				{Name: "--guardrail <text>", Description: "Repeatable product guardrail. Pass the flag multiple times to add several entries."},
				{Name: "--language-map <local:canonical>", Description: "Repeatable ubiquitous-language mapping."},
				{Name: "--bounded-context <name:description>", Description: "Repeatable bounded context definition."},
				{Name: "--step <text>", Description: "Repeatable operational workflow step."},
			},
			Examples: []string{
				"gh multiagent init --profile go --archetype cli --toolchain go",
				"gh multiagent init --profile typescript --archetype webapp --toolchain yarn",
				"gh multiagent init --profile java --archetype api --non-interactive --path /srv/payments",
				"gh multiagent init --profile rust --archetype cli --include-example",
			},
			Notes: []string{
				"`strong` and `allow-placeholders=false` are the default choices.",
				"`AGENTS.md` becomes the source of truth for the repository after initialization.",
				"Use this command both for brand new repositories and for existing repositories that already have code.",
			},
			SeeAlso: []string{"sync", "doctor", "profile list", "man"},
		},
		"sync": {
			Path:        "sync",
			Summary:     "Regenerate managed files from the current AGENTS.md.",
			Usage:       "gh multiagent sync [flags]",
			Description: "Refresh the derived compatibility files for Claude, GitHub Copilot, Cursor, and the active profile. Run this after editing AGENTS.md or after changing profile-related options.",
			Flags: []helpFlag{
				{Name: "--path <dir>", Description: "Target repository. Use `.` for the current directory.", Default: "."},
				{Name: "--prune", Description: "Delete stale managed files from older profiles or options. Unmanaged files are left alone.", Default: "false"},
				{Name: "--force", Description: "Allow overwriting compatibility files that are not currently tracked as managed.", Default: "false"},
			},
			Examples: []string{
				"gh multiagent sync",
				"gh multiagent sync --path /srv/payments --prune",
			},
			Notes: []string{
				"Use `sync` after manually editing `AGENTS.md`.",
				"`sync --prune` only removes files owned by the extension. It does not delete arbitrary project files.",
			},
			SeeAlso: []string{"doctor", "init", "profile use"},
		},
		"doctor": {
			Path:        "doctor",
			Summary:     "Validate drift, manifest health, and policy completeness.",
			Usage:       "gh multiagent doctor [flags]",
			Description: "Check whether the managed layer is healthy. Doctor validates required AGENTS.md sections, derived file drift, manifest integrity, stale profile assets, and placeholder policy.",
			Flags: []helpFlag{
				{Name: "--path <dir>", Description: "Target repository. Use `.` for the current directory.", Default: "."},
				{Name: "--json", Description: "Emit a machine-readable JSON report.", Default: "false"},
			},
			Examples: []string{
				"gh multiagent doctor",
				"gh multiagent doctor --json --path /srv/payments",
			},
			Notes: []string{
				"Exit code `0` means healthy. Exit code `1` means drift or policy issues were found.",
				"Run doctor before opening a pull request that changes AGENTS.md or managed files.",
			},
			SeeAlso: []string{"sync", "init", "man"},
		},
		"profile": {
			Path:        "profile",
			Summary:     "Inspect or switch the active language profile.",
			Usage:       "gh multiagent profile <subcommand> [flags]",
			Description: "Profile commands manage the language-specific layer that sits on top of the shared governance core. Use `list` to see available profiles and `use` to switch the active one.",
			Examples: []string{
				"gh multiagent profile list",
				"gh multiagent profile use typescript --path /srv/backstage",
			},
			Notes: []string{
				"Profiles change the profile-owned files under `.multiagent/profile/` and the language-specific defaults reflected in AGENTS.md.",
			},
			SeeAlso: []string{"profile list", "profile use", "init", "man"},
		},
		"profile list": {
			Path:        "profile list",
			Summary:     "Show the profiles that can be materialized.",
			Usage:       "gh multiagent profile list",
			Description: "Print the supported language profiles with a short explanation of the repository style each one targets.",
			Examples: []string{
				"gh multiagent profile list",
			},
			Notes: []string{
				"Use this command when you are not sure which profile matches your repository.",
			},
			SeeAlso: []string{"init", "profile use", "help"},
		},
		"profile use": {
			Path:        "profile use",
			Summary:     "Switch the active profile and refresh its managed assets.",
			Usage:       "gh multiagent profile use <name> [flags]",
			Description: "Change the active profile for a repository that was already initialized. This rewrites the profile metadata in AGENTS.md, refreshes profile assets, and can optionally manage the example project for the new profile.",
			Flags: []helpFlag{
				{Name: "--path <dir>", Description: "Target repository. Use `.` for the current directory.", Default: "."},
				{Name: "--include-example", Description: "Manage the example project shipped with the selected profile.", Default: "false"},
				{Name: "--force", Description: "Allow overwriting compatibility files that are not currently tracked as managed.", Default: "false"},
			},
			Examples: []string{
				"gh multiagent profile use typescript",
				"gh multiagent profile use typescript --include-example --path /srv/backstage",
			},
			Notes: []string{
				"Switching profile keeps unmanaged repository files intact.",
				"The command also refreshes AGENTS.md so the visible defaults stay aligned with the active profile.",
			},
			SeeAlso: []string{"profile list", "sync", "doctor"},
		},
		"help": {
			Path:        "help",
			Summary:     "Show short-form help for the root command or a specific topic.",
			Usage:       "gh multiagent help [command]",
			Description: "Display the friendly built-in help pages. The help command supports nested topics such as `profile use`.",
			Examples: []string{
				"gh multiagent help",
				"gh multiagent help init",
				"gh multiagent help profile use",
			},
			Notes: []string{
				"Use `man` when you want the longer tutorial-style manual instead of the short command reference.",
			},
			SeeAlso: []string{"man", "init", "doctor"},
		},
		"man": {
			Path:        "man",
			Summary:     "Show the built-in manual for the tool or for a specific topic.",
			Usage:       "gh multiagent man [command]",
			Description: "Print the longer built-in manual directly to stdout. The manual explains the mental model, lifecycle, defaults, and recovery flow for the managed layer.",
			Examples: []string{
				"gh multiagent man",
				"gh multiagent man doctor",
				"gh multiagent man profile use",
			},
			Notes: []string{
				"This is a built-in manual. It does not depend on the system `man` program.",
			},
			SeeAlso: []string{"help", "init", "sync"},
		},
		"version": {
			Path:        "version",
			Summary:     "Show the installed version, commit, and build date.",
			Usage:       "gh multiagent version",
			Description: "Print release metadata for the installed extension binary. This is useful when checking whether a local install or a remote release is active.",
			Examples: []string{
				"gh multiagent version",
			},
			SeeAlso: []string{"help", "man"},
		},
	}
}

func (app *App) printRootHelp() {
	fmt.Fprint(app.stdout, renderRootHelp())
}

func (app *App) printTopicHelp(writer io.Writer, topic string) error {
	contents, err := renderCommandHelp(topic)
	if err != nil {
		return err
	}

	fmt.Fprint(writer, contents)
	return nil
}

func (app *App) printManual(writer io.Writer, topic string) error {
	contents, err := renderManual(topic)
	if err != nil {
		return err
	}

	fmt.Fprint(writer, contents)
	return nil
}

func (app *App) newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

func (app *App) handleFlagParseError(topic string, err error) int {
	if err == nil {
		return 0
	}
	if err == flag.ErrHelp {
		if helpErr := app.printTopicHelp(app.stdout, topic); helpErr != nil {
			fmt.Fprintln(app.stderr, helpErr)
			return 1
		}
		return 0
	}

	fmt.Fprintf(app.stderr, "%v\n\n", err)
	if helpErr := app.printTopicHelp(app.stderr, topic); helpErr != nil {
		fmt.Fprintln(app.stderr, helpErr)
	}
	return 1
}

func renderRootHelp() string {
	var builder strings.Builder

	builder.WriteString("gh multiagent\n\n")
	builder.WriteString("Adopt and maintain an AGENTS.md-based multi-agent governance layer in any repository.\n\n")
	builder.WriteString("Most common workflow:\n")
	builder.WriteString("  1. Run `gh multiagent init` to bootstrap or retrofit the repository.\n")
	builder.WriteString("  2. Edit `AGENTS.md` so it reflects your real domain, guardrails, and commands.\n")
	builder.WriteString("  3. Run `gh multiagent sync` to refresh derived files.\n")
	builder.WriteString("  4. Run `gh multiagent doctor` to confirm the managed layer is healthy.\n\n")
	builder.WriteString("Command groups:\n")

	topics := commandHelpTopics()
	for _, group := range rootHelpGroups {
		builder.WriteString(fmt.Sprintf("  %s:\n", group.Title))
		for _, topic := range group.Topics {
			doc := topics[topic]
			builder.WriteString(fmt.Sprintf("    %-14s %s\n", doc.Path, doc.Summary))
		}
	}

	builder.WriteString("\nQuick examples:\n")
	builder.WriteString("  gh multiagent init --profile go --archetype cli --toolchain go\n")
	builder.WriteString("  gh multiagent init --profile typescript --archetype webapp --toolchain yarn\n")
	builder.WriteString("  gh multiagent sync --prune\n")
	builder.WriteString("  gh multiagent doctor --json\n")
	builder.WriteString("  gh multiagent profile use typescript --include-example\n\n")
	builder.WriteString("AGENTS.md is the source of truth. The extension manages derived files for Claude,\n")
	builder.WriteString("GitHub Copilot, Cursor, and the active profile based on that canonical file.\n\n")
	builder.WriteString("Run `gh multiagent help <command>` for focused help or `gh multiagent man`\n")
	builder.WriteString("for the full built-in manual.\n")

	return builder.String()
}

func renderCommandHelp(topic string) (string, error) {
	doc, ok := commandHelpTopics()[topic]
	if !ok {
		return "", fmt.Errorf("unknown help topic: %s", topic)
	}

	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("gh multiagent %s\n\n", doc.Path))
	builder.WriteString(doc.Summary + "\n\n")
	builder.WriteString("Usage:\n")
	builder.WriteString("  " + doc.Usage + "\n\n")
	builder.WriteString("What it does:\n")
	builder.WriteString("  " + doc.Description + "\n")

	writeFlagSection(&builder, doc.Flags)
	writeListSection(&builder, "Examples", doc.Examples, "  ")
	writeListSection(&builder, "Notes", doc.Notes, "  - ")
	writeListSection(&builder, "See also", doc.SeeAlso, "  - gh multiagent ")

	return builder.String(), nil
}

func renderManual(topic string) (string, error) {
	if topic == "" {
		return renderRootManual(), nil
	}

	return renderTopicManual(topic)
}

func renderRootManual() string {
	var builder strings.Builder

	builder.WriteString("gh multiagent manual\n\n")
	builder.WriteString("OVERVIEW\n")
	builder.WriteString("  gh multiagent helps you adopt a reusable AGENTS.md-based governance layer\n")
	builder.WriteString("  without dragging an extra maintenance workspace into the consumer project.\n")
	builder.WriteString("  The extension manages AGENTS.md-compatible files for Claude, GitHub Copilot,\n")
	builder.WriteString("  Cursor, and the selected language profile.\n\n")
	builder.WriteString("MENTAL MODEL\n")
	builder.WriteString("  - `AGENTS.md` is the source of truth.\n")
	builder.WriteString("  - `gh multiagent sync` regenerates derived files from that source of truth.\n")
	builder.WriteString("  - `.multiagent/manifest.json` tracks what the extension owns.\n")
	builder.WriteString("  - `.multiagent/profile/` contains the active profile guide, CI snippet, and\n")
	builder.WriteString("    optional example files.\n")
	builder.WriteString("  - `gh multiagent doctor` tells you whether the managed layer is healthy.\n\n")
	builder.WriteString("FULL LIFECYCLE\n")
	builder.WriteString("  Install\n")
	builder.WriteString("    gh extension install gabrielldn/gh-multiagent\n\n")
	builder.WriteString("  Greenfield bootstrap\n")
	builder.WriteString("    gh multiagent init --profile go --archetype cli --toolchain go\n")
	builder.WriteString("    Edit AGENTS.md so the domain, guardrails, and commands are real.\n")
	builder.WriteString("    gh multiagent sync\n")
	builder.WriteString("    gh multiagent doctor\n\n")
	builder.WriteString("  Retrofit an existing repository\n")
	builder.WriteString("    gh multiagent init --profile typescript --archetype webapp --toolchain yarn --non-interactive --path /srv/backstage\n")
	builder.WriteString("    gh multiagent sync --path /srv/backstage\n")
	builder.WriteString("    gh multiagent doctor --path /srv/backstage\n\n")
	builder.WriteString("  Switch profile later\n")
	builder.WriteString("    gh multiagent profile use typescript --include-example\n")
	builder.WriteString("    gh multiagent doctor\n\n")
	builder.WriteString("PROFILES AND DEFAULTS\n")
	for _, availableProfile := range profile.AvailableProfiles() {
		builder.WriteString(fmt.Sprintf("  - `%s`: %s Default toolchain: `%s`.\n", availableProfile.Name, availableProfile.Description, profile.DefaultToolchainForProfile(availableProfile.Name)))
	}
	builder.WriteString("  - `strong` is the default preset and enables the more opinionated baseline.\n")
	builder.WriteString("  - `allow-placeholders=false` is the default. Placeholder content stays only\n")
	builder.WriteString("    when you opt into it.\n")
	builder.WriteString("  - Go repositories should use the `go` profile; `golang` is accepted as a\n")
	builder.WriteString("    friendly alias.\n")
	builder.WriteString("  - JavaScript repositories should use the `typescript` profile; `js`,\n")
	builder.WriteString("    `javascript`, and `ts` are accepted as friendly aliases.\n")
	builder.WriteString("  - `Swagger/OpenAPI`, `Feature Flags`, `Clean Architecture`, and\n")
	builder.WriteString("    `microservices` are archetype-driven defaults, not universal defaults.\n\n")
	builder.WriteString("TROUBLESHOOTING\n")
	builder.WriteString("  - `refusing to overwrite unmanaged file`: run `doctor`, inspect the file,\n")
	builder.WriteString("    then retry with `--force` only if you want the extension to take ownership.\n")
	builder.WriteString("  - Placeholder errors: either replace the placeholders with real commands or\n")
	builder.WriteString("    re-run initialization with `--allow-placeholders` if you intentionally want\n")
	builder.WriteString("    an incomplete bootstrap.\n")
	builder.WriteString("  - Manifest drift: run `gh multiagent sync`, then `gh multiagent doctor`.\n")
	builder.WriteString("  - Profile mismatch or stale assets: run `gh multiagent profile use <name>` and\n")
	builder.WriteString("    then `gh multiagent doctor`.\n\n")
	builder.WriteString("COMMAND REFERENCE\n")

	for _, topic := range commandHelpOrder {
		builder.WriteString(renderManualReferenceBlock(commandHelpTopics()[topic]))
	}

	builder.WriteString("SEE ALSO\n")
	builder.WriteString("  gh multiagent help <command>\n")
	builder.WriteString("  gh multiagent man <command>\n")
	builder.WriteString("  gh multiagent version\n")

	return builder.String()
}

func renderTopicManual(topic string) (string, error) {
	doc, ok := commandHelpTopics()[topic]
	if !ok {
		return "", fmt.Errorf("unknown manual topic: %s", topic)
	}

	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("gh multiagent manual: %s\n\n", doc.Path))
	builder.WriteString("OVERVIEW\n")
	builder.WriteString("  " + doc.Description + "\n\n")
	builder.WriteString("USAGE\n")
	builder.WriteString("  " + doc.Usage + "\n")

	writeFlagManualSection(&builder, doc.Flags)
	writeListSection(&builder, "Examples", doc.Examples, "  ")
	writeListSection(&builder, "Operational notes", doc.Notes, "  - ")
	writeListSection(&builder, "See also", doc.SeeAlso, "  - gh multiagent ")

	return builder.String(), nil
}

func renderManualReferenceBlock(doc helpTopic) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("\n  %s\n", strings.ToUpper(doc.Path)))
	builder.WriteString("    " + doc.Summary + "\n")
	builder.WriteString("    Usage: " + doc.Usage + "\n")
	for _, example := range doc.Examples {
		builder.WriteString("    Example: " + example + "\n")
	}

	return builder.String()
}

func resolveDocTopic(args []string) (string, error) {
	if len(args) == 0 {
		return "", nil
	}

	topic := strings.Join(args, " ")
	if _, ok := commandHelpTopics()[topic]; ok {
		return topic, nil
	}

	return "", fmt.Errorf(
		"unknown help topic: %s\nAvailable topics: %s",
		topic,
		strings.Join(availableDocTopics(), ", "),
	)
}

func availableDocTopics() []string {
	topics := make([]string, 0, len(commandHelpTopics()))
	for topic := range commandHelpTopics() {
		topics = append(topics, topic)
	}

	sort.Strings(topics)
	return topics
}

func writeFlagSection(builder *strings.Builder, flags []helpFlag) {
	if len(flags) == 0 {
		return
	}

	builder.WriteString("\nFlags:\n")
	for _, item := range flags {
		builder.WriteString("  " + item.Name)
		if item.Default != "" {
			builder.WriteString(fmt.Sprintf(" (default: %s)", item.Default))
		}
		builder.WriteString("\n")
		builder.WriteString("    " + item.Description + "\n")
	}
}

func writeFlagManualSection(builder *strings.Builder, flags []helpFlag) {
	if len(flags) == 0 {
		return
	}

	builder.WriteString("\nFLAGS\n")
	for _, item := range flags {
		builder.WriteString("  " + item.Name)
		if item.Default != "" {
			builder.WriteString(fmt.Sprintf(" (default: %s)", item.Default))
		}
		builder.WriteString("\n")
		builder.WriteString("    " + item.Description + "\n")
	}
}

func writeListSection(builder *strings.Builder, title string, items []string, prefix string) {
	if len(items) == 0 {
		return
	}

	builder.WriteString("\n" + title + ":\n")
	for _, item := range items {
		builder.WriteString(prefix + item + "\n")
	}
}
