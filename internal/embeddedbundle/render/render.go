package render

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"text/template"

	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/assets"
	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/profile"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

var (
	placeholderPattern = regexp.MustCompile(`\[[A-Z][A-Z0-9_]+\]`)
)

const (
	managedMarker = "agents-source-hash:"
	profileMarker = "multiagent-profile-hash:"
)

func normalizeScaffold(input sharedkernel.Scaffold) sharedkernel.Scaffold {
	output := input

	output.Profile = profile.NormalizeProfile(output.Profile)
	output.Preset = profile.NormalizePreset(output.Preset)
	output.Archetype = profile.NormalizeArchetype(output.Archetype)
	output.Toolchain = profile.NormalizeToolchain(output.Profile, output.Toolchain)

	if len(output.ProductGuardrails) == 0 {
		output.ProductGuardrails = profile.DefaultGuardrails(output.Preset)
	}
	if len(output.LanguageMap) == 0 {
		output.LanguageMap = profile.DefaultLanguageMap()
	}
	if len(output.BoundedContexts) == 0 {
		output.BoundedContexts = profile.DefaultBoundedContexts(output.Archetype)
	}
	if len(output.OperationalSteps) == 0 {
		output.OperationalSteps = profile.DefaultOperationalSteps(output.Preset, output.Archetype)
	}
	if output.ReviewPolicy == "" {
		output.ReviewPolicy = profile.ReviewPolicy(output.Preset)
	}
	if output.TestingPolicy == "" {
		output.TestingPolicy = profile.TestingPolicy(output.Preset)
	}
	if output.SecurityPolicy == "" {
		output.SecurityPolicy = profile.SecurityPolicy(output.Preset)
	}
	if output.MicroservicesPolicy == "" {
		output.MicroservicesPolicy = profile.MicroservicesPolicy(output.Archetype)
	}
	if output.FeatureFlagsPolicy == "" {
		output.FeatureFlagsPolicy = profile.FeatureFlagsPolicy(output.Archetype)
	}
	if output.OpenAPIPolicy == "" {
		output.OpenAPIPolicy = profile.OpenAPIPolicy(output.Archetype)
	}
	if output.CleanArchitecturePolicy == "" {
		output.CleanArchitecturePolicy = profile.CleanArchitecturePolicy(output.Archetype)
	}

	return output
}

func RenderAgents(scaffold sharedkernel.Scaffold) (string, error) {
	source, err := assets.ReadAsset("templates/AGENTS.md.tmpl")
	if err != nil {
		return "", err
	}

	scaffold = normalizeScaffold(scaffold)

	tmpl, err := template.New("agents").Funcs(template.FuncMap{
		"add1": func(value int) int {
			return value + 1
		},
	}).Parse(source)
	if err != nil {
		return "", err
	}

	var builder strings.Builder
	if err := tmpl.Execute(&builder, scaffold); err != nil {
		return "", err
	}

	return strings.TrimSpace(builder.String()) + "\n", nil
}

func agentsHash(contents string) string {
	hash := sha256.Sum256([]byte(contents))
	return hex.EncodeToString(hash[:])[:12]
}

func withMarker(marker, body string) string {
	return fmt.Sprintf("<!-- %s -->\n%s\n", marker, strings.TrimSpace(body))
}

func withFrontmatter(frontmatter, marker, body string) string {
	return strings.TrimSpace(frontmatter) + "\n<!-- " + marker + " -->\n\n" + strings.TrimSpace(body) + "\n"
}

func ExtractSection(contents, title string) (string, error) {
	lines := strings.Split(contents, "\n")
	start := -1

	for index, line := range lines {
		if strings.TrimSpace(line) == "## "+title {
			start = index
			break
		}
	}

	if start == -1 {
		return "", fmt.Errorf("missing canonical section: %s", title)
	}

	body := []string{}
	for index := start + 1; index < len(lines); index += 1 {
		line := lines[index]
		if strings.HasPrefix(line, "## ") {
			break
		}

		body = append(body, line)
	}

	return strings.TrimSpace(strings.Join(body, "\n")), nil
}

