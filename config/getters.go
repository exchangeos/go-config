package config

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Get returns the value associated with the key.
func (c *Config) Get(key string) any {
	c.mu.RLock()
	defer c.mu.RUnlock()
	key = c.options.NormalizeKey(key)
	return c.data[key]
}

// MustGet returns value or panics if not found
func (c *Config) MustGet(key string) any {
	v := c.Get(key)
	if v == nil {
		panic(fmt.Sprintf("required key %q not found", key))
	}
	return v
}

// GetStringOrDefault returns string or default value
func (c *Config) GetStringOrDefault(key, defaultValue string) string {
	if str, err := c.GetString(key); err == nil {
		return str
	}
	return defaultValue
}

// GetSubConfig returns a scoped config for a prefix
func (c *Config) GetSubConfig(prefix string) *Config {
	sub := New(WithKeyNormalizer(c.options.NormalizeKey))

	c.mu.RLock()
	defer c.mu.RUnlock()

	prefix = c.options.NormalizeKey(prefix) + "."
	subData := make(map[string]any)

	for k, v := range c.data {
		if len(k) > len(prefix) && k[:len(prefix)] == prefix {
			subKey := k[len(prefix):]
			subData[subKey] = v
		}
	}

	sub.data = subData
	return sub
}

// GetString returns the string value associated with the key.
func (c *Config) GetString(key string) (string, error) {
	v := c.Get(key)
	if v == nil {
		return "", fmt.Errorf("key %q not found", key)
	}
	switch s := v.(type) {
	case string:
		return s, nil
	case fmt.Stringer:
		return s.String(), nil
	default:
		return "", fmt.Errorf("key %q is not a string: %T", key, v)
	}
}

// GetInt returns the int value associated with the key.
func (c *Config) GetInt(key string) (int, error) {
	v := c.Get(key)
	if v == nil {
		return 0, fmt.Errorf("key %q not found", key)
	}
	switch x := v.(type) {
	case int:
		return x, nil
	case int8, int16, int32, int64:
		return int(toInt64(x)), nil
	case uint, uint8, uint16, uint32, uint64:
		return int(toUint64(x)), nil
	case float32, float64:
		return int(toFloat64(x)), nil
	case string:
		i, err := strconv.Atoi(x)
		if err != nil {
			return 0, fmt.Errorf("key %q cannot be parsed as int: %w", key, err)
		}
		return i, nil
	default:
		return 0, fmt.Errorf("key %q is not an int: %T", key, v)
	}
}

// GetBool returns the bool value associated with the key.
func (c *Config) GetBool(key string) (bool, error) {
	v := c.Get(key)
	if v == nil {
		return false, fmt.Errorf("key %q not found", key)
	}
	switch b := v.(type) {
	case bool:
		return b, nil
	case string:
		return strconv.ParseBool(b)
	default:
		return false, fmt.Errorf("key %q is not a bool: %T", key, v)
	}
}

// GetDuration returns the duration value associated with the key.
func (c *Config) GetDuration(key string) (time.Duration, error) {
	v := c.Get(key)
	if v == nil {
		return 0, fmt.Errorf("key %q not found", key)
	}

	switch val := v.(type) {
	case string:
		d, err := time.ParseDuration(val)
		if err != nil {
			return 0, fmt.Errorf("invalid duration for key %q: %w", key, err)
		}
		return d, nil
	case int, int64, float64:
		return time.Duration(toInt64(val)) * time.Second, nil
	default:
		return 0, fmt.Errorf("key %q cannot be converted to duration: %T", key, v)
	}
}

// GetValidatedString returns the string value associated with the key after validating it.
func (c *Config) GetValidatedString(key string, validator func(string) error) (string, error) {
	str, err := c.GetString(key)
	if err != nil {
		return "", err
	}
	if validator != nil {
		if err := validator(str); err != nil {
			return "", fmt.Errorf("validation failed for key %q: %w", key, err)
		}
	}
	return str, nil
}

// GetURL returns the URL value associated with the key.
func (c *Config) GetURL(key string) (*url.URL, error) {
	str, err := c.GetString(key)
	if err != nil {
		return nil, err
	}
	return url.Parse(str)
}

// GetStringSlice returns the string slice value associated with the key.
func (c *Config) GetStringSlice(key string) ([]string, error) {
	v := c.Get(key)
	if v == nil {
		return nil, fmt.Errorf("key %q not found", key)
	}

	switch val := v.(type) {
	case []string:
		return val, nil
	case string:
		if val == "" {
			return []string{}, nil
		}
		parts := strings.Split(val, ",")
		for i, part := range parts {
			parts[i] = strings.TrimSpace(part)
		}
		return parts, nil
	case []any:
		result := make([]string, len(val))
		for i, item := range val {
			result[i] = fmt.Sprint(item)
		}
		return result, nil
	default:
		return nil, fmt.Errorf("key %q cannot be converted to string slice: %T", key, v)
	}
}

// GetIntSlice returns the int slice value associated with the key.
func (c *Config) GetIntSlice(key string) ([]int, error) {
	strSlice, err := c.GetStringSlice(key)
	if err != nil {
		return nil, err
	}

	result := make([]int, len(strSlice))
	for i, str := range strSlice {
		val, err := strconv.Atoi(str)
		if err != nil {
			return nil, fmt.Errorf("key %q: invalid integer at index %d: %w", key, i, err)
		}
		result[i] = val
	}
	return result, nil
}

// GetRegexp returns the regexp value associated with the key.
func (c *Config) GetRegexp(key string) (*regexp.Regexp, error) {
	pattern, err := c.GetString(key)
	if err != nil {
		return nil, err
	}
	return regexp.Compile(pattern)
}

// helper conversion functions
func toInt64(v any) int64 {
	switch x := v.(type) {
	case int:
		return int64(x)
	case int8:
		return int64(x)
	case int16:
		return int64(x)
	case int32:
		return int64(x)
	case int64:
		return x
	case float32:
		return int64(x)
	case float64:
		return int64(x)
	default:
		return 0
	}
}

func toUint64(v any) uint64 {
	switch x := v.(type) {
	case uint:
		return uint64(x)
	case uint8:
		return uint64(x)
	case uint16:
		return uint64(x)
	case uint32:
		return uint64(x)
	case uint64:
		return x
	default:
		return 0
	}
}

func toFloat64(v any) float64 {
	switch x := v.(type) {
	case float32:
		return float64(x)
	case float64:
		return x
	default:
		return 0
	}
}
