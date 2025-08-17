package api

import (
	"time"
)

type BaseResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type UserInfoResponse struct {
	BaseResponse
	Data UserInfo `json:"data"`
}

type UserInfo struct {
	Username     string       `json:"username"`
	Email        string       `json:"email"`
	Phone        string       `json:"phone"`
	CreatedAt    string       `json:"created_at"`
	Subscription Subscription `json:"subscription"`
}

type Subscription struct {
	Plan          string      `json:"plan"`
	EndDate       string      `json:"end_date"`
	Points        interface{} `json:"points"`
	ZoomEyePoints interface{} `json:"zoomeye_points"`
}

type AssetSearchRequest struct {
	QBase64     string `json:"qbase64"`
	Fields      string `json:"fields,omitempty"`
	SubType     string `json:"sub_type,omitempty"`
	Page        int    `json:"page,omitempty"`
	PageSize    int    `json:"pagesize,omitempty"`
	Facets      string `json:"facets,omitempty"`
	IgnoreCache bool   `json:"ignore_cache,omitempty"`
}

type AssetSearchResponse struct {
	BaseResponse
	Total int           `json:"total"`
	Query string        `json:"query"`
	Data  []AssetResult `json:"data"`
}

type AssetResult struct {
	URL              string   `json:"url,omitempty"`
	SSLJarm          string   `json:"ssl.jarm,omitempty"`
	SSLJa3s          string   `json:"ssl.ja3s,omitempty"`
	IconHashMD5      string   `json:"iconhash_md5,omitempty"`
	RobotsMD5        string   `json:"robots_md5,omitempty"`
	SecurityMD5      string   `json:"security_md5,omitempty"`
	IP               string   `json:"ip"`
	Domain           string   `json:"domain,omitempty"`
	Hostname         string   `json:"hostname,omitempty"`
	OS               string   `json:"os,omitempty"`
	Port             int      `json:"port"`
	Service          string   `json:"service,omitempty"`
	Title            []string `json:"title,omitempty"`
	Version          string   `json:"version,omitempty"`
	Device           string   `json:"device,omitempty"`
	RDNS             string   `json:"rdns,omitempty"`
	Product          string   `json:"product,omitempty"`
	Header           string   `json:"header,omitempty"`
	HeaderHash       string   `json:"header_hash,omitempty"`
	Body             string   `json:"body,omitempty"`
	BodyHash         string   `json:"body_hash,omitempty"`
	Banner           string   `json:"banner,omitempty"`
	UpdateTime       string   `json:"update_time"`
	HeaderServerName string   `json:"header.server.name,omitempty"`
	HeaderServerVer  string   `json:"header.server.version,omitempty"`
	ContinentName    string   `json:"continent.name,omitempty"`
	CountryName      string   `json:"country.name,omitempty"`
	ProvinceName     string   `json:"province.name,omitempty"`
	CityName         string   `json:"city.name,omitempty"`
	Longitude        string   `json:"lon,omitempty"`
	Latitude         string   `json:"lat,omitempty"`
	ISPName          string   `json:"isp.name,omitempty"`
	OrganizationName string   `json:"organization.name,omitempty"`
	ZipCode          string   `json:"zipcode,omitempty"`
	IDC              int      `json:"idc,omitempty"`
	Honeypot         int      `json:"honeypot,omitempty"`
	ASN              int      `json:"asn,omitempty"`
	Protocol         string   `json:"protocol,omitempty"`
	SSL              string   `json:"ssl,omitempty"`
	PrimaryIndustry  string   `json:"primary_industry,omitempty"`
	SubIndustry      string   `json:"sub_industry,omitempty"`
	Rank             int      `json:"rank,omitempty"`
}

type VulnerabilityDetailResponse struct {
	BaseResponse
	Data VulnerabilityDetail `json:"data"`
}

