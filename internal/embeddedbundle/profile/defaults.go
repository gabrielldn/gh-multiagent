package profile

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

const (
	DefaultPreset        = "strong"
	MinimalPreset        = "minimal"
	DefaultArchetype     = "generic"
	ToolchainAuto        = "auto"
	ToolchainCustom      = "custom"
	ToolchainUV          = "uv"
	ToolchainCargo       = "cargo"
	ToolchainGo          = "go"
	ToolchainMaven       = "maven"
	ToolchainDotnet      = "dotnet"
	ToolchainNPM         = "npm"
	ToolchainPNPM        = "pnpm"
	ToolchainYarn        = "yarn"
	ToolchainBun         = "bun"
	ArchetypeAPI         = "api"
	ArchetypeWorker      = "worker"
	ArchetypeLibrary     = "library"
	ArchetypeCLI         = "cli"
	ArchetypeWebapp      = "webapp"
	ArchetypeDistributed = "distributed"
)

var (
	supportedArchetypes = []string{
		ArchetypeAPI,
		ArchetypeWorker,
		ArchetypeLibrary,
		ArchetypeCLI,
		ArchetypeWebapp,
		ArchetypeDistributed,
		DefaultArchetype,
	}
	supportedToolchains = []string{
		ToolchainAuto,
		ToolchainNPM,
		ToolchainPNPM,
		ToolchainYarn,
		ToolchainBun,
		ToolchainUV,
		ToolchainCargo,
		ToolchainGo,
		ToolchainMaven,
		ToolchainDotnet,
		ToolchainCustom,
	}
	supportedPresets = []string{DefaultPreset, MinimalPreset}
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

func NormalizePreset(value string) string {
	if !IsSupportedPreset(value) {
		return DefaultPreset
	}

	return value
}

func NormalizeArchetype(value string) string {
	if !IsSupportedArchetype(value) {
		return DefaultArchetype
	}

	return value
}

func NormalizeToolchain(profile string, value string) string {
	profile = NormalizeProfile(profile)
	if value == "" || value == ToolchainAuto {
		return DefaultToolchainForProfile(profile)
	}
	if !IsSupportedToolchain(value) {
		return ToolchainCustom
	}

	return value
}

func DefaultToolchainForProfile(profile string) string {
	switch NormalizeProfile(profile) {
	case "python":
		return ToolchainUV
	case "rust":
		return ToolchainCargo
	case "go":
		return ToolchainGo
	case "java":
		return ToolchainMaven
	case "csharp":
		return ToolchainDotnet
	case "typescript":
		return ToolchainNPM
	default:
		return ToolchainCustom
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

func InferProfile(root string) string {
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

func InferToolchain(root string, profile string, agents string) (string, error) {
	profile = NormalizeProfile(profile)
	if commands, ok := ParseGateCommandsIfPresent(agents); ok {
		if inferred := inferToolchainFromCommands(commands); inferred != "" {
			return inferred, nil
		}
	}

	switch profile {
	case "python":
		if fileExists(filepath.Join(root, "uv.lock")) {
			return ToolchainUV, nil
		}
		if fileExists(filepath.Join(root, "poetry.lock")) || fileExists(filepath.Join(root, "requirements.txt")) {
			return ToolchainCustom, nil
		}
		if fileExists(filepath.Join(root, "pyproject.toml")) {
			contents, err := readFile(filepath.Join(root, "pyproject.toml"))
			if err == nil && strings.Contains(contents, "[tool.uv") {
				return ToolchainUV, nil
			}
		}
	case "rust":
		if fileExists(filepath.Join(root, "Cargo.toml")) {
			return ToolchainCargo, nil
		}
	case "go":
		if fileExists(filepath.Join(root, "go.mod")) {
			return ToolchainGo, nil
		}
	case "java":
		if fileExists(filepath.Join(root, "pom.xml")) || fileExists(filepath.Join(root, "mvnw")) {
			return ToolchainMaven, nil
		}
	case "csharp":
		if hasGlob(root, "*.sln") || hasGlob(root, "*.csproj") {
			return ToolchainDotnet, nil
		}
	case "typescript":
		return inferNodeToolchain(root)
	}

	return "", nil
}

func inferToolchainFromCommands(commands sharedkernel.GateCommands) string {
	joined := strings.ToLower(strings.Join([]string{
		commands.Setup,
		commands.Lint,
		commands.Test,
		commands.Build,
	}, "\n"))

	switch {
	case strings.Contains(joined, "pnpm "):
		return ToolchainPNPM
	case strings.Contains(joined, "yarn "):
		return ToolchainYarn
	case strings.Contains(joined, "bun "):
		return ToolchainBun
	case strings.Contains(joined, "npm "):
		return ToolchainNPM
	case strings.Contains(joined, "uv "):
		return ToolchainUV
	case strings.Contains(joined, "cargo "):
		return ToolchainCargo
	case strings.Contains(joined, "go "):
		return ToolchainGo
	case strings.Contains(joined, "mvnw") || strings.Contains(joined, "mvn "):
		return ToolchainMaven
	case strings.Contains(joined, "dotnet "):
		return ToolchainDotnet
	default:
		return ToolchainCustom
	}
}

func inferNodeToolchain(root string) (string, error) {
	if metadata, ok := readPackageJSON(root); ok {
		if inferred := parsePackageManagerValue(metadata.PackageManager); inferred != "" {
			return inferred, nil
		}
	}

	if fileExists(filepath.Join(root, "backstage.json")) {
		return ToolchainYarn, nil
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

	return ToolchainNPM, nil
}

func detectNodeLockfiles(root string) []string {
	lockfiles := []string{}

	if hasAnyFile(root, "bun.lock", "bun.lockb") {
		lockfiles = append(lockfiles, ToolchainBun)
	}
	if fileExists(filepath.Join(root, "pnpm-lock.yaml")) {
		lockfiles = append(lockfiles, ToolchainPNPM)
	}
	if fileExists(filepath.Join(root, "yarn.lock")) {
		lockfiles = append(lockfiles, ToolchainYarn)
	}
	if fileExists(filepath.Join(root, "package-lock.json")) {
		lockfiles = append(lockfiles, ToolchainNPM)
	}

	return lockfiles
}

func InferArchetype(root string, agents string) string {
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
		return ArchetypeAPI
	}
	if repositoryLooksLikeGoCLI(root) {
		return ArchetypeCLI
	}

	return DefaultArchetype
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
		return ArchetypeWebapp
	}
	if repositoryLooksLikeAPI(root) {
		return ArchetypeAPI
	}
	if repositoryLooksLikeNodeCLI(root) {
		return ArchetypeCLI
	}
	if repositoryLooksLikeNodeLibrary(root) {
		return ArchetypeLibrary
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

func ParseGateCommandsIfPresent(agents string) (sharedkernel.GateCommands, bool) {
	if strings.TrimSpace(agents) == "" {
		return sharedkernel.GateCommands{}, false
	}

	section, err := extractSection(agents, "Quality Gates")
	if err != nil {
		return sharedkernel.GateCommands{}, false
	}

	commands, err := parseGateCommands(section)
	if err != nil {
		return sharedkernel.GateCommands{}, false
	}

	return commands, true
}

func DefaultGateCommands(profile string, toolchain string) (sharedkernel.GateCommands, bool) {
	switch NormalizeToolchain(profile, toolchain) {
	case ToolchainNPM:
		return sharedkernel.GateCommands{
			Setup: "npm install",
			Lint:  "npm run lint",
			Test:  "npm test",
			Build: "npm run build",
		}, true
	case ToolchainPNPM:
		return sharedkernel.GateCommands{
			Setup: "pnpm install",
			Lint:  "pnpm lint",
			Test:  "pnpm test",
			Build: "pnpm build",
		}, true
	case ToolchainYarn:
		return sharedkernel.GateCommands{
			Setup: "yarn install",
			Lint:  "yarn lint",
			Test:  "yarn test",
			Build: "yarn build",
		}, true
	case ToolchainBun:
		return sharedkernel.GateCommands{
			Setup: "bun install",
			Lint:  "bun run lint",
			Test:  "bun test",
			Build: "bun run build",
		}, true
	case ToolchainUV:
		return sharedkernel.GateCommands{
			Setup: "uv sync",
			Lint:  "uv run ruff check .",
			Test:  "uv run pytest",
			Build: "uv run python -m compileall src tests",
		}, true
	case ToolchainCargo:
		return sharedkernel.GateCommands{
			Setup: "cargo fetch",
			Lint:  "cargo fmt --check && cargo clippy --all-targets --all-features -- -D warnings",
			Test:  "cargo test --all-features",
			Build: "cargo build --all-features",
		}, true
	case ToolchainGo:
		return sharedkernel.GateCommands{
			Setup: "go mod download",
			Lint:  "go vet ./...",
			Test:  "go test ./...",
			Build: "go build ./...",
		}, true
	case ToolchainMaven:
		return sharedkernel.GateCommands{
			Setup: "./mvnw -q -DskipTests dependency:go-offline",
			Lint:  "./mvnw -q spotless:check",
			Test:  "./mvnw -q verify",
			Build: "./mvnw -q -DskipTests package",
		}, true
	case ToolchainDotnet:
		return sharedkernel.GateCommands{
			Setup: "dotnet restore",
			Lint:  "dotnet format --verify-no-changes",
			Test:  "dotnet test --no-restore",
			Build: "dotnet build --no-restore",
		}, true
	default:
		return sharedkernel.GateCommands{}, false
	}
}

func PlaceholderGateCommands() sharedkernel.GateCommands {
	return sharedkernel.GateCommands{
		Setup: "[SETUP_COMMAND]",
		Lint:  "[LINT_COMMAND]",
		Test:  "[TEST_COMMAND]",
		Build: "[BUILD_COMMAND]",
	}
}

func resolveGateCommands(root string, profile string, toolchain string, scaffold sharedkernel.Scaffold, allowPlaceholders bool) (sharedkernel.GateCommands, error) {
	recommended, hasRecommended := DefaultGateCommands(profile, toolchain)
	commands := sharedkernel.GateCommands{
		Setup: firstNonEmpty(strings.TrimSpace(scaffold.SetupCommand), recommended.Setup),
		Lint:  firstNonEmpty(strings.TrimSpace(scaffold.LintCommand), recommended.Lint),
		Test:  firstNonEmpty(strings.TrimSpace(scaffold.TestCommand), recommended.Test),
		Build: firstNonEmpty(strings.TrimSpace(scaffold.BuildCommand), recommended.Build),
	}

	if commands.Setup != "" && commands.Lint != "" && commands.Test != "" && commands.Build != "" {
		return commands, nil
	}

	if allowPlaceholders {
		placeholders := PlaceholderGateCommands()
		commands.Setup = firstNonEmpty(commands.Setup, placeholders.Setup)
		commands.Lint = firstNonEmpty(commands.Lint, placeholders.Lint)
		commands.Test = firstNonEmpty(commands.Test, placeholders.Test)
		commands.Build = firstNonEmpty(commands.Build, placeholders.Build)
		return commands, nil
	}

	if hasRecommended {
		return commands, nil
	}

	return sharedkernel.GateCommands{}, NewMissingToolchainError(root, profile)
}

func NewMissingToolchainError(root string, profile string) error {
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

func DefaultGuardrails(preset string) []string {
	if NormalizePreset(preset) == MinimalPreset {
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

func DefaultLanguageMap() []sharedkernel.LanguageMapEntry {
	return []sharedkernel.LanguageMapEntry{
		{Local: "catalogue", Canonical: "catalog"},
		{Local: "organisation", Canonical: "organization"},
		{Local: "workflow", Canonical: "flow"},
	}
}

func DefaultBoundedContexts(archetype string) []sharedkernel.BoundedContext {
	switch NormalizeArchetype(archetype) {
	case ArchetypeAPI:
		return []sharedkernel.BoundedContext{
			{Name: "Application", Description: "ownership, HTTP/API contracts, use-case orchestration, and inbound adapters."},
			{Name: "Domain", Description: "ownership, business rules, entities, value objects, and core policies."},
		}
	case ArchetypeDistributed:
		return []sharedkernel.BoundedContext{
			{Name: "Core Domain", Description: "ownership, business rules, and contracts of the primary context."},
			{Name: "Platform Integration", Description: "ownership, events, messaging, external integrations, and operational policies."},
		}
	default:
		return []sharedkernel.BoundedContext{
			{Name: "Core", Description: "ownership, rules, and interfaces of the primary product context."},
			{Name: "Enablement", Description: "ownership, integrations, operational support, and cross-cutting capabilities."},
		}
	}
}

func DefaultOperationalSteps(preset string, archetype string) []string {
	if NormalizePreset(preset) == MinimalPreset {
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

	if NormalizeArchetype(archetype) == ArchetypeDistributed {
		steps[0] = "Align the goal, impact, owning bounded context, rollout plan, service-to-service contracts, and acceptance criteria before implementation."
	}

	return steps
}

func ReviewPolicy(preset string) string {
	if NormalizePreset(preset) == MinimalPreset {
		return "`Code Review` is required for risky changes, external contracts, or cross-cutting impact. Record self-review notes and residual risks before approval."
	}

	return "`Code Review` is mandatory. Every change must go through explicit self-review, a risk checklist, and review with subagents when the impact is cross-cutting, security-sensitive, architectural, or multi-context."
}

func TestingPolicy(preset string) string {
	if NormalizePreset(preset) == MinimalPreset {
		return "`Unit tests` remain mandatory. `Integration tests` are required whenever I/O, serialization, or service/database contracts are involved; `E2E` stays reserved for smoke coverage of the most critical flows."
	}

	return "`Unit tests` and `integration tests` are mandatory by default. `E2E` should exist only as smoke coverage for critical journeys, avoiding slow and brittle suites as the first line of defense."
}

func SecurityPolicy(preset string) string {
	if NormalizePreset(preset) == MinimalPreset {
		return "Adopt `shift-left security` as the baseline: secrets scanning, dependency review, and validation of sensitive configuration before merge."
	}

	return "Adopt `shift-left security` as the baseline: secrets scanning, `SAST`, `SCA`, dependency review, and threat modeling for sensitive changes, exposed contracts, or new attack surfaces."
}

func MicroservicesPolicy(archetype string) string {
	if NormalizeArchetype(archetype) == ArchetypeDistributed {
		return "Because this workspace operates in `distributed`, `microservices` are part of the default guidance, but only with stable bounded contexts, versioned contracts, observability, and safe rollout."
	}

	return "The default strategy is `monolith first`: do not adopt `microservices` prematurely. Extract services only when the bounded context is stable and the operational cost is justified."
}

func FeatureFlagsPolicy(archetype string) string {
	switch NormalizeArchetype(archetype) {
	case ArchetypeAPI, ArchetypeWebapp, ArchetypeDistributed:
		return "`Feature Flags` are part of the default guidance for this archetype to support progressive rollout, risk mitigation, and fast shutdown of new capabilities."
	case ArchetypeWorker:
		return "`Feature Flags` are optional in this archetype and should be used only when they help rollout, rollback, or controlled experimentation."
	default:
		return "`Feature Flags` are not part of the default guidance in this archetype. Avoid adding them without a clear operational need."
	}
}

func OpenAPIPolicy(archetype string) string {
	if NormalizeArchetype(archetype) == ArchetypeAPI {
		return "`Swagger/OpenAPI` and `living documentation` are part of the default guidance: HTTP contracts should stay versioned, validated, and aligned with the published implementation."
	}

	return "`Swagger/OpenAPI` is not a default outside APIs. Document contracts only when a real HTTP or external surface exists."
}

func CleanArchitecturePolicy(archetype string) string {
	switch NormalizeArchetype(archetype) {
	case ArchetypeAPI, ArchetypeWebapp, ArchetypeDistributed, ArchetypeLibrary:
		return "`Clean Architecture` is part of the default guidance in this archetype to keep domain rules protected from infrastructure and to support testing and evolution."
	default:
		return "`Clean Architecture` is optional in this archetype. Adopt it only when it reduces coupling or clarifies boundaries, not as bureaucracy."
	}
}

func PrepareScaffold(root string, profile string, archetype string, toolchain string, preset string, allowPlaceholders bool, scaffold sharedkernel.Scaffold) (sharedkernel.Scaffold, error) {
	profile = NormalizeProfile(profile)
	if !IsSupportedProfile(profile) {
		return sharedkernel.Scaffold{}, &unsupportedValueError{field: "profile", value: profile}
	}

	resolvedArchetype := NormalizeArchetype(archetype)
	resolvedPreset := NormalizePreset(preset)
	resolvedToolchain := toolchain
	if resolvedToolchain == "" || resolvedToolchain == ToolchainAuto {
		if scaffold.SetupCommand != "" || scaffold.LintCommand != "" || scaffold.TestCommand != "" || scaffold.BuildCommand != "" {
			resolvedToolchain = inferToolchainFromCommands(sharedkernel.GateCommands{
				Setup: scaffold.SetupCommand,
				Lint:  scaffold.LintCommand,
				Test:  scaffold.TestCommand,
				Build: scaffold.BuildCommand,
			})
		}
		if resolvedToolchain == "" {
			inferredToolchain, inferErr := InferToolchain(root, profile, "")
			if inferErr != nil {
				return sharedkernel.Scaffold{}, inferErr
			}
			resolvedToolchain = inferredToolchain
		}
		if resolvedToolchain == "" {
			resolvedToolchain = DefaultToolchainForProfile(profile)
		}
	}
	if !IsSupportedToolchain(resolvedToolchain) {
		resolvedToolchain = ToolchainCustom
	}

	commands, err := resolveGateCommands(root, profile, resolvedToolchain, scaffold, allowPlaceholders)
	if err != nil {
		return sharedkernel.Scaffold{}, err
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
		output.LanguageMap = DefaultLanguageMap()
	}
	if len(output.BoundedContexts) == 0 {
		output.BoundedContexts = DefaultBoundedContexts(resolvedArchetype)
	}
	if len(output.OperationalSteps) == 0 {
		output.OperationalSteps = DefaultOperationalSteps(resolvedPreset, resolvedArchetype)
	}
	output.ReviewPolicy = ReviewPolicy(resolvedPreset)
	output.TestingPolicy = TestingPolicy(resolvedPreset)
	output.SecurityPolicy = SecurityPolicy(resolvedPreset)
	output.MicroservicesPolicy = MicroservicesPolicy(resolvedArchetype)
	output.FeatureFlagsPolicy = FeatureFlagsPolicy(resolvedArchetype)
	output.OpenAPIPolicy = OpenAPIPolicy(resolvedArchetype)
	output.CleanArchitecturePolicy = CleanArchitecturePolicy(resolvedArchetype)

	return output, nil
}

func defaultOrExistingGuardrails(existing []string, preset string) []string {
	if len(existing) > 0 {
		return existing
	}

	return DefaultGuardrails(preset)
}

type unsupportedValueError struct {
	field string
	value string
}

func (err *unsupportedValueError) Error() string {
	return "unsupported " + err.field + ": " + err.value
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

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}

	return ""
}

func extractSection(contents, title string) (string, error) {
	lines := strings.Split(contents, "\n")
	start := -1

	for index, line := range lines {
		if strings.TrimSpace(line) == "## "+title {
			start = index
			break
		}
	}

	if start == -1 {
		return "", fmt.Errorf("missing canonical section: %s", title)
	}

	body := []string{}
	for index := start + 1; index < len(lines); index++ {
		line := lines[index]
		if strings.HasPrefix(line, "## ") {
			break
		}

		body = append(body, line)
	}

	return strings.TrimSpace(strings.Join(body, "\n")), nil
}

func parseGateCommands(section string) (sharedkernel.GateCommands, error) {
	lines := strings.Split(section, "\n")
	bullets := []string{}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "- `") && strings.HasSuffix(trimmed, "`") {
			bullets = append(bullets, strings.Trim(trimmed[2:], "`"))
		}
	}

	if len(bullets) < 4 {
		return sharedkernel.GateCommands{}, fmt.Errorf("quality gates section must expose setup, lint, test and build commands")
	}

	return sharedkernel.GateCommands{
		Setup: bullets[0],
		Lint:  bullets[1],
		Test:  bullets[2],
		Build: bullets[3],
	}, nil
}
