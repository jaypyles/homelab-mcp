package apigateway

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jaypyles/homelab-mcp/internal/catalog"
	"github.com/jaypyles/homelab-mcp/internal/jsonapi"
)

const (
	serviceSonarr   = "sonarr"
	serviceRadarr   = "radarr"
	serviceProwlarr = "prowlarr"
	serviceJellyfin = "jellyfin"
	serviceQB       = "qbittorrent"
	serviceYamtrack = "yamtrack"
)

// Gateway proxies authenticated REST calls using inventory URLs + secrets.
type Gateway struct {
	Catalog *catalog.Catalog
	Secrets Secrets
	Limit   int

	client *http.Client

	qbMu     sync.Mutex
	qbClient *http.Client
	qbBase   string
	qbErr    error
}

// New returns a Gateway with HTTP client timeouts.
func New(cat *catalog.Catalog, secrets Secrets, timeout time.Duration, responseLimit int) *Gateway {
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	return &Gateway{
		Catalog: cat,
		Secrets: secrets,
		Limit:   responseLimit,
		client:  &http.Client{Timeout: timeout},
	}
}

type keyAuth struct {
	header string
	value  string
}

// Sonarr proxies an authenticated Sonarr API request.
func (g *Gateway) Sonarr(in jsonapi.RequestInput) jsonapi.Result {
	return g.keyRequest(serviceSonarr, in, "SONARR")
}

// Radarr proxies an authenticated Radarr API request.
func (g *Gateway) Radarr(in jsonapi.RequestInput) jsonapi.Result {
	return g.keyRequest(serviceRadarr, in, "RADARR")
}

// Prowlarr proxies an authenticated Prowlarr API request.
func (g *Gateway) Prowlarr(in jsonapi.RequestInput) jsonapi.Result {
	return g.keyRequest(serviceProwlarr, in, "PROWLARR")
}

// Jellyfin proxies an authenticated Jellyfin API request.
func (g *Gateway) Jellyfin(in jsonapi.RequestInput) jsonapi.Result {
	return g.keyRequest(serviceJellyfin, in, "JELLYFIN")
}

// Yamtrack proxies Yamtrack REST with {token} path substitution.
func (g *Gateway) Yamtrack(in jsonapi.RequestInput) jsonapi.Result {
	base, err := g.baseURL(serviceYamtrack)
	if err != nil {
		return jsonapi.Result{OK: false, Body: []byte(`null`), Error: err.Error()}
	}
	token := g.Secrets.token("yamtrack_integration_token")
	if token == "" {
		token = g.Secrets.token("yamtrack_user_token")
	}
	if token == "" {
		return jsonapi.Result{OK: false, Body: []byte(`null`), Error: "yamtrack integration token not configured"}
	}
	path, err := jsonapi.SubstituteToken(in.Path, token)
	if err != nil {
		return jsonapi.Result{OK: false, Body: []byte(`null`), Error: err.Error()}
	}
	in.Path = path
	return jsonapi.Do(g.client, base, nil, g.Limit, in)
}

// QB proxies an authenticated qBittorrent WebUI GET.
func (g *Gateway) QB(path string, params map[string]any) jsonapi.Result {
	client, base, err := g.qbHTTPClient()
	if err != nil {
		return jsonapi.Result{OK: false, Body: []byte(`null`), Error: err.Error()}
	}
	in := jsonapi.RequestInput{Method: http.MethodGet, Path: NormalizeQBPath(path), Query: params}
	return jsonapi.Do(client, base, nil, g.Limit, in)
}

func (g *Gateway) keyRequest(serviceKey string, in jsonapi.RequestInput, envPrefix string) jsonapi.Result {
	base, err := g.baseURL(serviceKey)
	if err != nil {
		return jsonapi.Result{OK: false, Body: []byte(`null`), Error: err.Error()}
	}
	auth, err := g.keyAuthFor(serviceKey, envPrefix)
	if err != nil {
		return jsonapi.Result{OK: false, Body: []byte(`null`), Error: err.Error()}
	}
	hdr := http.Header{}
	hdr.Set(auth.header, auth.value)
	return jsonapi.Do(g.client, base, hdr, g.Limit, in)
}

func (g *Gateway) keyAuthFor(serviceKey, envPrefix string) (keyAuth, error) {
	detail, err := g.Catalog.DescribeService(serviceKey)
	if err != nil {
		return keyAuth{}, err
	}
	header := "X-Api-Key"
	secretName := strings.ToLower(envPrefix) + "_api"
	if detail.Integrations.API != nil {
		if h := strings.TrimSpace(detail.Integrations.API.Auth); h != "" && !strings.EqualFold(h, "qbittorrent") {
			header = h
		}
		if s := strings.TrimSpace(detail.Integrations.API.Secret); s != "" {
			secretName = s
		}
	}
	value := g.Secrets.apiKey(secretName)
	if value == "" {
		value = strings.TrimSpace(os.Getenv(envPrefix + "_API_KEY"))
	}
	if value == "" {
		return keyAuth{}, fmt.Errorf("%s API key not configured (secret %q or %s_API_KEY)", serviceKey, secretName, envPrefix)
	}
	return keyAuth{header: header, value: value}, nil
}

func (g *Gateway) baseURL(serviceKey string) (string, error) {
	detail, err := g.Catalog.DescribeService(serviceKey)
	if err != nil {
		return "", err
	}
	base := strings.TrimSpace(detail.URLs.Internal)
	if base == "" {
		base = strings.TrimSpace(detail.URLs.Public)
	}
	if base == "" {
		return "", fmt.Errorf("no internal or public url for %s", serviceKey)
	}
	return strings.TrimRight(base, "/"), nil
}