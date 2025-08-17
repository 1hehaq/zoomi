package zoomi

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type CacheEntry struct {
	Query       string          `json:"query"`
	Page        int             `json:"page"`
	PageSize    int             `json:"page_size"`
	Fields      string          `json:"fields"`
	SubType     string          `json:"sub_type"`
	Facets      string          `json:"facets"`
	IgnoreCache bool            `json:"ignore_cache"`
	Response    json.RawMessage `json:"response"`
	Timestamp   time.Time       `json:"timestamp"`
}

const (
	cacheDir = ".cache/zoomi"
	cacheTTL = 24 * time.Hour // for 24hrs
)

func getCachePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(homeDir, cacheDir), nil
}

func ensureCacheDir() error {
	cachePath, err := getCachePath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(cachePath, 0755); err != nil {
		return fmt.Errorf("failed to create cache directory: %w", err)
	}

	return nil
}

func generateCacheKey(query string, page, pageSize int, fields, subType, facets string, ignoreCache bool) string {
	data := fmt.Sprintf("%s:%d:%d:%s:%s:%s:%t", query, page, pageSize, fields, subType, facets, ignoreCache)
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}

func getCacheFilename(key string) string {
	return key + ".json"
}

func LoadFromCache(query string, page, pageSize int, fields, subType, facets string, ignoreCache bool) (*CacheEntry, error) {
	if ignoreCache {
		return nil, fmt.Errorf("cache ignored")
	}

	if err := ensureCacheDir(); err != nil {
		return nil, err
	}

	cachePath, err := getCachePath()
	if err != nil {
		return nil, err
	}

	key := generateCacheKey(query, page, pageSize, fields, subType, facets, ignoreCache)
	filename := getCacheFilename(key)
	filepath := filepath.Join(cachePath, filename)

	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("cache miss")
	}

	var entry CacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, fmt.Errorf("failed to parse cache: %w", err)
	}

	if time.Since(entry.Timestamp) > cacheTTL {
		os.Remove(filepath)
		return nil, fmt.Errorf("cache expired")
	}

	return &entry, nil
}

func SaveToCache(query string, page, pageSize int, fields, subType, facets string, ignoreCache bool, response interface{}) error {
	if ignoreCache {
		return nil
	}

	if err := ensureCacheDir(); err != nil {
		return err
	}

	cachePath, err := getCachePath()
	if err != nil {
		return err
	}

	key := generateCacheKey(query, page, pageSize, fields, subType, facets, ignoreCache)
	filename := getCacheFilename(key)
	filepath := filepath.Join(cachePath, filename)

	responseData, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("failed to marshal response: %w", err)
	}

	entry := CacheEntry{
		Query:       query,
		Page:        page,
		PageSize:    pageSize,
		Fields:      fields,
		SubType:     subType,
		Facets:      facets,
		IgnoreCache: ignoreCache,
		Response:    responseData,
		Timestamp:   time.Now(),
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal cache entry: %w", err)
	}

	if err := os.WriteFile(filepath, data, 0600); err != nil {
		return fmt.Errorf("failed to write cache: %w", err)
	}

	return nil
}
