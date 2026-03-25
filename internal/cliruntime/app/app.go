package app

import (
	"fmt"
	"io"
	"strings"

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
