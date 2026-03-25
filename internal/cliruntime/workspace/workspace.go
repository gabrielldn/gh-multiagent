package workspace

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/assets"
	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/profile"
	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/render"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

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

func ResolveRoot(pathValue string) (string, error) {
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

func loadManifest(root string) (sharedkernel.Manifest, error) {
	pathValue := manifestPath(root)
	contents, err := os.ReadFile(pathValue)
	if err != nil {
		return sharedkernel.Manifest{}, err
	}

	var manifest sharedkernel.Manifest
	if err := json.Unmarshal(contents, &manifest); err != nil {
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

func parseScaffoldFromAgents(root string, agents string, manifest sharedkernel.Manifest) (sharedkernel.Scaffold, error) {
	visaoGeral, err := render.ExtractSection(agents, "Visao Geral")
	if err != nil {
		return sharedkernel.Scaffold{}, err
	}

	guardrails, err := render.ExtractSection(agents, "Guardrails")
	if err != nil {
		return sharedkernel.Scaffold{}, err
	}

	qualityGates, err := render.ExtractSection(agents, "Quality Gates")
	if err != nil {
		return sharedkernel.Scaffold{}, err
	}

	languageSection, err := render.ExtractSection(agents, "Linguagem Ubiqua")
	if err != nil {
		return sharedkernel.Scaffold{}, err
	}

	boundedContextsSection, err := render.ExtractSection(agents, "Bounded Contexts")
	if err != nil {
		return sharedkernel.Scaffold{}, err
	}

	operationalFlow, err := render.ExtractSection(agents, "Fluxo Operacional")
	if err != nil {
		return sharedkernel.Scaffold{}, err
	}

	projectName := parseProjectName(root, agents)
	gateCommands, err := render.ParseGateCommands(qualityGates)
	if err != nil {
		return sharedkernel.Scaffold{}, err
	}

	return sharedkernel.Scaffold{
		ProjectName:       projectName,
		ProductSummary:    parseProductSummary(projectName, visaoGeral),
		ProductGuardrails: parseBulletItems(guardrails),
		SetupCommand:      gateCommands.Setup,
		LintCommand:       gateCommands.Lint,
		TestCommand:       gateCommands.Test,
		BuildCommand:      gateCommands.Build,
		LanguageMap:       parseLanguageMapEntries(languageSection),
		BoundedContexts:   parseBoundedContextSection(boundedContextsSection),
		OperationalSteps:  parseOperationalSteps(operationalFlow),
		Profile:           manifest.Profile,
		Archetype:         manifest.Archetype,
		Toolchain:         manifest.Toolchain,
		Preset:            manifest.Preset,
		AllowPlaceholders: manifest.AllowPlaceholders,
	}, nil
}

func parseProjectName(root string, agents string) string {
	lines := strings.Split(agents, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") && strings.HasSuffix(trimmed, " AGENTS") {
			return strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(trimmed, "# ")), " AGENTS")
		}
	}

	return filepath.Base(root)
}

func parseProductSummary(projectName string, section string) string {
	for _, line := range strings.Split(section, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		backtickedPrefix := fmt.Sprintf("`%s` e ", projectName)
		plainPrefix := projectName + " e "

		switch {
		case strings.HasPrefix(trimmed, backtickedPrefix):
			return strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(trimmed, backtickedPrefix)), ".")
		case strings.HasPrefix(trimmed, fmt.Sprintf("`%s` is ", projectName)):
			return strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(trimmed, fmt.Sprintf("`%s` is ", projectName))), ".")
		case strings.HasPrefix(trimmed, plainPrefix):
			return strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(trimmed, plainPrefix)), ".")
		case strings.HasPrefix(trimmed, projectName+" is "):
			return strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(trimmed, projectName+" is ")), ".")
		default:
			return strings.TrimSuffix(trimmed, ".")
		}
	}

	return "a product with reusable multi-agent governance, high-standard guardrails, and explicit ownership"
}

func parseBulletItems(section string) []string {
	items := []string{}
	for _, line := range strings.Split(section, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "- ") {
			items = append(items, strings.TrimSpace(strings.TrimPrefix(trimmed, "- ")))
		}
	}

	return items
}

func parseLanguageMapEntries(section string) []sharedkernel.LanguageMapEntry {
	items := []sharedkernel.LanguageMapEntry{}
	for _, line := range strings.Split(section, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "- `") {
			continue
		}

		parts := strings.SplitN(strings.TrimPrefix(trimmed, "- "), " -> ", 2)
		if len(parts) != 2 {
			continue
		}

		local := strings.Trim(parts[0], "`")
		canonical := strings.Trim(parts[1], "`")
		if local == "" || canonical == "" {
			continue
		}

		items = append(items, sharedkernel.LanguageMapEntry{
			Local:     local,
			Canonical: canonical,
		})
	}

	return items
}

func parseBoundedContextSection(section string) []sharedkernel.BoundedContext {
	items := []sharedkernel.BoundedContext{}
	for _, line := range strings.Split(section, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "- `") {
			continue
		}

		payload := strings.TrimPrefix(trimmed, "- ")
		parts := strings.SplitN(payload, ": ", 2)
		if len(parts) != 2 {
			continue
		}

		name := strings.Trim(parts[0], "`")
		description := strings.TrimSpace(parts[1])
		if name == "" || description == "" {
			continue
		}

		items = append(items, sharedkernel.BoundedContext{
			Name:        name,
			Description: description,
		})
	}

	return items
}

