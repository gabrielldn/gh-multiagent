package app

import (
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/embeddedbundle/profile"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}

	return ""
}

func parseLanguageEntries(values []string) []sharedkernel.LanguageMapEntry {
	result := []sharedkernel.LanguageMapEntry{}
	for _, value := range values {
		parts := strings.SplitN(value, ":", 2)
		if len(parts) != 2 {
			continue
		}

		result = append(result, sharedkernel.LanguageMapEntry{
			Local:     strings.TrimSpace(parts[0]),
			Canonical: strings.TrimSpace(parts[1]),
		})
	}

	return result
}

func parseBoundedContexts(values []string) []sharedkernel.BoundedContext {
	result := []sharedkernel.BoundedContext{}
	for _, value := range values {
		parts := strings.SplitN(value, ":", 2)
		if len(parts) != 2 {
			continue
		}

		result = append(result, sharedkernel.BoundedContext{
			Name:        strings.TrimSpace(parts[0]),
			Description: strings.TrimSpace(parts[1]),
		})
	}

	return result
}

func serializeLanguageMap(values []sharedkernel.LanguageMapEntry) string {
	if len(values) == 0 {
		values = profile.DefaultLanguageMap()
	}

	items := make([]string, 0, len(values))
	for _, entry := range values {
		items = append(items, strings.TrimSpace(entry.Local)+":"+strings.TrimSpace(entry.Canonical))
	}

	return strings.Join(items, ";")
}

func serializeBoundedContexts(fallback []sharedkernel.BoundedContext, values []sharedkernel.BoundedContext) string {
	if len(values) == 0 {
		values = fallback
	}

	items := make([]string, 0, len(values))
	for _, entry := range values {
		items = append(items, strings.TrimSpace(entry.Name)+":"+strings.TrimSpace(entry.Description))
	}

	return strings.Join(items, ";")
}

func valueAt(values []string, index int) string {
	if index >= 0 && index < len(values) {
		return values[index]
	}

	return ""
}
