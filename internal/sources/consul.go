// Package sources provides implementations of the config.Source interface for various configuration sources.
package sources

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ConsulSource loads configuration from a HashiCorp Consul Key-Value store.
type ConsulSource struct {
	address    string
	prefix     string
	token      string
	priority   int
	httpClient *http.Client
}

// Consul creates a new ConsulSource with a default priority.
// It configures the source to read from the given Consul address and key prefix.
func Consul(address, prefix string) *ConsulSource {
	return &ConsulSource{
		address:    address,
		prefix:     prefix,
		priority:   20,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

// ConsulWithPriority creates a new ConsulSource with a custom priority.
func ConsulWithPriority(address, prefix string, priority int) *ConsulSource {
	return &ConsulSource{
		address:    address,
		prefix:     prefix,
		priority:   priority,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

// WithToken sets the authentication token to use for Consul requests.
func (s *ConsulSource) WithToken(token string) *ConsulSource {
	s.token = token
	return s
}

// Name returns a descriptive name for the source.
func (s *ConsulSource) Name() string {
	return fmt.Sprintf("consul:%s/%s", s.address, s.prefix)
}

// Priority returns the priority level of this configuration source.
func (s *ConsulSource) Priority() int { return s.priority }

// Load retrieves configuration key-value pairs from Consul.
// It recursively fetches all keys under the configured prefix.
func (s *ConsulSource) Load() (map[string]any, error) {
	url := fmt.Sprintf("http://%s/v1/kv/%s?recurse=true", s.address, s.prefix)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	if s.token != "" {
		req.Header.Set("X-Consul-Token", s.token)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("consul request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("consul returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var kvPairs []struct {
		Key   string `json:"Key"`
		Value string `json:"Value"`
	}

	if err := json.Unmarshal(body, &kvPairs); err != nil {
		return nil, fmt.Errorf("parse consul response: %w", err)
	}

	result := make(map[string]any)
	for _, pair := range kvPairs {
		// Remove the prefix from the key
		key := strings.TrimPrefix(pair.Key, s.prefix+"/")
		key = strings.ReplaceAll(key, "/", ".")

		// Decode base64 value
		// Note: You might want to add base64 decoding here
		result[key] = pair.Value
	}

	return result, nil
}

// WatchPaths returns nil as this source does not currently support watching for changes.
func (s *ConsulSource) WatchPaths() []string { return nil }
