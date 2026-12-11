package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jaypyles/homelab-mcp/internal/apigateway"
	"github.com/jaypyles/homelab-mcp/internal/catalog"
	"github.com/jaypyles/homelab-mcp/internal/inventory"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestToolResultsExposeResponseData(t *testing.T) {
	bodies := map[string]string{
		"object": `{"version":"1"}`,
		"array":  `[{"title":"show"}]`,
		"string": `plain text`,
		"null":   `null`,
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v2/auth/login" {
			_, _ = w.Write([]byte("Ok."))
			return
		}
		parts := strings.Split(r.URL.Path, "/")
		_, _ = w.Write([]byte(bodies[parts[len(parts)-1]]))
	}))
	defer upstream.Close()
	for _, key := range []string{"SONARR_API_KEY", "RADARR_API_KEY", "PROWLARR_API_KEY", "JELLYFIN_API_KEY", "YAMTRACK_TOKEN"} {
		t.Setenv(key, "test-token")
	}
	t.Setenv("QB_USERNAME", "test-user")
	t.Setenv("QB_PASSWORD", "test-password")

	services := make(map[string]inventory.Service)
	for _, key := range []string{"sonarr", "radarr", "prowlarr", "jellyfin", "qbittorrent", "yamtrack"} {
		services[key] = inventory.Service{
			Title: key, URLs: inventory.URLs{Internal: upstream.URL, Public: upstream.URL},
			Health: inventory.Health{Path: "/object"},
		}
	}
	cat := catalog.New([]*inventory.File{{Node: "media", Services: services}}, time.Second, 2)
	gateway := apigateway.New(cat, apigateway.Secrets{}, time.Second, 12000)
	server := New(cat, gateway, nil, nil)
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	ctx := context.Background()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer serverSession.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	for _, tool := range []string{
		"homelab_sonarr_api_request", "homelab_radarr_api_request", "homelab_prowlarr_api_request",
		"homelab_jellyfin_api_request", "homelab_qb_api_request", "homelab_yamtrack_api_request",
	} {
		for _, kind := range []string{"object", "array", "string", "null"} {
			t.Run(tool+"/"+kind, func(t *testing.T) {
				path := "/" + kind
				if tool == "homelab_qb_api_request" {
					path = "/api/v2/" + kind
				}
				args := map[string]any{"path": path}
				if tool != "homelab_qb_api_request" {
					args["method"] = "GET"
				}
				result, err := session.CallTool(ctx, &mcp.CallToolParams{
					Name: tool, Arguments: args,
				})
				if err != nil || result.IsError {
					t.Fatalf("call: result=%+v err=%v", result, err)
				}
				var output struct {
					Result struct {
						OK   bool `json:"ok"`
						Body any  `json:"body"`
					} `json:"result"`
				}
				text := result.Content[0].(*mcp.TextContent).Text
				if err := json.Unmarshal([]byte(text), &output); err != nil {
					t.Fatalf("invalid result text %q: %v", text, err)
				}
				var want any
				if err := json.Unmarshal([]byte(bodies[kind]), &want); err != nil {
					want = bodies[kind]
				}
				if !output.Result.OK || !reflect.DeepEqual(output.Result.Body, want) {
					t.Fatalf("got %+v, want body %#v", output.Result, want)
				}
			})
		}
	}

	for _, tc := range []struct {
		name string
		args map[string]any
		want string
	}{
		{"homelab_list_services", map[string]any{"tag": ""}, `"public_url"`},
		{"homelab_describe_service", map[string]any{"id": "sonarr"}, `"urls"`},
		{"homelab_health_summary", map[string]any{"id": "sonarr", "tag": ""}, `"http_code"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: tc.args})
			if err != nil || result.IsError {
				t.Fatalf("call: result=%+v err=%v", result, err)
			}
			text := result.Content[0].(*mcp.TextContent).Text
			if !strings.Contains(text, tc.want) {
				t.Fatalf("response %q does not contain %q", text, tc.want)
			}
		})
	}
}
