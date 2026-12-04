package inventory_test

import (
	"path/filepath"
	"testing"

	"github.com/jaypyles/homelab-mcp/internal/inventory"
)

func TestLoadPathDirectory(t *testing.T) {
	dir := filepath.Join("testdata")
	files, err := inventory.LoadPath(dir)
	if err != nil {
		t.Fatalf("LoadPath: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("files = %d", len(files))
	}
}