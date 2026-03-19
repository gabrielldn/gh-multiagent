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

func AvailableProfiles() []ProfileInfo {
	return []ProfileInfo{
		{
			Name:        "python",
			Description: "Python com bounded contexts em packages, modulos ou services internos.",
		},
		{
			Name:        "rust",
			Description: "Rust com crates, libs ou binarios sob ownership explicito.",
		},
		{
			Name:        "java",
			Description: "Java com packages, modulos ou services orientados por dominio.",
		},
		{
			Name:        "csharp",
			Description: "C# com namespaces, projetos ou solutions por bounded context.",
		},
	}
}

func IsSupportedProfile(name string) bool {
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
