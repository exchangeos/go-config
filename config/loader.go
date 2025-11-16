package config

import (
	"fmt"
	"time"
)

// Load loads the configuration from all registered sources.
// It merges the sources in priority order, applies defaults, and validates the result.
func (c *Config) Load() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	merged := make(map[string]any)

	// Load sources in priority order (lowest to highest)
	for _, src := range c.sources {
		m, err := src.Load()
		if err != nil {
			if c.options.IgnoreSourceErrors {
				fmt.Printf("warning: failed to load source %s: %v\n", src.Name(), err)
				continue
			}
			return fmt.Errorf("load from %s: %w", src.Name(), err)
		}

		// Merge with existing data (higher priority overrides)
		for k, v := range m {
			nk := c.options.NormalizeKey(k)
			merged[nk] = v
		}
	}

	// Apply defaults for missing keys
	if c.options.Defaults != nil {
		for k, v := range c.options.Defaults {
			nk := c.options.NormalizeKey(k)
			if _, exists := merged[nk]; !exists {
				merged[nk] = v
			}
		}
	}

	// Validate before applying
	if err := c.validate(merged); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	c.data = merged
	c.lastLoad = time.Now()
	c.loadCount++

	return nil
}
