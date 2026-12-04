package inventory_test

import (
	"path/filepath"
	"testing"

	"github.com/jaypyles/homelab-mcp/internal/inventory"
)

func TestLoadNormalizesServices(t *testing.T) {
	path := filepath.Join("testdata", "media.yaml")
	file, err := inventory.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if file.Node != "media" {
		t.Fatalf("node = %q", file.Node)
	}
	svc := file.Services["yamtrack"]
	if svc.ComposeService != "yamtrack" {
		t.Fatalf("compose_service = %q", svc.ComposeService)
	}
	if file.ServiceID("yamtrack") != "media.yamtrack" {
		t.Fatalf("id = %q", file.ServiceID("yamtrack"))
	}
}