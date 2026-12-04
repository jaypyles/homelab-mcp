package mcpproxy

import (
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/jaypyles/homelab-mcp/internal/apigateway"
	"github.com/jaypyles/homelab-mcp/internal/inventory"
)

// Target is one upstream MCP server from inventory.
type Target struct {
	ServiceKey string
	URL        string
	Headers    http.Header
	// ToolAPIToken is injected as the "token" tool argument (inventory api.secret).
	ToolAPIToken string
}

// DiscoverTargets lists MCP integrations to proxy (service inventory keys).
func DiscoverTargets(files []*inventory.File, allowed []string, secrets apigateway.Secrets) []Target {
	allowAll := len(allowed) == 1 && allowed[0] == "*"
	allow := map[string]struct{}{}
	for _, k := range allowed {
		k = strings.TrimSpace(k)
		if k != "" {
			allow[k] = struct{}{}
		}
	}

	var out []Target
	for _, file := range files {
		for key, svc := range file.Services {
			if !allowAll {
				if _, ok := allow[key]; !ok {
					continue
				}
			}
			if svc.Integrations.MCP == nil {
				continue
			}
			rawURL := strings.TrimSpace(svc.Integrations.MCP.URL)
			if rawURL == "" {
				continue
			}
			hdr := http.Header{}
			authSecret := strings.TrimSpace(svc.Integrations.MCP.Auth)
			if authSecret != "" {
				if token := secrets.ByName(authSecret); token != "" {
					hdr.Set("Authorization", "Bearer "+token)
				}
			}
			if host := mcpHostOverride(key, rawURL); host != "" {
				hdr.Set("Host", host)
			}
			toolToken := ""
			if svc.Integrations.API != nil {
				if secretName := strings.TrimSpace(svc.Integrations.API.Secret); secretName != "" {
					toolToken = secrets.Token(secretName)
					if toolToken == "" {
						toolToken = secrets.ByName(secretName)
					}
				}
			}
			out = append(out, Target{
				ServiceKey:   key,
				URL:          rawURL,
				Headers:      hdr,
				ToolAPIToken: toolToken,
			})
		}
	}
	return out
}

func mcpHostOverride(serviceKey, mcpURL string) string {
	envKey := strings.ToUpper(strings.ReplaceAll(serviceKey, "-", "_")) + "_MCP_HOST"
	if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
		return v
	}
	u, err := url.Parse(mcpURL)
	if err != nil {
		return ""
	}
	host := u.Hostname()
	if host == "yamtrackt" || host == "yamtrack" {
		if v := strings.TrimSpace(os.Getenv("YAMTRACK_MCP_HOST")); v != "" {
			return v
		}
		return "127.0.0.1:23848"
	}
	return ""
}