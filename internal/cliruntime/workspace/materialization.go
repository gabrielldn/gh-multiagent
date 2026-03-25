package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/assets"
	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/render"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

func deriveExpectedFiles(agents string, manifest sharedkernel.Manifest) ([]ExpectedFile, error) {
	sections, err := render.ExtractRequiredSections(agents)
	if err != nil {
		return nil, err
	}

	gateCommands, err := render.ParseGateCommands(sections["Quality Gates"])
	if err != nil {
		return nil, err
	}

	derivedFiles, err := render.RenderDerivedFiles(agents)
	if err != nil {
		return nil, err
	}

	profileFiles, err := render.RenderProfileFiles(manifest, gateCommands)
	if err != nil {
		return nil, err
	}

	expected := []ExpectedFile{
		{
			Path:    "AGENTS.md",
			Kind:    "canonical",
			Content: agents,
		},
	}

	for pathValue, contents := range derivedFiles {
		expected = append(expected, ExpectedFile{
			Path:    pathValue,
			Kind:    "derived",
			Content: contents,
		})
	}
	for pathValue, contents := range profileFiles {
		kind := "profile"
		if strings.Contains(pathValue, "/example/") {
			kind = "profile-example"
		}

		expected = append(expected, ExpectedFile{
			Path:    filepath.ToSlash(pathValue),
			Kind:    kind,
			Content: contents,
		})
	}

	sort.Slice(expected, func(left, right int) bool {
		return expected[left].Path < expected[right].Path
	})

	return expected, nil
}

func materializeFiles(root string, manifest sharedkernel.Manifest, expected []ExpectedFile, force bool, prune bool) (sharedkernel.Manifest, error) {
	previousManaged := managedFileSet(manifest)
	expectedMap := map[string]ExpectedFile{}

	for _, file := range expected {
		expectedMap[file.Path] = file
	}

	for _, file := range expected {
		if file.Path == "AGENTS.md" {
			continue
		}

		absolutePath := filepath.Join(root, filepath.FromSlash(file.Path))
		if !fileExists(absolutePath) {
			continue
		}

		contents, err := readFile(absolutePath)
		if err != nil {
			return sharedkernel.Manifest{}, err
		}

		_, isManaged := previousManaged[file.Path]
		if !isManaged && !render.HasGeneratedMarker(contents) && !force {
			return sharedkernel.Manifest{}, fmt.Errorf(
				"refusing to overwrite unmanaged file: %s",
				file.Path,
			)
		}
	}

	for _, file := range expected {
		if file.Path == "AGENTS.md" {
			continue
		}

		if err := writeFile(
			filepath.Join(root, filepath.FromSlash(file.Path)),
			file.Content,
		); err != nil {
			return sharedkernel.Manifest{}, err
		}
	}

	if prune {
		for oldPath := range previousManaged {
			if oldPath == "AGENTS.md" {
				continue
			}

			if _, keep := expectedMap[oldPath]; keep {
				continue
			}

			target := filepath.Join(root, filepath.FromSlash(oldPath))
			if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return sharedkernel.Manifest{}, err
			}
		}

		if err := pruneProfileOwnedFiles(root, expectedMap); err != nil {
			return sharedkernel.Manifest{}, err
		}
	}

	nextManifest := manifest
	nextManifest.SchemaVersion = schemaVersion
	nextManifest.BundleHash = assets.BundleHash()
	nextManifest.ManagedFiles = []sharedkernel.ManagedFile{}

	for _, file := range expected {
		nextManifest.ManagedFiles = append(nextManifest.ManagedFiles, sharedkernel.ManagedFile{
			Path:   file.Path,
			Kind:   file.Kind,
			SHA256: render.HashContent(file.Content),
		})
	}

	return nextManifest, nil
}

func pruneProfileOwnedFiles(root string, expected map[string]ExpectedFile) error {
	ownedRoot := filepath.Join(root, ".multiagent", "profile")
	if !fileExists(ownedRoot) {
		return nil
	}

	dirs := []string{}
	err := filepath.WalkDir(ownedRoot, func(target string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			dirs = append(dirs, target)
			return nil
		}

		relative, err := filepath.Rel(root, target)
		if err != nil {
			return err
		}

		normalized := filepath.ToSlash(relative)
		if _, keep := expected[normalized]; keep {
			return nil
		}

		return os.Remove(target)
	})
	if err != nil {
		return err
	}

	for index := len(dirs) - 1; index >= 0; index-- {
		_ = os.Remove(dirs[index])
	}

	return nil
}

func syncProject(root string, manifest sharedkernel.Manifest, options SyncOptions) error {
	agents, err := readFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		return err
	}

	expected, err := deriveExpectedFiles(agents, manifest)
	if err != nil {
		return err
	}

	nextManifest, err := materializeFiles(root, manifest, expected, options.Force, options.Prune)
	if err != nil {
		return err
	}

	if nextManifest.BundleVersion == "" {
		nextManifest.BundleVersion = options.Version.Version
	}

	return saveManifest(root, nextManifest)
}
