package profile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type packageJSONMetadata struct {
	PackageManager  string            `json:"packageManager"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
	Bin             json.RawMessage   `json:"bin"`
	Exports         json.RawMessage   `json:"exports"`
	Main            string            `json:"main"`
	Types           string            `json:"types"`
}

func readPackageJSON(root string) (packageJSONMetadata, bool) {
	pathValue := filepath.Join(root, "package.json")
	if !fileExists(pathValue) {
		return packageJSONMetadata{}, false
	}

	contents, err := os.ReadFile(pathValue)
	if err != nil {
		return packageJSONMetadata{}, false
	}

	var metadata packageJSONMetadata
	if err := json.Unmarshal(contents, &metadata); err != nil {
		return packageJSONMetadata{}, false
	}

	return metadata, true
}

func parsePackageManagerValue(value string) string {
	normalized := strings.TrimSpace(strings.ToLower(value))
	if normalized == "" {
		return ""
	}

	if index := strings.Index(normalized, "@"); index > 0 {
		normalized = normalized[:index]
	}

	if IsSupportedToolchain(normalized) {
		return normalized
	}

	return ""
}

func packageJSONHasDependency(metadata packageJSONMetadata, names ...string) bool {
	for _, name := range names {
		if _, ok := metadata.Dependencies[name]; ok {
			return true
		}
		if _, ok := metadata.DevDependencies[name]; ok {
			return true
		}
	}

	return false
}

func packageJSONHasBin(metadata packageJSONMetadata) bool {
	return len(metadata.Bin) > 0 && string(metadata.Bin) != "null"
}

func packageJSONLooksLikeLibrary(metadata packageJSONMetadata) bool {
	return len(metadata.Exports) > 0 || strings.TrimSpace(metadata.Main) != "" || strings.TrimSpace(metadata.Types) != ""
}
