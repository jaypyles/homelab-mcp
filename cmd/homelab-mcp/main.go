package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/jaypyles/homelab-mcp/internal/api"
	"github.com/jaypyles/homelab-mcp/internal/apigateway"
	"github.com/jaypyles/homelab-mcp/internal/catalog"
	"github.com/jaypyles/homelab-mcp/internal/config"
	"github.com/jaypyles/homelab-mcp/internal/inventory"
	"github.com/jaypyles/homelab-mcp/internal/jsonapi"
	"github.com/jaypyles/homelab-mcp/internal/mcpserver"
	"github.com/jaypyles/homelab-mcp/internal/mcpproxy"
	"github.com/jaypyles/homelab-mcp/internal/rdg"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const upstreamConnectTimeout = 45 * time.Second

func main() {
	cfg := config.Load()

	files, err := inventory.LoadPath(cfg.InventoryPath)
	if err != nil {
		log.Fatalf("inventory: %v", err)
	}

	cat := catalog.New(files, cfg.HealthTimeout, cfg.HealthWorkers)
	secrets := apigateway.Secrets{Dir: cfg.SecretsPath}
	gw := apigateway.New(
		cat,
		secrets,
		cfg.APIRequestTimeout,
		jsonapi.DefaultResponseLimit,
	)
	proxyReg := &mcpproxy.Registry{}
	if len(cfg.MCPProxyServices) > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), upstreamConnectTimeout)
		if err := proxyReg.Connect(ctx, files, cfg.MCPProxyServices, secrets); err != nil {
			log.Printf("mcp proxy: partial connect failure: %v", err)
		}
		cancel()
	}
	rdgNodes, rdgErr := rdg.NewNodes(files, secrets, cfg.RDGTimeout, cfg.RDGPullTimeout)
	if rdgErr != nil {
		log.Printf("rdg: partial config: %v", rdgErr)
	}
	if rdgNodes != nil {
		log.Printf("rdg: nodes=%v", rdgNodes.NodeNames())
	}
	mcpServer := mcpserver.New(cat, gw, proxyReg, rdgNodes)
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