package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/haq/zoomi/internal/api"
	"github.com/haq/zoomi/internal/output"
)

var (
	searchPage        int
	searchPageSize    int
	searchSubType     string
	searchFields      string
	searchFacets      string
	searchIgnoreCache bool
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search network assets",
	Long: `Search network assets using ZoomEye query syntax.

Examples:
  zoomi search 'country=cn'
  zoomi search 'title="cisco vpn"'
  zoomi search 'port:22 os:linux' --page 2
  zoomi search 'app:"Apache"' --type web --facets country,port`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]
		logger.Debug("searching", "query", query)

		opts := api.SearchOptions{
			Page:        searchPage,
			PageSize:    searchPageSize,
			SubType:     searchSubType,
			Fields:      searchFields,
			Facets:      searchFacets,
			IgnoreCache: searchIgnoreCache,
		}

		resp, err := client.Search(query, opts)
		if err != nil {
			api.FormatAPIError(err)
			return nil
		}
		if resp.Code != 60000 {
			return fmt.Errorf("api error: %s", resp.Message)
		}

		logger.Debug("results", "total", resp.Total, "returned", len(resp.Data))

		if outputFmt == "json" {
			return output.JSON(os.Stdout, resp)
		}

		if len(resp.Data) == 0 {
			fmt.Println("No results found")
			return nil
		}

		headers := []string{"IP", "Port", "Domain", "Service", "Updated"}
		var rows [][]string
		for _, item := range resp.Data {
			rows = append(rows, []string{
				getString(item, "ip"),
				fmt.Sprintf("%v", item["port"]),
				getString(item, "domain"),
				getString(item, "service"),
				getString(item, "update_time"),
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

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		switch val := v.(type) {
		case string:
			return val
		case []interface{}:
			var parts []string
			for _, p := range val {
				parts = append(parts, fmt.Sprintf("%v", p))
			}
			return strings.Join(parts, ", ")
		default:
			return fmt.Sprintf("%v", val)
		}
	}
	return ""
}

func init() {
	searchCmd.Flags().IntVarP(&searchPage, "page", "p", 1, "Page number")
	searchCmd.Flags().IntVarP(&searchPageSize, "size", "s", 10, "Results per page (max 10000)")
	searchCmd.Flags().StringVarP(&searchSubType, "type", "t", "v4", "Data type: v4, v6, web")
	searchCmd.Flags().StringVarP(&searchFields, "fields", "f", "", "Fields to return (comma-separated)")
	searchCmd.Flags().StringVar(&searchFacets, "facets", "", "Statistics: country,subdivisions,city,product,service,device,OS,port")
	searchCmd.Flags().BoolVar(&searchIgnoreCache, "no-cache", false, "Ignore cache (Business plan+)")
	rootCmd.AddCommand(searchCmd)
}
