package multiagent

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"path"
	"sort"
	"strings"
	"sync"
)

//go:embed assets/**
var embeddedAssets embed.FS

const (
	schemaVersion = 2
	rendererSalt  = "gh-multiagent-renderer-v2"
	managedMarker = "agents-source-hash:"
	profileMarker = "multiagent-profile-hash:"
)

var (
	bundleHashOnce sync.Once
	bundleHash     string
)

var profileAliases = map[string]string{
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

func AvailableProfiles() []ProfileInfo {
	return []ProfileInfo{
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

func normalizeProfile(value string) string {
	normalized := strings.TrimSpace(strings.ToLower(value))
	if alias, ok := profileAliases[normalized]; ok {
		return alias
	}

	return normalized
}

func IsSupportedProfile(name string) bool {
	name = normalizeProfile(name)
	for _, profile := range AvailableProfiles() {
		if profile.Name == name {
			return true
		}
	}

	return false
}

func readAsset(relativePath string) (string, error) {
	contents, err := fs.ReadFile(embeddedAssets, path.Join("assets", relativePath))
	if err != nil {
		return "", err
	}

	return string(contents), nil
}

func walkAssetPaths(prefix string) ([]string, error) {
	base := path.Join("assets", prefix)
	paths := []string{}

	err := fs.WalkDir(embeddedAssets, base, func(target string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			return nil
		}

		paths = append(paths, strings.TrimPrefix(target, "assets/"))
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Strings(paths)
	return paths, nil
}

func BundleHash() string {
	bundleHashOnce.Do(func() {
		paths, err := walkAssetPaths("")
		if err != nil {
			bundleHash = "unavailable"
			return
		}

		hash := sha256.New()
		hash.Write([]byte(rendererSalt))

		for _, assetPath := range paths {
			contents, readErr := readAsset(assetPath)
			if readErr != nil {
				bundleHash = "unavailable"
				return
			}

			hash.Write([]byte(assetPath))
			hash.Write([]byte{0})
			hash.Write([]byte(contents))
			hash.Write([]byte{0})
		}

		bundleHash = hex.EncodeToString(hash.Sum(nil))
	})

	return bundleHash
}