type VulnerabilityDetail struct {
	ID             string           `json:"id"`
	Title          string           `json:"title"`
	Description    string           `json:"description"`
	VulType        []string         `json:"vul_type"`
	Affected       []Affected       `json:"affected"`
	References     []Reference      `json:"references"`
	Severity       Severity         `json:"severity"`
	Recommendation []Recommendation `json:"recommendation"`
	CWE            []CWE            `json:"cwe"`
	CVSS           []CVSS           `json:"cvss"`
	CPEs           []string         `json:"cpes"`
	UpdatedAt      string           `json:"updated_at"`
	CreatedAt      string           `json:"created_at"`
	CVE            string           `json:"cve"`
	CNNVD          string           `json:"cnnvd"`
	PublishedAt    string           `json:"published_at"`
	Dork           string           `json:"dork"`
}

type Affected struct {
	Vendor  string `json:"vendor"`
	Product string `json:"product"`
	Version string `json:"version"`
}

type Reference struct {
	URL  string   `json:"url"`
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}

type Severity struct {
	Value  string  `json:"value"`
	Source string  `json:"source"`
	Score  float64 `json:"score"`
}

type Recommendation struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

type CWE struct {
	CWEID       string `json:"cwe_id"`
	Description string `json:"description"`
}

type CVSS struct {
	Version      string  `json:"version"`
	Score        float64 `json:"score"`
	VectorString string  `json:"vector_string"`
	Severity     string  `json:"severity"`
}

type VulnerabilitySearchResponse struct {
	BaseResponse
	Data  []VulnerabilityDetail `json:"data"`
	Total int                   `json:"total"`
}

type BugbountySearchRequest struct {
	QBase64     string `json:"qbase64"`
	Fields      string `json:"fields,omitempty"`
	SubType     string `json:"sub_type,omitempty"`
	Page        int    `json:"page,omitempty"`
	Facets      string `json:"facets,omitempty"`
	IgnoreCache bool   `json:"ignore_cache,omitempty"`
}

type BugbountySearchResponse struct {
	BaseResponse
	Query  string                 `json:"query"`
	Total  int                    `json:"total"`
	Data   []BugbountyResult      `json:"data"`
	Facets map[string]interface{} `json:"facets"`
}

type BugbountyResult struct {
	Current  BugbountyData    `json:"current"`
	Previous BugbountyData    `json:"previous"`
	Changed  BugbountyChanged `json:"changed"`
}

type BugbountyData struct {
	UpdateTime string `json:"update_time"`
	Port       int    `json:"port"`
	IP         string `json:"ip"`
	Header     string `json:"header"`
	Domain     string `json:"domain"`
	IsChanged  bool   `json:"is_changed"`
}

type BugbountyChanged struct {
	IP     bool `json:"ip"`
	Header bool `json:"header"`
}

type SearchRequest struct {
	Query     string            `json:"query"`
	Page      int               `json:"page,omitempty"`
	PageSize  int               `json:"page_size,omitempty"`
	Facets    []string          `json:"facets,omitempty"`
	Filters   map[string]string `json:"filters,omitempty"`
	SortBy    string            `json:"sort_by,omitempty"`
	SortOrder string            `json:"sort_order,omitempty"`
}

type SearchResponse struct {
	Total     int                    `json:"total"`
	Matches   []SearchResult         `json:"matches"`
	Facets    map[string]interface{} `json:"facets,omitempty"`
	Available int                    `json:"available"`
}

type SearchResult struct {
	IP        string                 `json:"ip"`
	Portinfo  PortInfo               `json:"portinfo"`
	Geoinfo   GeoInfo                `json:"geoinfo"`
	Protocol  string                 `json:"protocol"`
	Banner    string                 `json:"banner"`
	Timestamp time.Time              `json:"timestamp"`
	RawData   map[string]interface{} `json:"rdns,omitempty"`
}

type PortInfo struct {
	Port      int    `json:"port"`
	Hostname  string `json:"hostname"`
	Service   string `json:"service"`
	Title     string `json:"title"`
	Banner    string `json:"banner"`
	Device    string `json:"device"`
	Extrainfo string `json:"extrainfo"`
}

