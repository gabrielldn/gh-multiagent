package profile

import (
	"path/filepath"
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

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
