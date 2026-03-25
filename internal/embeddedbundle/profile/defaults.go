package profile

const (
	DefaultPreset        = "strong"
	MinimalPreset        = "minimal"
	DefaultArchetype     = "generic"
	ToolchainAuto        = "auto"
	ToolchainCustom      = "custom"
	ToolchainUV          = "uv"
	ToolchainCargo       = "cargo"
	ToolchainGo          = "go"
	ToolchainMaven       = "maven"
	ToolchainDotnet      = "dotnet"
	ToolchainNPM         = "npm"
	ToolchainPNPM        = "pnpm"
	ToolchainYarn        = "yarn"
	ToolchainBun         = "bun"
	ArchetypeAPI         = "api"
	ArchetypeWorker      = "worker"
	ArchetypeLibrary     = "library"
	ArchetypeCLI         = "cli"
	ArchetypeWebapp      = "webapp"
	ArchetypeDistributed = "distributed"
)

var (
	supportedArchetypes = []string{
		ArchetypeAPI,
		ArchetypeWorker,
		ArchetypeLibrary,
		ArchetypeCLI,
		ArchetypeWebapp,
		ArchetypeDistributed,
		DefaultArchetype,
	}
	supportedToolchains = []string{
		ToolchainAuto,
		ToolchainNPM,
		ToolchainPNPM,
		ToolchainYarn,
		ToolchainBun,
		ToolchainUV,
		ToolchainCargo,
		ToolchainGo,
		ToolchainMaven,
		ToolchainDotnet,
		ToolchainCustom,
	}
	supportedPresets = []string{DefaultPreset, MinimalPreset}
)

func IsSupportedArchetype(value string) bool {
	for _, item := range supportedArchetypes {
		if item == value {
			return true
		}
	}

	return false
}

func IsSupportedToolchain(value string) bool {
	for _, item := range supportedToolchains {
		if item == value {
			return true
		}
	}

	return false
}

func IsSupportedPreset(value string) bool {
	for _, item := range supportedPresets {
		if item == value {
			return true
		}
	}

	return false
}

func NormalizePreset(value string) string {
	if !IsSupportedPreset(value) {
		return DefaultPreset
	}

	return value
}

func NormalizeArchetype(value string) string {
	if !IsSupportedArchetype(value) {
		return DefaultArchetype
	}

	return value
}

func NormalizeToolchain(profile string, value string) string {
	profile = NormalizeProfile(profile)
	if value == "" || value == ToolchainAuto {
		return DefaultToolchainForProfile(profile)
	}
	if !IsSupportedToolchain(value) {
		return ToolchainCustom
	}

	return value
}

func DefaultToolchainForProfile(profile string) string {
	switch NormalizeProfile(profile) {
	case "python":
		return ToolchainUV
	case "rust":
		return ToolchainCargo
	case "go":
		return ToolchainGo
	case "java":
		return ToolchainMaven
	case "csharp":
		return ToolchainDotnet
	case "typescript":
		return ToolchainNPM
	default:
		return ToolchainCustom
	}
}
