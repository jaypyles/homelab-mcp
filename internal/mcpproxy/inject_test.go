package mcpproxy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jaypyles/homelab-mcp/internal/apigateway"
	"github.com/jaypyles/homelab-mcp/internal/inventory"
)

func TestInjectToolAPIToken(t *testing.T) {
	t.Parallel()
	const tok = "integration-secret"

	got, err := injectToolAPIToken(nil, tok)
	if err != nil {
		t.Fatal(err)
	}
	m, ok := got.(map[string]any)
	if !ok || m["token"] != tok {
		t.Fatalf("nil args: %#v", got)
	}

	got, err = injectToolAPIToken(map[string]any{"media_type": "movie"}, tok)
	if err != nil {
		t.Fatal(err)
	}
	m = got.(map[string]any)
	if m["token"] != tok || m["media_type"] != "movie" {
		t.Fatalf("merge: %#v", got)
	}

	existing, err := injectToolAPIToken(map[string]any{"token": "caller"}, tok)
	if err != nil {
		t.Fatal(err)
	}
	if existing.(map[string]any)["token"] != "caller" {
		t.Fatalf("should not override caller token: %#v", existing)
	}

	pass, err := injectToolAPIToken(map[string]any{"x": 1}, "")
	if err != nil {
		t.Fatal(err)
	}
	if pass.(map[string]any)["token"] != nil {
		t.Fatalf("empty api token: %#v", pass)
	}
}

func TestDiscoverTargetsLoadsToolAPIToken(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "yamtrack_user_token"), "mcp-bearer")
	writeFile(t, filepath.Join(dir, "yamtrack_integration_token"), "yt-api-key")

	file, err := inventory.Load("../inventory/testdata/media.yaml")
	if err != nil {
		t.Fatal(err)
	}
	secrets := apigateway.Secrets{Dir: dir}
	targets := DiscoverTargets([]*inventory.File{file}, []string{"yamtrack"}, secrets)
	if len(targets) != 1 {
		t.Fatalf("targets=%d", len(targets))
	}
	if targets[0].ToolAPIToken != "yt-api-key" {
		t.Fatalf("tool token=%q", targets[0].ToolAPIToken)
	}
	if targets[0].Headers.Get("Authorization") != "Bearer mcp-bearer" {
		t.Fatalf("authorization=%q", targets[0].Headers.Get("Authorization"))
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}