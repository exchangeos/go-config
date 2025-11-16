package config

import (
	"fmt"
	"regexp"
)

// ValidationError represents a configuration validation error.
type ValidationError struct {
	Key     string
	Value   any
	Message string
}

// Error returns the error message for a ValidationError.
func (e ValidationError) Error() string {
	return fmt.Sprintf("validation error for key %q: %s", e.Key, e.Message)
}

// Validator is the interface that all configuration validators must implement.
type Validator interface {
	Validate() error
}

// validate runs all registered validators.
func (c *Config) validate(data map[string]any) error {
	for _, validator := range c.validators {
		if err := validator(c, data); err != nil {
			return err
		}
	}
	return nil
}

// AddValidator registers a configuration validator.
func (c *Config) AddValidator(validator func(*Config, map[string]any) error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.validators = append(c.validators, validator)
}

// Keys returns all configuration keys.
func (c *Config) Keys() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	keys := make([]string, 0, len(c.data))
	for k := range c.data {
		keys = append(keys, k)
	}
	return keys
}

// Stats returns configuration statistics.
func (c *Config) Stats() map[string]any {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return map[string]any{
		"sources":    len(c.sources),
		"keys":       len(c.data),
		"last_load":  c.lastLoad,
		"load_count": c.loadCount,
	}
}

// ValidateRequired returns a validator that checks if a key is present.
func ValidateRequired(key string) func(*Config, map[string]any) error {
	return func(c *Config, data map[string]any) error {
		nk := c.options.NormalizeKey(key)
		if data[nk] == nil {
			return ValidationError{Key: key, Message: "required key is missing"}
		}
		return nil
	}
}

// ValidatePattern returns a validator that checks if a key's value matches a regex pattern.
func ValidatePattern(key string, pattern string) func(*Config, map[string]any) error {
	return func(c *Config, data map[string]any) error {
		nk := c.options.NormalizeKey(key)
		val, exists := data[nk]
		if !exists {
			return ValidationError{Key: key, Message: "key not found"}
		}
		value, ok := val.(string)
		if !ok {
			return ValidationError{Key: key, Value: val, Message: "value is not a string"}
		}
		matched, _ := regexp.MatchString(pattern, value)
		if !matched {
			return ValidationError{Key: key, Value: value, Message: fmt.Sprintf("does not match pattern %s", pattern)}
		}
		return nil
	}
}
