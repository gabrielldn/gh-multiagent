package workspace

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/profile"
	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/render"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel/policydoc"
)

func requiredSectionTitles() []string {
	return []string{
		"Visao Geral",
		"Guardrails",
		"Guardrails de Implementacao",
		"Quality Gates",
		"Linguagem Ubiqua",
		"Bounded Contexts",
		"Fluxo Operacional",
		"Compatibilidade Multi-Agent",
	}
}

type technicalDefaults struct {
	Profile           string
	Archetype         string
	Toolchain         string
	Preset            string
	AllowPlaceholders *bool
}

func parseTechnicalDefaults(agents string) technicalDefaults {
	section, err := policydoc.ExtractSection(agents, "Defaults Tecnicos")
	if err != nil {
		return technicalDefaults{}
	}

	output := technicalDefaults{}
	for _, line := range strings.Split(section, "\n") {
		trimmed := strings.TrimSpace(line)

		switch {
		case strings.HasPrefix(trimmed, "- `Profile`: `") && strings.HasSuffix(trimmed, "`"):
			output.Profile = profile.NormalizeProfile(strings.TrimSuffix(strings.TrimPrefix(trimmed, "- `Profile`: `"), "`"))
		case strings.HasPrefix(trimmed, "- `Archetype`: `") && strings.HasSuffix(trimmed, "`"):
			output.Archetype = strings.TrimSuffix(strings.TrimPrefix(trimmed, "- `Archetype`: `"), "`")
		case strings.HasPrefix(trimmed, "- `Toolchain`: `") && strings.HasSuffix(trimmed, "`"):
			output.Toolchain = strings.TrimSuffix(strings.TrimPrefix(trimmed, "- `Toolchain`: `"), "`")
		case strings.HasPrefix(trimmed, "- `Preset`: `") && strings.HasSuffix(trimmed, "`"):
			output.Preset = strings.TrimSuffix(strings.TrimPrefix(trimmed, "- `Preset`: `"), "`")
		case strings.HasPrefix(trimmed, "- `Allow Placeholders`: `") && strings.HasSuffix(trimmed, "`"):
			value := strings.TrimSuffix(strings.TrimPrefix(trimmed, "- `Allow Placeholders`: `"), "`")
			allowed := value == "yes"
			output.AllowPlaceholders = &allowed
		}
	}

	return output
}