type GeoInfo struct {
	Continent string `json:"continent"`
	Country   string `json:"country"`
	City      string `json:"city"`
	Region    string `json:"region"`
	ISP       string `json:"isp"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
}

type Geolocation struct {
	Country     string  `json:"country"`
	Province    string  `json:"province"`
	City        string  `json:"city"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	CountryCode string  `json:"country_code"`
}

type HostSearchRequest struct {
	IP        string            `json:"ip"`
	Page      int               `json:"page,omitempty"`
	PageSize  int               `json:"page_size,omitempty"`
	Facets    []string          `json:"facets,omitempty"`
	Filters   map[string]string `json:"filters,omitempty"`
	SortBy    string            `json:"sort_by,omitempty"`
	SortOrder string            `json:"sort_order,omitempty"`
}

type HostSearchResponse struct {
	Total     int                    `json:"total"`
	Matches   []HostSearchResult     `json:"matches"`
	Facets    map[string]interface{} `json:"facets,omitempty"`
	Available int                    `json:"available"`
}

type HostSearchResult struct {
	IP          string                 `json:"ip"`
	Port        int                    `json:"port"`
	Protocol    string                 `json:"protocol"`
	Service     string                 `json:"service"`
	Banner      string                 `json:"banner"`
	Title       string                 `json:"title"`
	Headers     map[string]string      `json:"headers"`
	Cert        map[string]interface{} `json:"cert"`
	Timestamp   time.Time              `json:"timestamp"`
	RawData     map[string]interface{} `json:"raw_data"`
	Geolocation *Geolocation           `json:"geolocation,omitempty"`
}

type WebSearchRequest struct {
	Query     string            `json:"query"`
	Page      int               `json:"page,omitempty"`
	PageSize  int               `json:"page_size,omitempty"`
	Facets    []string          `json:"facets,omitempty"`
	Filters   map[string]string `json:"filters,omitempty"`
	SortBy    string            `json:"sort_by,omitempty"`
	SortOrder string            `json:"sort_order,omitempty"`
}

type WebSearchResponse struct {
	Total     int                    `json:"total"`
	Matches   []WebSearchResult      `json:"matches"`
	Facets    map[string]interface{} `json:"facets,omitempty"`
	Available int                    `json:"available"`
}

type WebSearchResult struct {
	IP          string                 `json:"ip"`
	Port        int                    `json:"port"`
	Protocol    string                 `json:"protocol"`
	Domain      string                 `json:"domain"`
	Hostname    string                 `json:"hostname"`
	Title       string                 `json:"title"`
	URL         string                 `json:"url"`
	Headers     map[string]string      `json:"headers"`
	Cert        map[string]interface{} `json:"cert"`
	Timestamp   time.Time              `json:"timestamp"`
	RawData     map[string]interface{} `json:"raw_data"`
	Geolocation *Geolocation           `json:"geolocation,omitempty"`
}

type APIKeyInfo struct {
	Plan      string         `json:"plan"`
	Resources map[string]int `json:"resources"`
}

type UsageInfo struct {
	Plan      string         `json:"plan"`
	Resources map[string]int `json:"resources"`
}

type ResourceInfo struct {
	Plan      string         `json:"plan"`
	Resources map[string]int `json:"resources"`
}

type FilterOptions struct {
	Country     []string `json:"country,omitempty"`
	Province    []string `json:"province,omitempty"`
	City        []string `json:"city,omitempty"`
	ISP         []string `json:"isp,omitempty"`
	Port        []int    `json:"port,omitempty"`
	Protocol    []string `json:"protocol,omitempty"`
	Service     []string `json:"service,omitempty"`
	Domain      []string `json:"domain,omitempty"`
	Hostname    []string `json:"hostname,omitempty"`
	Title       []string `json:"title,omitempty"`
	CertSubject []string `json:"cert_subject,omitempty"`
	CertIssuer  []string `json:"cert_issuer,omitempty"`
}

type SortOption struct {
	Field     string `json:"field"`
	Direction string `json:"direction"`
}

type FacetOption struct {
	Name   string `json:"name"`
	Size   int    `json:"size,omitempty"`
	Filter string `json:"filter,omitempty"`
}