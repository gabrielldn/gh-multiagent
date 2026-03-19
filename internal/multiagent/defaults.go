package multiagent

import (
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
	toolchainMaven       = "maven"
	toolchainDotnet      = "dotnet"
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
		toolchainUV,
		toolchainCargo,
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
	if value == "" || value == toolchainAuto {
		return defaultToolchainForProfile(profile)
	}
	if !IsSupportedToolchain(value) {
		return toolchainCustom
	}

	return value
}

func defaultToolchainForProfile(profile string) string {
	switch profile {
	case "python":
		return toolchainUV
	case "rust":
		return toolchainCargo
	case "java":
		return toolchainMaven
	case "csharp":
		return toolchainDotnet
	default:
		return toolchainCustom
	}
}

func inferProfile(root string) string {
	candidates := map[string]bool{}

	if fileExists(filepath.Join(root, "pyproject.toml")) {
		candidates["python"] = true
	}
	if fileExists(filepath.Join(root, "Cargo.toml")) {
		candidates["rust"] = true
	}
	if fileExists(filepath.Join(root, "pom.xml")) || fileExists(filepath.Join(root, "mvnw")) {
		candidates["java"] = true
	}
	if hasGlob(root, "*.sln") || hasGlob(root, "*.csproj") {
		candidates["csharp"] = true
	}

	if len(candidates) != 1 {
		return ""
	}

	for candidate := range candidates {
		return candidate
	}

	return ""
}

func inferToolchain(root string, profile string, agents string) string {
	if commands, ok := parseGateCommandsIfPresent(agents); ok {
		if inferred := inferToolchainFromCommands(commands); inferred != "" {
			return inferred
		}
	}

	switch profile {
	case "python":
		if fileExists(filepath.Join(root, "uv.lock")) {
			return toolchainUV
		}
		if fileExists(filepath.Join(root, "poetry.lock")) || fileExists(filepath.Join(root, "requirements.txt")) {
			return toolchainCustom
		}
		if fileExists(filepath.Join(root, "pyproject.toml")) {
			contents, err := readFile(filepath.Join(root, "pyproject.toml"))
			if err == nil && strings.Contains(contents, "[tool.uv") {
				return toolchainUV
			}
		}
	case "rust":
		if fileExists(filepath.Join(root, "Cargo.toml")) {
			return toolchainCargo
		}
	case "java":
		if fileExists(filepath.Join(root, "pom.xml")) || fileExists(filepath.Join(root, "mvnw")) {
			return toolchainMaven
		}
	case "csharp":
		if hasGlob(root, "*.sln") || hasGlob(root, "*.csproj") {
			return toolchainDotnet
		}
	}

	return ""
}

func inferToolchainFromCommands(commands GateCommands) string {
	joined := strings.ToLower(strings.Join([]string{
		commands.Setup,
		commands.Lint,
		commands.Test,
		commands.Build,
	}, "\n"))

	switch {
	case strings.Contains(joined, "uv "):
		return toolchainUV
	case strings.Contains(joined, "cargo "):
		return toolchainCargo
	case strings.Contains(joined, "mvnw") || strings.Contains(joined, "mvn "):
		return toolchainMaven
	case strings.Contains(joined, "dotnet "):
		return toolchainDotnet
	default:
		return toolchainCustom
	}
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

	if repositoryLooksLikeAPI(root) {
		return archetypeAPI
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
		"axum",
		"actix-web",
		"spring-boot-starter-web",
		"springdoc-openapi",
		"@restcontroller",
		"webapplication.createbuilder",
		"mapcontrollers(",
		"minimal api",
	}

	return repositoryContainsAnyToken(root, tokens)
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
	case ".cs", ".go", ".java", ".json", ".kt", ".kts", ".md", ".py", ".rs", ".toml", ".txt", ".xml", ".yml", ".yaml":
		return true
	default:
		return filepath.Base(pathValue) == "mvnw" || filepath.Base(pathValue) == "pyproject.toml"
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
}

func (err *toolchainResolutionError) Error() string {
	return "unable to determine canonical quality gates; pass --toolchain <name> or rerun with --allow-placeholders"
}

func defaultGuardrails(preset string) []string {
	if normalizePreset(preset) == minimalPreset {
		return []string{
			"Preserve contratos externos, ownership e comportamento observavel antes de otimizar velocidade.",
			"Proteja segredos e dados sensiveis com o menor privilegio possivel.",
			"Prefira mudancas pequenas, reversiveis e com criterio de aceite explicito.",
			"Mantenha testes e documentacao coerentes com a entrega publicada.",
		}
	}

	return []string{
		"Preserve contratos externos, integridade de dados, rastreabilidade e compromissos operacionais antes de otimizar velocidade.",
		"Proteja segredos, dados sensiveis e integracoes externas com o menor privilegio possivel e sem bypasses temporarios.",
		"Prefira mudancas pequenas, reversiveis, observaveis e com feature rollout controlado quando houver risco operacional.",
		"Mantenha documentacao, testes, runbooks, telemetria e ownership coerentes com o comportamento entregue.",
	}
}

func defaultLanguageMap() []LanguageMapEntry {
	return []LanguageMapEntry{
		{Local: "dominio", Canonical: "domain"},
		{Local: "contexto", Canonical: "context"},
		{Local: "mudanca", Canonical: "change"},
	}
}

