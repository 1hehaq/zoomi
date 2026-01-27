package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/haq/zoomi/internal/api"
	"github.com/haq/zoomi/internal/output"
)

var vulnCmd = &cobra.Command{
	Use:   "vuln",
	Short: "Vulnerability database operations",
}

var (
	vulnSearchQuery   string
	vulnSearchVendor  string
	vulnSearchProduct string
	vulnSearchPage    int
	vulnSearchSize    int
)

var vulnSearchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search vulnerabilities",
	Long: `Search vulnerability database.

Examples:
  zoomi vuln search --query apache
  zoomi vuln search --vendor Microsoft --product Windows`,
	RunE: func(cmd *cobra.Command, args []string) error {
		opts := api.VulnSearchOptions{
			Search:   vulnSearchQuery,
			Vendor:   vulnSearchVendor,
			Product:  vulnSearchProduct,
			Page:     vulnSearchPage,
			PageSize: vulnSearchSize,
		}

		logger.Debug("searching vulns", "query", vulnSearchQuery)
		resp, err := client.SearchVuln(opts)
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

		fmt.Printf("Total: %d\n\n", resp.Total)

		if len(resp.Data) == 0 {
			fmt.Println("No vulnerabilities found")
			return nil
		}

		headers := []string{"CVE", "Title", "Severity", "Score", "Published"}
		var rows [][]string
		for _, v := range resp.Data {
			title := v.Title
			if len(title) > 50 {
				title = title[:47] + "..."
			}
			rows = append(rows, []string{
				v.CVE,
				title,
				v.Severity.Value,
				fmt.Sprintf("%.1f", v.Severity.Score),
				v.PublishedAt,
			})
		}
		output.Table(os.Stdout, headers, rows)
		return nil
	},
}

var vulnDetailCmd = &cobra.Command{
	Use:   "get [CVE-ID]",
	Short: "Get vulnerability details",
	Long: `Get detailed information about a specific vulnerability.

Examples:
  zoomi vuln get CVE-2023-46747
  zoomi vuln get CNVD-2023-12345`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		logger.Debug("fetching vuln detail", "id", id)

		resp, err := client.GetVulnDetail(id)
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

		d := resp.Data
		fmt.Printf("CVE: %s\n", d.CVE)
		fmt.Printf("Title: %s\n", d.Title)
		fmt.Printf("Severity: %s (%.1f)\n", d.Severity.Value, d.Severity.Score)
		fmt.Printf("Published: %s\n", d.PublishedAt)
		fmt.Printf("Updated: %s\n\n", d.UpdatedAt)

		fmt.Println("Description:")
		fmt.Printf("  %s\n\n", d.Description)

		if len(d.Affected) > 0 {
			fmt.Println("Affected Products:")
			for _, a := range d.Affected {
				fmt.Printf("  - %s %s %s\n", a.Vendor, a.Product, a.Version)
			}
			fmt.Println()
		}

		if len(d.CWE) > 0 {
			fmt.Println("CWE:")
			for _, c := range d.CWE {
				fmt.Printf("  - %s: %s\n", c.CWEID, c.Description)
			}
			fmt.Println()
		}

		if len(d.CVSS) > 0 {
			fmt.Println("CVSS:")
			for _, c := range d.CVSS {
				fmt.Printf("  v%s: %.1f (%s)\n", c.Version, c.Score, c.Severity)
				fmt.Printf("  Vector: %s\n", c.VectorString)
			}
			fmt.Println()
		}

		if len(d.Recommendation) > 0 {
			fmt.Println("Recommendations:")
			for _, r := range d.Recommendation {
				fmt.Printf("  [%s] %s\n", r.Type, r.Content)
			}
			fmt.Println()
		}

		if len(d.References) > 0 {
			fmt.Println("References:")
			for _, r := range d.References {
				tags := ""
				if len(r.Tags) > 0 {
					tags = fmt.Sprintf(" [%s]", strings.Join(r.Tags, ", "))
				}
				fmt.Printf("  - %s%s\n", r.URL, tags)
			}
		}

		if d.Dork != "" {
			fmt.Printf("\nZoomEye Dork: %s\n", d.Dork)
		}

		return nil
	},
}

func init() {
	vulnSearchCmd.Flags().StringVarP(&vulnSearchQuery, "query", "q", "", "Search query")
	vulnSearchCmd.Flags().StringVar(&vulnSearchVendor, "vendor", "", "Filter by vendor")
	vulnSearchCmd.Flags().StringVar(&vulnSearchProduct, "product", "", "Filter by product")
	vulnSearchCmd.Flags().IntVarP(&vulnSearchPage, "page", "p", 1, "Page number")
	vulnSearchCmd.Flags().IntVarP(&vulnSearchSize, "size", "s", 10, "Results per page (max 100)")

	vulnCmd.AddCommand(vulnSearchCmd)
	vulnCmd.AddCommand(vulnDetailCmd)
	rootCmd.AddCommand(vulnCmd)
}
