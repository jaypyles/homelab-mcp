package inventory

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LoadPath loads one YAML file or every *.yaml in a directory (sorted by name).
func LoadPath(path string) ([]*File, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("inventory path %q: %w", path, err)
	}
	if info.IsDir() {
		return loadDir(path)
	}
	file, err := Load(path)
	if err != nil {
		return nil, err
	}
	return []*File{file}, nil
}

func loadDir(dir string) ([]*File, error) {
	matches, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, fmt.Errorf("glob inventory %q: %w", dir, err)
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("inventory dir %q: no *.yaml files", dir)
	}
	sort.Strings(matches)
	files := make([]*File, 0, len(matches))
	seen := make(map[string]struct{})
	for _, match := range matches {
		file, err := Load(match)
		if err != nil {
			return nil, err
		}
		if _, dup := seen[file.Node]; dup {
			return nil, fmt.Errorf("inventory dir %q: duplicate node %q", dir, file.Node)
		}
		seen[file.Node] = struct{}{}
		files = append(files, file)
	}
	return files, nil
}

// NodesLabel joins node names for logging (media, nginx).
func NodesLabel(files []*File) string {
	nodes := make([]string, len(files))
	for i, f := range files {
		nodes[i] = f.Node
	}
	return strings.Join(nodes, ",")
}