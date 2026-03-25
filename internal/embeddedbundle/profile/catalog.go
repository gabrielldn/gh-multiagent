package profile

import (
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

var aliases = map[string]string{
	"csharp":     "csharp",
	"cs":         "csharp",
	"go":         "go",
	"golang":     "go",
	"java":       "java",
	"js":         "typescript",
	"javascript": "typescript",
	"py":         "python",
	"python":     "python",
	"rs":         "rust",
	"rust":       "rust",
	"ts":         "typescript",
	"typescript": "typescript",
}

func AvailableProfiles() []sharedkernel.ProfileInfo {
	return []sharedkernel.ProfileInfo{
		{
			Name:        "python",
			Description: "Python projects with bounded contexts expressed as packages, modules, or internal services.",
		},
		{
			Name:        "rust",
			Description: "Rust projects organized around crates, libraries, or binaries with explicit ownership.",
		},
		{
			Name:        "java",
			Description: "Java projects with domain-oriented packages, modules, or services.",
		},
		{
			Name:        "csharp",
			Description: "C# projects that map bounded contexts to namespaces, projects, or solutions.",
		},
		{
			Name:        "go",
			Description: "Go projects organized around packages, cmd binaries, or services with explicit ownership.",
		},
		{
			Name:        "typescript",
			Description: "TypeScript-first repositories, including plain JavaScript, Node services, web apps, CLIs, libraries, and monorepos such as Backstage.",
		},
	}
}

func NormalizeProfile(value string) string {
	normalized := strings.TrimSpace(strings.ToLower(value))
	if alias, ok := aliases[normalized]; ok {
		return alias
	}

	return normalized
}

func IsSupportedProfile(name string) bool {
	name = NormalizeProfile(name)
	for _, profile := range AvailableProfiles() {
		if profile.Name == name {
			return true
		}
	}

	return false
}
