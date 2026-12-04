package jsonapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const DefaultResponseLimit = 12_000

// RequestInput mirrors the Discord bot api-request schema.
type RequestInput struct {
	Method string         `json:"method"`
	Path   string         `json:"path"`
	Query  map[string]any `json:"query,omitempty"`
	Body   any            `json:"body,omitempty"`
}

// Result is returned from proxied REST calls.
type Result struct {
	OK        bool            `json:"ok"`
	Status    int             `json:"status"`
	Body      json.RawMessage `json:"body"`
	Truncated bool            `json:"truncated"`
	Error     string          `json:"error,omitempty"`
}

// Do performs a JSON HTTP request against baseURL with optional extra headers.
func Do(client *http.Client, baseURL string, headers http.Header, limit int, in RequestInput) Result {
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	if limit <= 0 {
		limit = DefaultResponseLimit
	}

	method := strings.ToUpper(strings.TrimSpace(in.Method))
	if method == "" {
		method = http.MethodGet
	}
	if !isMethod(method) {
		return failResult(fmt.Sprintf("unsupported method %q", method))
	}

	reqURL, err := resolveURL(baseURL, in.Path, in.Query)
	if err != nil {
		return failResult(err.Error())
	}

	req, err := http.NewRequest(method, reqURL, nil)
	if err != nil {
		return failResult(err.Error())
	}
	if headers != nil {
		req.Header = headers.Clone()
	}

	if in.Body != nil && method != http.MethodGet {
		if req.Header.Get("Content-Type") == "" {
			req.Header.Set("Content-Type", "application/json")
		}
		b, err := json.Marshal(in.Body)
		if err != nil {
			return failResult(fmt.Sprintf("marshal body: %v", err))
		}
		req.Body = io.NopCloser(bytes.NewReader(b))
		req.ContentLength = int64(len(b))
	}

	resp, err := client.Do(req)
	if err != nil {
		return failResult(err.Error())
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return failResult(err.Error())
	}

	truncated := len(raw) > limit
	if truncated {
		raw = raw[:limit]
	}

	body := parseBody(raw, truncated)
	return Result{
		OK:        resp.StatusCode >= 200 && resp.StatusCode < 300,
		Status:    resp.StatusCode,
		Body:      body,
		Truncated: truncated,
	}
}

func failResult(msg string) Result {
	return Result{OK: false, Status: 0, Body: json.RawMessage(`null`), Error: msg}
}

func isMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func resolveURL(baseURL, path string, query map[string]any) (string, error) {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.Contains(path, "..") {
		return "", fmt.Errorf("path must be a relative API path starting with /")
	}

	base, err := url.Parse(strings.TrimRight(baseURL, "/") + "/")
	if err != nil {
		return "", fmt.Errorf("invalid base url: %w", err)
	}
	ref, err := url.Parse(path)
	if err != nil {
		return "", fmt.Errorf("invalid path: %w", err)
	}
	full := base.ResolveReference(ref)
	if full.Host != base.Host || full.Scheme != base.Scheme {
		return "", fmt.Errorf("path must stay on the configured host")
	}

	q := full.Query()
	for k, v := range query {
		q.Set(k, fmt.Sprint(v))
	}
	full.RawQuery = q.Encode()
	return full.String(), nil
}

func parseBody(raw []byte, truncated bool) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(`null`)
	}
	if truncated {
		return json.RawMessage(mustMarshal(string(raw)))
	}
	if json.Valid(raw) {
		return json.RawMessage(raw)
	}
	return json.RawMessage(mustMarshal(string(raw)))
}

func mustMarshal(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return []byte(`null`)
	}
	return b
}

// SubstituteToken replaces `{token}` placeholders in path.
func SubstituteToken(path, token string) (string, error) {
	out := strings.ReplaceAll(path, "{token}", token)
	if strings.Contains(out, "{token}") {
		return "", fmt.Errorf("path still contains {token} after substitution")
	}
	return out, nil
}