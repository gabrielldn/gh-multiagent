package assets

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

//go:embed bundle/**
var embeddedBundle embed.FS

const rendererSalt = "gh-multiagent-renderer-v2"

var (
	bundleHashOnce sync.Once
	bundleHash     string
)

func ReadAsset(relativePath string) (string, error) {
	contents, err := fs.ReadFile(embeddedBundle, path.Join("bundle", relativePath))
	if err != nil {
		return "", err
	}

	return string(contents), nil
}

func WalkAssetPaths(prefix string) ([]string, error) {
	base := path.Join("bundle", prefix)
	paths := []string{}

	err := fs.WalkDir(embeddedBundle, base, func(target string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			return nil
		}

		paths = append(paths, strings.TrimPrefix(target, "bundle/"))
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
		paths, err := WalkAssetPaths("")
		if err != nil {
			bundleHash = "unavailable"
			return
		}

		hash := sha256.New()
		hash.Write([]byte(rendererSalt))

		for _, assetPath := range paths {
			contents, readErr := ReadAsset(assetPath)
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
