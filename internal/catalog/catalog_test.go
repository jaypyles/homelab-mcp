package catalog_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/jaypyles/homelab-mcp/internal/catalog"
	"github.com/jaypyles/homelab-mcp/internal/inventory"
)

func TestDescribeAndHealth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	path := filepath.Join("..", "inventory", "testdata", "media.yaml")
	file, err := inventory.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	file.Services["yamtrack"] = func() inventory.Service {
		s := file.Services["yamtrack"]
		s.URLs.Internal = server.URL
		s.Health.Path = "/"
		return s
	}()

	cat := catalog.New([]*inventory.File{file}, 2*time.Second, 2)
	detail, err := cat.DescribeService("media.yamtrack")
	if err != nil {
		t.Fatalf("DescribeService: %v", err)
	}
	if detail.Title != "Yamtrack" {
		t.Fatalf("title = %q", detail.Title)
	}

	results := cat.HealthSummary(context.Background(), "yamtrack", "")
	if len(results) != 1 {
		t.Fatalf("results len = %d", len(results))
	}
	if results[0].Status != "up" {
		t.Fatalf("status = %q", results[0].Status)
	}
}