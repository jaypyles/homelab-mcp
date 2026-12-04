package rdg

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client calls the Remote Docker Gateway HTTP API on one host/node.
type Client struct {
	Node        string
	BaseURL     string
	Token       string
	HTTPClient  *http.Client
	PullClient  *http.Client
}

// NewClient builds an RDG client for a registered inventory node.
func NewClient(node, baseURL, token string, timeout, pullTimeout time.Duration) (*Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("rdg url empty for node %q", node)
	}
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	if pullTimeout <= 0 {
		pullTimeout = 10 * time.Minute
	}
	return &Client{
		Node:    node,
		BaseURL: baseURL,
		Token:   strings.TrimSpace(token),
		HTTPClient: &http.Client{
			Timeout: timeout,
		},
		PullClient: &http.Client{
			Timeout: pullTimeout,
		},
	}, nil
}

func (c *Client) authHeader() http.Header {
	hdr := http.Header{}
	if c.Token != "" {
		hdr.Set("Authorization", "Bearer "+c.Token)
	}
	return hdr
}

func (c *Client) do(ctx context.Context, client *http.Client, method, pathQuery string, hdr http.Header) ([]byte, int, error) {
	if !strings.HasPrefix(pathQuery, "/") {
		pathQuery = "/" + pathQuery
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+pathQuery, nil)
	if err != nil {
		return nil, 0, err
	}
	for k, vs := range hdr {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, res.StatusCode, err
	}
	if res.StatusCode >= 400 {
		msg := strings.TrimSpace(string(body))
		var api struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(body, &api) == nil && api.Error != "" {
			msg = api.Error
		}
		if msg == "" {
			msg = res.Status
		}
		return body, res.StatusCode, fmt.Errorf("%s", msg)
	}
	return body, res.StatusCode, nil
}

// Sync runs POST /sync (git fetch + compose apply when needed).
func (c *Client) Sync(ctx context.Context) (any, error) {
	body, _, err := c.do(ctx, c.HTTPClient, http.MethodPost, "/sync", c.authHeader())
	if err != nil {
		return nil, err
	}
	return parseJSONValue(body)
}

// Ps runs GET /ps (newline-separated compose ps JSON).
func (c *Client) Ps(ctx context.Context) (string, error) {
	body, _, err := c.do(ctx, c.HTTPClient, http.MethodGet, "/ps", c.authHeader())
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// Logs runs GET /services/:name/logs.
func (c *Client) Logs(ctx context.Context, service string, tail int) (string, error) {
	service = strings.TrimSpace(service)
	if service == "" {
		return "", fmt.Errorf("service name required")
	}
	if tail <= 0 {
		tail = 100
	}
	path := fmt.Sprintf("/services/%s/logs?%s", url.PathEscape(service), url.Values{
		"tail": {strconv.Itoa(tail)},
	}.Encode())
	body, _, err := c.do(ctx, c.HTTPClient, http.MethodGet, path, c.authHeader())
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// Restart runs POST /restart or POST /services/:name/restart (non-streaming JSON).
func (c *Client) Restart(ctx context.Context, service string, pull bool) (any, error) {
	client := c.HTTPClient
	path := "/restart"
	if pull {
		client = c.PullClient
	}
	q := url.Values{}
	if pull {
		q.Set("pull", "true")
	}
	if s := strings.TrimSpace(service); s != "" {
		path = fmt.Sprintf("/services/%s/restart", url.PathEscape(s))
	}
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}
	body, _, err := c.do(ctx, client, http.MethodPost, path, c.authHeader())
	if err != nil {
		return nil, err
	}
	return parseJSONValue(body)
}

func parseJSONValue(body []byte) (any, error) {
	trim := strings.TrimSpace(string(body))
	if trim == "" {
		return nil, nil
	}
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return trim, nil
	}
	return v, nil
}