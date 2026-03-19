package multiagent

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func resolveRoot(pathValue string) (string, error) {
	if pathValue == "" {
		pathValue = "."
	}

	return filepath.Abs(pathValue)
}

func ensureParent(pathValue string) error {
	return os.MkdirAll(filepath.Dir(pathValue), 0o755)
}

func fileExists(pathValue string) bool {
	_, err := os.Stat(pathValue)
	return err == nil
}

func readFile(pathValue string) (string, error) {
	contents, err := os.ReadFile(pathValue)
	if err != nil {
		return "", err
	}

	return string(contents), nil
}

func writeFile(pathValue, contents string) error {
	if err := ensureParent(pathValue); err != nil {
		return err
	}

	return os.WriteFile(pathValue, []byte(contents), 0o644)
}

func manifestPath(root string) string {
	return filepath.Join(root, ".multiagent", "manifest.json")
}

func loadManifest(root string) (Manifest, error) {
	pathValue := manifestPath(root)
	contents, err := os.ReadFile(pathValue)
	if err != nil {
		return Manifest{}, err
	}

	var manifest Manifest
	if err := json.Unmarshal(contents, &manifest); err != nil {
		return Manifest{}, err
	}

	if manifest.SchemaVersion != 1 && manifest.SchemaVersion != schemaVersion {
		return Manifest{}, fmt.Errorf(
			"unsupported manifest schema version %d; expected %d",
			manifest.SchemaVersion,
			schemaVersion,
		)
	}

	agents, _ := readFile(filepath.Join(root, "AGENTS.md"))
	return normalizeManifest(root, manifest, agents)
}

func saveManifest(root string, manifest Manifest) error {
	pathValue := manifestPath(root)
	manifest.SchemaVersion = schemaVersion

	contents, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}

	return writeFile(pathValue, string(contents)+"\n")
}

func managedFileSet(manifest Manifest) map[string]ManagedFile {
	set := map[string]ManagedFile{}

	for _, file := range manifest.ManagedFiles {
		set[file.Path] = file
	}

	return set
}

func normalizeManifest(root string, manifest Manifest, agents string) (Manifest, error) {
	output := manifest
	output.SchemaVersion = schemaVersion
	output.Preset = normalizePreset(output.Preset)
	output.AllowPlaceholders = manifest.AllowPlaceholders

	if !IsSupportedProfile(output.Profile) {
		return Manifest{}, fmt.Errorf("unsupported profile: %s", output.Profile)
	}

	if output.Archetype == "" {
		output.Archetype = inferArchetype(root, agents)
	}
	output.Archetype = normalizeArchetype(output.Archetype)

	if output.Toolchain == "" || output.Toolchain == toolchainAuto {
		output.Toolchain = inferToolchain(root, output.Profile, agents)
	}
	if output.Toolchain == "" {
		if output.AllowPlaceholders {
			output.Toolchain = toolchainCustom
		} else {
			return Manifest{}, newMissingToolchainError(root, output.Profile)
		}
	}
	if !IsSupportedToolchain(output.Toolchain) {
		output.Toolchain = toolchainCustom
	}

	return output, nil
}

