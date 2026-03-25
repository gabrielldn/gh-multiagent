package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeProfileAliases(t *testing.T) {
	testCases := map[string]string{
		"typescript": "typescript",
		"ts":         "typescript",
		"javascript": "typescript",
		"js":         "typescript",
		"python":     "python",
		"go":         "go",
		"golang":     "go",
	}

	for input, expected := range testCases {
		if got := NormalizeProfile(input); got != expected {
			t.Fatalf("NormalizeProfile(%q) = %q, want %q", input, got, expected)
		}
	}
}

func TestInferProfileDetectsTypeScriptFromNodeMarkers(t *testing.T) {
	root := t.TempDir()

	if err := writeTestFile(root, "package.json", "{\n  \"name\": \"backstage-idp\"\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	if got := InferProfile(root); got != "typescript" {
		t.Fatalf("InferProfile returned %q, want typescript", got)
	}
}

func TestInferProfileReturnsEmptyForAmbiguousLanguageFamilies(t *testing.T) {
	root := t.TempDir()

	if err := writeTestFile(root, "package.json", "{\n  \"name\": \"polyglot\"\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}
	if err := writeTestFile(root, "pyproject.toml", "[project]\nname = \"polyglot\"\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	if got := InferProfile(root); got != "" {
		t.Fatalf("InferProfile returned %q, want empty string for ambiguous repository", got)
	}
}

func TestInferProfileDetectsGoFromGoMod(t *testing.T) {
	root := t.TempDir()

	if err := writeTestFile(root, "go.mod", "module github.com/example/catalog\n\ngo 1.26.0\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	if got := InferProfile(root); got != "go" {
		t.Fatalf("InferProfile returned %q, want go", got)
	}
}

func TestInferToolchainForTypeScriptUsesPackageManagerField(t *testing.T) {
	root := t.TempDir()

	if err := writeTestFile(root, "package.json", "{\n  \"name\": \"workspace\",\n  \"packageManager\": \"pnpm@9.0.0\"\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	got, err := InferToolchain(root, "typescript", "")
	if err != nil {
		t.Fatalf("inferToolchain returned error: %v", err)
	}
	if got != ToolchainPNPM {
		t.Fatalf("InferToolchain returned %q, want %q", got, ToolchainPNPM)
	}
}

func TestInferToolchainForTypeScriptPrefersBackstageYarn(t *testing.T) {
	root := t.TempDir()

	if err := writeTestFile(root, "backstage.json", "{\n  \"version\": \"1.0.0\"\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}
	if err := writeTestFile(root, "package.json", "{\n  \"name\": \"backstage-idp\"\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	got, err := InferToolchain(root, "typescript", "")
	if err != nil {
		t.Fatalf("inferToolchain returned error: %v", err)
	}
	if got != ToolchainYarn {
		t.Fatalf("InferToolchain returned %q, want %q", got, ToolchainYarn)
	}
}

func TestInferToolchainForGoUsesGoMod(t *testing.T) {
	root := t.TempDir()

	if err := writeTestFile(root, "go.mod", "module github.com/example/catalog\n\ngo 1.26.0\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	got, err := InferToolchain(root, "go", "")
	if err != nil {
		t.Fatalf("inferToolchain returned error: %v", err)
	}
	if got != ToolchainGo {
		t.Fatalf("InferToolchain returned %q, want %q", got, ToolchainGo)
	}
}

func TestInferToolchainForTypeScriptErrorsOnConflictingLockfiles(t *testing.T) {
	root := t.TempDir()

	if err := writeTestFile(root, "package-lock.json", "{}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}
	if err := writeTestFile(root, "yarn.lock", "# yarn lockfile\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	if _, err := InferToolchain(root, "typescript", ""); err == nil {
		t.Fatalf("expected inferToolchain to fail on conflicting lockfiles")
	}
}

func TestInferArchetypeForGoRepositories(t *testing.T) {
	testCases := []struct {
		name     string
		files    map[string]string
		expected string
	}{
		{
			name: "cli main package",
			files: map[string]string{
				"go.mod":  "module github.com/example/cli\n\ngo 1.26.0\n",
				"main.go": "package main\n\nfunc main() {}\n",
			},
			expected: ArchetypeCLI,
		},
		{
			name: "api http listen and serve",
			files: map[string]string{
				"go.mod":  "module github.com/example/api\n\ngo 1.26.0\n",
				"main.go": "package main\n\nimport \"net/http\"\n\nfunc main() { _ = http.ListenAndServe(\":8080\", nil) }\n",
			},
			expected: ArchetypeAPI,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			for relativePath, contents := range testCase.files {
				if err := writeTestFile(root, relativePath, contents); err != nil {
					t.Fatalf("writeFile returned error: %v", err)
				}
			}

			if got := InferArchetype(root, ""); got != testCase.expected {
				t.Fatalf("InferArchetype returned %q, want %q", got, testCase.expected)
			}
		})
	}
}

func TestInferArchetypeForNodeRepositories(t *testing.T) {
	testCases := []struct {
		name     string
		files    map[string]string
		expected string
	}{
		{
			name: "webapp backstage",
			files: map[string]string{
				"backstage.json": "{\n  \"version\": \"1.0.0\"\n}\n",
				"package.json":   "{\n  \"dependencies\": {\"@backstage/app-defaults\": \"^1.0.0\"}\n}\n",
			},
			expected: ArchetypeWebapp,
		},
		{
			name: "api express",
			files: map[string]string{
				"package.json": "{\n  \"dependencies\": {\"express\": \"^4.0.0\"}\n}\n",
			},
			expected: ArchetypeAPI,
		},
		{
			name: "cli bin",
			files: map[string]string{
				"package.json": "{\n  \"bin\": \"bin/index.js\"\n}\n",
			},
			expected: ArchetypeCLI,
		},
		{
			name: "library exports",
			files: map[string]string{
				"package.json": "{\n  \"exports\": \"./dist/index.js\",\n  \"types\": \"./dist/index.d.ts\"\n}\n",
			},
			expected: ArchetypeLibrary,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			for relativePath, contents := range testCase.files {
				if err := writeTestFile(root, relativePath, contents); err != nil {
					t.Fatalf("writeFile returned error: %v", err)
				}
			}

			if got := InferArchetype(root, ""); got != testCase.expected {
				t.Fatalf("InferArchetype returned %q, want %q", got, testCase.expected)
			}
		})
	}
}

func TestDefaultGateCommandsForSupportedToolchains(t *testing.T) {
	testCases := []struct {
		profile   string
		toolchain string
		setup     string
		lint      string
		test      string
		build     string
	}{
		{profile: "go", toolchain: ToolchainGo, setup: "go mod download", lint: "go vet ./...", test: "go test ./...", build: "go build ./..."},
		{profile: "typescript", toolchain: ToolchainNPM, setup: "npm install", lint: "npm run lint", test: "npm test", build: "npm run build"},
		{profile: "typescript", toolchain: ToolchainPNPM, setup: "pnpm install", lint: "pnpm lint", test: "pnpm test", build: "pnpm build"},
		{profile: "typescript", toolchain: ToolchainYarn, setup: "yarn install", lint: "yarn lint", test: "yarn test", build: "yarn build"},
		{profile: "typescript", toolchain: ToolchainBun, setup: "bun install", lint: "bun run lint", test: "bun test", build: "bun run build"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.toolchain, func(t *testing.T) {
			got, ok := DefaultGateCommands(testCase.profile, testCase.toolchain)
			if !ok {
				t.Fatalf("DefaultGateCommands returned ok=false for %s", testCase.toolchain)
			}
			if got.Setup != testCase.setup || got.Lint != testCase.lint || got.Test != testCase.test || got.Build != testCase.build {
				t.Fatalf("unexpected commands for %s: %#v", testCase.toolchain, got)
			}
		})
	}
}

func writeTestFile(root string, relativePath string, contents string) error {
	target := filepath.Join(root, relativePath)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}

	return os.WriteFile(target, []byte(contents), 0o644)
}
