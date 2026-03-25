package workspace

import "github.com/gabrielldn/gh-multiagent/internal/sharedkernel"

const schemaVersion = 2

type InitOptions struct {
	Path              string
	Profile           string
	Archetype         string
	Toolchain         string
	Preset            string
	Force             bool
	NonInteractive    bool
	IncludeExample    bool
	AllowPlaceholders bool
	Scaffold          sharedkernel.Scaffold
	CustomizationMode string
	Version           sharedkernel.VersionInfo
}

type SyncOptions struct {
	Path    string
	Prune   bool
	Force   bool
	Version sharedkernel.VersionInfo
}

type ProfileUseOptions struct {
	Path           string
	Profile        string
	IncludeExample *bool
	Force          bool
	Prune          bool
	Version        sharedkernel.VersionInfo
}

type ExpectedFile struct {
	Path    string
	Kind    string
	Content string
}
