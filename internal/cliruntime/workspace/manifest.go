package workspace

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/profile"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

func manifestPath(root string) string {
	return filepath.Join(root, ".multiagent", "manifest.json")
}

func loadManifest(root string) (sharedkernel.Manifest, error) {
	pathValue := manifestPath(root)
	contents, err := readFile(pathValue)
	if err != nil {
		return sharedkernel.Manifest{}, err
	}

	var manifest sharedkernel.Manifest
	if err := json.Unmarshal([]byte(contents), &manifest); err != nil {
		return sharedkernel.Manifest{}, err
	}

	if manifest.SchemaVersion != 1 && manifest.SchemaVersion != schemaVersion {
		return sharedkernel.Manifest{}, fmt.Errorf(
			"unsupported manifest schema version %d; expected %d",
			manifest.SchemaVersion,
			schemaVersion,
		)
	}

	agents, _ := readFile(filepath.Join(root, "AGENTS.md"))
	return normalizeManifest(root, manifest, agents)
}

func saveManifest(root string, manifest sharedkernel.Manifest) error {
	pathValue := manifestPath(root)
	manifest.SchemaVersion = schemaVersion

	contents, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}

	return writeFile(pathValue, string(contents)+"\n")
}

func managedFileSet(manifest sharedkernel.Manifest) map[string]sharedkernel.ManagedFile {
	set := map[string]sharedkernel.ManagedFile{}

	for _, file := range manifest.ManagedFiles {
		set[file.Path] = file
	}

	return set
}

func normalizeManifest(root string, manifest sharedkernel.Manifest, agents string) (sharedkernel.Manifest, error) {
	output := manifest
	output.SchemaVersion = schemaVersion
	output.Preset = profile.NormalizePreset(output.Preset)
	output.AllowPlaceholders = manifest.AllowPlaceholders
	output.Profile = profile.NormalizeProfile(output.Profile)

	if !profile.IsSupportedProfile(output.Profile) {
		return sharedkernel.Manifest{}, fmt.Errorf("unsupported profile: %s", output.Profile)
	}

	if output.Archetype == "" {
		output.Archetype = profile.InferArchetype(root, agents)
	}
	output.Archetype = profile.NormalizeArchetype(output.Archetype)

	if output.Toolchain == "" || output.Toolchain == profile.ToolchainAuto {
		inferredToolchain, inferErr := profile.InferToolchain(root, output.Profile, agents)
		if inferErr != nil {
			return sharedkernel.Manifest{}, inferErr
		}
		output.Toolchain = inferredToolchain
	}
	if output.Toolchain == "" {
		if output.AllowPlaceholders {
			output.Toolchain = profile.ToolchainCustom
		} else {
			return sharedkernel.Manifest{}, profile.NewMissingToolchainError(root, output.Profile)
		}
	}
	if !profile.IsSupportedToolchain(output.Toolchain) {
		output.Toolchain = profile.ToolchainCustom
	}

	return output, nil
}
