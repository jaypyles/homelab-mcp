package mcpserver

import (
	"context"
	"fmt"

	"github.com/jaypyles/homelab-mcp/internal/apigateway"
	"github.com/jaypyles/homelab-mcp/internal/catalog"
	"github.com/jaypyles/homelab-mcp/internal/mcpproxy"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// New builds the homelab MCP tool server.
func New(cat *catalog.Catalog, gw *apigateway.Gateway, proxies *mcpproxy.Registry) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "homelab-mcp",
		Version: "0.3.0",
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "homelab_list_services",
		Description: "List homelab services from inventory (optional tag filter, e.g. mcp, arr, media)",
	}, listServicesTool(cat))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "homelab_describe_service",
		Description: "Describe one service by id (media.yamtrack) or key (yamtrack): URLs, health, MCP hints",
	}, describeServiceTool(cat))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "homelab_health_summary",
		Description: "HTTP health probe for inventoried services (optional id or tag filter)",
	}, healthSummaryTool(cat))

	registerAPITools(server, gw)

	if proxies != nil {
		proxies.RegisterTools(server)
	}

	return server
}

type listServicesParams struct {
	Tag string `json:"tag" jsonschema:"Optional tag filter (any match)"`
}

type listServicesOutput struct {
	Node     string                  `json:"node"`
	Services []catalog.ServiceSummary `json:"services"`
}

func listServicesTool(cat *catalog.Catalog) mcp.ToolHandlerFor[listServicesParams, listServicesOutput] {
	return func(_ context.Context, _ *mcp.CallToolRequest, params listServicesParams) (*mcp.CallToolResult, listServicesOutput, error) {
		out := listServicesOutput{
			Node:     cat.Node(),
			Services: cat.ListServices(params.Tag),
		}
		return textResult("%d service(s) on node %s", len(out.Services), out.Node), out, nil
	}
}

type describeServiceParams struct {
	ID string `json:"id" jsonschema:"Service id (media.yamtrack) or key (yamtrack)"`
}

type describeServiceOutput struct {
	Service catalog.ServiceDetail `json:"service"`
}

func describeServiceTool(cat *catalog.Catalog) mcp.ToolHandlerFor[describeServiceParams, describeServiceOutput] {
	return func(_ context.Context, _ *mcp.CallToolRequest, params describeServiceParams) (*mcp.CallToolResult, describeServiceOutput, error) {
		detail, err := cat.DescribeService(params.ID)
		if err != nil {
			return nil, describeServiceOutput{}, err
		}
		return textResult("service %s", detail.ID), describeServiceOutput{Service: detail}, nil
	}
}

type healthSummaryParams struct {
	ID  string `json:"id" jsonschema:"Optional single service id"`
	Tag string `json:"tag" jsonschema:"Optional tag filter when id is empty"`
}

type healthSummaryOutput struct {
	Results []catalog.HealthResult `json:"results"`
}

func healthSummaryTool(cat *catalog.Catalog) mcp.ToolHandlerFor[healthSummaryParams, healthSummaryOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, params healthSummaryParams) (*mcp.CallToolResult, healthSummaryOutput, error) {
		results := cat.HealthSummary(ctx, params.ID, params.Tag)
		out := healthSummaryOutput{Results: results}
		return textResult("%d health result(s)", len(results)), out, nil
	}
}

func textResult(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf(format, args...)},
		},
	}
}