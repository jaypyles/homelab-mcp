package apigateway

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

func (g *Gateway) qbHTTPClient() (*http.Client, string, error) {
	g.qbMu.Lock()
	defer g.qbMu.Unlock()

	base, err := g.baseURL(serviceQB)
	if err != nil {
		return nil, "", err
	}
	if g.qbClient != nil && g.qbBase == base && g.qbErr == nil {
		return g.qbClient, base, nil
	}

	user, pass := g.Secrets.qbCredentials()
	if user == "" || pass == "" {
		return nil, "", fmt.Errorf("qbittorrent credentials not configured (QB_USERNAME/QB_PASSWORD or secrets qb_webui)")
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, "", err
	}
	client := &http.Client{Jar: jar, Timeout: 30 * time.Second}

	loginURL, err := url.JoinPath(base, "/api/v2/auth/login")
	if err != nil {
		return nil, "", err
	}
	resp, err := client.PostForm(loginURL, url.Values{
		"username": {user},
		"password": {pass},
	})
	if err != nil {
		return nil, "", fmt.Errorf("qb login: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("qb login: http %d", resp.StatusCode)
	}

	g.qbClient = client
	g.qbBase = base
	g.qbErr = nil
	return client, base, nil
}

// NormalizeQBPath ensures paths are under /api/v2.
func NormalizeQBPath(path string) string {
	path = strings.TrimSpace(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if strings.HasPrefix(path, "/api/v2") {
		return path
	}
	return "/api/v2" + strings.TrimPrefix(path, "/")
}