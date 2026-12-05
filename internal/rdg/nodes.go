package rdg

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jaypyles/homelab-mcp/internal/apigateway"
	"github.com/jaypyles/homelab-mcp/internal/inventory"
)

// Nodes maps inventory RDG node names to API clients.
type Nodes struct {
	clients   map[string]*Client
	nodeNames []string
}

// NewNodes wires RDG clients from inventory rdg blocks and secrets.
func NewNodes(files []*inventory.File, secrets apigateway.Secrets, timeout, pullTimeout time.Duration) (*Nodes, error) {
	out := &Nodes{clients: map[string]*Client{}}
	var joined error
	for _, file := range files {
		if file == nil || file.RDG == nil {
			continue
		}
		node := strings.TrimSpace(file.Node)
		if node == "" {
			continue
		}
		base := nodeURL(file, secrets)
		if base == "" {
			joined = errorsJoin(joined, fmt.Errorf("node %q: rdg url not configured", node))
			continue
		}
		token := ""
		if auth := strings.TrimSpace(file.RDG.Auth); auth != "" {
			token = secrets.ByName(auth)
			if token == "" {
				token = secrets.Token(auth)
			}
		}
		client, err := NewClient(node, base, token, timeout, pullTimeout)
		if err != nil {
			joined = errorsJoin(joined, err)
			continue
		}
		out.clients[node] = client
		out.nodeNames = append(out.nodeNames, node)
	}
	if len(out.clients) == 0 {
		return nil, joined
	}
	return out, joined
}

func nodeURL(file *inventory.File, secrets apigateway.Secrets) string {
	node := strings.TrimSpace(file.Node)
	envKey := "RDG_" + strings.ToUpper(strings.ReplaceAll(node, "-", "_")) + "_URL"
	if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
		return v
	}
	_ = secrets
	return strings.TrimSpace(file.RDG.URL)
}

// ClientFor returns the RDG client for an inventory node (e.g. media, nginx).
func (n *Nodes) ClientFor(node string) (*Client, error) {
	if n == nil {
		return nil, fmt.Errorf("rdg not configured")
	}
	node = strings.TrimSpace(node)
	if node == "" && len(n.nodeNames) == 1 {
		node = n.nodeNames[0]
	}
	client := n.clients[node]
	if client == nil {
		return nil, fmt.Errorf("unknown or unconfigured rdg node %q (configured: %s)", node, strings.Join(n.nodeNames, ", "))
	}
	return client, nil
}

// NodeNames returns configured RDG inventory nodes.
func (n *Nodes) NodeNames() []string {
	if n == nil {
		return nil
	}
	return append([]string(nil), n.nodeNames...)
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