package config

import "sort"

// Source interface remains the same but with default implementation
// Source is the interface that all configuration sources must implement.
// It provides a way to load configuration from various sources like files, environment variables, etc.
type Source interface {
	// Load loads the configuration from the source and returns it as a map.
 	Load() (map[string]any, error)
	// Name returns the name of the source.
 	Name() string
	// WatchPaths returns the paths to watch for changes.
 	WatchPaths() []string
	// Priority returns the priority of the source.
 	Priority() int
 }


// BaseSource provides a default implementation for the Source interface.
// It can be embedded in other source implementations to provide default behavior.
type BaseSource struct{}

// SourceWrapper wraps a Source to provide additional functionality.
// It is used for backward compatibility.
type SourceWrapper struct {
	Source
	priority int
}

// AddSource adds a configuration source to the Config object.
// Sources are sorted by priority, with higher priority sources overriding lower priority ones.
func (c *Config) AddSource(src Source) *Config {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.sources = append(c.sources, src)

	// Sort sources by priority (higher priority last to override)
	sort.SliceStable(c.sources, func(i, j int) bool {
		return c.sources[i].Priority() < c.sources[j].Priority()
	})

	return c
}

// AddSourceWithPriority for explicit priority setting
func (c *Config) AddSourceWithPriority(src Source, priority int) *Config {
	// Create a wrapper that implements the priority
	wrappedSrc := &PrioritySource{
		Source:   src,
		priority: priority,
	}
	return c.AddSource(wrappedSrc)
}
