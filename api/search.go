package api

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

func (c *Client) AssetSearch(ctx context.Context, req *AssetSearchRequest) (*AssetSearchResponse, error) {
	var resp AssetSearchResponse
	err := c.post(ctx, "/v2/search", req, &resp)
	if err != nil {
		return nil, fmt.Errorf("asset search failed: %w", err)
	}
	return &resp, nil
}

func (c *Client) SearchAssets(ctx context.Context, query string, page, pageSize int) (*AssetSearchResponse, error) {
	qbase64 := base64.StdEncoding.EncodeToString([]byte(query))

	req := &AssetSearchRequest{
		QBase64:  qbase64,
		Page:     page,
		PageSize: pageSize,
	}

	return c.AssetSearch(ctx, req)
}

func (c *Client) GetVulnerabilityDetail(ctx context.Context, id string) (*VulnerabilityDetail, error) {
	var resp VulnerabilityDetailResponse
	err := c.get(ctx, "/v2/vuldb/"+id, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to get vulnerability detail: %w", err)
	}
	return &resp.Data, nil
}

func (c *Client) SearchVulnerabilities(ctx context.Context, search string, page, pageSize int, vendor, product string) (*VulnerabilitySearchResponse, error) {
	params := url.Values{}
	if search != "" {
		params.Set("search", search)
	}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if pageSize > 0 {
		params.Set("page_size", strconv.Itoa(pageSize))
	}
	if vendor != "" {
		params.Set("vendor", vendor)
	}
	if product != "" {
		params.Set("product", product)
	}

	path := "/v2/search/vuldb"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var resp VulnerabilitySearchResponse
	err := c.get(ctx, path, &resp)
	if err != nil {
		return nil, fmt.Errorf("vulnerability search failed: %w", err)
	}
	return &resp, nil
}

func (c *Client) BugbountySearch(ctx context.Context, req *BugbountySearchRequest) (*BugbountySearchResponse, error) {
	var resp BugbountySearchResponse
	err := c.post(ctx, "/v2/bugbounty", req, &resp)
	if err != nil {
		return nil, fmt.Errorf("bugbounty search failed: %w", err)
	}
	return &resp, nil
}

func (c *Client) SearchBugbounty(ctx context.Context, query string, page int) (*BugbountySearchResponse, error) {
	qbase64 := base64.StdEncoding.EncodeToString([]byte(query))

	req := &BugbountySearchRequest{
		QBase64: qbase64,
		Page:    page,
	}

	return c.BugbountySearch(ctx, req)
}


func (c *Client) Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
	qbase64 := base64.StdEncoding.EncodeToString([]byte(req.Query))

	assetReq := &AssetSearchRequest{
		QBase64:  qbase64,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	if len(req.Facets) > 0 {
		assetReq.Facets = strings.Join(req.Facets, ",")
	}

	assetResp, err := c.AssetSearch(ctx, assetReq)
	if err != nil {
		return nil, err
	}

	legacyResp := &SearchResponse{
		Total:  assetResp.Total,
		Facets: make(map[string]interface{}),
	}

	for _, asset := range assetResp.Data {
		legacyResult := SearchResult{
			IP:       asset.IP,
			Protocol: asset.Protocol,
			Banner:   asset.Banner,
			RawData:  make(map[string]interface{}),
		}

		legacyResult.Portinfo = PortInfo{
			Port:    asset.Port,
			Service: asset.Service,
			Title:   strings.Join(asset.Title, " "),
			Banner:  asset.Banner,
			Device:  asset.Device,
		}

		legacyResult.Geoinfo = GeoInfo{
			Country:   asset.CountryName,
			City:      asset.CityName,
			Latitude:  asset.Latitude,
			Longitude: asset.Longitude,
			ISP:       asset.ISPName,
		}

		legacyResp.Matches = append(legacyResp.Matches, legacyResult)
	}

	return legacyResp, nil
}

