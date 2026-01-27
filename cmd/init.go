package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/haq/zoomi/internal/config"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize zoomi with API key",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Print("Enter ZoomEye API key: ")
		keyBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			return fmt.Errorf("read input: %w", err)
		}
		fmt.Println()
		key := strings.TrimSpace(string(keyBytes))
		if key == "" {
			return fmt.Errorf("API key cannot be empty")
		}
		if err := config.SaveAPIKey(key); err != nil {
			return fmt.Errorf("save config: %w", err)
		}
		fmt.Printf("API key saved to %s\n", config.GetConfigPath())
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
