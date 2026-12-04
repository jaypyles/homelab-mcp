package mcpproxy

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/jaypyles/homelab-mcp/internal/apigateway"
	"github.com/jaypyles/homelab-mcp/internal/inventory"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Registry holds live upstream MCP sessions and registers proxy tools on the homelab server.
type Registry struct {
	mu       sync.Mutex
	sessions []*upstreamSession
}

type upstreamSession struct {
	serviceKey   string
	session      *mcp.ClientSession
	tools        []*mcp.Tool
	toolAPIToken string
}

// Connect discovers upstream MCP servers and connects to each.
func (r *Registry) Connect(ctx context.Context, files []*inventory.File, allowed []string, secrets apigateway.Secrets) error {
	targets := DiscoverTargets(files, allowed, secrets)
	if len(targets) == 0 {
		return nil
	}

	var joined error
	for _, t := range targets {
		sess, tools, err := connectUpstream(ctx, t)
		if err != nil {
			joined = errorsJoin(joined, fmt.Errorf("%s: %w", t.ServiceKey, err))
			log.Printf("mcp proxy: skip %s: %v", t.ServiceKey, err)
			continue
		}
		r.mu.Lock()
		r.sessions = append(r.sessions, &upstreamSession{
			serviceKey:   t.ServiceKey,
			session:      sess,
			tools:        tools,
			toolAPIToken: t.ToolAPIToken,
		})
		r.mu.Unlock()
		log.Printf("mcp proxy: connected %s (%d tools)", t.ServiceKey, len(tools))
	}
	return joined
}

func connectUpstream(ctx context.Context, t Target) (*mcp.ClientSession, []*mcp.Tool, error) {
	client := mcp.NewClient(&mcp.Implementation{Name: "homelab-mcp-proxy", Version: "0.3.0"}, nil)
	transport := &mcp.StreamableClientTransport{
		Endpoint: t.URL,
		HTTPClient: &http.Client{
			Transport: staticHeaderRoundTripper{headers: t.Headers},
			Timeout:   0,
		},
		DisableStandaloneSSE: true,
		MaxRetries:           2,
	}
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return nil, nil, err
	}
	list, err := session.ListTools(ctx, nil)
	if err != nil {
		_ = session.Close()
		return nil, nil, err
	}
	return session, list.Tools, nil
}

// RegisterTools adds proxy handlers for each upstream tool (names unchanged).
func (r *Registry) RegisterTools(server *mcp.Server) {
	r.mu.Lock()
	sessions := append([]*upstreamSession(nil), r.sessions...)
	r.mu.Unlock()

	for _, up := range sessions {
		for _, tool := range up.tools {
			registerOne(server, up.session, tool, up.toolAPIToken)
		}
	}
}

func registerOne(server *mcp.Server, session *mcp.ClientSession, tool *mcp.Tool, toolAPIToken string) {
	if tool == nil {
		return
	}
	toolDef := *tool
	upstreamName := tool.Name

	server.AddTool(&toolDef, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args any
		if len(req.Params.Arguments) > 0 {
			if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
				return nil, fmt.Errorf("arguments: %w", err)
			}
		}
		args, err := injectToolAPIToken(args, toolAPIToken)
		if err != nil {
			return nil, fmt.Errorf("inject api token: %w", err)
		}
		callCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		return session.CallTool(callCtx, &mcp.CallToolParams{
			Name:      upstreamName,
			Arguments: args,
		})
	})
}

func errorsJoin(a, b error) error {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	return fmt.Errorf("%v; %w", a, b)
}