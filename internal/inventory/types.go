package inventory

// File is the on-disk inventory format (compose repo inventory/<node>.yaml).
type File struct {
	Version  int                `yaml:"version"`
	Node     string             `yaml:"node"`
	RDG      *RDGIntegration    `yaml:"rdg,omitempty"`
	Services map[string]Service `yaml:"services"`
}

// RDGIntegration points homelab-mcp at a Remote Docker Gateway for this node.
type RDGIntegration struct {
	URL  string `yaml:"url"`
	Auth string `yaml:"auth"`
}

// Service describes one compose-managed workload for agents and health checks.
type Service struct {
	Title          string       `yaml:"title"`
	Stack          string       `yaml:"stack"`
	ComposeService string       `yaml:"compose_service"`
	Container      string       `yaml:"container"`
	URLs           URLs         `yaml:"urls"`
	Health         Health       `yaml:"health"`
	Integrations   Integrations `yaml:"integrations"`
	Tags           []string     `yaml:"tags"`
	AgentHints     string       `yaml:"agent_hints"`
}

// URLs lists human-facing and in-cluster base URLs (no trailing path).
type URLs struct {
	Public   string `yaml:"public"`
	Internal string `yaml:"internal"`
}

// Health configures optional HTTP probes.
type Health struct {
	Path string `yaml:"path"`
	Use  string `yaml:"use"`
}

// Integrations points agents at MCP or REST (secret names only).
type Integrations struct {
	MCP *MCPIntegration `yaml:"mcp"`
	API *APIIntegration `yaml:"api"`
}

// MCPIntegration documents an MCP HTTP endpoint.
type MCPIntegration struct {
	URL  string `yaml:"url"`
	Auth string `yaml:"auth"`
}

// APIIntegration documents REST integration metadata.
type APIIntegration struct {
	Base   string `yaml:"base"`
	Auth   string `yaml:"auth"`
	Secret string `yaml:"secret"`
}