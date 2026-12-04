package catalog

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jaypyles/homelab-mcp/internal/inventory"
)

// Catalog answers list/describe/health queries over a loaded inventory file.
type Catalog struct {
	file    *inventory.File
	client  *http.Client
	timeout time.Duration
	workers int
}

// Node returns the inventory node name (e.g. media).
func (c *Catalog) Node() string {
	return c.file.Node
}

// New builds a catalog from a parsed inventory file.
func New(file *inventory.File, timeout time.Duration, workers int) *Catalog {
	return &Catalog{
		file: file,
		client: &http.Client{
			Timeout: timeout,
		},
		timeout: timeout,
		workers: workers,
	}
}

// ServiceSummary is the list view for agents.
type ServiceSummary struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Public string   `json:"public_url,omitempty"`
	Tags   []string `json:"tags,omitempty"`
}

// ServiceDetail is the full describe view.
type ServiceDetail struct {
	ID             string                 `json:"id"`
	Title          string                 `json:"title"`
	Node           string                 `json:"node"`
	Stack          string                 `json:"stack"`
	ComposeService string                 `json:"compose_service"`
	Container      string                 `json:"container"`
	URLs           inventory.URLs         `json:"urls"`
	Health         inventory.Health       `json:"health,omitempty"`
	Integrations   inventory.Integrations `json:"integrations,omitempty"`
	Tags           []string               `json:"tags,omitempty"`
	AgentHints     string                 `json:"agent_hints,omitempty"`
}

// HealthResult is one probe outcome.
type HealthResult struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	URL      string `json:"url,omitempty"`
	HTTPCode int    `json:"http_code,omitempty"`
	Error    string `json:"error,omitempty"`
}

// ListServices returns summaries, optionally filtered by tag (any match).
func (c *Catalog) ListServices(tagFilter string) []ServiceSummary {
	tagFilter = strings.ToLower(strings.TrimSpace(tagFilter))
	out := make([]ServiceSummary, 0, len(c.file.Services))
	for key, svc := range c.file.Services {
		if tagFilter != "" && !hasTag(svc.Tags, tagFilter) {
			continue
		}
		out = append(out, ServiceSummary{
			ID:     c.file.ServiceID(key),
			Title:  svc.Title,
			Public: svc.URLs.Public,
			Tags:   append([]string(nil), svc.Tags...),
		})
	}
	return out
}

// DescribeService returns one service by canonical id or bare key (yamtrack).
func (c *Catalog) DescribeService(id string) (ServiceDetail, error) {
	key, err := c.resolveKey(id)
	if err != nil {
		return ServiceDetail{}, err
	}
	svc := c.file.Services[key]
	return ServiceDetail{
		ID:             c.file.ServiceID(key),
		Title:          svc.Title,
		Node:           c.file.Node,
		Stack:          svc.Stack,
		ComposeService: svc.ComposeService,
		Container:      svc.Container,
		URLs:           svc.URLs,
		Health:         svc.Health,
		Integrations:   svc.Integrations,
		Tags:           append([]string(nil), svc.Tags...),
		AgentHints:     strings.TrimSpace(svc.AgentHints),
	}, nil
}

// HealthSummary probes services that define health.path.
func (c *Catalog) HealthSummary(ctx context.Context, idFilter, tagFilter string) []HealthResult {
	keys := c.matchingKeys(idFilter, tagFilter)
	if len(keys) == 0 {
		return nil
	}
	results := make([]HealthResult, len(keys))
	sem := make(chan struct{}, c.workers)
	var wg sync.WaitGroup
	for i, key := range keys {
		wg.Add(1)
		go func(i int, key string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = c.probe(ctx, key)
		}(i, key)
	}
	wg.Wait()
	return results
}

func (c *Catalog) matchingKeys(idFilter, tagFilter string) []string {
	idFilter = strings.TrimSpace(idFilter)
	tagFilter = strings.ToLower(strings.TrimSpace(tagFilter))
	if idFilter != "" {
		key, err := c.resolveKey(idFilter)
		if err != nil {
			return nil
		}
		return []string{key}
	}
	keys := make([]string, 0, len(c.file.Services))
	for key, svc := range c.file.Services {
		if svc.Health.Path == "" {
			continue
		}
		if tagFilter != "" && !hasTag(svc.Tags, tagFilter) {
			continue
		}
		keys = append(keys, key)
	}
	return keys
}

func (c *Catalog) resolveKey(id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", fmt.Errorf("service id is required")
	}
	prefix := c.file.Node + "."
	if strings.HasPrefix(id, prefix) {
		id = strings.TrimPrefix(id, prefix)
	}
	if _, ok := c.file.Services[id]; !ok {
		return "", fmt.Errorf("unknown service %q", id)
	}
	return id, nil
}

func (c *Catalog) probe(ctx context.Context, key string) HealthResult {
	svc := c.file.Services[key]
	result := HealthResult{
		ID:    c.file.ServiceID(key),
		Title: svc.Title,
	}
	base, err := healthBaseURL(svc)
	if err != nil {
		result.Status = "skipped"
		result.Error = err.Error()
		return result
	}
	url := strings.TrimRight(base, "/") + svc.Health.Path
	result.URL = url
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		result.Status = "error"
		result.Error = err.Error()
		return result
	}
	resp, err := c.client.Do(req)
	if err != nil {
		result.Status = "down"
		result.Error = err.Error()
		return result
	}
	defer resp.Body.Close()
	result.HTTPCode = resp.StatusCode
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		result.Status = "up"
		return result
	}
	result.Status = "degraded"
	result.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
	return result
}

func healthBaseURL(svc inventory.Service) (string, error) {
	use := strings.ToLower(svc.Health.Use)
	if use == "" {
		use = "internal"
	}
	switch use {
	case "internal":
		if svc.URLs.Internal == "" {
			return "", fmt.Errorf("no internal url for health check")
		}
		return svc.URLs.Internal, nil
	case "public":
		if svc.URLs.Public == "" {
			return "", fmt.Errorf("no public url for health check")
		}
		return svc.URLs.Public, nil
	default:
		return "", fmt.Errorf("unsupported health.use %q", svc.Health.Use)
	}
}

func hasTag(tags []string, want string) bool {
	want = strings.ToLower(want)
	for _, tag := range tags {
		if strings.ToLower(tag) == want {
			return true
		}
	}
	return false
}