func defaultBoundedContexts(archetype string) []BoundedContext {
	switch normalizeArchetype(archetype) {
	case archetypeAPI:
		return []BoundedContext{
			{Name: "Application", Description: "ownership, contratos HTTP/API, orquestracao de casos de uso e adaptadores de entrada."},
			{Name: "Domain", Description: "ownership, regras de negocio, entidades, value objects e politicas centrais."},
		}
	case archetypeDistributed:
		return []BoundedContext{
			{Name: "Core Domain", Description: "ownership, regras de negocio e contratos do contexto principal."},
			{Name: "Platform Integration", Description: "ownership, eventos, mensageria, integrações externas e politicas operacionais."},
		}
	default:
		return []BoundedContext{
			{Name: "Core", Description: "ownership, regras e interfaces do contexto principal do produto."},
			{Name: "Enablement", Description: "ownership, integrações, suporte operacional e capacidades transversais."},
		}
	}
}

func defaultOperationalSteps(preset string, archetype string) []string {
	if normalizePreset(preset) == minimalPreset {
		return []string{
			"Alinhe objetivo, bounded context dono e criterio de aceite antes da implementacao.",
			"Comece pelos testes mais proximos do comportamento alterado.",
			"Implemente respeitando DDD, ownership e os contratos do contexto responsavel.",
			"Rode os Quality Gates canonicos e gh multiagent doctor antes de aceitar a mudanca.",
		}
	}

	steps := []string{
		"Alinhe objetivo, impacto, bounded context dono, rollout e criterio de aceite antes da implementacao.",
		"Comece por testes unitarios ou de integracao que protejam o comportamento esperado, deixando E2E apenas para smoke das jornadas criticas.",
		"Implemente respeitando DDD, SOLID, Clean Code, DRY, YAGNI e Design Patterns coerentes com o contexto responsavel.",
		"Rode os Quality Gates canonicos, gh multiagent doctor e finalize com self-review antes de pedir code review.",
	}

	if normalizeArchetype(archetype) == archetypeDistributed {
		steps[0] = "Alinhe objetivo, impacto, bounded context dono, plano de rollout, contratos entre servicos e criterio de aceite antes da implementacao."
	}

	return steps
}

func reviewPolicy(preset string) string {
	if normalizePreset(preset) == minimalPreset {
		return "`Code Review` e obrigatorio para mudancas de risco, contratos externos ou impactos cross-cutting. Registre o self-review e os riscos residuais antes de aprovar."
	}

	return "`Code Review` e obrigatorio. Toda mudanca deve passar por self-review explicito, checklist de risco e review com subagents quando houver impacto cross-cutting, de seguranca, arquitetura ou multi-contexto."
}

func testingPolicy(preset string) string {
	if normalizePreset(preset) == minimalPreset {
		return "`Testes unitarios` continuam obrigatorios. `Integracao` entra sempre que houver I/O, serializacao ou contratos com banco/servicos; `E2E` fica reservado para smoke dos fluxos mais criticos."
	}

	return "`Testes unitarios` e `de integracao` sao obrigatorios por default. `E2E` deve existir apenas como smoke das jornadas criticas, evitando suites lentas e frágeis como primeira linha de defesa."
}

func securityPolicy(preset string) string {
	if normalizePreset(preset) == minimalPreset {
		return "Adote `shift-left security` como baseline: secrets scan, dependency review e validacao de configuracoes sensiveis antes do merge."
	}

	return "Adote `shift-left security` como baseline: secrets scan, `SAST`, `SCA`, dependency review e threat modeling para mudancas sensiveis, contratos expostos ou superfícies novas."
}

func microservicesPolicy(archetype string) string {
	if normalizeArchetype(archetype) == archetypeDistributed {
		return "Como este workspace opera em `distributed`, `microservices` entram como default, mas somente com bounded contexts estaveis, contratos versionados, observabilidade e rollout seguro."
	}

	return "A estrategia default e `monolith first`: nao adote `microservices` por antecipacao. So extraia servicos quando o bounded context estiver estavel e o custo operacional estiver justificado."
}

func featureFlagsPolicy(archetype string) string {
	switch normalizeArchetype(archetype) {
	case archetypeAPI, archetypeWebapp, archetypeDistributed:
		return "`Feature Flags` entram por default neste arquetipo para rollout progressivo, mitigacao de risco e desligamento rapido de capacidades novas."
	case archetypeWorker:
		return "`Feature Flags` sao opcionais neste arquetipo e devem ser usadas apenas quando ajudarem rollout, reversao ou experimentacao controlada."
	default:
		return "`Feature Flags` nao sao default neste arquetipo. Evite adiciona-las sem necessidade operacional clara."
	}
}

func openAPIPolicy(archetype string) string {
	if normalizeArchetype(archetype) == archetypeAPI {
		return "`Swagger/OpenAPI` e `documentacao viva` entram por default: contratos HTTP devem permanecer versionados, validados e coerentes com a implementacao publicada."
	}

	return "`Swagger/OpenAPI` nao e default fora de APIs. Documente contratos somente quando houver superficie HTTP/externa real."
}

func cleanArchitecturePolicy(archetype string) string {
	switch normalizeArchetype(archetype) {
	case archetypeAPI, archetypeWebapp, archetypeDistributed, archetypeLibrary:
		return "`Clean Architecture` entra por default neste arquetipo para manter regras de dominio protegidas da infraestrutura e facilitar testes e evolucao."
	default:
		return "`Clean Architecture` e opcional neste arquetipo. Adote apenas quando ela reduzir acoplamento ou clarificar fronteiras, nao como burocracia."
	}
}

func prepareScaffold(root string, profile string, archetype string, toolchain string, preset string, allowPlaceholders bool, scaffold Scaffold) (Scaffold, error) {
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
			resolvedToolchain = inferToolchain(root, profile, "")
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
	output.ProductSummary = firstNonEmpty(strings.TrimSpace(output.ProductSummary), "um produto com governanca multi-agent, guardrails de alto padrao e ownership explicito")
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
