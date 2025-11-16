package config

import "github.com/exchangeos/go-config/internal/reflect"

// UnmarshalConfig populates a struct from the config map.
// The `prefix` argument is used to specify which part of the configuration
// should be unmarshaled. The `spec` argument is a pointer to the struct
// that the configuration will be unmarshaled into.
func (c *Config) UnmarshalConfig(prefix string, spec interface{}) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return reflect.UnmarshalStruct(prefix, spec, c.data)
}
