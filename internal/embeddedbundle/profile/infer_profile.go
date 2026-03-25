package profile

import "path/filepath"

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
