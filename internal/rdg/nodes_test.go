package rdg

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jaypyles/homelab-mcp/internal/apigateway"
	"github.com/jaypyles/homelab-mcp/internal/inventory"
)

func TestNewNodesFromInventory(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "rdg_token"), []byte("bearer"), 0o600); err != nil {
		t.Fatal(err)
	}
	file := &inventory.File{
		Version: 1,
		Node:    "media",
		RDG:     &inventory.RDGIntegration{URL: "http://192.168.50.130:6005", Auth: "rdg_token"},
		Services: map[string]inventory.Service{
			"homelab-mcp": {Title: "Homelab MCP"},
		},
	}
	nodes, err := NewNodes([]*inventory.File{file}, apigateway.Secrets{Dir: dir}, 5*time.Second, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	c, err := nodes.ClientFor("")
	if err != nil {
		t.Fatal(err)
	}
	if c.Token != "bearer" || c.Node != "media" {
		t.Fatalf("client=%+v", c)
	}
	t.Setenv("RDG_MEDIA_URL", "http://override:6005")
	file2 := *file
	nodes2, err := NewNodes([]*inventory.File{&file2}, apigateway.Secrets{Dir: dir}, 5*time.Second, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	c2, _ := nodes2.ClientFor("media")
	if c2.BaseURL != "http://override:6005" {
		t.Fatalf("env override base=%q", c2.BaseURL)
	}
}