package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds process-wide settings from the environment.
type Config struct {
	Addr              string
	MCPPath           string
	InventoryPath     string
	MCPToken          string
	SecretsPath       string
	APIRequestTimeout time.Duration
	HealthTimeout     time.Duration
	HealthWorkers     int
	MCPProxyServices  []string
	RDGTimeout        time.Duration
	RDGPullTimeout    time.Duration
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	return Config{
		Addr:          envOr("ADDR", ":8080"),
		MCPPath:       envOr("MCP_PATH", "/mcp"),
		InventoryPath: envOr("INVENTORY_PATH", "/inventory"),
		MCPToken:          secretFromEnv("HOMELAB_MCP_TOKEN", "HOMELAB_MCP_TOKEN_FILE"),
		SecretsPath:       envOr("SECRETS_PATH", "/run/secrets"),
		APIRequestTimeout: durationEnv("API_REQUEST_TIMEOUT", 20*time.Second),
		HealthTimeout:     durationEnv("HEALTH_TIMEOUT", 5*time.Second),
		HealthWorkers:     intEnv("HEALTH_WORKERS", 8),
		MCPProxyServices:  csvEnv("MCP_PROXY_SERVICES", []string{"yamtrack"}),
		RDGTimeout:        durationEnv("RDG_TIMEOUT", 30*time.Second),
		RDGPullTimeout:    durationEnv("RDG_PULL_TIMEOUT", 10*time.Minute),
	}
}

func csvEnv(key string, defaultValue []string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return defaultValue
	}
	if raw == "none" || raw == "off" || raw == "-" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func secretFromEnv(valueKey, fileKey string) string {
	if v := strings.TrimSpace(os.Getenv(valueKey)); v != "" {
		return v
	}
	path := strings.TrimSpace(os.Getenv(fileKey))
	if path == "" {
		return ""
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func envOr(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func durationEnv(key string, defaultValue time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return defaultValue
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil || parsed <= 0 {
		return defaultValue
	}
	return parsed
}

func intEnv(key string, defaultValue int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return defaultValue
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return defaultValue
	}
	return n
}