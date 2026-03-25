package multiagent

import (
	"strings"
	"testing"
)

func TestBundledProfilesShipDocsCIAndExampleCoverage(t *testing.T) {
	for _, profile := range AvailableProfiles() {
		paths, err := walkAssetPaths("profiles/" + profile.Name)
		if err != nil {
			t.Fatalf("walkAssetPaths returned error: %v", err)
		}

		expectedReadme := "profiles/" + profile.Name + "/README.md"
		expectedSnippet := "profiles/" + profile.Name + "/ci-snippet.yml"
		foundReadme := false
		foundSnippet := false
		foundExampleSource := false
		foundExampleTest := false

		for _, assetPath := range paths {
			if assetPath == expectedReadme {
				foundReadme = true
			}
			if assetPath == expectedSnippet {
				foundSnippet = true
			}

			relative := strings.TrimPrefix(assetPath, "profiles/"+profile.Name+"/")
			if !strings.HasPrefix(relative, "example/") {
				continue
			}
			if isExampleTestPath(relative) {
				foundExampleTest = true
				continue
			}
			if !strings.HasSuffix(relative, ".md") {
				foundExampleSource = true
			}
		}

		if !foundReadme {
			t.Fatalf("profile %s is missing a README asset", profile.Name)
		}
		if !foundSnippet {
			t.Fatalf("profile %s is missing a ci-snippet asset", profile.Name)
		}
		if !foundExampleSource {
			t.Fatalf("profile %s is missing an example source asset", profile.Name)
		}
		if !foundExampleTest {
			t.Fatalf("profile %s is missing an example test asset", profile.Name)
		}
	}
}

func TestBundledAssetsDoNotReferenceDeprecatedTemplateRepository(t *testing.T) {
	paths, err := walkAssetPaths("")
	if err != nil {
		t.Fatalf("walkAssetPaths returned error: %v", err)
	}

	deprecatedRepoName := strings.Join([]string{"template", "multiagent"}, "-")

	for _, assetPath := range paths {
		contents, readErr := readAsset(assetPath)
		if readErr != nil {
			t.Fatalf("readAsset returned error: %v", readErr)
		}

		if strings.Contains(contents, deprecatedRepoName) {
			t.Fatalf("bundled asset %s still references the deprecated template repository", assetPath)
		}
	}
}

func isExampleTestPath(path string) bool {
	return strings.Contains(path, "/tests/") ||
		strings.Contains(path, "/test/") ||
		strings.HasSuffix(path, "_test.go") ||
		strings.HasSuffix(path, ".test.ts") ||
		strings.HasSuffix(path, "Tests.cs") ||
		strings.HasSuffix(path, "_test.py") ||
		strings.HasSuffix(path, "Test.java") ||
		strings.HasSuffix(path, "test.rs")
}
