package mcpserver

import (
	"context"

	"github.com/jaypyles/homelab-mcp/internal/rdg"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type rdgNodeParams struct {
	Node string `json:"node" jsonschema:"RDG inventory node (media, nginx). Default when only one node is configured."`
}

type rdgOutput struct {
	OK    bool   `json:"ok"`
	Node  string `json:"node,omitempty"`
	Data  any    `json:"data,omitempty"`
	Text  string `json:"text,omitempty"`
	Error string `json:"error,omitempty"`
}

func registerRDGTools(server *mcp.Server, nodes *rdg.Nodes) {
	if nodes == nil || len(nodes.NodeNames()) == 0 {
		return
	}
	names := nodes.NodeNames()
	hint := "Targets Remote Docker Gateway (rdg): compose git sync, ps, logs, restart/pull on node(s) " + joinNodes(names) + "."

	mcp.AddTool(server, &mcp.Tool{
		Name:        "homelab_rdg_sync",
		Description: hint + " POST /sync — fetch compose repo and apply changed stacks.",
	}, rdgSyncTool(nodes))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "homelab_rdg_ps",
		Description: hint + " GET /ps — docker compose ps JSON for this node.",
	}, rdgPsTool(nodes))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "homelab_rdg_logs",
		Description: hint + " GET /services/{service}/logs. Service = compose stack file stem or compose service name.",
	}, rdgLogsTool(nodes))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "homelab_rdg_restart",
		Description: hint + " POST /restart or /services/{service}/restart. Set pull=true to pull images and recreate (:latest republish).",
	}, rdgRestartTool(nodes))
}

type rdgLogsParams struct {
	Node    string `json:"node" jsonschema:"RDG node (media, nginx)."`
	Service string `json:"service" jsonschema:"Stack filename stem or compose service name (e.g. homelab-mcp, yamtrack, nginx)."`
	Tail    int    `json:"tail,omitempty" jsonschema:"Log lines (default 100)."`
}

type rdgRestartParams struct {
	Node    string `json:"node" jsonschema:"RDG node (media, nginx)."`
	Service string `json:"service,omitempty" jsonschema:"Optional stack/service name; omit to restart every stack on the node."`
	Pull    bool   `json:"pull,omitempty" jsonschema:"Pull images and recreate (rdg restart --pull)."`
}

func rdgSyncTool(nodes *rdg.Nodes) mcp.ToolHandlerFor[rdgNodeParams, rdgOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, params rdgNodeParams) (*mcp.CallToolResult, rdgOutput, error) {
		return runRDG(ctx, nodes, params.Node, func(c *rdg.Client) (any, string, error) {
			data, err := c.Sync(ctx)
			return data, "", err
		})
	}
}

func rdgPsTool(nodes *rdg.Nodes) mcp.ToolHandlerFor[rdgNodeParams, rdgOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, params rdgNodeParams) (*mcp.CallToolResult, rdgOutput, error) {
		return runRDG(ctx, nodes, params.Node, func(c *rdg.Client) (any, string, error) {
			text, err := c.Ps(ctx)
			return nil, text, err
		})
	}
}

func rdgLogsTool(nodes *rdg.Nodes) mcp.ToolHandlerFor[rdgLogsParams, rdgOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, params rdgLogsParams) (*mcp.CallToolResult, rdgOutput, error) {
		return runRDG(ctx, nodes, params.Node, func(c *rdg.Client) (any, string, error) {
			text, err := c.Logs(ctx, params.Service, params.Tail)
			return nil, text, err
		})
	}
}

func rdgRestartTool(nodes *rdg.Nodes) mcp.ToolHandlerFor[rdgRestartParams, rdgOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, params rdgRestartParams) (*mcp.CallToolResult, rdgOutput, error) {
		return runRDG(ctx, nodes, params.Node, func(c *rdg.Client) (any, string, error) {
			data, err := c.Restart(ctx, params.Service, params.Pull)
			return data, "", err
		})
	}
}

type rdgCall func(*rdg.Client) (data any, text string, err error)

func runRDG(ctx context.Context, nodes *rdg.Nodes, node string, fn rdgCall) (*mcp.CallToolResult, rdgOutput, error) {
	client, err := nodes.ClientFor(node)
	if err != nil {
		return nil, rdgOutput{OK: false, Error: err.Error()}, err
	}
	data, text, err := fn(client)
	out := rdgOutput{OK: err == nil, Node: client.Node, Data: data, Text: text}
	if err != nil {
		out.Error = err.Error()
		return nil, out, err
	}
	return nil, out, nil
}

func joinNodes(names []string) string {
	if len(names) == 0 {
		return ""
	}
	if len(names) == 1 {
		return names[0]
	}
	out := names[0]
	for _, n := range names[1:] {
		out += ", " + n
	}
	return out
}