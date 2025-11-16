// Package sources provides implementations of the config.Source interface for various configuration sources.
package sources

import (
	"fmt"
)

// VaultSource is a configuration source that retrieves secrets from HashiCorp Vault.
// It requires the Vault address, a path to the secrets, and a token for authentication.
type VaultSource struct {
	address string
	path    string
	token   string
}

// Vault creates a new VaultSource.
//
// Parameters:
//   - address: The network address of the Vault server (e.g., "http://127.0.0.1:8200").
//   - path:    The path where the secret is stored in Vault (e.g., "secret/data/myapp").
//   - token:   The Vault token used for authentication.
func Vault(address, path, token string) *VaultSource {
	return &VaultSource{
		address: address,
		path:    path,
		token:   token,
	}
}

// Name returns a descriptive name for the source, including the Vault address and path.
func (s *VaultSource) Name() string {
	return fmt.Sprintf("vault:%s/%s", s.address, s.path)
}

// Priority returns a high priority value for this source, as secrets should override other configurations.
func (s *VaultSource) Priority() int { return 30 } // High priority for secrets

// Load retrieves the secrets from the configured Vault path.
// Note: This is a placeholder implementation. A real implementation would use the Vault API client.
func (s *VaultSource) Load() (map[string]any, error) {
	// Implement Vault integration
	return map[string]any{
		"database.password": "secret-from-vault",
	}, nil
}

// WatchPaths returns nil as this source does not support live watching for changes.
func (s *VaultSource) WatchPaths() []string { return nil }
