package rdg

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClientSyncAndRestart(t *testing.T) {
	var auth string
	var restartPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/sync":
			_, _ = w.Write([]byte(`{"changed":true,"applied":true,"node":"media"}`))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/restart"):
			restartPath = r.URL.Path + "?" + r.URL.RawQuery
			_, _ = w.Write([]byte(`{"output":"ok","pull":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/ps":
			_, _ = w.Write([]byte(`{"Name":"homelab-mcp"}`))
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/logs"):
			_, _ = w.Write([]byte("line1\nline2"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient("media", srv.URL, "secret", 5*time.Second, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	v, err := c.Sync(ctx)
	if err != nil {
		t.Fatal(err)
	}
	m, ok := v.(map[string]any)
	if !ok || m["node"] != "media" {
		t.Fatalf("sync: %#v", v)
	}

	text, err := c.Ps(ctx)
	if err != nil || !strings.Contains(text, "homelab-mcp") {
		t.Fatalf("ps: %q err=%v", text, err)
	}

	logs, err := c.Logs(ctx, "yamtrack", 50)
	if err != nil || !strings.Contains(logs, "line1") {
		t.Fatalf("logs: %q err=%v", logs, err)
	}

	_, err = c.Restart(ctx, "homelab-mcp", true)
	if err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer secret" {
		t.Fatalf("auth=%q", auth)
	}
	if !strings.Contains(restartPath, "pull=true") {
		t.Fatalf("restart path=%q", restartPath)
	}
}