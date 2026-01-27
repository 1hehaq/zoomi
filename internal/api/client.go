package api

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/haq/zoomi/internal/config"
	"github.com/haq/zoomi/pkg/types"
)

type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func New(apiKey string) *Client {
	return &Client{
		apiKey:  apiKey,
		baseURL: config.BaseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) request(method, path string, body interface{}) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.baseURL+path, reqBody)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("API-KEY", c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, ParseAPIError(resp.StatusCode, respBody)
	}

	return respBody, nil
}

func (c *Client) GetUser() (*types.UserResponse, error) {
	data, err := c.request(http.MethodPost, "/v2/userinfo", nil)
	if err != nil {
		return nil, err
	}
	var result types.UserResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

func (c *Client) Search(query string, opts SearchOptions) (*types.SearchResponse, error) {
	req := types.SearchRequest{
		QBase64:     base64.StdEncoding.EncodeToString([]byte(query)),
		Page:        opts.Page,
		PageSize:    opts.PageSize,
		SubType:     opts.SubType,
		Fields:      opts.Fields,
		Facets:      opts.Facets,
		IgnoreCache: opts.IgnoreCache,
	}

	data, err := c.request(http.MethodPost, "/v2/search", req)
	if err != nil {
		return nil, err
	}

	var result types.SearchResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

func (c *Client) GetVulnDetail(id string) (*types.VulnDetailResponse, error) {
	data, err := c.request(http.MethodGet, "/v2/vuldb/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, err
	}
	var result types.VulnDetailResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

func (c *Client) SearchVuln(opts VulnSearchOptions) (*types.VulnSearchResponse, error) {
	path := "/v2/search/vuldb?"
	params := url.Values{}
	if opts.Search != "" {
		params.Set("search", opts.Search)
	}
	if opts.Vendor != "" {
		params.Set("vendor", opts.Vendor)
	}
	if opts.Product != "" {
		params.Set("product", opts.Product)
	}
	if opts.Page > 0 {
		params.Set("page", fmt.Sprintf("%d", opts.Page))
	}
	if opts.PageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", opts.PageSize))
	}

	data, err := c.request(http.MethodGet, path+params.Encode(), nil)
	if err != nil {
		return nil, err
	}

	var result types.VulnSearchResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

func (c *Client) BugBounty(query string, opts BugBountyOptions) (*types.BugBountyResponse, error) {
	req := map[string]interface{}{
		"qbase64": base64.StdEncoding.EncodeToString([]byte(query)),
	}
	if opts.Page > 0 {
		req["page"] = opts.Page
	}
	if opts.Fields != "" {
		req["fields"] = opts.Fields
	}
	if opts.SubType != "" {
		req["sub_type"] = opts.SubType
	}
	if opts.Facets != "" {
		req["facets"] = opts.Facets
	}
	if opts.IgnoreCache {
		req["ignore_cache"] = opts.IgnoreCache
	}

	data, err := c.request(http.MethodPost, "/v2/bugbounty", req)
	if err != nil {
		return nil, err
	}

	var result types.BugBountyResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

type SearchOptions struct {
	Page        int
	PageSize    int
	SubType     string
	Fields      string
	Facets      string
	IgnoreCache bool
}

type VulnSearchOptions struct {
	Search   string
	Vendor   string
	Product  string
	Page     int
	PageSize int
}

type BugBountyOptions struct {
	Page        int
	Fields      string
	SubType     string
	Facets      string
	IgnoreCache bool
}
