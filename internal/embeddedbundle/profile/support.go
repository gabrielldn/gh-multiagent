package profile

import (
	"os"
	"path/filepath"
	"strings"
)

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

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}

	return ""
}

func hasAnyFile(root string, names ...string) bool {
	for _, name := range names {
		if fileExists(filepath.Join(root, name)) {
			return true
		}
	}

	return false
}

func hasGlob(root string, pattern string) bool {
	matches, err := filepath.Glob(filepath.Join(root, pattern))
	return err == nil && len(matches) > 0
}
