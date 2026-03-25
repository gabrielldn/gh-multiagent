package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/profile"
	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/render"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
	"github.com/gabrielldn/gh-multiagent/internal/testsupport"
)

func TestInitProjectAppliesStrongDefaultsForAPIBootstrap(t *testing.T) {
	root := t.TempDir()

	err := InitProject(InitOptions{
		Path:              root,
		Profile:           "python",
		Archetype:         profile.ArchetypeAPI,
		Preset:            profile.DefaultPreset,
		CustomizationMode: "flags",
		Scaffold: sharedkernel.Scaffold{
			ProjectName:    "Atlas API",
			ProductSummary: "an API for publishing catalogs with explicit governance",
		},
		Version: testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("InitProject returned error: %v", err)
	}

	agents, err := readFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("readFile returned error: %v", err)
	}

	for _, expected := range []string{
		"`SOLID`",
		"`Clean Code`",
		"`DRY`",
		"`YAGNI`",
		"`Feature Flags` are part of the default guidance",
		"`Swagger/OpenAPI` and `living documentation` are part of the default guidance",
		"`Clean Architecture` is part of the default guidance",
		"`Code Review` is mandatory",
		"uv sync",
		"uv run ruff check .",
	} {
		if !strings.Contains(agents, expected) {
			t.Fatalf("expected generated AGENTS.md to contain %q", expected)
		}
	}

	if placeholders := render.FindPlaceholders(agents); len(placeholders) > 0 {
		t.Fatalf("expected strong bootstrap without placeholders, got %v", placeholders)
	}

	manifest, err := loadManifest(root)
	if err != nil {
		t.Fatalf("loadManifest returned error: %v", err)
	}

	if manifest.Archetype != profile.ArchetypeAPI {
		t.Fatalf("expected api archetype, got %s", manifest.Archetype)
	}
	if manifest.Toolchain != profile.ToolchainUV {
		t.Fatalf("expected uv toolchain, got %s", manifest.Toolchain)
	}
	if manifest.Preset != profile.DefaultPreset {
		t.Fatalf("expected strong preset, got %s", manifest.Preset)
	}
	if manifest.AllowPlaceholders {
		t.Fatalf("expected allowPlaceholders to default to false")
	}
}

func TestInitProjectDetectsTypeScriptBackstageDefaults(t *testing.T) {
	root := t.TempDir()

	if err := writeFile(filepath.Join(root, "backstage.json"), "{\n  \"version\": \"1.0.0\"\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}
	if err := writeFile(filepath.Join(root, "package.json"), "{\n  \"name\": \"backstage-idp\",\n  \"dependencies\": {\"@backstage/app-defaults\": \"^1.0.0\"}\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	err := InitProject(InitOptions{
		Path:              root,
		Profile:           "javascript",
		CustomizationMode: "flags",
		Scaffold: sharedkernel.Scaffold{
			ProjectName:    "Backstage IDP",
			ProductSummary: "an internal developer platform built on Backstage",
		},
		Version: testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("InitProject returned error: %v", err)
	}

	manifest, err := loadManifest(root)
	if err != nil {
		t.Fatalf("loadManifest returned error: %v", err)
	}
	if manifest.Profile != "typescript" {
		t.Fatalf("expected canonical typescript profile, got %s", manifest.Profile)
	}
	if manifest.Toolchain != profile.ToolchainYarn {
		t.Fatalf("expected yarn toolchain for backstage repo, got %s", manifest.Toolchain)
	}
	if manifest.Archetype != profile.ArchetypeWebapp {
		t.Fatalf("expected webapp archetype for backstage repo, got %s", manifest.Archetype)
	}

	agents, err := readFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("readFile returned error: %v", err)
	}
	for _, expected := range []string{
		"- `Profile`: `typescript`",
		"- `Toolchain`: `yarn`",
		"- `Archetype`: `webapp`",
		"`Feature Flags` are part of the default guidance",
	} {
		if !strings.Contains(agents, expected) {
			t.Fatalf("expected AGENTS.md to contain %q", expected)
		}
	}

	if placeholders := render.FindPlaceholders(agents); len(placeholders) > 0 {
		t.Fatalf("expected no placeholders in typescript bootstrap, got %v", placeholders)
	}
}

