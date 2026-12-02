package ai

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func LaunchCopilotLogin() error {
	bin, err := findCopilotBinary()
	if err != nil {
		return err
	}
	baseDirectory, err := copilotBaseDirectory()
	if err != nil {
		return err
	}
	return launchCopilotConsole(bin, baseDirectory)
}

var launchCopilotConsole = func(bin, baseDirectory string) error {
	cmd := exec.Command("cmd", "/c", "start", "Conectar com GitHub Copilot", "cmd", "/k", bin)
	cmd.Env = copilotEnvironment(baseDirectory)
	return cmd.Start()
}

func copilotEnvironment(home string) []string {
	env := os.Environ()
	filtered := make([]string, 0, len(env)+1)
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		switch {
		case strings.EqualFold(key, "COPILOT_HOME"),
			strings.EqualFold(key, "COPILOT_DISABLE_KEYTAR"),
			strings.EqualFold(key, "COPILOT_GITHUB_TOKEN"),
			strings.EqualFold(key, "GITHUB_TOKEN"),
			strings.EqualFold(key, "GH_TOKEN"),
			strings.EqualFold(key, "GH_ENTERPRISE_TOKEN"),
			strings.EqualFold(key, "GITHUB_ENTERPRISE_TOKEN"):
		default:
			filtered = append(filtered, entry)
		}
	}
	return append(filtered, "COPILOT_HOME="+home)
}

func findCopilotBinary() (string, error) {
	const executable = "copilot.exe"
	candidates := make([]string, 0, 6)
	if binary, err := os.Executable(); err == nil {
		executableDirectory := filepath.Dir(binary)
		candidates = append(candidates,
			filepath.Join(executableDirectory, "copilot-cli", executable),
			filepath.Join(executableDirectory, "..", "copilot-cli", executable),
		)
	}
	candidates = append(candidates,
		filepath.Join(".", "build", "copilot-cli", executable),
		filepath.Join(".", "cmd", "desktop", "build", "copilot-cli", executable),
	)
	for _, candidate := range candidates {
		absolute, err := filepath.Abs(candidate)
		if err != nil {
			continue
		}
		if info, err := os.Stat(absolute); err == nil && !info.IsDir() {
			return absolute, nil
		}
	}
	return "", fmt.Errorf("%w (bundle do GitHub Copilot CLI ausente; execute cmd\\desktop\\build\\fetch-copilot-cli.ps1)", ErrNotConfigured)
}