func ExtractRequiredSections(contents string) (map[string]string, error) {
	requiredTitles := []string{
		"Guardrails de Implementacao",
		"Quality Gates",
		"Linguagem Ubiqua",
		"Bounded Contexts",
	}

	sections := map[string]string{}
	for _, title := range requiredTitles {
		body, err := ExtractSection(contents, title)
		if err != nil {
			return nil, err
		}

		sections[title] = body
	}

	return sections, nil
}

func RenderDerivedFiles(agents string) (map[string]string, error) {
	sections, err := ExtractRequiredSections(agents)
	if err != nil {
		return nil, err
	}

	hash := agentsHash(agents)
	marker := fmt.Sprintf("agents-source-hash: %s", hash)
	implementationGuardrails := sections["Guardrails de Implementacao"]
	qualityGates := sections["Quality Gates"]
	languageSection := sections["Linguagem Ubiqua"]
	boundedContexts := sections["Bounded Contexts"]

	renderClaudeMd := withMarker(marker, fmt.Sprintf(`
# CLAUDE

This file is derived from [AGENTS.md](./AGENTS.md). If there is a conflict,
AGENTS.md wins. Do not edit it manually; use gh multiagent sync.

## Canonical Policy

%s

## Quality Gates

%s

## Compatibility

- Use [AGENTS.md](./AGENTS.md) as the source of truth for rules, limits, DDD,
  Design Patterns, and TDD.
- Preserve the ubiquitous language and bounded contexts defined in the
  canonical file.
- Validate drift with gh multiagent doctor before accepting governance-layer
  changes.
`, implementationGuardrails, qualityGates))

	renderCopilotInstructions := withMarker(marker, fmt.Sprintf(`
# GitHub Copilot Repository Instructions

Read [AGENTS.md](../AGENTS.md) before making changes. This file is derived from
the canonical policy; if there is a conflict, AGENTS.md wins.

## Canonical Policy

%s

## Quality Gates

%s

## Quick Reminders

- Preserve DDD, Design Patterns, and TDD as acceptance criteria.
- Respect the bounded contexts and ubiquitous language defined in AGENTS.md.
- Always regenerate the derived layer with gh multiagent sync when AGENTS.md changes.
`, implementationGuardrails, qualityGates))

	renderGithubCodeInstructions := withFrontmatter(`
---
applyTo: "**/*.{go,js,jsx,ts,tsx,py,rs,java,kt,kts,scala,cs,sql,sh,yml,yaml,json}"
---
`, marker, fmt.Sprintf(`
# Code Instructions

This file is derived from [AGENTS.md](../../AGENTS.md). If there is a conflict,
AGENTS.md wins.

%s

## Quality Gates Reminder

%s

## Bounded Context Reminder

%s

## Ubiquitous Language Reminder

%s
`, implementationGuardrails, qualityGates, boundedContexts, languageSection))

	renderGithubDocsInstructions := withFrontmatter(`
---
applyTo: "**/*.md"
---
`, marker, `
# Documentation Instructions

This file is derived from [AGENTS.md](../../AGENTS.md). If there is a conflict,
AGENTS.md wins.

- Documentation must reflect the same DDD, Design Patterns, and TDD policy
  defined in AGENTS.md.
- Describe commands, ownership, and contracts using the same ubiquitous
  language as the canonical bounded contexts.
- When governance-layer documentation changes, regenerate the derived files
  with gh multiagent sync.
- Validate pending placeholders, drift, and inconsistencies with
  gh multiagent doctor.
`)

	renderCursorCorePolicy := withFrontmatter(`
---
description: Core multi-agent policy derived from AGENTS.md
alwaysApply: true
---
`, marker, fmt.Sprintf(`
# Cursor Core Policy

Read [AGENTS.md](../../AGENTS.md) before making changes. If there is a
conflict, AGENTS.md wins.

%s

## Quality Gates

%s
`, implementationGuardrails, qualityGates))

	renderCursorCodePolicy := withFrontmatter(`
---
description: Code-focused Cursor policy derived from AGENTS.md
globs:
  - "**/*.go"
  - "**/*.js"
  - "**/*.jsx"
  - "**/*.ts"
  - "**/*.tsx"
  - "**/*.py"
  - "**/*.rs"
  - "**/*.java"
  - "**/*.cs"
  - "**/*.sql"
  - "**/*.yml"
  - "**/*.yaml"
  - "**/*.sh"
---
`, marker, fmt.Sprintf(`
# Cursor Code Policy

This file is derived from [AGENTS.md](../../AGENTS.md).

%s

## Quality Gates Reminder

%s

## Bounded Context Reminder

%s
`, implementationGuardrails, qualityGates, boundedContexts))

	renderCursorDocsPolicy := withFrontmatter(`
---
description: Documentation-focused Cursor policy derived from AGENTS.md
globs:
  - "**/*.md"
---
`, marker, `
# Cursor Docs Policy

This file is derived from [AGENTS.md](../../AGENTS.md).

- Workspace documentation must remain aligned with AGENTS.md.
- Preserve DDD, Design Patterns, and TDD as part of engineering and acceptance
  documentation.
- Record the real project Quality Gates and keep the ubiquitous language
  aligned with the bounded contexts.
- Never edit derived rules manually without revalidating with
  gh multiagent sync and gh multiagent doctor.
`)

	claudeSettings, err := json.MarshalIndent(map[string]any{
		"multiagentManaged": true,
		"agentsSourceHash":  hash,
		"permissions": map[string]any{
			"deny": []string{
				"Read(.env)",
				"Read(.env.*)",
				"Read(secrets/**)",
			},
		},
	}, "", "  ")
	if err != nil {
		return nil, err
	}

	renderPullRequestTemplate := withMarker(marker, `
## Summary

- What changed?
- Why is this change needed?

## Quality Gates

- [ ] The change respects DDD, bounded contexts and ownership of the domain owner.
- [ ] The change uses Design Patterns coherently with the current architecture.
- [ ] The change followed TDD and started with tests before implementation.
- [ ] gh multiagent doctor passed.
- [ ] The canonical setup command passed in the adopted project.
- [ ] The canonical lint command passed in the adopted project.
- [ ] The canonical test command passed in the adopted project.
- [ ] The canonical build command passed in the adopted project.

## Notes

- Mention any updates to AGENTS.md, .multiagent/profile and the multi-agent compatibility layer.
- Note any architectural tradeoffs or follow-up work.
`)

	return map[string]string{
		"CLAUDE.md":                                 renderClaudeMd,
		".claude/settings.json":                     string(claudeSettings) + "\n",
		".github/copilot-instructions.md":           renderCopilotInstructions,
		".github/instructions/code.instructions.md": renderGithubCodeInstructions,
		".github/instructions/docs.instructions.md": renderGithubDocsInstructions,
		".cursor/rules/00-core-policy.mdc":          renderCursorCorePolicy,
		".cursor/rules/10-code-policy.mdc":          renderCursorCodePolicy,
		".cursor/rules/20-docs-policy.mdc":          renderCursorDocsPolicy,
		".github/PULL_REQUEST_TEMPLATE.md":          renderPullRequestTemplate,
	}, nil
}

