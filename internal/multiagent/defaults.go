package multiagent

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	defaultPreset        = "strong"
	minimalPreset        = "minimal"
	defaultArchetype     = "generic"
	toolchainAuto        = "auto"
	toolchainCustom      = "custom"
	toolchainUV          = "uv"
	toolchainCargo       = "cargo"
	toolchainGo          = "go"
	toolchainMaven       = "maven"
	toolchainDotnet      = "dotnet"
	toolchainNPM         = "npm"
	toolchainPNPM        = "pnpm"
	toolchainYarn        = "yarn"
	toolchainBun         = "bun"
	archetypeAPI         = "api"
	archetypeWorker      = "worker"
	archetypeLibrary     = "library"
	archetypeCLI         = "cli"
	archetypeWebapp      = "webapp"
	archetypeDistributed = "distributed"
)

var (
	supportedArchetypes = []string{
		archetypeAPI,
		archetypeWorker,
		archetypeLibrary,
		archetypeCLI,
		archetypeWebapp,
		archetypeDistributed,
		defaultArchetype,
	}
	supportedToolchains = []string{
		toolchainAuto,
		toolchainNPM,
		toolchainPNPM,
		toolchainYarn,
		toolchainBun,
		toolchainUV,
		toolchainCargo,
		toolchainGo,
		toolchainMaven,
		toolchainDotnet,
		toolchainCustom,
	}
	supportedPresets = []string{defaultPreset, minimalPreset}
)

func IsSupportedArchetype(value string) bool {
	for _, item := range supportedArchetypes {
		if item == value {
			return true
		}
	}

	return false
}

func IsSupportedToolchain(value string) bool {
	for _, item := range supportedToolchains {
		if item == value {
			return true
		}
	}

	return false
}

func IsSupportedPreset(value string) bool {
	for _, item := range supportedPresets {
		if item == value {
			return true
		}
	}

	return false
}

func normalizePreset(value string) string {
	if !IsSupportedPreset(value) {
		return defaultPreset
	}

	return value
}

func normalizeArchetype(value string) string {
	if !IsSupportedArchetype(value) {
		return defaultArchetype
	}

	return value
}

func normalizeToolchain(profile string, value string) string {
	profile = normalizeProfile(profile)
	if value == "" || value == toolchainAuto {
		return defaultToolchainForProfile(profile)
	}
	if !IsSupportedToolchain(value) {
		return toolchainCustom
	}

	return value
}

func defaultToolchainForProfile(profile string) string {
	switch normalizeProfile(profile) {
	case "python":
		return toolchainUV
	case "rust":
		return toolchainCargo
	case "go":
		return toolchainGo
	case "java":
		return toolchainMaven
	case "csharp":
		return toolchainDotnet
	case "typescript":
		return toolchainNPM
	default:
		return toolchainCustom
	}
}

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

func inferProfile(root string) string {
	candidates := map[string]bool{}

	if fileExists(filepath.Join(root, "pyproject.toml")) {
		candidates["python"] = true
	}
	if fileExists(filepath.Join(root, "Cargo.toml")) {
		candidates["rust"] = true
	}
	if fileExists(filepath.Join(root, "go.mod")) {
		candidates["go"] = true
	}
	if fileExists(filepath.Join(root, "pom.xml")) || fileExists(filepath.Join(root, "mvnw")) {
		candidates["java"] = true
	}
	if hasGlob(root, "*.sln") || hasGlob(root, "*.csproj") {
		candidates["csharp"] = true
	}
	if repositoryLooksLikeNode(root) {
		candidates["typescript"] = true
	}

	if len(candidates) != 1 {
		return ""
	}

	for candidate := range candidates {
		return candidate
	}

	return ""
}

func repositoryLooksLikeNode(root string) bool {
	return hasAnyFile(
		root,
		"package.json",
		"tsconfig.json",
		"jsconfig.json",
		"package-lock.json",
		"pnpm-lock.yaml",
		"yarn.lock",
		".yarnrc.yml",
		"bun.lock",
		"bun.lockb",
		"backstage.json",
	)
}