func TestInitProjectDetectsGoCLIDefaults(t *testing.T) {
	root := t.TempDir()

	if err := writeFile(filepath.Join(root, "go.mod"), "module github.com/example/gh-multiagent\n\ngo 1.26.0\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}
	if err := writeFile(filepath.Join(root, "main.go"), "package main\n\nfunc main() {}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	err := InitProject(InitOptions{
		Path:              root,
		Profile:           "golang",
		CustomizationMode: "flags",
		Scaffold: sharedkernel.Scaffold{
			ProjectName:    "gh-multiagent",
			ProductSummary: "a GitHub CLI extension for managing AGENTS.md-based governance",
		},
		Version: testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("InitProject returned error: %v", err)
	}

	manifest, err := loadManifest(root)
	if err != nil {
		t.Fatalf("loadManifest returned error: %v", err)
	}
	if manifest.Profile != "go" {
		t.Fatalf("expected canonical go profile, got %s", manifest.Profile)
	}
	if manifest.Toolchain != profile.ToolchainGo {
		t.Fatalf("expected go toolchain, got %s", manifest.Toolchain)
	}
	if manifest.Archetype != profile.ArchetypeCLI {
		t.Fatalf("expected cli archetype for go repo, got %s", manifest.Archetype)
	}

	agents, err := readFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("readFile returned error: %v", err)
	}
	for _, expected := range []string{
		"- `Profile`: `go`",
		"- `Toolchain`: `go`",
		"- `Archetype`: `cli`",
		"`go mod download`",
		"`go vet ./...`",
		"`go test ./...`",
		"`go build ./...`",
	} {
		if !strings.Contains(agents, expected) {
			t.Fatalf("expected AGENTS.md to contain %q", expected)
		}
	}
}

