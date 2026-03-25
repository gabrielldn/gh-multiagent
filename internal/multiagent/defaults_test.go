package multiagent

import "testing"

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
		if got := normalizeProfile(input); got != expected {
			t.Fatalf("normalizeProfile(%q) = %q, want %q", input, got, expected)
		}
	}
}

func TestInferProfileDetectsTypeScriptFromNodeMarkers(t *testing.T) {
	root := t.TempDir()

	if err := writeFile(root+"/package.json", "{\n  \"name\": \"backstage-idp\"\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	if got := inferProfile(root); got != "typescript" {
		t.Fatalf("inferProfile returned %q, want typescript", got)
	}
}

func TestInferProfileReturnsEmptyForAmbiguousLanguageFamilies(t *testing.T) {
	root := t.TempDir()

	if err := writeFile(root+"/package.json", "{\n  \"name\": \"polyglot\"\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}
	if err := writeFile(root+"/pyproject.toml", "[project]\nname = \"polyglot\"\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	if got := inferProfile(root); got != "" {
		t.Fatalf("inferProfile returned %q, want empty string for ambiguous repository", got)
	}
}

func TestInferProfileDetectsGoFromGoMod(t *testing.T) {
	root := t.TempDir()

	if err := writeFile(root+"/go.mod", "module github.com/example/catalog\n\ngo 1.26.0\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	if got := inferProfile(root); got != "go" {
		t.Fatalf("inferProfile returned %q, want go", got)
	}
}

func TestInferToolchainForTypeScriptUsesPackageManagerField(t *testing.T) {
	root := t.TempDir()

	if err := writeFile(root+"/package.json", "{\n  \"name\": \"workspace\",\n  \"packageManager\": \"pnpm@9.0.0\"\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	got, err := inferToolchain(root, "typescript", "")
	if err != nil {
		t.Fatalf("inferToolchain returned error: %v", err)
	}
	if got != toolchainPNPM {
		t.Fatalf("inferToolchain returned %q, want %q", got, toolchainPNPM)
	}
}

func TestInferToolchainForTypeScriptPrefersBackstageYarn(t *testing.T) {
	root := t.TempDir()

	if err := writeFile(root+"/backstage.json", "{\n  \"version\": \"1.0.0\"\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}
	if err := writeFile(root+"/package.json", "{\n  \"name\": \"backstage-idp\"\n}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	got, err := inferToolchain(root, "typescript", "")
	if err != nil {
		t.Fatalf("inferToolchain returned error: %v", err)
	}
	if got != toolchainYarn {
		t.Fatalf("inferToolchain returned %q, want %q", got, toolchainYarn)
	}
}

func TestInferToolchainForGoUsesGoMod(t *testing.T) {
	root := t.TempDir()

	if err := writeFile(root+"/go.mod", "module github.com/example/catalog\n\ngo 1.26.0\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	got, err := inferToolchain(root, "go", "")
	if err != nil {
		t.Fatalf("inferToolchain returned error: %v", err)
	}
	if got != toolchainGo {
		t.Fatalf("inferToolchain returned %q, want %q", got, toolchainGo)
	}
}

func TestInferToolchainForTypeScriptErrorsOnConflictingLockfiles(t *testing.T) {
	root := t.TempDir()

	if err := writeFile(root+"/package-lock.json", "{}\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}
	if err := writeFile(root+"/yarn.lock", "# yarn lockfile\n"); err != nil {
		t.Fatalf("writeFile returned error: %v", err)
	}

	if _, err := inferToolchain(root, "typescript", ""); err == nil {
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
			expected: archetypeCLI,
		},
		{
			name: "api http listen and serve",
			files: map[string]string{
				"go.mod":  "module github.com/example/api\n\ngo 1.26.0\n",
				"main.go": "package main\n\nimport \"net/http\"\n\nfunc main() { _ = http.ListenAndServe(\":8080\", nil) }\n",
			},
			expected: archetypeAPI,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			for relativePath, contents := range testCase.files {
				if err := writeFile(root+"/"+relativePath, contents); err != nil {
					t.Fatalf("writeFile returned error: %v", err)
				}
			}

			if got := inferArchetype(root, ""); got != testCase.expected {
				t.Fatalf("inferArchetype returned %q, want %q", got, testCase.expected)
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
			expected: archetypeWebapp,
		},
		{
			name: "api express",
			files: map[string]string{
				"package.json": "{\n  \"dependencies\": {\"express\": \"^4.0.0\"}\n}\n",
			},
			expected: archetypeAPI,
		},
		{
			name: "cli bin",
			files: map[string]string{
				"package.json": "{\n  \"bin\": \"bin/index.js\"\n}\n",
			},
			expected: archetypeCLI,
		},
		{
			name: "library exports",
			files: map[string]string{
				"package.json": "{\n  \"exports\": \"./dist/index.js\",\n  \"types\": \"./dist/index.d.ts\"\n}\n",
			},
			expected: archetypeLibrary,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			for relativePath, contents := range testCase.files {
				if err := writeFile(root+"/"+relativePath, contents); err != nil {
					t.Fatalf("writeFile returned error: %v", err)
				}
			}

			if got := inferArchetype(root, ""); got != testCase.expected {
				t.Fatalf("inferArchetype returned %q, want %q", got, testCase.expected)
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
		{profile: "go", toolchain: toolchainGo, setup: "go mod download", lint: "go vet ./...", test: "go test ./...", build: "go build ./..."},
		{profile: "typescript", toolchain: toolchainNPM, setup: "npm install", lint: "npm run lint", test: "npm test", build: "npm run build"},
		{profile: "typescript", toolchain: toolchainPNPM, setup: "pnpm install", lint: "pnpm lint", test: "pnpm test", build: "pnpm build"},
		{profile: "typescript", toolchain: toolchainYarn, setup: "yarn install", lint: "yarn lint", test: "yarn test", build: "yarn build"},
		{profile: "typescript", toolchain: toolchainBun, setup: "bun install", lint: "bun run lint", test: "bun test", build: "bun run build"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.toolchain, func(t *testing.T) {
			got, ok := defaultGateCommands(testCase.profile, testCase.toolchain)
			if !ok {
				t.Fatalf("defaultGateCommands returned ok=false for %s", testCase.toolchain)
			}
			if got.Setup != testCase.setup || got.Lint != testCase.lint || got.Test != testCase.test || got.Build != testCase.build {
				t.Fatalf("unexpected commands for %s: %#v", testCase.toolchain, got)
			}
		})
	}
}
