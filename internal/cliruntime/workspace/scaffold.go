package workspace

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel/policydoc"
)

func parseScaffoldFromAgents(root string, agents string, manifest sharedkernel.Manifest) (sharedkernel.Scaffold, error) {
	visaoGeral, err := policydoc.ExtractSection(agents, "Visao Geral")
	if err != nil {
		return sharedkernel.Scaffold{}, err
	}

	guardrails, err := policydoc.ExtractSection(agents, "Guardrails")
	if err != nil {
		return sharedkernel.Scaffold{}, err
	}

	qualityGates, err := policydoc.ExtractSection(agents, "Quality Gates")
	if err != nil {
		return sharedkernel.Scaffold{}, err
	}

	languageSection, err := policydoc.ExtractSection(agents, "Linguagem Ubiqua")
	if err != nil {
		return sharedkernel.Scaffold{}, err
	}

	boundedContextsSection, err := policydoc.ExtractSection(agents, "Bounded Contexts")
	if err != nil {
		return sharedkernel.Scaffold{}, err
	}

	operationalFlow, err := policydoc.ExtractSection(agents, "Fluxo Operacional")
	if err != nil {
		return sharedkernel.Scaffold{}, err
	}

	projectName := parseProjectName(root, agents)
	gateCommands, err := policydoc.ParseGateCommands(qualityGates)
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
