package main

import (
	"log"
	"net/http"

	"github.com/jaypyles/homelab-mcp/internal/api"
	"github.com/jaypyles/homelab-mcp/internal/apigateway"
	"github.com/jaypyles/homelab-mcp/internal/catalog"
	"github.com/jaypyles/homelab-mcp/internal/config"
	"github.com/jaypyles/homelab-mcp/internal/inventory"
	"github.com/jaypyles/homelab-mcp/internal/jsonapi"
	"github.com/jaypyles/homelab-mcp/internal/mcpserver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	cfg := config.Load()

	files, err := inventory.LoadPath(cfg.InventoryPath)
	if err != nil {
		log.Fatalf("inventory: %v", err)
	}

	cat := catalog.New(files, cfg.HealthTimeout, cfg.HealthWorkers)
	gw := apigateway.New(
		cat,
		apigateway.Secrets{Dir: cfg.SecretsPath},
		cfg.APIRequestTimeout,
		jsonapi.DefaultResponseLimit,
	)
	mcpServer := mcpserver.New(cat, gw)
	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return mcpServer
	}, &mcp.StreamableHTTPOptions{Stateless: true})

	handler := api.NewRouter(cfg.MCPPath, cfg.MCPToken, mcpHandler)

	log.Printf(
		"homelab-mcp listening on %s (nodes=%s, inventory=%s, mcp=%s)",
		cfg.Addr,
		inventory.NodesLabel(files),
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