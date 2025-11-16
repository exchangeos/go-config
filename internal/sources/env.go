// Package sources provides implementations of the config.Source interface for various configuration sources.
package sources

import (
	"os"
	"strings"
)

// EnvSource loads configuration from environment variables.
// It can be configured to only load variables with a specific prefix.
type EnvSource struct {
	prefix   string
	priority int
}

// Env creates a new EnvSource with a default priority.
// It will load all environment variables if the prefix is empty,
// or only those starting with the given prefix.
func Env(prefix string) *EnvSource {
	return &EnvSource{prefix: prefix, priority: 0}
}

// EnvWithPriority creates a new EnvSource with a custom priority.
func EnvWithPriority(prefix string, priority int) *EnvSource {
	return &EnvSource{prefix: prefix, priority: priority}
}

// Name returns the name of the source, which is "env".
func (s *EnvSource) Name() string {
	return "env"
}

// Priority returns the priority level of this configuration source.
func (s *EnvSource) Priority() int { return s.priority }

// Load reads environment variables and returns them as a map.
// If a prefix is configured, it only loads variables with that prefix
// and removes the prefix from the key.
func (s *EnvSource) Load() (map[string]any, error) {
	out := make(map[string]any)
	for _, kv := range os.Environ() {
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key, value := parts[0], parts[1]
		if s.prefix == "" || strings.HasPrefix(key, s.prefix) {
			// Remove prefix if present
			if s.prefix != "" {
				key = strings.TrimPrefix(key, s.prefix)
			}
			out[key] = value
		}
	}
	return out, nil
}

// WatchPaths returns nil as this source does not support watching for changes.
func (s *EnvSource) WatchPaths() []string {
	return nil
}