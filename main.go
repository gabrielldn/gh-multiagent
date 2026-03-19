package main

import (
	"os"

	"github.com/gabrielldn/gh-multiagent/internal/multiagent"
)

var (
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"
)

func main() {
	app := multiagent.NewApp(
		os.Stdin,
		os.Stdout,
		os.Stderr,
		multiagent.VersionInfo{
			Version:   version,
			Commit:    commit,
			BuildDate: buildDate,
		},
	)

	os.Exit(app.Run(os.Args[1:]))
}
