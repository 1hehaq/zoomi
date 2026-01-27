package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/haq/zoomi/internal/api"
	"github.com/haq/zoomi/internal/output"
)

var (
	bbPage        int
	bbFields      string
	bbSubType     string
	bbFacets      string
	bbIgnoreCache bool
)

var bugbountyCmd = &cobra.Command{
	Use:   "bugbounty [query]",
	Short: "Search bug bounty assets",
	Long: `Search bug bounty network assets.

Examples:
  zoomi bugbounty 'bugbounty.source=hackerone'
  zoomi bugbounty 'domain="*.example.com"' --page 2`,
	Aliases: []string{"bb"},
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]
		logger.Debug("searching bugbounty", "query", query)

		opts := api.BugBountyOptions{
			Page:        bbPage,
			Fields:      bbFields,
			SubType:     bbSubType,
			Facets:      bbFacets,
			IgnoreCache: bbIgnoreCache,
		}

		resp, err := client.BugBounty(query, opts)
		if err != nil {
			api.FormatAPIError(err)
			return nil
		}
		if resp.Code != 60000 {
			return fmt.Errorf("api error: %s", resp.Message)
		}

		if outputFmt == "json" {
			return output.JSON(os.Stdout, resp)
		}

		if len(resp.Data) == 0 {
			fmt.Println("No results found")
			return nil
		}

		headers := []string{"Domain", "IP", "Port", "Updated", "Changed"}
		var rows [][]string
		for _, item := range resp.Data {
			changed := ""
			for k, v := range item.Changed {
				if v {
					if changed != "" {
						changed += ","
					}
					changed += k
				}
			}
			rows = append(rows, []string{
				item.Current.Domain,
				item.Current.IP,
				fmt.Sprintf("%d", item.Current.Port),
				item.Current.UpdateTime,
				changed,
			})
		}
		output.Table(os.Stdout, headers, rows)

		if len(resp.Facets) > 0 {
			fmt.Println("\nFacets:")
			for k, v := range resp.Facets {
				fmt.Printf("  %s: %v\n", k, v)
			}
		}
		return nil
	},
}

func init() {
	bugbountyCmd.Flags().IntVarP(&bbPage, "page", "p", 1, "Page number")
	bugbountyCmd.Flags().StringVarP(&bbFields, "fields", "f", "", "Fields to return")
	bugbountyCmd.Flags().StringVarP(&bbSubType, "type", "t", "v4", "Data type: v4, v6, web")
	bugbountyCmd.Flags().StringVar(&bbFacets, "facets", "", "Statistics")
	bugbountyCmd.Flags().BoolVar(&bbIgnoreCache, "no-cache", false, "Ignore cache")
	rootCmd.AddCommand(bugbountyCmd)
}
