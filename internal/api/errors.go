package api

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
)

var errLogger *log.Logger

func init() {
	log.SetTimeFormat("15:04:05")
	log.SetLevel(log.DebugLevel)

	styles := log.DefaultStyles()
	styles.Levels[log.ErrorLevel] = lipgloss.NewStyle().
		SetString("ERR").
		Foreground(lipgloss.Color("9"))
	styles.Levels[log.WarnLevel] = lipgloss.NewStyle().
		SetString("WRN").
		Foreground(lipgloss.Color("11"))
	styles.Levels[log.InfoLevel] = lipgloss.NewStyle().
		SetString("INF").
		Foreground(lipgloss.Color("14"))

	errLogger = log.NewWithOptions(os.Stderr, log.Options{
		ReportTimestamp: true,
		TimeFormat:      "15:04:05",
	})
	errLogger.SetStyles(styles)
	errLogger.SetLevel(log.DebugLevel)
}

type APIError struct {
	StatusCode int
	Code       int    `json:"code"`
	Error_     string `json:"error"`
	Message    string `json:"message"`
	URL        string `json:"url"`
}

func (e *APIError) Error() string {
	return e.Message
}

func (e *APIError) IsForbidden() bool {
	return e.StatusCode == 403 || e.Code == 50000
}

func (e *APIError) IsRateLimited() bool {
	return e.StatusCode == 429
}

func (e *APIError) IsUnauthorized() bool {
	return e.StatusCode == 401
}

func ParseAPIError(statusCode int, body []byte) *APIError {
	apiErr := &APIError{StatusCode: statusCode}
	if err := json.Unmarshal(body, apiErr); err != nil {
		apiErr.Message = string(body)
	}
	return apiErr
}

func FormatAPIError(err error) string {
	dimStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))

	if apiErr, ok := err.(*APIError); ok {
		switch {
		case apiErr.IsForbidden():
			errLogger.Error("access denied", "code", apiErr.Code)
			return fmt.Sprintf("%s\n%s",
				"this feature requires a paid subscription",
				dimStyle.Render("upgrade at: https://www.zoomeye.ai/pricing"))
		case apiErr.IsUnauthorized():
			errLogger.Error("authentication failed")
			return fmt.Sprintf("%s\n%s",
				"invalid or expired API key",
				dimStyle.Render("run 'zoomi init' to set a valid key"))
		case apiErr.IsRateLimited():
			errLogger.Warn("rate limit exceeded")
			return "too many requests, please wait"
		default:
			errLogger.Error(apiErr.Message)
			return apiErr.Message
		}
	}
	errLogger.Error(err.Error())
	return err.Error()
}
