package config

import (
	"time"
)

// Options holds configuration for the Config object.
type Options struct {
	NormalizeKey       func(string) string
	Defaults           map[string]any
	IgnoreSourceErrors bool
	WatchDebounce      time.Duration
	EnvPrefix          string
	RequiredKeys       []string
}

// Option is a function that configures the Options.
type Option func(*Options)

// defaultOptions returns the default options.
func defaultOptions() Options {
	return Options{
		NormalizeKey:       func(s string) string { return s },
		Defaults:           make(map[string]any),
		IgnoreSourceErrors: false,
		WatchDebounce:      100 * time.Millisecond,
	}
}

// WithKeyNormalizer sets the key normalizer function.
func WithKeyNormalizer(f func(string) string) Option {
	return func(o *Options) { o.NormalizeKey = f }
}

// WithDefaults sets the default values.
func WithDefaults(defaults map[string]any) Option {
	return func(o *Options) { o.Defaults = defaults }
}

// WithIgnoreSourceErrors sets whether to ignore source errors.
func WithIgnoreSourceErrors(ignore bool) Option {
	return func(o *Options) { o.IgnoreSourceErrors = ignore }
}

// WithWatchDebounce sets the watch debounce duration.
func WithWatchDebounce(duration time.Duration) Option {
	return func(o *Options) { o.WatchDebounce = duration }
}

// WithEnvPrefix sets the environment variable prefix.
func WithEnvPrefix(prefix string) Option {
	return func(o *Options) { o.EnvPrefix = prefix }
}

// WithRequiredKeys sets the required keys.
func WithRequiredKeys(keys []string) Option {
	return func(o *Options) { o.RequiredKeys = keys }
}

// WithPriority wraps a source with a specific priority.
func WithPriority(source Source, priority int) Source {
	return &struct {
		Source
		priority int
	}{
		Source:   source,
		priority: priority,
	}
}