func deriveExpectedFiles(agents string, manifest Manifest) ([]ExpectedFile, error) {
	sections, err := ExtractRequiredSections(agents)
	if err != nil {
		return nil, err
	}

	gateCommands, err := ParseGateCommands(sections["Quality Gates"])
	if err != nil {
		return nil, err
	}

	derivedFiles, err := RenderDerivedFiles(agents)
	if err != nil {
		return nil, err
	}

	profileFiles, err := RenderProfileFiles(manifest, gateCommands)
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

func materializeFiles(root string, manifest Manifest, expected []ExpectedFile, force bool, prune bool) (Manifest, error) {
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
			return Manifest{}, err
		}

		_, isManaged := previousManaged[file.Path]
		if !isManaged && !HasGeneratedMarker(contents) && !force {
			return Manifest{}, fmt.Errorf(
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
			return Manifest{}, err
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
				return Manifest{}, err
			}
		}

		if err := pruneProfileOwnedFiles(root, expectedMap); err != nil {
			return Manifest{}, err
		}
	}

	nextManifest := manifest
	nextManifest.SchemaVersion = schemaVersion
	nextManifest.BundleHash = BundleHash()
	nextManifest.ManagedFiles = []ManagedFile{}

	for _, file := range expected {
		nextManifest.ManagedFiles = append(nextManifest.ManagedFiles, ManagedFile{
			Path:   file.Path,
			Kind:   file.Kind,
			SHA256: HashContent(file.Content),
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

	for index := len(dirs) - 1; index >= 0; index -= 1 {
		_ = os.Remove(dirs[index])
	}

	return nil
}

func syncProject(root string, manifest Manifest, options SyncOptions) error {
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

func InitProject(options InitOptions) error {
	root, err := resolveRoot(options.Path)
	if err != nil {
		return err
	}

	agentsPath := filepath.Join(root, "AGENTS.md")
	manifestLocation := manifestPath(root)
	agentsExists := fileExists(agentsPath)
	manifestExists := fileExists(manifestLocation)

	if manifestExists {
		return fmt.Errorf("repository already initialized: %s", manifestLocation)
	}

	profile := options.Profile
	if !IsSupportedProfile(profile) {
		return fmt.Errorf("unsupported profile: %s", profile)
	}

	agentsContents := ""
	if agentsExists {
		agentsContents, err = readFile(agentsPath)
		if err != nil {
			return err
		}
		if !options.AllowPlaceholders && len(FindPlaceholders(agentsContents)) > 0 {
			return fmt.Errorf("existing AGENTS.md still contains placeholders; replace them or rerun init with --allow-placeholders")
		}
	}

	archetype := options.Archetype
	if archetype == "" {
		archetype = inferArchetype(root, agentsContents)
	}
	toolchain := options.Toolchain
	if toolchain == "" || toolchain == toolchainAuto {
		toolchain = inferToolchain(root, profile, agentsContents)
		if toolchain == "" && !agentsExists {
			toolchain = defaultToolchainForProfile(profile)
		}
	}
	preset := normalizePreset(options.Preset)
	if preset == "" {
		preset = defaultPreset
	}

	manifest := Manifest{
		SchemaVersion:     schemaVersion,
		BundleVersion:     options.Version.Version,
		BundleHash:        BundleHash(),
		Profile:           profile,
		Archetype:         normalizeArchetype(archetype),
		Toolchain:         toolchain,
		Preset:            preset,
		IncludeExample:    options.IncludeExample,
		AllowPlaceholders: options.AllowPlaceholders,
		CustomizationMode: options.CustomizationMode,
	}

	if !agentsExists {
		scaffold, prepErr := prepareScaffold(
			root,
			profile,
			manifest.Archetype,
			manifest.Toolchain,
			manifest.Preset,
			manifest.AllowPlaceholders,
			options.Scaffold,
		)
		if prepErr != nil {
			return prepErr
		}
		manifest.Toolchain = scaffold.Toolchain
		manifest.Archetype = scaffold.Archetype
		manifest.Preset = scaffold.Preset

		agents, renderErr := RenderAgents(scaffold)
		if renderErr != nil {
			return renderErr
		}

		if !options.Force && fileExists(agentsPath) {
			return fmt.Errorf("refusing to overwrite existing AGENTS.md")
		}

		if err := writeFile(agentsPath, agents); err != nil {
			return err
		}
	} else if manifest.CustomizationMode == "" {
		manifest.CustomizationMode = "retrofit"
	}

	manifest, err = normalizeManifest(root, manifest, agentsContents)
	if err != nil {
		return err
	}

	return syncProject(root, manifest, SyncOptions{
		Path:    root,
		Prune:   true,
		Force:   options.Force,
		Version: options.Version,
	})
}

func SyncProject(options SyncOptions) error {
	root, err := resolveRoot(options.Path)
	if err != nil {
		return err
	}

	manifest, err := loadManifest(root)
	if err != nil {
		return err
	}

	if manifest.BundleVersion == "" {
		manifest.BundleVersion = options.Version.Version
	}

	return syncProject(root, manifest, options)
}

func UseProfile(options ProfileUseOptions) error {
	root, err := resolveRoot(options.Path)
	if err != nil {
		return err
	}

	if !IsSupportedProfile(options.Profile) {
		return fmt.Errorf("unsupported profile: %s", options.Profile)
	}

	manifest, err := loadManifest(root)
	if err != nil {
		return err
	}

	manifest.Profile = options.Profile
	if options.IncludeExample != nil {
		manifest.IncludeExample = *options.IncludeExample
	}
	if manifest.BundleVersion == "" {
		manifest.BundleVersion = options.Version.Version
	}

	return syncProject(root, manifest, SyncOptions{
		Path:    root,
		Prune:   options.Prune,
		Force:   options.Force,
		Version: options.Version,
	})
}
