package mcpproxy

import "encoding/json"

// injectToolAPIToken adds token to proxied tool arguments when the upstream MCP
// expects an API/integration token separate from transport Bearer auth (Yamtrack).
func injectToolAPIToken(args any, apiToken string) (any, error) {
	if apiToken == "" {
		return args, nil
	}
	switch v := args.(type) {
	case nil:
		return map[string]any{"token": apiToken}, nil
	case map[string]any:
		if hasTokenArg(v) {
			return v, nil
		}
		out := make(map[string]any, len(v)+1)
		for k, val := range v {
			out[k] = val
		}
		out["token"] = apiToken
		return out, nil
	default:
		// Arguments occasionally decode as typed structs via json round-trip.
		var m map[string]any
		if err := remarshalArgs(v, &m); err != nil {
			return nil, err
		}
		if m == nil {
			m = map[string]any{}
		}
		if hasTokenArg(m) {
			return m, nil
		}
		m["token"] = apiToken
		return m, nil
	}
}

func hasTokenArg(m map[string]any) bool {
	if _, ok := m["token"]; ok {
		return true
	}
	if _, ok := m["api_token"]; ok {
		return true
	}
	return false
}

func remarshalArgs(v any, out *map[string]any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if string(b) == "null" {
		*out = nil
		return nil
	}
	return json.Unmarshal(b, out)
}