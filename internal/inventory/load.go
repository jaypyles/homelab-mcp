package inventory

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Load parses a node inventory file from disk.
func Load(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read inventory %q: %w", path, err)
	}
	var file File
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parse inventory %q: %w", path, err)
	}
	if file.Version == 0 {
		return nil, fmt.Errorf("inventory %q: version is required", path)
	}
	if strings.TrimSpace(file.Node) == "" {
		return nil, fmt.Errorf("inventory %q: node is required", path)
	}
	if len(file.Services) == 0 {
		return nil, fmt.Errorf("inventory %q: services is empty", path)
	}
	normalize(&file)
	return &file, nil
}

func normalize(file *File) {
	for key, svc := range file.Services {
		if svc.ComposeService == "" {
			svc.ComposeService = key
		}
		if svc.Container == "" {
			svc.Container = svc.ComposeService
		}
		if svc.Health.Use == "" && svc.Health.Path != "" {
			svc.Health.Use = "internal"
		}
		file.Services[key] = svc
	}
}

// ServiceID returns the canonical id media.yamtrack.
func (f *File) ServiceID(serviceKey string) string {
	return f.Node + "." + serviceKey
}