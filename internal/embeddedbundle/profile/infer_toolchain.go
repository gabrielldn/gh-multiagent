package profile

import (
	"path/filepath"
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel/policydoc"
)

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

func ParseGateCommandsIfPresent(agents string) (sharedkernel.GateCommands, bool) {
	if strings.TrimSpace(agents) == "" {
		return sharedkernel.GateCommands{}, false
	}

	section, err := policydoc.ExtractSection(agents, "Quality Gates")
	if err != nil {
		return sharedkernel.GateCommands{}, false
	}

	commands, err := policydoc.ParseGateCommands(section)
	if err != nil {
		return sharedkernel.GateCommands{}, false
	}

	return commands, true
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