func inferToolchain(root string, profile string, agents string) (string, error) {
	profile = normalizeProfile(profile)
	if commands, ok := parseGateCommandsIfPresent(agents); ok {
		if inferred := inferToolchainFromCommands(commands); inferred != "" {
			return inferred, nil
		}
	}

	switch profile {
	case "python":
		if fileExists(filepath.Join(root, "uv.lock")) {
			return toolchainUV, nil
		}
		if fileExists(filepath.Join(root, "poetry.lock")) || fileExists(filepath.Join(root, "requirements.txt")) {
			return toolchainCustom, nil
		}
		if fileExists(filepath.Join(root, "pyproject.toml")) {
			contents, err := readFile(filepath.Join(root, "pyproject.toml"))
			if err == nil && strings.Contains(contents, "[tool.uv") {
				return toolchainUV, nil
			}
		}
	case "rust":
		if fileExists(filepath.Join(root, "Cargo.toml")) {
			return toolchainCargo, nil
		}
	case "go":
		if fileExists(filepath.Join(root, "go.mod")) {
			return toolchainGo, nil
		}
	case "java":
		if fileExists(filepath.Join(root, "pom.xml")) || fileExists(filepath.Join(root, "mvnw")) {
			return toolchainMaven, nil
		}
	case "csharp":
		if hasGlob(root, "*.sln") || hasGlob(root, "*.csproj") {
			return toolchainDotnet, nil
		}
	case "typescript":
		return inferNodeToolchain(root)
	}

	return "", nil
}

func inferToolchainFromCommands(commands GateCommands) string {
	joined := strings.ToLower(strings.Join([]string{
		commands.Setup,
		commands.Lint,
		commands.Test,
		commands.Build,
	}, "\n"))

	switch {
	case strings.Contains(joined, "pnpm "):
		return toolchainPNPM
	case strings.Contains(joined, "yarn "):
		return toolchainYarn
	case strings.Contains(joined, "bun "):
		return toolchainBun
	case strings.Contains(joined, "npm "):
		return toolchainNPM
	case strings.Contains(joined, "uv "):
		return toolchainUV
	case strings.Contains(joined, "cargo "):
		return toolchainCargo
	case strings.Contains(joined, "go "):
		return toolchainGo
	case strings.Contains(joined, "mvnw") || strings.Contains(joined, "mvn "):
		return toolchainMaven
	case strings.Contains(joined, "dotnet "):
		return toolchainDotnet
	default:
		return toolchainCustom
	}
}

func inferNodeToolchain(root string) (string, error) {
	if metadata, ok := readPackageJSON(root); ok {
		if inferred := parsePackageManagerValue(metadata.PackageManager); inferred != "" {
			return inferred, nil
		}
	}

	if fileExists(filepath.Join(root, "backstage.json")) {
		return toolchainYarn, nil
	}

	lockfiles := detectNodeLockfiles(root)
	if len(lockfiles) > 1 {
		return "", &toolchainResolutionError{
			root:    root,
			profile: "typescript",
			reason:  "multiple Node package manager lockfiles were found; pass --toolchain <name> to choose the canonical toolchain",
		}
	}
	if len(lockfiles) == 1 {
		return lockfiles[0], nil
	}

	return toolchainNPM, nil
}

func detectNodeLockfiles(root string) []string {
	lockfiles := []string{}

	if hasAnyFile(root, "bun.lock", "bun.lockb") {
		lockfiles = append(lockfiles, toolchainBun)
	}
	if fileExists(filepath.Join(root, "pnpm-lock.yaml")) {
		lockfiles = append(lockfiles, toolchainPNPM)
	}
	if fileExists(filepath.Join(root, "yarn.lock")) {
		lockfiles = append(lockfiles, toolchainYarn)
	}
	if fileExists(filepath.Join(root, "package-lock.json")) {
		lockfiles = append(lockfiles, toolchainNPM)
	}

	return lockfiles
}

