package app

import (
	"fmt"
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/cliruntime/workspace"
)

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
