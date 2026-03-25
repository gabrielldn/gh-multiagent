package workspace

import (
	"os"
	"path/filepath"
)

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
