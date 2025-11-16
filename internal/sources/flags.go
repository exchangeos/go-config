// Package sources provides implementations of the config.Source interface for various configuration sources.
package sources

import "flag"

// FlagSource loads configuration from command-line flags.
// It uses a standard `flag.FlagSet` to define and parse the flags.
type FlagSource struct {
	*flag.FlagSet
	priority int
}

// Flags creates a new FlagSource with a default priority.
func Flags(fs *flag.FlagSet) *FlagSource {
	return &FlagSource{fs, 0}
}

// FlagsWithPriority creates a new FlagSource with a custom priority.
func FlagsWithPriority(fs *flag.FlagSet, priority int) *FlagSource {
	return &FlagSource{fs, priority}
}

// Name returns the name of the source, which is "flags".
func (s *FlagSource) Name() string { return "flags" }

// Priority returns the priority level of this configuration source.
func (s *FlagSource) Priority() int { return s.priority }

// Load reads the parsed flags from the FlagSet and returns them as a map.
func (s *FlagSource) Load() (map[string]any, error) {
	out := make(map[string]any)
	s.VisitAll(func(f *flag.Flag) {
		out[f.Name] = f.Value.String()
	})
	return out, nil
}

// WatchPaths returns nil as this source does not support watching for changes.
func (s *FlagSource) WatchPaths() []string { return nil }