func inferArchetype(root string, agents string) string {
	if strings.TrimSpace(agents) != "" {
		if section, err := extractSection(agents, "Defaults Tecnicos"); err == nil {
			for _, line := range strings.Split(section, "\n") {
				trimmed := strings.TrimSpace(line)
				if strings.HasPrefix(trimmed, "- `Archetype`: `") && strings.HasSuffix(trimmed, "`") {
					value := strings.TrimSuffix(strings.TrimPrefix(trimmed, "- `Archetype`: `"), "`")
					if IsSupportedArchetype(value) {
						return value
					}
				}
			}
		}
	}

	if nodeArchetype := inferNodeArchetype(root); nodeArchetype != "" {
		return nodeArchetype
	}

	if repositoryLooksLikeAPI(root) {
		return archetypeAPI
	}
	if repositoryLooksLikeGoCLI(root) {
		return archetypeCLI
	}

	return defaultArchetype
}

func repositoryLooksLikeAPI(root string) bool {
	if hasAnyFile(root, "openapi.yaml", "openapi.yml", "swagger.yaml", "swagger.yml", "swagger.json") {
		return true
	}

	tokens := []string{
		"fastapi",
		"swagger",
		"openapi",
		"http.listenandserve",
		"http.newservemux",
		"http.handlefunc(",
		"gin.default(",
		"fiber.new(",
		"echo.new(",
		"chi.newrouter(",
		"grpc.newserver(",
		"axum",
		"actix-web",
		"spring-boot-starter-web",
		"springdoc-openapi",
		"@restcontroller",
		"webapplication.createbuilder",
		"mapcontrollers(",
		"minimal api",
		"express",
		"fastify",
		"koa",
		"hono",
		"@nestjs/core",
	}

	return repositoryContainsAnyToken(root, tokens)
}

func repositoryLooksLikeGoCLI(root string) bool {
	if !fileExists(filepath.Join(root, "go.mod")) {
		return false
	}

	return fileExists(filepath.Join(root, "main.go")) || fileExists(filepath.Join(root, "cmd"))
}

func inferNodeArchetype(root string) string {
	if !repositoryLooksLikeNode(root) {
		return ""
	}

	if repositoryLooksLikeNodeWebapp(root) {
		return archetypeWebapp
	}
	if repositoryLooksLikeAPI(root) {
		return archetypeAPI
	}
	if repositoryLooksLikeNodeCLI(root) {
		return archetypeCLI
	}
	if repositoryLooksLikeNodeLibrary(root) {
		return archetypeLibrary
	}

	return ""
}

func repositoryLooksLikeNodeWebapp(root string) bool {
	if fileExists(filepath.Join(root, "backstage.json")) {
		return true
	}
	if fileExists(filepath.Join(root, "packages", "app")) && fileExists(filepath.Join(root, "packages", "backend")) {
		return true
	}

	if metadata, ok := readPackageJSON(root); ok {
		if packageJSONHasDependency(
			metadata,
			"@backstage/app-defaults",
			"@backstage/backend-defaults",
			"@backstage/cli",
			"react",
			"react-dom",
			"next",
			"vite",
		) {
			return true
		}
	}

	return repositoryContainsAnyToken(root, []string{"@backstage/", "\"react\"", "\"next\"", "\"vite\""})
}

func repositoryLooksLikeNodeCLI(root string) bool {
	if metadata, ok := readPackageJSON(root); ok {
		if packageJSONHasBin(metadata) {
			return true
		}
		if packageJSONHasDependency(metadata, "commander", "yargs", "oclif") {
			return true
		}
	}

	return repositoryContainsAnyToken(root, []string{"commander", "yargs", "oclif"})
}

func repositoryLooksLikeNodeLibrary(root string) bool {
	if metadata, ok := readPackageJSON(root); ok {
		return packageJSONLooksLikeLibrary(metadata)
	}

	return false
}