func (c *Client) SearchHost(ctx context.Context, req *HostSearchRequest) (*HostSearchResponse, error) {
	query := fmt.Sprintf("ip:%s", req.IP)
	qbase64 := base64.StdEncoding.EncodeToString([]byte(query))

	assetReq := &AssetSearchRequest{
		QBase64:  qbase64,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	assetResp, err := c.AssetSearch(ctx, assetReq)
	if err != nil {
		return nil, err
	}

	legacyResp := &HostSearchResponse{
		Total:  assetResp.Total,
		Facets: make(map[string]interface{}),
	}

	for _, asset := range assetResp.Data {
		legacyResult := HostSearchResult{
			IP:       asset.IP,
			Port:     asset.Port,
			Protocol: asset.Protocol,
			Service:  asset.Service,
			Banner:   asset.Banner,
			Title:    strings.Join(asset.Title, " "),
			Headers:  make(map[string]string),
			Cert:     make(map[string]interface{}),
			RawData:  make(map[string]interface{}),
		}

		legacyResp.Matches = append(legacyResp.Matches, legacyResult)
	}

	return legacyResp, nil
}

func (c *Client) SearchWeb(ctx context.Context, req *WebSearchRequest) (*WebSearchResponse, error) {
	qbase64 := base64.StdEncoding.EncodeToString([]byte(req.Query))

	assetReq := &AssetSearchRequest{
		QBase64:  qbase64,
		SubType:  "web",
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	assetResp, err := c.AssetSearch(ctx, assetReq)
	if err != nil {
		return nil, err
	}

	legacyResp := &WebSearchResponse{
		Total:  assetResp.Total,
		Facets: make(map[string]interface{}),
	}

	for _, asset := range assetResp.Data {
		legacyResult := WebSearchResult{
			IP:       asset.IP,
			Port:     asset.Port,
			Protocol: asset.Protocol,
			Domain:   asset.Domain,
			Hostname: asset.Hostname,
			Title:    strings.Join(asset.Title, " "),
			URL:      asset.URL,
			Headers:  make(map[string]string),
			Cert:     make(map[string]interface{}),
			RawData:  make(map[string]interface{}),
		}

		legacyResp.Matches = append(legacyResp.Matches, legacyResult)
	}

	return legacyResp, nil
}

func (c *Client) SearchWithFilters(ctx context.Context, query string, filters *FilterOptions, page, pageSize int) (*SearchResponse, error) {
	req := &SearchRequest{
		Query:    query,
		Page:     page,
		PageSize: pageSize,
		Filters:  make(map[string]string),
	}

	if filters != nil {
		if len(filters.Country) > 0 {
			req.Filters["country"] = strings.Join(filters.Country, ",")
		}
		if len(filters.Province) > 0 {
			req.Filters["province"] = strings.Join(filters.Province, ",")
		}
		if len(filters.City) > 0 {
			req.Filters["city"] = strings.Join(filters.City, ",")
		}
		if len(filters.ISP) > 0 {
			req.Filters["isp"] = strings.Join(filters.ISP, ",")
		}
		if len(filters.Port) > 0 {
			portStrs := make([]string, len(filters.Port))
			for i, port := range filters.Port {
				portStrs[i] = strconv.Itoa(port)
			}
			req.Filters["port"] = strings.Join(portStrs, ",")
		}
		if len(filters.Protocol) > 0 {
			req.Filters["protocol"] = strings.Join(filters.Protocol, ",")
		}
		if len(filters.Service) > 0 {
			req.Filters["service"] = strings.Join(filters.Service, ",")
		}
		if len(filters.Domain) > 0 {
			req.Filters["domain"] = strings.Join(filters.Domain, ",")
		}
		if len(filters.Hostname) > 0 {
			req.Filters["hostname"] = strings.Join(filters.Hostname, ",")
		}
		if len(filters.Title) > 0 {
			req.Filters["title"] = strings.Join(filters.Title, ",")
		}
		if len(filters.CertSubject) > 0 {
			req.Filters["cert_subject"] = strings.Join(filters.CertSubject, ",")
		}
		if len(filters.CertIssuer) > 0 {
			req.Filters["cert_issuer"] = strings.Join(filters.CertIssuer, ",")
		}
	}

	return c.Search(ctx, req)
}

func (c *Client) SearchWithFacets(ctx context.Context, query string, facets []string, page, pageSize int) (*SearchResponse, error) {
	req := &SearchRequest{
		Query:    query,
		Page:     page,
		PageSize: pageSize,
		Facets:   facets,
	}

	return c.Search(ctx, req)
}

func (c *Client) SearchWithSorting(ctx context.Context, query string, sortBy, sortOrder string, page, pageSize int) (*SearchResponse, error) {
	req := &SearchRequest{
		Query:     query,
		Page:      page,
		PageSize:  pageSize,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}

	return c.Search(ctx, req)
}
