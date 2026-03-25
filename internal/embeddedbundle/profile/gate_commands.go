package profile

import (
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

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