func TestInitProjectMaterializesMinimalWorkspace(t *testing.T) {
	root := t.TempDir()

	err := InitProject(InitOptions{
		Path:              root,
		Profile:           "python",
		IncludeExample:    false,
		Scaffold:          testsupport.SampleScaffold(),
		CustomizationMode: "flags",
		Version:           testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("InitProject returned error: %v", err)
	}

	requiredFiles := []string{
		"AGENTS.md",
		"CLAUDE.md",
		".claude/settings.json",
		".github/copilot-instructions.md",
		".github/PULL_REQUEST_TEMPLATE.md",
		".multiagent/manifest.json",
		".multiagent/profile/README.md",
		".multiagent/profile/ci-snippet.yml",
	}

	for _, relativePath := range requiredFiles {
		if !fileExists(filepath.Join(root, relativePath)) {
			t.Fatalf("expected managed file %s to exist", relativePath)
		}
	}

	if fileExists(filepath.Join(root, ".multiagent/profile/example/src/catalog/catalog_service.py")) {
		t.Fatalf("python example should not be materialized by default")
	}
	if fileExists(filepath.Join(root, "package.json")) {
		t.Fatalf("consumer workspace must not inherit repository maintenance files")
	}

	manifest, err := loadManifest(root)
	if err != nil {
		t.Fatalf("loadManifest returned error: %v", err)
	}

	if manifest.Profile != "python" {
		t.Fatalf("expected python profile, got %s", manifest.Profile)
	}
	if manifest.IncludeExample {
		t.Fatalf("expected includeExample to default to false")
	}

	profileReadme, err := readFile(filepath.Join(root, ".multiagent/profile/README.md"))
	if err != nil {
		t.Fatalf("readFile returned error: %v", err)
	}

	if strings.Contains(profileReadme, "[SETUP_COMMAND]") {
		t.Fatalf("profile README still contains placeholders")
	}
	if !strings.Contains(profileReadme, "make lint") {
		t.Fatalf("profile README should contain rendered quality gates")
	}
}

func TestSyncProjectRefreshesDerivedFilesFromAgents(t *testing.T) {
	root := t.TempDir()

	err := InitProject(InitOptions{
		Path:              root,
		Profile:           "python",
		Scaffold:          testsupport.SampleScaffold(),
		CustomizationMode: "flags",
		Version:           testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("InitProject returned error: %v", err)
	}

	agentsPath := filepath.Join(root, "AGENTS.md")
	agents, err := readFile(agentsPath)
	if err != nil {
		t.Fatalf("readFile returned error: %v", err)
	}

	agents = strings.ReplaceAll(agents, "make lint", "ruff check .")
	if err := writeFile(agentsPath, agents); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	if err := SyncProject(SyncOptions{
		Path:    root,
		Prune:   true,
		Version: testsupport.TestVersion,
	}); err != nil {
		t.Fatalf("SyncProject returned error: %v", err)
	}

	claude, err := readFile(filepath.Join(root, "CLAUDE.md"))
	if err != nil {
		t.Fatalf("readFile returned error: %v", err)
	}
	if !strings.Contains(claude, "ruff check .") {
		t.Fatalf("derived files should be refreshed from the updated AGENTS.md")
	}

	profileReadme, err := readFile(filepath.Join(root, ".multiagent/profile/README.md"))
	if err != nil {
		t.Fatalf("readFile returned error: %v", err)
	}
	if !strings.Contains(profileReadme, "ruff check .") {
		t.Fatalf("profile README should be re-rendered from the AGENTS quality gates")
	}
}

func TestUseProfilePrunesOldProfileExampleFiles(t *testing.T) {
	root := t.TempDir()
	includeExample := true

	err := InitProject(InitOptions{
		Path:              root,
		Profile:           "python",
		IncludeExample:    true,
		Scaffold:          testsupport.SampleScaffold(),
		CustomizationMode: "flags",
		Version:           testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("InitProject returned error: %v", err)
	}

	oldPythonExample := filepath.Join(root, ".multiagent/profile/example/src/catalog/catalog_service.py")
	if !fileExists(oldPythonExample) {
		t.Fatalf("expected python example to exist before switching profile")
	}

	if err := UseProfile(ProfileUseOptions{
		Path:           root,
		Profile:        "rust",
		IncludeExample: &includeExample,
		Prune:          true,
		Version:        testsupport.TestVersion,
	}); err != nil {
		t.Fatalf("UseProfile returned error: %v", err)
	}

	if fileExists(oldPythonExample) {
		t.Fatalf("old python example should be pruned after switching to rust")
	}
	if !fileExists(filepath.Join(root, ".multiagent/profile/example/Cargo.toml")) {
		t.Fatalf("expected rust example files to be materialized")
	}

	manifest, err := loadManifest(root)
	if err != nil {
		t.Fatalf("loadManifest returned error: %v", err)
	}
	if manifest.Profile != "rust" {
		t.Fatalf("expected rust profile after switch, got %s", manifest.Profile)
	}
	if manifest.Toolchain != profile.ToolchainCargo {
		t.Fatalf("expected cargo toolchain after switch, got %s", manifest.Toolchain)
	}

	agents, err := readFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("readFile returned error: %v", err)
	}
	if !strings.Contains(agents, "- `Profile`: `rust`") {
		t.Fatalf("expected AGENTS defaults to declare rust profile")
	}
	if !strings.Contains(agents, "- `Toolchain`: `cargo`") {
		t.Fatalf("expected AGENTS defaults to declare cargo toolchain")
	}
	if !strings.Contains(agents, "cargo clippy --all-targets --all-features -- -D warnings") {
		t.Fatalf("expected rust quality gates after switching profile")
	}
	if strings.Contains(agents, "`uv run pytest`") {
		t.Fatalf("did not expect python quality gates to survive a rust profile switch")
	}
}

func TestUseProfileAcceptsJavaScriptAliasAndRefreshesToolchain(t *testing.T) {
	root := t.TempDir()

	if err := InitProject(InitOptions{
		Path:              root,
		Profile:           "python",
		Scaffold:          testsupport.SampleScaffold(),
		CustomizationMode: "flags",
		Version:           testsupport.TestVersion,
	}); err != nil {
		t.Fatalf("InitProject returned error: %v", err)
	}

	if err := writeFile(filepath.Join(root, "package.json"), "{\n  \"name\": \"cli-app\",\n  \"bin\": \"bin/index.js\"\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	if err := UseProfile(ProfileUseOptions{
		Path:    root,
		Profile: "js",
		Prune:   true,
		Version: testsupport.TestVersion,
	}); err != nil {
		t.Fatalf("UseProfile returned error: %v", err)
	}

	manifest, err := loadManifest(root)
	if err != nil {
		t.Fatalf("loadManifest returned error: %v", err)
	}
	if manifest.Profile != "typescript" {
		t.Fatalf("expected canonical typescript profile, got %s", manifest.Profile)
	}
	if manifest.Toolchain != profile.ToolchainNPM {
		t.Fatalf("expected npm toolchain after alias switch, got %s", manifest.Toolchain)
	}

	agents, err := readFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("readFile returned error: %v", err)
	}
	if !strings.Contains(agents, "- `Profile`: `typescript`") {
		t.Fatalf("expected AGENTS defaults to declare typescript profile")
	}
	if !strings.Contains(agents, "npm run lint") {
		t.Fatalf("expected node quality gates after switching profile")
	}
}

