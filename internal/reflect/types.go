package reflect

import (
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"time"
)

// customHandlers is a map that stores custom type handlers. The key is the
// `reflect.Type` of the custom type, and the value is a function that can
// assign a raw value to a `reflect.Value` of that type.
var customHandlers = map[reflect.Type]func(reflect.Value, any) error{}

// RegisterCustomType registers a new custom type handler. This allows the
// application to extend the configuration system with support for its own
// custom types.
func RegisterCustomType(typ reflect.Type, handler func(reflect.Value, any) error) {
	customHandlers[typ] = handler
}

// init registers the default custom type handlers for common types like
// `url.URL`, `regexp.Regexp`, and `time.Time`.
func init() {
	// Register common custom types
	RegisterCustomType(reflect.TypeOf((*url.URL)(nil)).Elem(), assignURL)
	RegisterCustomType(reflect.TypeOf((*regexp.Regexp)(nil)).Elem(), assignRegexp)
	RegisterCustomType(reflect.TypeOf(time.Time{}), assignTime)
}

// assignURL is the handler for assigning `url.URL` values. It parses the raw
// string value into a `url.URL` and sets the target value.
func assignURL(target reflect.Value, raw any) error {
	str := fmt.Sprint(raw)
	u, err := url.Parse(str)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	target.Set(reflect.ValueOf(*u))
	return nil
}

// assignRegexp is the handler for assigning `regexp.Regexp` values. It compiles
// the raw string value into a `regexp.Regexp` and sets the target value.
func assignRegexp(target reflect.Value, raw any) error {
	pattern := fmt.Sprint(raw)
	re, err := regexp.Compile(pattern)
	if err != nil {
		return fmt.Errorf("invalid regex pattern: %w", err)
	}
	target.Set(reflect.ValueOf(*re))
	return nil
}

// assignTime is the handler for assigning `time.Time` values. It attempts to
// parse the raw string value using a variety of common time formats.
func assignTime(target reflect.Value, raw any) error {
	str := fmt.Sprint(raw)

	// Try common time formats
	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02",
		"2006-01-02 15:04:05",
		time.RFC1123,
	}

	var lastErr error
	for _, format := range formats {
		t, err := time.Parse(format, str)
		if err == nil {
			target.Set(reflect.ValueOf(t))
			return nil
		}
		lastErr = err
	}

	return fmt.Errorf("cannot parse time %q: %w", str, lastErr)
}
