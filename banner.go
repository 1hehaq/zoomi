package zoomi

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
)

const ZoomiBanner = `
  ▄▄▄▄▄  ▄▄▄   ▄▄▄  ▄▄▄▄  ▄
   ▄▄▄▀ █   █ █   █ █ █ █ ▄
  █▄▄▄▄ ▀▄▄▄▀ ▀▄▄▄▀ █   █ █
                          █
`

func PrintBanner() {
	for _, arg := range os.Args {
		if arg == "-silent" {
			return
		}
	}
	style := lipgloss.NewStyle().Foreground(lipgloss.Color("99"))
	fmt.Print(style.Render(ZoomiBanner))
}

func GetConfigInfo() (string, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return "unknown path", err
	}
	return configPath, nil
}

func GetSearchInfo(query string) string {
	return fmt.Sprintf("Fetching results from ZoomEye for %s", query)
}
