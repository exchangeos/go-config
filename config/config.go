package config

import (
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Config is the main configuration object.
// It holds the configuration data, sources, watchers, and other options.
type Config struct {
	mu          sync.RWMutex
	sources     []Source
	data        map[string]any
	watchers    []*fsnotify.Watcher
	hooks       []func(*Config)
	validators  []func(*Config, map[string]any) error
	options     Options
	done        chan struct{}
	lastLoad    time.Time
	loadCount   int
	watchEvents chan fsnotify.Event
}

// New creates a new Config object with the given options.
func New(opts ...Option) *Config {
	cfg := &Config{
		data:        make(map[string]any),
		options:     defaultOptions(),
		done:        make(chan struct{}),
		validators:  make([]func(*Config, map[string]any) error, 0),
		watchEvents: make(chan fsnotify.Event, 100), // Buffered channel
	}
	for _, o := range opts {
		o(&cfg.options)
	}
	return cfg
}
