// Package util provides utility functions for the config library.
package util

import "strings"

// UpperSnake converts a string to UPPER_SNAKE_CASE.
func UpperSnake(s string) string {
	return strings.ToUpper(toSnakeCase(s))
}

// LowerSnake converts a string to lower_snake_case.
func LowerSnake(s string) string {
	return strings.ToLower(toSnakeCase(s))
}

// KebabCase converts a string to kebab-case.
func KebabCase(s string) string {
	snake := toSnakeCase(s)
	return strings.ReplaceAll(snake, "_", "-")
}

// toSnakeCase converts a string to snake_case.
// This is an internal helper function.
func toSnakeCase(s string) string {
	var out strings.Builder
	out.Grow(len(s) + 5) // Pre-allocate for efficiency

	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				out.WriteByte('_')
			}
			out.WriteRune(r + 32)
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}
