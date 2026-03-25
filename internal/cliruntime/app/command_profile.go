package app

import (
	"flag"
	"fmt"
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/cliruntime/workspace"
	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/profile"
)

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
