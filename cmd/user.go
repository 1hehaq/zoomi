package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/haq/zoomi/internal/api"
	"github.com/haq/zoomi/internal/output"
)

var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Get user information and subscription details",
	RunE: func(cmd *cobra.Command, args []string) error {
		logger.Debug("fetching user info")
		resp, err := client.GetUser()
		if err != nil {
			api.FormatAPIError(err)
			return nil
		}
		if resp.Code != 60000 {
			return fmt.Errorf("api error: %s", resp.Message)
		}

		if outputFmt == "json" {
			return output.JSON(os.Stdout, resp.Data)
		}

		rows := [][]string{
			{"Username", resp.Data.Username},
			{"Email", resp.Data.Email},
			{"Phone", resp.Data.Phone},
			{"Created", resp.Data.CreatedAt},
			{"Plan", resp.Data.Subscription.Plan},
			{"Expires", resp.Data.Subscription.EndDate},
			{"Points", fmt.Sprintf("%d", resp.Data.Subscription.Points)},
			{"ZoomEye Points", fmt.Sprintf("%d", resp.Data.Subscription.ZoomeyePoints)},
		}
		output.KeyValueTable(os.Stdout, rows)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(userCmd)
}
