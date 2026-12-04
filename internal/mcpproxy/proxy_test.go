package mcpproxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jaypyles/homelab-mcp/internal/apigateway"
	"github.com/jaypyles/homelab-mcp/internal/inventory"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestProxyRoundTrip(t *testing.T) {
	upstream := mcp.NewServer(&mcp.Implementation{Name: "yamtrack", Version: "1"}, nil)
	mcp.AddTool(upstream, &mcp.Tool{
		Name:        "yamtrack_ping",
		Description: "ping",
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "pong"}}}, map[string]string{"ok": "true"}, nil
	})

	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return upstream
	}, &mcp.StreamableHTTPOptions{Stateless: true})
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	file, err := inventory.Load("../inventory/testdata/media.yaml")
	if err != nil {
		t.Fatal(err)
	}
	yam := file.Services["yamtrack"]
	yam.Integrations.MCP.URL = srv.URL
	file.Services["yamtrack"] = yam

	reg := &Registry{}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := reg.Connect(ctx, []*inventory.File{file}, []string{"yamtrack"}, apigateway.Secrets{}); err != nil {
		t.Fatalf("connect: %v", err)
	}

	homelab := mcp.NewServer(&mcp.Implementation{Name: "homelab-mcp", Version: "test"}, nil)
	reg.RegisterTools(homelab)

	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	cs, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: srv.URL, DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	_ = cs.Close()

	// Homelab server tool list should include proxied name.
	listHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return homelab }, &mcp.StreamableHTTPOptions{Stateless: true})
	hSrv := httptest.NewServer(listHandler)
	t.Cleanup(hSrv.Close)

	cs2, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: hSrv.URL, DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatalf("homelab connect: %v", err)
	}
	defer cs2.Close()

	tools, err := cs2.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	found := false
	for _, tool := range tools.Tools {
		if tool.Name == "yamtrack_ping" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected yamtrack_ping in %d tools", len(tools.Tools))
	}
}