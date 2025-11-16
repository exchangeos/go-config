package config

import "github.com/exchangeos/go-config/internal/reflect"

// Bind binds the configuration to a given struct.
// The `prefix` argument is used to specify which part of the configuration
// should be bound. The `spec` argument is a pointer to the struct
// that the configuration will be bound to.
func (c *Config) Bind(prefix string, spec interface{}) error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return reflect.Bind(prefix, spec, c.data, c.options.NormalizeKey)
}
