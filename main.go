package main

import (
	"os"

	"github.com/gabrielldn/gh-multiagent/internal/cliruntime/app"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

var (
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"
)

func main() {
	runtimeApp := app.NewApp(
		os.Stdin,
		os.Stdout,
		os.Stderr,
		sharedkernel.VersionInfo{
			Version:   version,
			Commit:    commit,
			BuildDate: buildDate,
		},
	)

	os.Exit(runtimeApp.Run(os.Args[1:]))
}