func TestUseProfilePreservesDetectedNodeToolchainForSameProfile(t *testing.T) {
	root := t.TempDir()
	includeExample := true

	if err := writeFile(filepath.Join(root, "backstage.json"), "{\n  \"version\": \"1.0.0\"\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}
	if err := writeFile(filepath.Join(root, "package.json"), "{\n  \"name\": \"backstage-idp\",\n  \"dependencies\": {\"@backstage/app-defaults\": \"^1.0.0\"}\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	if err := InitProject(InitOptions{
		Path:              root,
		Profile:           "typescript",
		CustomizationMode: "flags",
		Scaffold: sharedkernel.Scaffold{
			ProjectName:    "Backstage IDP",
			ProductSummary: "an internal developer platform built on Backstage",
		},
		Version: testsupport.TestVersion,
	}); err != nil {
		t.Fatalf("InitProject returned error: %v", err)
	}

	if err := UseProfile(ProfileUseOptions{
		Path:           root,
		Profile:        "typescript",
		IncludeExample: &includeExample,
		Prune:          true,
		Version:        testsupport.TestVersion,
	}); err != nil {
		t.Fatalf("UseProfile returned error: %v", err)
	}

	manifest, err := loadManifest(root)
	if err != nil {
		t.Fatalf("loadManifest returned error: %v", err)
	}
	if manifest.Toolchain != profile.ToolchainYarn {
		t.Fatalf("expected yarn toolchain to be preserved, got %s", manifest.Toolchain)
	}
	if !manifest.IncludeExample {
		t.Fatalf("expected includeExample to be enabled")
	}
	if !fileExists(filepath.Join(root, ".multiagent/profile/example/package.json")) {
		t.Fatalf("expected example files to be materialized")
	}
}