func ParseGateCommands(section string) (sharedkernel.GateCommands, error) {
	lines := strings.Split(section, "\n")
	bullets := []string{}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "- `") && strings.HasSuffix(trimmed, "`") {
			bullets = append(bullets, strings.Trim(trimmed[2:], "`"))
		}
	}

	if len(bullets) < 4 {
		return sharedkernel.GateCommands{}, fmt.Errorf("quality gates section must expose setup, lint, test and build commands")
	}

	return sharedkernel.GateCommands{
		Setup: bullets[0],
		Lint:  bullets[1],
		Test:  bullets[2],
		Build: bullets[3],
	}, nil
}

func renderProfileTemplate(templatePath string, manifest sharedkernel.Manifest, commands sharedkernel.GateCommands) (string, error) {
	source, err := assets.ReadAsset(templatePath)
	if err != nil {
		return "", err
	}

	replacements := map[string]string{
		"[SETUP_COMMAND]":             commands.Setup,
		"[LINT_COMMAND]":              commands.Lint,
		"[TEST_COMMAND]":              commands.Test,
		"[BUILD_COMMAND]":             commands.Build,
		"[PROFILE]":                   manifest.Profile,
		"[ARCHETYPE]":                 manifest.Archetype,
		"[TOOLCHAIN]":                 manifest.Toolchain,
		"[PRESET]":                    manifest.Preset,
		"[ALLOW_PLACEHOLDERS]":        map[bool]string{true: "yes", false: "no"}[manifest.AllowPlaceholders],
		"[MICROSERVICES_POLICY]":      profile.MicroservicesPolicy(manifest.Archetype),
		"[FEATURE_FLAGS_POLICY]":      profile.FeatureFlagsPolicy(manifest.Archetype),
		"[OPENAPI_POLICY]":            profile.OpenAPIPolicy(manifest.Archetype),
		"[CLEAN_ARCHITECTURE_POLICY]": profile.CleanArchitecturePolicy(manifest.Archetype),
	}

	rendered := source
	for placeholder, value := range replacements {
		rendered = strings.ReplaceAll(rendered, placeholder, value)
	}

	return rendered, nil
}

