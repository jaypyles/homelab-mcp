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

// Catalog answers list/describe/health queries over one or more inventory files.
type Catalog struct {
	files   []*inventory.File
	client  *http.Client
	timeout time.Duration
	workers int
}

// Node returns inventory node name(s) (e.g. media or media,nginx).
func (c *Catalog) Node() string {
	nodes := make([]string, len(c.files))
	for i, f := range c.files {
		nodes[i] = f.Node
	}
	return strings.Join(nodes, ",")
}

// New builds a catalog from parsed inventory file(s).
func New(files []*inventory.File, timeout time.Duration, workers int) *Catalog {
	return &Catalog{
		files: files,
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
	Node   string   `json:"node"`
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
	var out []ServiceSummary
	for _, file := range c.files {
		for key, svc := range file.Services {
			if tagFilter != "" && !hasTag(svc.Tags, tagFilter) {
				continue
			}
			out = append(out, ServiceSummary{
				ID:     file.ServiceID(key),
				Node:   file.Node,
				Title:  svc.Title,
				Public: svc.URLs.Public,
				Tags:   append([]string(nil), svc.Tags...),
			})
		}
	}
	return out
}

// DescribeService returns one service by canonical id or bare key (yamtrack).
func (c *Catalog) DescribeService(id string) (ServiceDetail, error) {
	file, key, err := c.resolveService(id)
	if err != nil {
		return ServiceDetail{}, err
	}
	svc := file.Services[key]
	return ServiceDetail{
		ID:             file.ServiceID(key),
		Title:          svc.Title,
		Node:           file.Node,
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
	refs := c.matchingRefs(idFilter, tagFilter)
	if len(refs) == 0 {
		return nil
	}
	results := make([]HealthResult, len(refs))
	sem := make(chan struct{}, c.workers)
	var wg sync.WaitGroup
	for i, ref := range refs {
		wg.Add(1)
		go func(i int, ref serviceRef) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = c.probe(ctx, ref)
		}(i, ref)
	}
	wg.Wait()
	return results
}

type serviceRef struct {
	file *inventory.File
	key  string
}

func (c *Catalog) matchingRefs(idFilter, tagFilter string) []serviceRef {
	idFilter = strings.TrimSpace(idFilter)
	tagFilter = strings.ToLower(strings.TrimSpace(tagFilter))
	if idFilter != "" {
		file, key, err := c.resolveService(idFilter)
		if err != nil {
			return nil
		}
		return []serviceRef{{file: file, key: key}}
	}
	var refs []serviceRef
	for _, file := range c.files {
		for key, svc := range file.Services {
			if svc.Health.Path == "" {
				continue
			}
			if tagFilter != "" && !hasTag(svc.Tags, tagFilter) {
				continue
			}
			refs = append(refs, serviceRef{file: file, key: key})
		}
	}
	return refs
}

func (c *Catalog) resolveService(id string) (*inventory.File, string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, "", fmt.Errorf("service id is required")
	}
	for _, file := range c.files {
		prefix := file.Node + "."
		local := id
		if strings.HasPrefix(id, prefix) {
			local = strings.TrimPrefix(id, prefix)
			if _, ok := file.Services[local]; ok {
				return file, local, nil
			}
		}
	}
	if strings.Contains(id, ".") {
		return nil, "", fmt.Errorf("unknown service %q", id)
	}
	var matches []serviceRef
	for _, file := range c.files {
		if _, ok := file.Services[id]; ok {
			matches = append(matches, serviceRef{file: file, key: id})
		}
	}
	switch len(matches) {
	case 0:
		return nil, "", fmt.Errorf("unknown service %q", id)
	case 1:
		return matches[0].file, matches[0].key, nil
	default:
		return nil, "", fmt.Errorf("ambiguous service %q (use node.service id)", id)
	}
}

func (c *Catalog) probe(ctx context.Context, ref serviceRef) HealthResult {
	svc := ref.file.Services[ref.key]
	result := HealthResult{
		ID:    ref.file.ServiceID(ref.key),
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