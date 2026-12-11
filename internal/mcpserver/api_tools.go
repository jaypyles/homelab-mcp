package mcpserver

import (
	"context"

	"github.com/jaypyles/homelab-mcp/internal/apigateway"
	"github.com/jaypyles/homelab-mcp/internal/jsonapi"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type apiRequestParams struct {
	Method string         `json:"method" jsonschema:"HTTP method (GET, POST, PUT, PATCH, DELETE). Default GET."`
	Path   string         `json:"path" jsonschema:"API path starting with /, without the host."`
	Query  map[string]any `json:"query,omitempty" jsonschema:"Query parameters."`
	Body   any            `json:"body,omitempty" jsonschema:"JSON body for non-GET requests."`
}

type apiRequestOutput struct {
	Result apiResult `json:"result"`
}

// Body is arbitrary JSON. json.RawMessage would be inferred as a byte-array
// schema, even though its JSON encoding may be any JSON value.
type apiResult struct {
	OK        bool   `json:"ok"`
	Status    int    `json:"status"`
	Body      any    `json:"body"`
	Truncated bool   `json:"truncated"`
	Error     string `json:"error,omitempty"`
}

func apiOutput(res jsonapi.Result) apiRequestOutput {
	return apiRequestOutput{Result: apiResult{
		OK: res.OK, Status: res.Status, Body: res.Body,
		Truncated: res.Truncated, Error: res.Error,
	}}
}

type qbRequestParams struct {
	Path   string         `json:"path" jsonschema:"API path such as /torrents/info (under /api/v2)."`
	Params map[string]any `json:"params,omitempty" jsonschema:"Query parameters."`
}

func registerAPITools(server *mcp.Server, gw *apigateway.Gateway) {
	if gw == nil {
		return
	}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "homelab_sonarr_api_request",
		Description: "Call the Sonarr API (/api/v3/...). Auth from inventory + secrets. Do not include API key.",
	}, sonarrTool(gw))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "homelab_radarr_api_request",
		Description: "Call the Radarr API (/api/v3/...). Auth from inventory + secrets. Do not include API key.",
	}, radarrTool(gw))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "homelab_prowlarr_api_request",
		Description: "Call the Prowlarr API (/api/v1/...). Auth from inventory + secrets. Do not include API key.",
	}, prowlarrTool(gw))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "homelab_jellyfin_api_request",
		Description: "Call the Jellyfin API. X-Emby-Token auth is added. Paths start with /.",
	}, jellyfinTool(gw))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "homelab_qb_api_request",
		Description: "Call the qBittorrent WebUI API (/api/v2/...). Session login is handled for you.",
	}, qbTool(gw))

	mcp.AddTool(server, &mcp.Tool{
		Name: "homelab_yamtrack_api_request",
		Description: "Call the Yamtrack REST API. Use {token} in the path where the integration token belongs " +
			"(e.g. /api/v1/media/movie/{token}/). Prefer yamtrack MCP tools when available.",
	}, yamtrackTool(gw))
}

func sonarrTool(gw *apigateway.Gateway) mcp.ToolHandlerFor[apiRequestParams, apiRequestOutput] {
	return apiTool(gw, func(g *apigateway.Gateway, in jsonapi.RequestInput) jsonapi.Result {
		return g.Sonarr(in)
	})
}

func radarrTool(gw *apigateway.Gateway) mcp.ToolHandlerFor[apiRequestParams, apiRequestOutput] {
	return apiTool(gw, func(g *apigateway.Gateway, in jsonapi.RequestInput) jsonapi.Result {
		return g.Radarr(in)
	})
}

func prowlarrTool(gw *apigateway.Gateway) mcp.ToolHandlerFor[apiRequestParams, apiRequestOutput] {
	return apiTool(gw, func(g *apigateway.Gateway, in jsonapi.RequestInput) jsonapi.Result {
		return g.Prowlarr(in)
	})
}

func jellyfinTool(gw *apigateway.Gateway) mcp.ToolHandlerFor[apiRequestParams, apiRequestOutput] {
	return apiTool(gw, func(g *apigateway.Gateway, in jsonapi.RequestInput) jsonapi.Result {
		return g.Jellyfin(in)
	})
}

func yamtrackTool(gw *apigateway.Gateway) mcp.ToolHandlerFor[apiRequestParams, apiRequestOutput] {
	return apiTool(gw, func(g *apigateway.Gateway, in jsonapi.RequestInput) jsonapi.Result {
		return g.Yamtrack(in)
	})
}

func qbTool(gw *apigateway.Gateway) mcp.ToolHandlerFor[qbRequestParams, apiRequestOutput] {
	return func(_ context.Context, _ *mcp.CallToolRequest, params qbRequestParams) (*mcp.CallToolResult, apiRequestOutput, error) {
		return nil, apiOutput(gw.QB(params.Path, params.Params)), nil
	}
}

func apiTool(
	gw *apigateway.Gateway,
	call func(*apigateway.Gateway, jsonapi.RequestInput) jsonapi.Result,
) mcp.ToolHandlerFor[apiRequestParams, apiRequestOutput] {
	return func(_ context.Context, _ *mcp.CallToolRequest, params apiRequestParams) (*mcp.CallToolResult, apiRequestOutput, error) {
		in := jsonapi.RequestInput{
			Method: params.Method,
			Path:   params.Path,
			Query:  params.Query,
			Body:   params.Body,
		}
		return nil, apiOutput(call(gw, in)), nil
	}
}
