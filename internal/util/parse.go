package util

import (
	"fmt"
	"strconv"
	"strings"
)

// StringToBool converts a string to a boolean value.
// It handles common boolean representations such as:
// - "true", "false"
// - "1", "0"
// - "yes", "no"
// - "on", "off"
// The comparison is case-insensitive.
func StringToBool(s string) (bool, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "true", "1", "yes", "on":
		return true, nil
	case "false", "0", "no", "off":
		return false, nil
	}
	// Fallback to strconv.ParseBool for any other cases
	b, err := strconv.ParseBool(s)
	if err != nil {
		return false, fmt.Errorf("invalid boolean value: %q", s)
	}
	return b, nil
}