func RenderProfileFiles(manifest sharedkernel.Manifest, commands sharedkernel.GateCommands) (map[string]string, error) {
	if !profile.IsSupportedProfile(manifest.Profile) {
		return nil, fmt.Errorf("unsupported profile: %s", manifest.Profile)
	}

	profilePaths, err := assets.WalkAssetPaths("profiles/" + manifest.Profile)
	if err != nil {
		return nil, err
	}

	files := map[string]string{}
	for _, assetPath := range profilePaths {
		relative := strings.TrimPrefix(assetPath, "profiles/"+manifest.Profile+"/")
		target := path.Join(".multiagent/profile", relative)

		if strings.HasPrefix(relative, "example/") && !manifest.IncludeExample {
			continue
		}

		contents, readErr := assets.ReadAsset(assetPath)
		if readErr != nil {
			return nil, readErr
		}

		if relative == "README.md" || relative == "ci-snippet.yml" {
			rendered, renderErr := renderProfileTemplate(assetPath, manifest, commands)
			if renderErr != nil {
				return nil, renderErr
			}

			markerHash := assets.BundleHash()[:12]
			if relative == "README.md" {
				contents = withMarker(profileMarker+" "+markerHash, rendered)
			} else {
				contents = "# " + profileMarker + " " + markerHash + "\n" + strings.TrimSpace(rendered) + "\n"
			}
		}

		files[target] = contents
	}

	return files, nil
}

func HashContent(contents string) string {
	hash := sha256.Sum256([]byte(contents))
	return hex.EncodeToString(hash[:])
}

func FindPlaceholders(contents string) []string {
	matches := placeholderPattern.FindAllString(contents, -1)
	if len(matches) == 0 {
		return nil
	}

	unique := map[string]struct{}{}
	for _, match := range matches {
		unique[match] = struct{}{}
	}

	result := make([]string, 0, len(unique))
	for match := range unique {
		result = append(result, match)
	}

	sort.Strings(result)
	return result
}

func HasGeneratedMarker(contents string) bool {
	return strings.Contains(contents, managedMarker) ||
		strings.Contains(contents, "\"agentsSourceHash\"") ||
		strings.Contains(contents, profileMarker)
}
