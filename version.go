package zoomi

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

const (
	CurrentVersion = "v1.0"
	VersionStatus  = "latest" // This could be updated via API check in the future
)

func GetVersionInfo() (string, string) {
	return CurrentVersion, VersionStatus
}

func PrintVersionInfo() {
	version, status := GetVersionInfo()
	var statusColored string

	switch status {
	case "latest":
		statusColored = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Render(status) // green
	default:
		statusColored = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render(status) // red
	}

	fmt.Print("\n")
	LogINF("Current zoomi version %s (%s)", version, statusColored)
}

// CheckLatestVersionFromGitHub checks the latest version from GitHub API (future use)
// func CheckLatestVersionFromGitHub() (string, error) {
// 	// Example endpoint: https://api.github.com/repos/1hehaq/zoomi/releases/latest
// 	// Implement HTTP GET, parse JSON, and extract "tag_name" for latest version
// 	// Compare with CurrentVersion and return status
// 	return "", nil
// }
