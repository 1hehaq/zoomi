package config

import (
	"os"
	"path/filepath"
)

const (
	BaseURL    = "https://api.zoomeye.ai"
	ConfigDir  = ".config/zoomi"
	ConfigFile = ".key.yaml"
)

type Config struct {
	APIKey string `yaml:"api_key"`
}

func GetConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ConfigFile
	}
	return filepath.Join(home, ConfigDir, ConfigFile)
}

func LoadAPIKey() string {
	if key := os.Getenv("ZOOMEYE_API_KEY"); key != "" {
		return key
	}
	data, err := os.ReadFile(GetConfigPath())
	if err != nil {
		return ""
	}
	for _, line := range splitLines(data) {
		if len(line) > 9 && string(line[:8]) == "api_key:" {
			return trimSpace(string(line[8:]))
		}
	}
	return ""
}

func SaveAPIKey(key string) error {
	configPath := GetConfigPath()
	if err := os.MkdirAll(filepath.Dir(configPath), 0700); err != nil {
		return err
	}
	return os.WriteFile(configPath, []byte("api_key: "+key+"\n"), 0600)
}

func splitLines(data []byte) [][]byte {
	var lines [][]byte
	start := 0
	for i, b := range data {
		if b == '\n' {
			lines = append(lines, data[start:i])
			start = i + 1
		}
	}
	if start < len(data) {
		lines = append(lines, data[start:])
	}
	return lines
}

func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '"' || s[start] == '\'') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '"' || s[end-1] == '\'') {
		end--
	}
	return s[start:end]
}
