package multiagent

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
)

var (
	placeholderPattern = regexp.MustCompile(`\[[A-Z][A-Z0-9_]+\]`)
)

func normalizeScaffold(input Scaffold) Scaffold {
	output := input

	output.Preset = normalizePreset(output.Preset)
	output.Archetype = normalizeArchetype(output.Archetype)
	output.Toolchain = normalizeToolchain(output.Profile, output.Toolchain)

	if len(output.ProductGuardrails) == 0 {
		output.ProductGuardrails = defaultGuardrails(output.Preset)
	}
	if len(output.LanguageMap) == 0 {
		output.LanguageMap = defaultLanguageMap()
	}
	if len(output.BoundedContexts) == 0 {
		output.BoundedContexts = defaultBoundedContexts(output.Archetype)
	}
	if len(output.OperationalSteps) == 0 {
		output.OperationalSteps = defaultOperationalSteps(output.Preset, output.Archetype)
	}
	if output.ReviewPolicy == "" {
		output.ReviewPolicy = reviewPolicy(output.Preset)
	}
	if output.TestingPolicy == "" {
		output.TestingPolicy = testingPolicy(output.Preset)
	}
	if output.SecurityPolicy == "" {
		output.SecurityPolicy = securityPolicy(output.Preset)
	}
	if output.MicroservicesPolicy == "" {
		output.MicroservicesPolicy = microservicesPolicy(output.Archetype)
	}
	if output.FeatureFlagsPolicy == "" {
		output.FeatureFlagsPolicy = featureFlagsPolicy(output.Archetype)
	}
	if output.OpenAPIPolicy == "" {
		output.OpenAPIPolicy = openAPIPolicy(output.Archetype)
	}
	if output.CleanArchitecturePolicy == "" {
		output.CleanArchitecturePolicy = cleanArchitecturePolicy(output.Archetype)
	}

	return output
}

func RenderAgents(scaffold Scaffold) (string, error) {
	source, err := readAsset("templates/AGENTS.md.tmpl")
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

func extractSection(contents, title string) (string, error) {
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
		body, err := extractSection(contents, title)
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

Este arquivo e derivado de [AGENTS.md](./AGENTS.md). Em caso de conflito, AGENTS.md vence. Nao edite manualmente; use gh multiagent sync.

## Politica Canonica

%s

## Quality Gates

%s

## Compatibilidade

- Use [AGENTS.md](./AGENTS.md) como fonte de verdade para regras, limites, DDD, Design Patterns e TDD.
- Preserve a linguagem ubiqua e os bounded contexts definidos no arquivo canonico.
- Valide drift com gh multiagent doctor antes de aceitar mudancas na camada institucional.
`, implementationGuardrails, qualityGates))

	renderCopilotInstructions := withMarker(marker, fmt.Sprintf(`
# GitHub Copilot Repository Instructions

Leia [AGENTS.md](../AGENTS.md) antes de qualquer alteracao. Este arquivo e derivado da politica canonica; em caso de conflito, AGENTS.md vence.

## Politica Canonica

%s

## Quality Gates

%s

## Lembretes Rapidos

- Preserve DDD, Design Patterns e TDD como criterios de aceite.
- Respeite os bounded contexts e a linguagem ubiqua definidos em AGENTS.md.
- Sempre regenere a camada derivada com gh multiagent sync quando AGENTS.md mudar.
`, implementationGuardrails, qualityGates))

	renderGithubCodeInstructions := withFrontmatter(`
---
applyTo: "**/*.{go,js,jsx,ts,tsx,py,rs,java,kt,kts,scala,cs,sql,sh,yml,yaml,json}"
---
`, marker, fmt.Sprintf(`
# Code Instructions

Este arquivo deriva de [AGENTS.md](../../AGENTS.md). Em caso de conflito, AGENTS.md vence.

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

Este arquivo deriva de [AGENTS.md](../../AGENTS.md). Em caso de conflito, AGENTS.md vence.

- Documentacao deve refletir a mesma politica de DDD, Design Patterns e TDD definida em AGENTS.md.
- Descreva comandos, ownership e contratos usando a mesma linguagem ubiqua dos bounded contexts canonicos.
- Quando a documentacao da camada institucional mudar, regenere os arquivos derivados com gh multiagent sync.
- Valide placeholders pendentes, drift e inconsistencias com gh multiagent doctor.
`)

	renderCursorCorePolicy := withFrontmatter(`
---
description: Core multi-agent policy derived from AGENTS.md
alwaysApply: true
---
`, marker, fmt.Sprintf(`
# Cursor Core Policy

Leia [AGENTS.md](../../AGENTS.md) antes de qualquer alteracao. Em caso de conflito, AGENTS.md vence.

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

Este arquivo deriva de [AGENTS.md](../../AGENTS.md).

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

Este arquivo deriva de [AGENTS.md](../../AGENTS.md).

- Documentacao do workspace deve permanecer alinhada a AGENTS.md.
- Preserve DDD, Design Patterns e TDD como parte da documentacao de engenharia e aceite.
- Registre os Quality Gates reais do projeto e mantenha a linguagem ubiqua coerente com os bounded contexts.
- Nunca edite manualmente regras derivadas sem revalidar com gh multiagent sync e gh multiagent doctor.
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

func ParseGateCommands(section string) (GateCommands, error) {
	lines := strings.Split(section, "\n")
	bullets := []string{}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "- `") && strings.HasSuffix(trimmed, "`") {
			bullets = append(bullets, strings.Trim(trimmed[2:], "`"))
		}
	}

	if len(bullets) < 4 {
		return GateCommands{}, fmt.Errorf("quality gates section must expose setup, lint, test and build commands")
	}

	return GateCommands{
		Setup: bullets[0],
		Lint:  bullets[1],
		Test:  bullets[2],
		Build: bullets[3],
	}, nil
}

func renderProfileTemplate(templatePath string, manifest Manifest, commands GateCommands) (string, error) {
	source, err := readAsset(templatePath)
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
		"[MICROSERVICES_POLICY]":      microservicesPolicy(manifest.Archetype),
		"[FEATURE_FLAGS_POLICY]":      featureFlagsPolicy(manifest.Archetype),
		"[OPENAPI_POLICY]":            openAPIPolicy(manifest.Archetype),
		"[CLEAN_ARCHITECTURE_POLICY]": cleanArchitecturePolicy(manifest.Archetype),
	}

	rendered := source
	for placeholder, value := range replacements {
		rendered = strings.ReplaceAll(rendered, placeholder, value)
	}

	return rendered, nil
}

func RenderProfileFiles(manifest Manifest, commands GateCommands) (map[string]string, error) {
	if !IsSupportedProfile(manifest.Profile) {
		return nil, fmt.Errorf("unsupported profile: %s", manifest.Profile)
	}

	profilePaths, err := walkAssetPaths("profiles/" + manifest.Profile)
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

		contents, readErr := readAsset(assetPath)
		if readErr != nil {
			return nil, readErr
		}

		if relative == "README.md" || relative == "ci-snippet.yml" {
			rendered, renderErr := renderProfileTemplate(assetPath, manifest, commands)
			if renderErr != nil {
				return nil, renderErr
			}

			markerHash := BundleHash()[:12]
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
