// Package sources provides implementations of the config.Source interface for various configuration sources.
package sources

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// FileSource loads configuration from a file.
// It supports JSON and YAML file formats, detected by the file extension.
type FileSource struct {
	path     string
	priority int
}

// File creates a new FileSource with a default priority.
func File(path string) *FileSource {
	return &FileSource{path: path, priority: 0}
}

// FileWithPriority creates a new FileSource with a custom priority.
func FileWithPriority(path string, priority int) *FileSource {
	return &FileSource{path: path, priority: priority}
}

// Name returns a descriptive name for the source, including the file path.
func (s *FileSource) Name() string { return "file:" + s.path }

// Priority returns the priority level of this configuration source.
func (s *FileSource) Priority() int { return s.priority }

// Load reads the configuration file, unmarshals it based on its extension,
// and flattens the nested map into a single-level map.
func (s *FileSource) Load() (map[string]any, error) {
	b, err := os.ReadFile(s.path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var raw map[string]any
	switch ext := strings.ToLower(filepath.Ext(s.path)); ext {
	case ".json":
		if err := json.Unmarshal(b, &raw); err != nil {
			return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
		}
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(b, &raw); err != nil {
			return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported file type: %s", ext)
	}

	flat := make(map[string]any)
	flatten("", raw, flat)
	return flat, nil
}

// WatchPaths returns the path to the configuration file to watch for changes.
func (s *FileSource) WatchPaths() []string { return []string{s.path} }

// flatten recursively traverses a nested map and converts it into a flat
// map with dot-separated keys.
func flatten(prefix string, in map[string]any, out map[string]any) {
	for k, v := range in {
		key := k
		if prefix != "" {
			key = prefix + "." + k
		}

		switch val := v.(type) {
		case map[string]any:
			flatten(key, val, out)
		case []any:
			// Handle array by treating elements individually
			for i, item := range val {
				itemKey := fmt.Sprintf("%s.%d", key, i)
				if m, ok := item.(map[string]any); ok {
					flatten(itemKey, m, out)
				} else {
					out[itemKey] = item
				}
			}
			// Optional: emit a comma-separated string for []string if needed
			var parts []string
			for _, x := range val {
				parts = append(parts, fmt.Sprint(x))
			}
			out[key] = strings.Join(parts, ",")
		default:
			out[key] = val
		}
	}
}