func Doctor(options SyncOptions) (sharedkernel.DoctorReport, error) {
	root, err := ResolveRoot(options.Path)
	if err != nil {
		return sharedkernel.DoctorReport{}, err
	}

	report := sharedkernel.DoctorReport{
		Status: "ok",
		Root:   root,
	}

	if fileExists(filepath.Join(root, "AGENT.md")) {
		report.Issues = append(report.Issues, sharedkernel.Issue{
			Code:     "legacy_agent_file",
			Path:     "AGENT.md",
			Message:  "Legacy AGENT.md file still exists. Use AGENTS.md as the only canonical file.",
			Severity: "error",
		})
	}

	agentsPath := filepath.Join(root, "AGENTS.md")
	agents, err := readFile(agentsPath)
	if err != nil {
		report.Issues = append(report.Issues, sharedkernel.Issue{
			Code:     "missing_agents",
			Path:     "AGENTS.md",
			Message:  "AGENTS.md is missing.",
			Severity: "error",
		})
		report.Status = "error"
		return report, nil
	}

	for _, title := range requiredSectionTitles() {
		if _, extractErr := render.ExtractSection(agents, title); extractErr != nil {
			report.Issues = append(report.Issues, sharedkernel.Issue{
				Code:     "missing_section",
				Path:     "AGENTS.md",
				Message:  extractErr.Error(),
				Severity: "error",
			})
		}
	}

	manifest, manifestErr := loadManifest(root)
	if manifestErr != nil {
		report.Issues = append(report.Issues, sharedkernel.Issue{
			Code:     "invalid_manifest",
			Path:     ".multiagent/manifest.json",
			Message:  manifestErr.Error(),
			Severity: "error",
		})
		report.Status = "error"
		return report, nil
	}

	report.Profile = manifest.Profile
	report.Archetype = manifest.Archetype
	report.Toolchain = manifest.Toolchain
	report.Preset = manifest.Preset

	defaults := parseTechnicalDefaults(agents)
	if defaults.Profile != "" && defaults.Profile != manifest.Profile {
		report.Issues = append(report.Issues, sharedkernel.Issue{
			Code:     "manifest_profile_divergence",
			Path:     ".multiagent/manifest.json",
			Message:  fmt.Sprintf("Manifest profile is %q but AGENTS.md declares profile %q.", manifest.Profile, defaults.Profile),
			Severity: "error",
		})
	}
	if defaults.Archetype != "" && defaults.Archetype != manifest.Archetype {
		report.Issues = append(report.Issues, sharedkernel.Issue{
			Code:     "manifest_archetype_divergence",
			Path:     ".multiagent/manifest.json",
			Message:  fmt.Sprintf("Manifest archetype is %q but AGENTS.md declares archetype %q.", manifest.Archetype, defaults.Archetype),
			Severity: "error",
		})
	}
	if defaults.Toolchain != "" && defaults.Toolchain != manifest.Toolchain {
		report.Issues = append(report.Issues, sharedkernel.Issue{
			Code:     "manifest_toolchain_divergence",
			Path:     ".multiagent/manifest.json",
			Message:  fmt.Sprintf("Manifest toolchain is %q but AGENTS.md declares toolchain %q.", manifest.Toolchain, defaults.Toolchain),
			Severity: "error",
		})
	}
	if defaults.Preset != "" && defaults.Preset != manifest.Preset {
		report.Issues = append(report.Issues, sharedkernel.Issue{
			Code:     "manifest_preset_divergence",
			Path:     ".multiagent/manifest.json",
			Message:  fmt.Sprintf("Manifest preset is %q but AGENTS.md declares preset %q.", manifest.Preset, defaults.Preset),
			Severity: "error",
		})
	}
	if defaults.AllowPlaceholders != nil && *defaults.AllowPlaceholders != manifest.AllowPlaceholders {
		report.Issues = append(report.Issues, sharedkernel.Issue{
			Code:     "manifest_placeholder_divergence",
			Path:     ".multiagent/manifest.json",
			Message:  fmt.Sprintf("Manifest allowPlaceholders is %t but AGENTS.md declares %t.", manifest.AllowPlaceholders, *defaults.AllowPlaceholders),
			Severity: "error",
		})
	}

	if !manifest.AllowPlaceholders {
		if placeholders := render.FindPlaceholders(agents); len(placeholders) > 0 {
			report.Issues = append(report.Issues, sharedkernel.Issue{
				Code:     "placeholder_pending",
				Path:     "AGENTS.md",
				Message:  fmt.Sprintf("Pending placeholders found: %s", strings.Join(placeholders, ", ")),
				Severity: "error",
			})
		}
	}

	expected, err := deriveExpectedFiles(agents, manifest)
	if err != nil {
		report.Issues = append(report.Issues, sharedkernel.Issue{
			Code:     "render_error",
			Path:     "AGENTS.md",
			Message:  err.Error(),
			Severity: "error",
		})
		report.Status = "error"
		return report, nil
	}

	expectedMap := map[string]ExpectedFile{}
	for _, file := range expected {
		expectedMap[file.Path] = file
	}

	for _, file := range manifest.ManagedFiles {
		report.ManagedFiles += 1

		expectedFile, shouldExist := expectedMap[file.Path]
		if !shouldExist {
			report.Issues = append(report.Issues, sharedkernel.Issue{
				Code:     "stale_managed_file",
				Path:     file.Path,
				Message:  "File is still tracked by the manifest but is no longer expected for the active profile or options.",
				Severity: "error",
			})
			continue
		}

		currentPath := filepath.Join(root, filepath.FromSlash(file.Path))
		currentContents, readErr := readFile(currentPath)
		if readErr != nil {
			report.Issues = append(report.Issues, sharedkernel.Issue{
				Code:     "missing_managed_file",
				Path:     file.Path,
				Message:  "Managed file is missing from the workspace.",
				Severity: "error",
			})
			continue
		}

		if render.HashContent(currentContents) != render.HashContent(expectedFile.Content) {
			report.Issues = append(report.Issues, sharedkernel.Issue{
				Code:     "out_of_sync",
				Path:     file.Path,
				Message:  "Managed file differs from the expected content derived from AGENTS.md.",
				Severity: "error",
			})
		}

		if !manifest.AllowPlaceholders {
			if placeholders := render.FindPlaceholders(currentContents); len(placeholders) > 0 {
				report.Issues = append(report.Issues, sharedkernel.Issue{
					Code:     "placeholder_pending",
					Path:     file.Path,
					Message:  fmt.Sprintf("Pending placeholders found: %s", strings.Join(placeholders, ", ")),
					Severity: "error",
				})
			}
		}

		if file.Kind == "profile" || file.Kind == "profile-example" {
			if manifest.Archetype == "" {
				report.Issues = append(report.Issues, sharedkernel.Issue{
					Code:     "manifest_archetype_divergence",
					Path:     ".multiagent/manifest.json",
					Message:  "Manifest is missing the active archetype metadata.",
					Severity: "error",
				})
			}
		}
	}

	for pathValue := range expectedMap {
		managed := false
		for _, file := range manifest.ManagedFiles {
			if file.Path == pathValue {
				managed = true
				break
			}
		}

		if !managed {
			report.Issues = append(report.Issues, sharedkernel.Issue{
				Code:     "manifest_profile_divergence",
				Path:     pathValue,
				Message:  "Expected managed file is missing from the manifest.",
				Severity: "error",
			})
		}
	}

	profileRoot := filepath.Join(root, ".multiagent", "profile")
	if fileExists(profileRoot) {
		_ = filepath.Walk(profileRoot, func(target string, info os.FileInfo, walkErr error) error {
			if walkErr != nil || info == nil || info.IsDir() {
				return nil
			}

			relative, err := filepath.Rel(root, target)
			if err != nil {
				return nil
			}

			normalized := filepath.ToSlash(relative)
			if _, exists := expectedMap[normalized]; exists {
				return nil
			}

			report.Issues = append(report.Issues, sharedkernel.Issue{
				Code:     "stale_profile_file",
				Path:     normalized,
				Message:  "File lives under the extension-owned .multiagent/profile area but is not expected for the active profile.",
				Severity: "error",
			})
			return nil
		})
	}

	if len(report.Issues) > 0 {
		report.Status = "error"
		sort.Slice(report.Issues, func(left, right int) bool {
			if report.Issues[left].Path == report.Issues[right].Path {
				return report.Issues[left].Code < report.Issues[right].Code
			}

			return report.Issues[left].Path < report.Issues[right].Path
		})
	}

	return report, nil
}

func FormatDoctorReport(report sharedkernel.DoctorReport, asJSON bool) (string, error) {
	if asJSON {
		contents, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return "", err
		}

		return string(contents) + "\n", nil
	}

	if report.Status == "ok" {
		return fmt.Sprintf(
			"Workspace is aligned with AGENTS.md.\nProfile: %s\nArchetype: %s\nToolchain: %s\nPreset: %s\nManaged files: %d\n",
			report.Profile,
			report.Archetype,
			report.Toolchain,
			report.Preset,
			report.ManagedFiles,
		), nil
	}

	var builder strings.Builder
	builder.WriteString("Detected drift or policy issues:\n")
	for _, issue := range report.Issues {
		pathValue := issue.Path
		if pathValue == "" {
			pathValue = "(workspace)"
		}

		builder.WriteString(fmt.Sprintf("- [%s] %s: %s\n", issue.Code, pathValue, issue.Message))
	}

	return builder.String(), nil
}

func DoctorExitCode(report sharedkernel.DoctorReport) int {
	if report.Status == "ok" {
		return 0
	}

	return 1
}

func cleanTestWorkspace(pathValue string) error {
	if err := os.RemoveAll(pathValue); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	return os.MkdirAll(pathValue, 0o755)
}