func TestDoctorDetectsOutOfSyncManagedFiles(t *testing.T) {
	root := t.TempDir()

	err := InitProject(InitOptions{
		Path:              root,
		Profile:           "python",
		Scaffold:          testsupport.SampleScaffold(),
		CustomizationMode: "flags",
		Version:           testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("InitProject returned error: %v", err)
	}

	report, err := Doctor(SyncOptions{
		Path:    root,
		Version: testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("Doctor returned error: %v", err)
	}
	if report.Status != "ok" {
		t.Fatalf("expected healthy report, got %#v", report)
	}

	if err := os.WriteFile(filepath.Join(root, "CLAUDE.md"), []byte("manual drift\n"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	report, err = Doctor(SyncOptions{
		Path:    root,
		Version: testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("Doctor returned error: %v", err)
	}
	if report.Status != "error" {
		t.Fatalf("expected doctor to detect drift")
	}

	foundOutOfSync := false
	for _, issue := range report.Issues {
		if issue.Code == "out_of_sync" && issue.Path == "CLAUDE.md" {
			foundOutOfSync = true
		}
	}
	if !foundOutOfSync {
		t.Fatalf("expected out_of_sync issue for CLAUDE.md, got %#v", report.Issues)
	}
}

func TestDoctorDetectsManifestDefaultsDivergence(t *testing.T) {
	root := t.TempDir()

	err := InitProject(InitOptions{
		Path:              root,
		Profile:           "python",
		Scaffold:          testsupport.SampleScaffold(),
		CustomizationMode: "flags",
		Version:           testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("InitProject returned error: %v", err)
	}

	manifest, err := loadManifest(root)
	if err != nil {
		t.Fatalf("loadManifest returned error: %v", err)
	}

	manifest.Profile = "rust"
	manifest.Toolchain = profile.ToolchainCargo
	if err := saveManifest(root, manifest); err != nil {
		t.Fatalf("saveManifest returned error: %v", err)
	}

	report, err := Doctor(SyncOptions{
		Path:    root,
		Version: testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("Doctor returned error: %v", err)
	}
	if report.Status != "error" {
		t.Fatalf("expected doctor to detect manifest divergence")
	}

	foundProfile := false
	foundToolchain := false
	for _, issue := range report.Issues {
		if issue.Code == "manifest_profile_divergence" {
			foundProfile = true
		}
		if issue.Code == "manifest_toolchain_divergence" {
			foundToolchain = true
		}
	}

	if !foundProfile {
		t.Fatalf("expected manifest_profile_divergence issue, got %#v", report.Issues)
	}
	if !foundToolchain {
		t.Fatalf("expected manifest_toolchain_divergence issue, got %#v", report.Issues)
	}
}

func TestSyncProjectMigratesManifestV1ToV2(t *testing.T) {
	root := t.TempDir()

	err := InitProject(InitOptions{
		Path:              root,
		Profile:           "rust",
		Archetype:         profile.ArchetypeCLI,
		CustomizationMode: "flags",
		Scaffold:          testsupport.SampleScaffold(),
		Version:           testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("InitProject returned error: %v", err)
	}

	manifest, err := loadManifest(root)
	if err != nil {
		t.Fatalf("loadManifest returned error: %v", err)
	}

	legacy := map[string]any{
		"schemaVersion":     1,
		"bundleVersion":     manifest.BundleVersion,
		"bundleHash":        manifest.BundleHash,
		"profile":           manifest.Profile,
		"includeExample":    manifest.IncludeExample,
		"customizationMode": manifest.CustomizationMode,
		"managedFiles":      manifest.ManagedFiles,
	}
	raw, err := json.MarshalIndent(legacy, "", "  ")
	if err != nil {
		t.Fatalf("MarshalIndent returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, ".multiagent", "manifest.json"), append(raw, '\n'), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	if err := SyncProject(SyncOptions{
		Path:    root,
		Prune:   true,
		Version: testsupport.TestVersion,
	}); err != nil {
		t.Fatalf("SyncProject returned error: %v", err)
	}

	migrated, err := loadManifest(root)
	if err != nil {
		t.Fatalf("loadManifest returned error after migration: %v", err)
	}

	if migrated.SchemaVersion != schemaVersion {
		t.Fatalf("expected migrated schema version %d, got %d", schemaVersion, migrated.SchemaVersion)
	}
	if migrated.Preset != profile.DefaultPreset {
		t.Fatalf("expected migrated preset %s, got %s", profile.DefaultPreset, migrated.Preset)
	}
	if migrated.Toolchain != profile.ToolchainCustom {
		t.Fatalf("expected custom toolchain inferred from make commands, got %s", migrated.Toolchain)
	}
	if migrated.Archetype != profile.ArchetypeCLI {
		t.Fatalf("expected cli archetype inferred from AGENTS defaults, got %s", migrated.Archetype)
	}
}

func TestAllowPlaceholdersOptInKeepsDoctorGreen(t *testing.T) {
	root := t.TempDir()

	err := InitProject(InitOptions{
		Path:              root,
		Profile:           "python",
		Archetype:         profile.DefaultArchetype,
		Toolchain:         profile.ToolchainCustom,
		Preset:            profile.DefaultPreset,
		AllowPlaceholders: true,
		CustomizationMode: "flags",
		Scaffold: sharedkernel.Scaffold{
			ProjectName:    "Placeholder Ready",
			ProductSummary: "a project that intentionally opted into placeholders",
		},
		Version: testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("InitProject returned error: %v", err)
	}

	agents, err := readFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("readFile returned error: %v", err)
	}
	if !strings.Contains(agents, "[SETUP_COMMAND]") {
		t.Fatalf("expected AGENTS.md to keep placeholders when allowPlaceholders=true")
	}

	report, err := Doctor(SyncOptions{
		Path:    root,
		Version: testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("Doctor returned error: %v", err)
	}
	if report.Status != "ok" {
		t.Fatalf("expected doctor to accept opted-in placeholders, got %#v", report)
	}
}

func TestDoctorFlagsPlaceholdersWhenNotAllowed(t *testing.T) {
	root := t.TempDir()

	err := InitProject(InitOptions{
		Path:              root,
		Profile:           "python",
		Archetype:         profile.ArchetypeAPI,
		CustomizationMode: "flags",
		Scaffold:          testsupport.SampleScaffold(),
		Version:           testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("InitProject returned error: %v", err)
	}

	agentsPath := filepath.Join(root, "AGENTS.md")
	agents, err := readFile(agentsPath)
	if err != nil {
		t.Fatalf("readFile returned error: %v", err)
	}
	agents = strings.Replace(agents, "make setup", "[SETUP_COMMAND]", 1)
	if err := writeFile(agentsPath, agents); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	report, err := Doctor(SyncOptions{
		Path:    root,
		Version: testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("Doctor returned error: %v", err)
	}
	if report.Status != "error" {
		t.Fatalf("expected doctor to flag placeholders")
	}

	foundPlaceholderIssue := false
	for _, issue := range report.Issues {
		if issue.Code == "placeholder_pending" && issue.Path == "AGENTS.md" {
			foundPlaceholderIssue = true
		}
	}
	if !foundPlaceholderIssue {
		t.Fatalf("expected placeholder_pending issue for AGENTS.md, got %#v", report.Issues)
	}
}

func TestInitProjectRefusesToOverwriteUnmanagedCompatibilityFileWithoutForce(t *testing.T) {
	root := t.TempDir()

	if err := writeFile(filepath.Join(root, ".github/copilot-instructions.md"), "manual instructions\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	err := InitProject(InitOptions{
		Path:              root,
		Profile:           "python",
		Scaffold:          testsupport.SampleScaffold(),
		CustomizationMode: "flags",
		Version:           testsupport.TestVersion,
	})
	if err == nil {
		t.Fatalf("expected InitProject to refuse overwriting unmanaged compatibility files")
	}
	if !strings.Contains(err.Error(), "refusing to overwrite unmanaged file") {
		t.Fatalf("expected unmanaged file error, got %v", err)
	}
}

func TestInitProjectOverwritesUnmanagedCompatibilityFileWithForce(t *testing.T) {
	root := t.TempDir()

	if err := writeFile(filepath.Join(root, ".github/copilot-instructions.md"), "manual instructions\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	if err := InitProject(InitOptions{
		Path:              root,
		Profile:           "python",
		Force:             true,
		Scaffold:          testsupport.SampleScaffold(),
		CustomizationMode: "flags",
		Version:           testsupport.TestVersion,
	}); err != nil {
		t.Fatalf("InitProject returned error with force=true: %v", err)
	}

	contents, err := readFile(filepath.Join(root, ".github/copilot-instructions.md"))
	if err != nil {
		t.Fatalf("readFile returned error: %v", err)
	}
	if !strings.Contains(contents, "GitHub Copilot Repository Instructions") {
		t.Fatalf("expected managed compatibility file to be regenerated, got %q", contents)
	}
}

func TestManagedFilesMatchExpectedBytesAndManifestHashes(t *testing.T) {
	root := t.TempDir()

	if err := InitProject(InitOptions{
		Path:              root,
		Profile:           "python",
		Scaffold:          testsupport.SampleScaffold(),
		CustomizationMode: "flags",
		Version:           testsupport.TestVersion,
	}); err != nil {
		t.Fatalf("InitProject returned error: %v", err)
	}

	manifest, err := loadManifest(root)
	if err != nil {
		t.Fatalf("loadManifest returned error: %v", err)
	}

	agents, err := readFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("readFile returned error: %v", err)
	}

	expectedFiles, err := deriveExpectedFiles(agents, manifest)
	if err != nil {
		t.Fatalf("deriveExpectedFiles returned error: %v", err)
	}

	expectedByPath := map[string]ExpectedFile{}
	for _, file := range expectedFiles {
		expectedByPath[file.Path] = file
	}

	for _, managedFile := range manifest.ManagedFiles {
		expectedFile, ok := expectedByPath[managedFile.Path]
		if !ok {
			t.Fatalf("manifest tracked unexpected file %s", managedFile.Path)
		}

		actualContents, err := readFile(filepath.Join(root, filepath.FromSlash(managedFile.Path)))
		if err != nil {
			t.Fatalf("readFile returned error for %s: %v", managedFile.Path, err)
		}
		if actualContents != expectedFile.Content {
			t.Fatalf("managed file %s does not match expected bytes", managedFile.Path)
		}
		if managedFile.SHA256 != render.HashContent(expectedFile.Content) {
			t.Fatalf("managed file %s has stale manifest hash", managedFile.Path)
		}
	}
}

func TestSelfDogfoodWorkspaceIsDoctorCleanAndByteAligned(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd returned error: %v", err)
	}
	root := filepath.Clean(filepath.Join(wd, "..", "..", ".."))

	report, err := Doctor(SyncOptions{
		Path:    root,
		Version: testsupport.TestVersion,
	})
	if err != nil {
		t.Fatalf("Doctor returned error: %v", err)
	}
	if report.Status != "ok" {
		t.Fatalf("expected self-dogfood doctor to be ok, got %#v", report)
	}

	manifest, err := loadManifest(root)
	if err != nil {
		t.Fatalf("loadManifest returned error: %v", err)
	}

	agents, err := readFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("readFile returned error: %v", err)
	}

	expectedFiles, err := deriveExpectedFiles(agents, manifest)
	if err != nil {
		t.Fatalf("deriveExpectedFiles returned error: %v", err)
	}

	for _, expectedFile := range expectedFiles {
		actualContents, err := readFile(filepath.Join(root, filepath.FromSlash(expectedFile.Path)))
		if err != nil {
			t.Fatalf("readFile returned error for %s: %v", expectedFile.Path, err)
		}
		if actualContents != expectedFile.Content {
			t.Fatalf("self-dogfood file %s drifted from rendered bytes", expectedFile.Path)
		}
	}
}
