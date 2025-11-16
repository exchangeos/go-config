package config

import (
	"fmt"

	"github.com/fsnotify/fsnotify"
)

// Watch starts monitoring the file system for changes in the source's watch paths.
func (c *Config) Watch() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, src := range c.sources {
		paths := src.WatchPaths()
		if len(paths) == 0 {
			continue
		}

		w, err := fsnotify.NewWatcher()
		if err != nil {
			return err
		}
		c.watchers = append(c.watchers, w)

		for _, p := range paths {
			if err := w.Add(p); err != nil {
				return fmt.Errorf("watch %s: %w", p, err)
			}
		}

		go c.watchLoop(w)
	}
	return nil
}

// watchLoop listens for file system events and triggers reload when changes are detected.
func (c *Config) watchLoop(w *fsnotify.Watcher) {
	defer w.Close()

	for {
		select {
		case ev := <-w.Events:
			if ev.Op&(fsnotify.Write|fsnotify.Create) > 0 {
				if err := c.Load(); err != nil {
					fmt.Printf("reload error: %v\n", err)
				} else {
					c.triggerHooks()
				}
			}
		case err := <-w.Errors:
			fmt.Printf("watch error: %v\n", err)
		case <-c.done:
			return // Stop the loop gracefully when the done channel is closed
		}
	}
}

// Close stops all watchers and terminates the watch loops.
func (c *Config) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Close watchers and signal goroutines to stop
	close(c.done)

	// Ensure that all watchers are closed
	for _, w := range c.watchers {
		_ = w.Close()
	}
	c.watchers = nil
	return nil
}
