package zoomi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
	"zoomi/api"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

func SearchAssets(query string, page, pageSize int, fields, subType, facets string, ignoreCache bool, useTable, ipOnly bool) error {
	_, err := getValidatedUserInfo()
	if err != nil {
		return err
	}

	apiKey, err := GetAPIKey()
	if err != nil {
		return fmt.Errorf("failed to get API key: %w", err)
	}

	cacheEntry, err := LoadFromCache(query, page, pageSize, fields, subType, facets, ignoreCache)
	if err == nil {
		var resp api.AssetSearchResponse
		if err := json.Unmarshal(cacheEntry.Response, &resp); err != nil {
			return fmt.Errorf("failed to unmarshal cached response: %w", err)
		}

		displayResults(resp.Data, useTable, ipOnly)
		LogDEB("loaded from cache (saved %s ago)", time.Since(cacheEntry.Timestamp).Round(time.Minute))
		return nil
	}

	client := api.NewClient(apiKey)
	ctx := context.Background()

	qbase64 := base64.StdEncoding.EncodeToString([]byte(query))

	req := &api.AssetSearchRequest{
		QBase64:     qbase64,
		Fields:      fields,
		SubType:     subType,
		Page:        page,
		PageSize:    pageSize,
		Facets:      facets,
		IgnoreCache: ignoreCache,
	}

	resp, err := client.AssetSearch(ctx, req)
	if err != nil {
		if strings.Contains(err.Error(), "exceed_result_page") {
			return fmt.Errorf("page %d with size %d exceeds available results. Try a smaller page size or lower page number", page, pageSize)
		}
		if strings.Contains(err.Error(), "403") {
			return fmt.Errorf("API access denied. Check your plan limits and quota")
		}
		return fmt.Errorf("asset search failed: %w", err)
	}

	if err := SaveToCache(query, page, pageSize, fields, subType, facets, ignoreCache, resp); err != nil {
		LogDEB("failed to save to cache: %v", err)
	}

	displayResults(resp.Data, useTable, ipOnly)
	return nil
}

func displayResults(data []api.AssetResult, useTable, ipOnly bool) {
	if useTable {
		displayResultsTable(data)
	} else {
		displayResultsRaw(data, ipOnly)
	}
}

func displayResultsRaw(data []api.AssetResult, ipOnly bool) {
	for _, asset := range data {
		if ipOnly {
			fmt.Println(asset.IP)
		} else {
			fmt.Printf("%s:%d\n", asset.IP, asset.Port)
		}
	}
}

func displayResultsTable(data []api.AssetResult) {
	re := lipgloss.NewRenderer(os.Stdout)

	baseStyle := re.NewStyle().Padding(0, 1)
	headerStyle := baseStyle.Copy().Foreground(lipgloss.Color("99")).Bold(true)

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(re.NewStyle().Foreground(lipgloss.Color("99"))).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == 0 {
				return headerStyle
			}
			return baseStyle
		}).
		Headers("IP", "PORT", "UPDATE TIME")

	for _, asset := range data {
		updateTime := asset.UpdateTime
		if updateTime == "" {
			updateTime = "N/A"
		}
		t.Row(asset.IP, fmt.Sprintf("%d", asset.Port), updateTime)
	}

	fmt.Println(t)
}
