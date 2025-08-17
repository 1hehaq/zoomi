package zoomi

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
)

var (
	debColor = lipgloss.Color("99") // violet
	infColor = lipgloss.Color("14") // cyan
	errColor = lipgloss.Color("9")  // red
	ftlColor = lipgloss.Color("15") // white text
	ftlBg    = lipgloss.Color("9")  // red bg
)

func isSilent() bool {
	for _, arg := range os.Args {
		if arg == "-silent" {
			return true
		}
	}
	return false
}

func coloredTag(tag string, color lipgloss.Color, bg ...lipgloss.Color) string {
	style := lipgloss.NewStyle().Foreground(color)
	if len(bg) > 0 {
		style = style.Background(bg[0])
	}
	return "[" + style.Render(tag) + "]"
}

func LogDEB(format string, a ...interface{}) {
	if isSilent() {
		return
	}
	fmt.Printf("%s %s\n", coloredTag("DEB", debColor), fmt.Sprintf(format, a...))
}

func LogINF(format string, a ...interface{}) {
	if isSilent() {
		return
	}
	fmt.Printf("%s %s\n", coloredTag("INF", infColor), fmt.Sprintf(format, a...))
}

func LogERR(format string, a ...interface{}) {
	if isSilent() {
		return
	}
	fmt.Printf("%s %s\n", coloredTag("ERR", errColor), fmt.Sprintf(format, a...))
}

func LogFTL(format string, a ...interface{}) {
	if isSilent() {
		os.Exit(1)
	}
	fmt.Printf("%s %s\n", coloredTag("FTL", ftlColor, ftlBg), fmt.Sprintf(format, a...))
	os.Exit(1)
}