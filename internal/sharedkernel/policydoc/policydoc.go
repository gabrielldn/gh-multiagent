package policydoc

import (
	"fmt"
	"strings"

	"github.com/gabrielldn/gh-multiagent/internal/sharedkernel"
)

func ExtractSection(contents, title string) (string, error) {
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

func ParseGateCommands(section string) (sharedkernel.GateCommands, error) {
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
