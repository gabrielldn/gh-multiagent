package profile

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel/policydoc"
)

func InferArchetype(root string, agents string) string {
	if strings.TrimSpace(agents) != "" {
		if section, err := policydoc.ExtractSection(agents, "Defaults Tecnicos"); err == nil {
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