func repositoryContainsAnyToken(root string, tokens []string) bool {
	lowerTokens := make([]string, 0, len(tokens))
	for _, token := range tokens {
		lowerTokens = append(lowerTokens, strings.ToLower(token))
	}

	ignoredDirectories := map[string]struct{}{
		".git":         {},
		".idea":        {},
		".next":        {},
		".venv":        {},
		".tools":       {},
		".turbo":       {},
		"bin":          {},
		"build":        {},
		"coverage":     {},
		"dist":         {},
		"node_modules": {},
		"obj":          {},
		"target":       {},
	}

	found := false
	_ = filepath.WalkDir(root, func(pathValue string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || found {
			return walkErr
		}

		if entry.IsDir() {
			if _, ignored := ignoredDirectories[entry.Name()]; ignored && pathValue != root {
				return filepath.SkipDir
			}
			return nil
		}

		if !looksLikeSearchableText(pathValue) {
			return nil
		}

		info, err := entry.Info()
		if err != nil || info.Size() > 512*1024 {
			return nil
		}

		contents, err := os.ReadFile(pathValue)
		if err != nil {
			return nil
		}

		lower := strings.ToLower(string(contents))
		for _, token := range lowerTokens {
			if strings.Contains(lower, token) {
				found = true
				break
			}
		}

		return nil
	})

	return found
}

