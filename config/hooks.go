package config

// OnChange registers a hook to be executed when the configuration changes.
func (c *Config) OnChange(fn func(*Config)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.hooks = append(c.hooks, fn)
}

// triggerHooks executes all registered OnChange hooks.
func (c *Config) triggerHooks() {
	for _, h := range c.hooks {
		go h(c) // Pass config to hooks
	}
}
