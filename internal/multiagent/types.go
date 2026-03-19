package multiagent

type VersionInfo struct {
	Version   string
	Commit    string
	BuildDate string
}

type LanguageMapEntry struct {
	Local     string
	Canonical string
}

type BoundedContext struct {
	Name        string
	Description string
}

type Scaffold struct {
	ProjectName             string
	ProductSummary          string
	ProductGuardrails       []string
	SetupCommand            string
	LintCommand             string
	TestCommand             string
	BuildCommand            string
	LanguageMap             []LanguageMapEntry
	BoundedContexts         []BoundedContext
	OperationalSteps        []string
	Profile                 string
	Archetype               string
	Toolchain               string
	Preset                  string
	AllowPlaceholders       bool
	ReviewPolicy            string
	TestingPolicy           string
	SecurityPolicy          string
	MicroservicesPolicy     string
	FeatureFlagsPolicy      string
	OpenAPIPolicy           string
	CleanArchitecturePolicy string
}

type ManagedFile struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	SHA256 string `json:"sha256"`
}

type Manifest struct {
	SchemaVersion     int           `json:"schemaVersion"`
	BundleVersion     string        `json:"bundleVersion"`
	BundleHash        string        `json:"bundleHash"`
	Profile           string        `json:"profile"`
	Archetype         string        `json:"archetype"`
	Toolchain         string        `json:"toolchain"`
	Preset            string        `json:"preset"`
	IncludeExample    bool          `json:"includeExample"`
	AllowPlaceholders bool          `json:"allowPlaceholders"`
	CustomizationMode string        `json:"customizationMode"`
	ManagedFiles      []ManagedFile `json:"managedFiles"`
}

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
	Scaffold          Scaffold
	CustomizationMode string
	Version           VersionInfo
}

type SyncOptions struct {
	Path    string
	Prune   bool
	Force   bool
	Version VersionInfo
}

type ProfileUseOptions struct {
	Path           string
	Profile        string
	IncludeExample *bool
	Force          bool
	Prune          bool
	Version        VersionInfo
}

type GateCommands struct {
	Setup string
	Lint  string
	Test  string
	Build string
}

type ExpectedFile struct {
	Path    string
	Kind    string
	Content string
}

type Issue struct {
	Code     string `json:"code"`
	Path     string `json:"path,omitempty"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
}

type DoctorReport struct {
	Status       string  `json:"status"`
	Root         string  `json:"root"`
	Profile      string  `json:"profile,omitempty"`
	Archetype    string  `json:"archetype,omitempty"`
	Toolchain    string  `json:"toolchain,omitempty"`
	Preset       string  `json:"preset,omitempty"`
	ManagedFiles int     `json:"managedFiles"`
	Issues       []Issue `json:"issues"`
}

type ProfileInfo struct {
	Name        string
	Description string
}
