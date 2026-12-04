package main

import (
	"log"
	"net/http"

	"github.com/jaypyles/homelab-mcp/internal/api"
	"github.com/jaypyles/homelab-mcp/internal/catalog"
	"github.com/jaypyles/homelab-mcp/internal/config"
	"github.com/jaypyles/homelab-mcp/internal/inventory"
	"github.com/jaypyles/homelab-mcp/internal/mcpserver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	cfg := config.Load()

	inv, err := inventory.Load(cfg.InventoryPath)
	if err != nil {
		log.Fatalf("inventory: %v", err)
	}

	cat := catalog.New(inv, cfg.HealthTimeout, cfg.HealthWorkers)
	mcpServer := mcpserver.New(cat)
	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return mcpServer
	}, &mcp.StreamableHTTPOptions{Stateless: true})

	handler := api.NewRouter(cfg.MCPPath, cfg.MCPToken, mcpHandler)

	log.Printf(
		"homelab-mcp listening on %s (node=%s, inventory=%s, mcp=%s)",
		cfg.Addr,
		inv.Node,
		cfg.InventoryPath,
		cfg.MCPPath,
	)
	if cfg.MCPToken == "" {
		log.Printf("warning: HOMELAB_MCP_TOKEN unset; MCP endpoint is unauthenticated")
	}

	if err := http.ListenAndServe(cfg.Addr, handler); err != nil {
		log.Fatalf("server: %v", err)
	}
}