func looksLikeSearchableText(pathValue string) bool {
	switch filepath.Ext(pathValue) {
	case ".cjs", ".cs", ".go", ".java", ".js", ".json", ".jsx", ".kt", ".kts", ".md", ".mjs", ".py", ".rs", ".toml", ".ts", ".tsx", ".txt", ".xml", ".yml", ".yaml":
		return true
	default:
		switch filepath.Base(pathValue) {
		case "mvnw", "pyproject.toml", "package.json", "tsconfig.json", "jsconfig.json", "backstage.json":
			return true
		default:
			return false
		}
	}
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

func parseGateCommandsIfPresent(agents string) (GateCommands, bool) {
	if strings.TrimSpace(agents) == "" {
		return GateCommands{}, false
	}

	sections, err := ExtractRequiredSections(agents)
	if err != nil {
		return GateCommands{}, false
	}

	commands, err := ParseGateCommands(sections["Quality Gates"])
	if err != nil {
		return GateCommands{}, false
	}

	return commands, true
}

func defaultGateCommands(profile string, toolchain string) (GateCommands, bool) {
	switch normalizeToolchain(profile, toolchain) {
	case toolchainNPM:
		return GateCommands{
			Setup: "npm install",
			Lint:  "npm run lint",
			Test:  "npm test",
			Build: "npm run build",
		}, true
	case toolchainPNPM:
		return GateCommands{
			Setup: "pnpm install",
			Lint:  "pnpm lint",
			Test:  "pnpm test",
			Build: "pnpm build",
		}, true
	case toolchainYarn:
		return GateCommands{
			Setup: "yarn install",
			Lint:  "yarn lint",
			Test:  "yarn test",
			Build: "yarn build",
		}, true
	case toolchainBun:
		return GateCommands{
			Setup: "bun install",
			Lint:  "bun run lint",
			Test:  "bun test",
			Build: "bun run build",
		}, true
	case toolchainUV:
		return GateCommands{
			Setup: "uv sync",
			Lint:  "uv run ruff check .",
			Test:  "uv run pytest",
			Build: "uv run python -m compileall src tests",
		}, true
	case toolchainCargo:
		return GateCommands{
			Setup: "cargo fetch",
			Lint:  "cargo fmt --check && cargo clippy --all-targets --all-features -- -D warnings",
			Test:  "cargo test --all-features",
			Build: "cargo build --all-features",
		}, true
	case toolchainGo:
		return GateCommands{
			Setup: "go mod download",
			Lint:  "go vet ./...",
			Test:  "go test ./...",
			Build: "go build ./...",
		}, true
	case toolchainMaven:
		return GateCommands{
			Setup: "./mvnw -q -DskipTests dependency:go-offline",
			Lint:  "./mvnw -q spotless:check",
			Test:  "./mvnw -q verify",
			Build: "./mvnw -q -DskipTests package",
		}, true
	case toolchainDotnet:
		return GateCommands{
			Setup: "dotnet restore",
			Lint:  "dotnet format --verify-no-changes",
			Test:  "dotnet test --no-restore",
			Build: "dotnet build --no-restore",
		}, true
	default:
		return GateCommands{}, false
	}
}

func placeholderGateCommands() GateCommands {
	return GateCommands{
		Setup: "[SETUP_COMMAND]",
		Lint:  "[LINT_COMMAND]",
		Test:  "[TEST_COMMAND]",
		Build: "[BUILD_COMMAND]",
	}
}

func resolveGateCommands(root string, profile string, toolchain string, scaffold Scaffold, allowPlaceholders bool) (GateCommands, error) {
	recommended, hasRecommended := defaultGateCommands(profile, toolchain)
	commands := GateCommands{
		Setup: firstNonEmpty(strings.TrimSpace(scaffold.SetupCommand), recommended.Setup),
		Lint:  firstNonEmpty(strings.TrimSpace(scaffold.LintCommand), recommended.Lint),
		Test:  firstNonEmpty(strings.TrimSpace(scaffold.TestCommand), recommended.Test),
		Build: firstNonEmpty(strings.TrimSpace(scaffold.BuildCommand), recommended.Build),
	}

	if commands.Setup != "" && commands.Lint != "" && commands.Test != "" && commands.Build != "" {
		return commands, nil
	}

	if allowPlaceholders {
		placeholders := placeholderGateCommands()
		commands.Setup = firstNonEmpty(commands.Setup, placeholders.Setup)
		commands.Lint = firstNonEmpty(commands.Lint, placeholders.Lint)
		commands.Test = firstNonEmpty(commands.Test, placeholders.Test)
		commands.Build = firstNonEmpty(commands.Build, placeholders.Build)
		return commands, nil
	}

	if hasRecommended {
		return commands, nil
	}

	return GateCommands{}, newMissingToolchainError(root, profile)
}

func newMissingToolchainError(root string, profile string) error {
	return &toolchainResolutionError{
		root:    root,
		profile: profile,
	}
}

type toolchainResolutionError struct {
	root    string
	profile string
	reason  string
}

func (err *toolchainResolutionError) Error() string {
	if strings.TrimSpace(err.reason) != "" {
		return err.reason
	}

	return "unable to determine canonical quality gates; pass --toolchain <name> or rerun with --allow-placeholders"
}

func defaultGuardrails(preset string) []string {
	if normalizePreset(preset) == minimalPreset {
		return []string{
			"Preserve external contracts, ownership, and observable behavior before optimizing for speed.",
			"Protect secrets and sensitive data with the least privilege necessary.",
			"Prefer small, reversible changes with explicit acceptance criteria.",
			"Keep tests and documentation aligned with the published behavior.",
		}
	}

	return []string{
		"Preserve external contracts, data integrity, traceability, and operational commitments before optimizing for speed.",
		"Protect secrets, sensitive data, and external integrations with least privilege and without temporary bypasses.",
		"Prefer small, reversible, observable changes with controlled feature rollout when operational risk exists.",
		"Keep documentation, tests, runbooks, telemetry, and ownership aligned with the delivered behavior.",
	}
}

func defaultLanguageMap() []LanguageMapEntry {
	return []LanguageMapEntry{
		{Local: "catalogue", Canonical: "catalog"},
		{Local: "organisation", Canonical: "organization"},
		{Local: "workflow", Canonical: "flow"},
	}
}

func defaultBoundedContexts(archetype string) []BoundedContext {
	switch normalizeArchetype(archetype) {
	case archetypeAPI:
		return []BoundedContext{
			{Name: "Application", Description: "ownership, HTTP/API contracts, use-case orchestration, and inbound adapters."},
			{Name: "Domain", Description: "ownership, business rules, entities, value objects, and core policies."},
		}
	case archetypeDistributed:
		return []BoundedContext{
			{Name: "Core Domain", Description: "ownership, business rules, and contracts of the primary context."},
			{Name: "Platform Integration", Description: "ownership, events, messaging, external integrations, and operational policies."},
		}
	default:
		return []BoundedContext{
			{Name: "Core", Description: "ownership, rules, and interfaces of the primary product context."},
			{Name: "Enablement", Description: "ownership, integrations, operational support, and cross-cutting capabilities."},
		}
	}
}

func defaultOperationalSteps(preset string, archetype string) []string {
	if normalizePreset(preset) == minimalPreset {
		return []string{
			"Align the goal, owning bounded context, and acceptance criteria before implementation.",
			"Start with the tests closest to the behavior being changed.",
			"Implement while respecting DDD, ownership, and the contracts of the responsible context.",
			"Run the canonical Quality Gates and `gh multiagent doctor` before accepting the change.",
		}
	}

	steps := []string{
		"Align the goal, impact, owning bounded context, rollout plan, and acceptance criteria before implementation.",
		"Start with unit or integration tests that protect the expected behavior, leaving E2E for smoke coverage of critical journeys only.",
		"Implement while respecting DDD, SOLID, Clean Code, DRY, YAGNI, and design patterns that fit the responsible context.",
		"Run the canonical Quality Gates, `gh multiagent doctor`, and finish with self-review before requesting code review.",
	}

	if normalizeArchetype(archetype) == archetypeDistributed {
		steps[0] = "Align the goal, impact, owning bounded context, rollout plan, service-to-service contracts, and acceptance criteria before implementation."
	}

	return steps
}

func reviewPolicy(preset string) string {
	if normalizePreset(preset) == minimalPreset {
		return "`Code Review` is required for risky changes, external contracts, or cross-cutting impact. Record self-review notes and residual risks before approval."
	}

	return "`Code Review` is mandatory. Every change must go through explicit self-review, a risk checklist, and review with subagents when the impact is cross-cutting, security-sensitive, architectural, or multi-context."
}

func testingPolicy(preset string) string {
	if normalizePreset(preset) == minimalPreset {
		return "`Unit tests` remain mandatory. `Integration tests` are required whenever I/O, serialization, or service/database contracts are involved; `E2E` stays reserved for smoke coverage of the most critical flows."
	}

	return "`Unit tests` and `integration tests` are mandatory by default. `E2E` should exist only as smoke coverage for critical journeys, avoiding slow and brittle suites as the first line of defense."
}

func securityPolicy(preset string) string {
	if normalizePreset(preset) == minimalPreset {
		return "Adopt `shift-left security` as the baseline: secrets scanning, dependency review, and validation of sensitive configuration before merge."
	}

	return "Adopt `shift-left security` as the baseline: secrets scanning, `SAST`, `SCA`, dependency review, and threat modeling for sensitive changes, exposed contracts, or new attack surfaces."
}

func microservicesPolicy(archetype string) string {
	if normalizeArchetype(archetype) == archetypeDistributed {
		return "Because this workspace operates in `distributed`, `microservices` are part of the default guidance, but only with stable bounded contexts, versioned contracts, observability, and safe rollout."
	}

	return "The default strategy is `monolith first`: do not adopt `microservices` prematurely. Extract services only when the bounded context is stable and the operational cost is justified."
}

func featureFlagsPolicy(archetype string) string {
	switch normalizeArchetype(archetype) {
	case archetypeAPI, archetypeWebapp, archetypeDistributed:
		return "`Feature Flags` are part of the default guidance for this archetype to support progressive rollout, risk mitigation, and fast shutdown of new capabilities."
	case archetypeWorker:
		return "`Feature Flags` are optional in this archetype and should be used only when they help rollout, rollback, or controlled experimentation."
	default:
		return "`Feature Flags` are not part of the default guidance in this archetype. Avoid adding them without a clear operational need."
	}
}

func openAPIPolicy(archetype string) string {
	if normalizeArchetype(archetype) == archetypeAPI {
		return "`Swagger/OpenAPI` and `living documentation` are part of the default guidance: HTTP contracts should stay versioned, validated, and aligned with the published implementation."
	}

	return "`Swagger/OpenAPI` is not a default outside APIs. Document contracts only when a real HTTP or external surface exists."
}

func cleanArchitecturePolicy(archetype string) string {
	switch normalizeArchetype(archetype) {
	case archetypeAPI, archetypeWebapp, archetypeDistributed, archetypeLibrary:
		return "`Clean Architecture` is part of the default guidance in this archetype to keep domain rules protected from infrastructure and to support testing and evolution."
	default:
		return "`Clean Architecture` is optional in this archetype. Adopt it only when it reduces coupling or clarifies boundaries, not as bureaucracy."
	}
}

func prepareScaffold(root string, profile string, archetype string, toolchain string, preset string, allowPlaceholders bool, scaffold Scaffold) (Scaffold, error) {
	profile = normalizeProfile(profile)
	if !IsSupportedProfile(profile) {
		return Scaffold{}, &unsupportedValueError{field: "profile", value: profile}
	}

	resolvedArchetype := normalizeArchetype(archetype)
	resolvedPreset := normalizePreset(preset)
	resolvedToolchain := toolchain
	if resolvedToolchain == "" || resolvedToolchain == toolchainAuto {
		if scaffold.SetupCommand != "" || scaffold.LintCommand != "" || scaffold.TestCommand != "" || scaffold.BuildCommand != "" {
			resolvedToolchain = inferToolchainFromCommands(GateCommands{
				Setup: scaffold.SetupCommand,
				Lint:  scaffold.LintCommand,
				Test:  scaffold.TestCommand,
				Build: scaffold.BuildCommand,
			})
		}
		if resolvedToolchain == "" {
			inferredToolchain, inferErr := inferToolchain(root, profile, "")
			if inferErr != nil {
				return Scaffold{}, inferErr
			}
			resolvedToolchain = inferredToolchain
		}
		if resolvedToolchain == "" {
			resolvedToolchain = defaultToolchainForProfile(profile)
		}
	}
	if !IsSupportedToolchain(resolvedToolchain) {
		resolvedToolchain = toolchainCustom
	}

	commands, err := resolveGateCommands(root, profile, resolvedToolchain, scaffold, allowPlaceholders)
	if err != nil {
		return Scaffold{}, err
	}

	output := scaffold
	output.ProjectName = firstNonEmpty(strings.TrimSpace(output.ProjectName), filepath.Base(root))
	output.ProductSummary = firstNonEmpty(strings.TrimSpace(output.ProductSummary), "a product with reusable multi-agent governance, high-standard guardrails, and explicit ownership")
	output.SetupCommand = commands.Setup
	output.LintCommand = commands.Lint
	output.TestCommand = commands.Test
	output.BuildCommand = commands.Build
	output.Profile = profile
	output.Archetype = resolvedArchetype
	output.Toolchain = resolvedToolchain
	output.Preset = resolvedPreset
	output.AllowPlaceholders = allowPlaceholders
	output.ProductGuardrails = defaultOrExistingGuardrails(output.ProductGuardrails, resolvedPreset)
	if len(output.LanguageMap) == 0 {
		output.LanguageMap = defaultLanguageMap()
	}
	if len(output.BoundedContexts) == 0 {
		output.BoundedContexts = defaultBoundedContexts(resolvedArchetype)
	}
	if len(output.OperationalSteps) == 0 {
		output.OperationalSteps = defaultOperationalSteps(resolvedPreset, resolvedArchetype)
	}
	output.ReviewPolicy = reviewPolicy(resolvedPreset)
	output.TestingPolicy = testingPolicy(resolvedPreset)
	output.SecurityPolicy = securityPolicy(resolvedPreset)
	output.MicroservicesPolicy = microservicesPolicy(resolvedArchetype)
	output.FeatureFlagsPolicy = featureFlagsPolicy(resolvedArchetype)
	output.OpenAPIPolicy = openAPIPolicy(resolvedArchetype)
	output.CleanArchitecturePolicy = cleanArchitecturePolicy(resolvedArchetype)

	return output, nil
}

func defaultOrExistingGuardrails(existing []string, preset string) []string {
	if len(existing) > 0 {
		return existing
	}

	return defaultGuardrails(preset)
}

type unsupportedValueError struct {
	field string
	value string
}

func (err *unsupportedValueError) Error() string {
	return "unsupported " + err.field + ": " + err.value
}
