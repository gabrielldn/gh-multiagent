package multiagent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBundledProfilesMatchTemplateRepositoryWhenAvailable(t *testing.T) {
	templateRoot := os.Getenv("TEMPLATE_MULTIAGENT_DIR")
	if templateRoot == "" {
		t.Skip("TEMPLATE_MULTIAGENT_DIR is not set")
	}

	for _, profile := range AvailableProfiles() {
		paths, err := walkAssetPaths("profiles/" + profile.Name)
		if err != nil {
			t.Fatalf("walkAssetPaths returned error: %v", err)
		}

		for _, assetPath := range paths {
			if assetPath == "profiles/"+profile.Name+"/README.md" ||
				assetPath == "profiles/"+profile.Name+"/ci-snippet.yml" ||
				filepath.Base(assetPath) != "" {
				bundled, readErr := readAsset(assetPath)
				if readErr != nil {
					t.Fatalf("readAsset returned error: %v", readErr)
				}

				upstreamPath := filepath.Join(templateRoot, filepath.FromSlash(assetPath))
				upstream, readUpstreamErr := os.ReadFile(upstreamPath)
				if readUpstreamErr != nil {
					t.Fatalf("failed to read upstream asset %s: %v", upstreamPath, readUpstreamErr)
				}

				if bundled != string(upstream) {
					t.Fatalf("asset drift detected for %s", assetPath)
				}
			}
		}
	}
}
