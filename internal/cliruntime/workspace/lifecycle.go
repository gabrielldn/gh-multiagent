package workspace

import (
	"fmt"
	"path/filepath"

	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/assets"
	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/profile"
	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/render"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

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