func parseOperationalSteps(section string) []string {
	items := []string{}
	for _, line := range strings.Split(section, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		dot := strings.Index(trimmed, ". ")
		if dot <= 0 {
			continue
		}

		if _, err := fmt.Sscanf(trimmed[:dot], "%d", new(int)); err != nil {
			continue
		}

		items = append(items, strings.TrimSpace(trimmed[dot+2:]))
	}

	return items
}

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

	for index := len(dirs) - 1; index >= 0; index -= 1 {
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

func InitProject(options InitOptions) error {
	root, err := ResolveRoot(options.Path)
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

	profileName := profile.NormalizeProfile(options.Profile)
	if !profile.IsSupportedProfile(profileName) {
		return fmt.Errorf("unsupported profile: %s", profileName)
	}

	agentsContents := ""
	if agentsExists {
		agentsContents, err = readFile(agentsPath)
		if err != nil {
			return err
		}
		if !options.AllowPlaceholders && len(render.FindPlaceholders(agentsContents)) > 0 {
			return fmt.Errorf("existing AGENTS.md still contains placeholders; replace them or rerun init with --allow-placeholders")
		}
	}

	archetype := options.Archetype
	if archetype == "" {
		archetype = profile.InferArchetype(root, agentsContents)
	}
	toolchain := options.Toolchain
	if toolchain == "" || toolchain == profile.ToolchainAuto {
		inferredToolchain, inferErr := profile.InferToolchain(root, profileName, agentsContents)
		if inferErr != nil {
			return inferErr
		}
		toolchain = inferredToolchain
		if toolchain == "" && !agentsExists {
			toolchain = profile.DefaultToolchainForProfile(profileName)
		}
	}
	preset := profile.NormalizePreset(options.Preset)
	if preset == "" {
		preset = profile.DefaultPreset
	}

	manifest := sharedkernel.Manifest{
		SchemaVersion:     schemaVersion,
		BundleVersion:     options.Version.Version,
		BundleHash:        assets.BundleHash(),
		Profile:           profileName,
		Archetype:         profile.NormalizeArchetype(archetype),
		Toolchain:         toolchain,
		Preset:            preset,
		IncludeExample:    options.IncludeExample,
		AllowPlaceholders: options.AllowPlaceholders,
		CustomizationMode: options.CustomizationMode,
	}

	if !agentsExists {
		scaffold, prepErr := profile.PrepareScaffold(
			root,
			profileName,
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

		agents, renderErr := render.RenderAgents(scaffold)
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
	root, err := ResolveRoot(options.Path)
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
	root, err := ResolveRoot(options.Path)
	if err != nil {
		return err
	}

	targetProfile := profile.NormalizeProfile(options.Profile)
	if !profile.IsSupportedProfile(targetProfile) {
		return fmt.Errorf("unsupported profile: %s", options.Profile)
	}

	manifest, err := loadManifest(root)
	if err != nil {
		return err
	}

	agents, err := readFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		return err
	}

	scaffold, err := parseScaffoldFromAgents(root, agents, manifest)
	if err != nil {
		return err
	}

	if manifest.Profile == targetProfile && manifest.Toolchain != "" && manifest.Toolchain != profile.ToolchainAuto {
		manifest.Profile = targetProfile
	} else {
		manifest.Profile = targetProfile
		inferredToolchain, inferErr := profile.InferToolchain(root, manifest.Profile, "")
		if inferErr != nil {
			return inferErr
		}
		manifest.Toolchain = inferredToolchain
		if manifest.Toolchain == "" || manifest.Toolchain == profile.ToolchainAuto {
			manifest.Toolchain = profile.DefaultToolchainForProfile(manifest.Profile)
		}
	}
	if options.IncludeExample != nil {
		manifest.IncludeExample = *options.IncludeExample
	}
	if manifest.BundleVersion == "" {
		manifest.BundleVersion = options.Version.Version
	}

	scaffold.Profile = manifest.Profile
	scaffold.Toolchain = manifest.Toolchain
	scaffold.Archetype = manifest.Archetype
	scaffold.Preset = manifest.Preset
	scaffold.AllowPlaceholders = manifest.AllowPlaceholders
	scaffold.SetupCommand = ""
	scaffold.LintCommand = ""
	scaffold.TestCommand = ""
	scaffold.BuildCommand = ""

	prepared, err := profile.PrepareScaffold(
		root,
		manifest.Profile,
		manifest.Archetype,
		manifest.Toolchain,
		manifest.Preset,
		manifest.AllowPlaceholders,
		scaffold,
	)
	if err != nil {
		return err
	}

	manifest.Toolchain = prepared.Toolchain
	manifest.Archetype = prepared.Archetype
	manifest.Preset = prepared.Preset

	renderedAgents, err := render.RenderAgents(prepared)
	if err != nil {
		return err
	}

	if err := writeFile(filepath.Join(root, "AGENTS.md"), renderedAgents); err != nil {
		return err
	}

	return syncProject(root, manifest, SyncOptions{
		Path:    root,
		Prune:   options.Prune,
		Force:   options.Force,
		Version: options.Version,
	})
}
