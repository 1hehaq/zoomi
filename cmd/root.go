package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"

	"github.com/haq/zoomi/internal/api"
	"github.com/haq/zoomi/internal/config"
)

var (
	apiKey    string
	outputFmt string
	verbose   bool
	logger    *log.Logger
	client    *api.Client
)

func init() {
	log.SetTimeFormat("15:04:05")
	log.SetLevel(log.DebugLevel)
}

var (
	bannerStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#cfff4a"))
	headerStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	cmdStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
	flagStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	descStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	warningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
)

var helpTemplate = `{{ .Long }}
` + headerStyle.Render(" example:") + `
    ` + cmdStyle.Render("zoomi search -q \"apache\"") + `
    ` + cmdStyle.Render("zoomi bugbounty -q \"hackerone\"") + `
    ` + cmdStyle.Render("zoomi user") + `

` + headerStyle.Render(" commands:") + `
{{- range .Commands}}{{if .IsAvailableCommand}}
    ` + flagStyle.Render("{{rpad .Name .NamePadding}}") + `  {{.Short}}{{end}}{{end}}

` + headerStyle.Render(" options:") + `
{{- range $flag := .LocalFlags.FlagUsages | trimTrailingWhitespaces | splitLines}}
    {{$flag}}{{end}}

` + warningStyle.Render("use of zoomeye for attacking targets without prior mutual consent is illegal!") + `
`

func splitLines(s string) []string {
	return strings.Split(s, "\n")
}

var rootCmd = &cobra.Command{
	Use:   "zoomi",
	Short: "ZoomEye CLI",
	Long:  bannerStyle.Render(Banner),
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		styles := log.DefaultStyles()
		styles.Levels[log.DebugLevel] = lipgloss.NewStyle().
			SetString("DBG").
			Foreground(lipgloss.Color("8"))
		styles.Levels[log.InfoLevel] = lipgloss.NewStyle().
			SetString("INF").
			Foreground(lipgloss.Color("14"))
		styles.Levels[log.WarnLevel] = lipgloss.NewStyle().
			SetString("WRN").
			Foreground(lipgloss.Color("11"))
		styles.Levels[log.ErrorLevel] = lipgloss.NewStyle().
			SetString("ERR").
			Foreground(lipgloss.Color("9"))

		logger = log.NewWithOptions(os.Stderr, log.Options{
			ReportTimestamp: true,
			TimeFormat:      "15:04:05",
		})
		logger.SetStyles(styles)

		if verbose {
			logger.SetLevel(log.DebugLevel)
		} else {
			logger.SetLevel(log.WarnLevel)
		}

		if cmd.Name() == "init" || cmd.Name() == "help" || cmd.Name() == "version" {
			return nil
		}

		if apiKey == "" {
			apiKey = config.LoadAPIKey()
		}
		if apiKey == "" {
			return fmt.Errorf("API key required: set via --api-key, ZOOMEYE_API_KEY env, or run 'zoomi init'")
		}
		client = api.New(apiKey)
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.AddTemplateFunc("splitLines", splitLines)
	rootCmd.SetHelpTemplate(helpTemplate)
	rootCmd.PersistentFlags().StringVarP(&apiKey, "api-key", "k", "", "ZoomEye API key")
	rootCmd.PersistentFlags().StringVarP(&outputFmt, "output", "o", "table", "Output format: json, table")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
}
