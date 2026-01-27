package types

type UserResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Username     string `json:"username"`
		Email        string `json:"email"`
		Phone        string `json:"phone"`
		CreatedAt    string `json:"created_at"`
		Subscription struct {
			Plan          string `json:"plan"`
			EndDate       string `json:"end_date"`
			Points        int    `json:"points"`
			ZoomeyePoints int    `json:"zoomeye_points"`
		} `json:"subscription"`
	} `json:"data"`
}

type SearchRequest struct {
	QBase64     string `json:"qbase64"`
	Fields      string `json:"fields,omitempty"`
	SubType     string `json:"sub_type,omitempty"`
	Page        int    `json:"page,omitempty"`
	PageSize    int    `json:"pagesize,omitempty"`
	Facets      string `json:"facets,omitempty"`
	IgnoreCache bool   `json:"ignore_cache,omitempty"`
}

type SearchResponse struct {
	Code    int                      `json:"code"`
	Message string                   `json:"message"`
	Total   int                      `json:"total"`
	Query   string                   `json:"query"`
	Data    []map[string]interface{} `json:"data"`
	Facets  map[string]interface{}   `json:"facets,omitempty"`
}

type VulnDetailResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		ID          string `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		VulType     []string `json:"vul_type"`
		Affected    []struct {
			Vendor  string `json:"vendor"`
			Product string `json:"product"`
			Version string `json:"version"`
		} `json:"affected"`
		References []struct {
			URL  string   `json:"url"`
			Name string   `json:"name"`
			Tags []string `json:"tags"`
		} `json:"references"`
		Severity struct {
			Value  string  `json:"value"`
			Source string  `json:"source"`
			Score  float64 `json:"score"`
		} `json:"severity"`
		Recommendation []struct {
			Type    string `json:"type"`
			Content string `json:"content"`
		} `json:"recommendation"`
		CWE []struct {
			CWEID       string `json:"cwe_id"`
			Description string `json:"description"`
		} `json:"cwe"`
		CVSS []struct {
			Version      string  `json:"version"`
			Score        float64 `json:"score"`
			VectorString string  `json:"vector_string"`
			Severity     string  `json:"severity"`
		} `json:"cvss"`
		CPEs        []string `json:"cpes"`
		UpdatedAt   string   `json:"updated_at"`
		CreatedAt   string   `json:"created_at"`
		CVE         string   `json:"cve"`
		CNNVD       string   `json:"cnnvd"`
		PublishedAt string   `json:"published_at"`
		Dork        string   `json:"dork"`
	} `json:"data"`
}

type VulnSearchResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Total   int    `json:"total"`
	Data    []struct {
		ID          string `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		VulType     []string `json:"vul_type"`
		Affected    []struct {
			Vendor  string `json:"vendor"`
			Product string `json:"product"`
			Version string `json:"version"`
		} `json:"affected"`
		References []struct {
			URL  string   `json:"url"`
			Name string   `json:"name"`
			Tags []string `json:"tags"`
		} `json:"references"`
		Severity struct {
			Value  string  `json:"value"`
			Source string  `json:"source"`
			Score  float64 `json:"score"`
		} `json:"severity"`
		CVE         string `json:"cve"`
		PublishedAt string `json:"published_at"`
		UpdatedAt   string `json:"updated_at"`
	} `json:"data"`
}

type BugBountyResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Query   string `json:"query"`
	Total   int    `json:"total"`
	Data    []struct {
		Current struct {
			UpdateTime string                 `json:"update_time"`
			Port       int                    `json:"port"`
			IP         string                 `json:"ip"`
			Header     string                 `json:"header"`
			Domain     string                 `json:"domain"`
			IsChanged  bool                   `json:"is_changed"`
			Extra      map[string]interface{} `json:"-"`
		} `json:"current"`
		Previous struct {
			UpdateTime string                 `json:"update_time"`
			Port       int                    `json:"port"`
			IP         string                 `json:"ip"`
			Header     string                 `json:"header"`
			Domain     string                 `json:"domain"`
			IsChanged  bool                   `json:"is_changed"`
			Extra      map[string]interface{} `json:"-"`
		} `json:"previous"`
		Changed map[string]bool `json:"changed"`
	} `json:"data"`
	Facets map[string]interface{} `json:"facets"`
}
