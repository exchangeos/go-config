package reflect

import (
	r "reflect"
	"regexp"
	"strings"
)

// derefPtr dereferences a pointer value. If the pointer is nil, it creates a
// new instance of the underlying type and sets the pointer to it.
func derefPtr(v r.Value) r.Value {
	if v.Kind() == r.Ptr {
		if v.IsNil() {
			v.Set(r.New(v.Type().Elem()))
		}
		return v.Elem()
	}
	return v
}

// derefStructPtr repeatedly dereferences a pointer until a non-pointer or a
// non-struct pointer is encountered. If a nil pointer to a struct is found,
// a new struct is allocated.
func derefStructPtr(v r.Value) r.Value {
	for v.Kind() == r.Ptr {
		if v.IsNil() && v.Type().Elem().Kind() == r.Struct {
			v.Set(r.New(v.Type().Elem()))
		}
		v = v.Elem()
	}
	return v
}

// camel is a regular expression that matches transitions from a lowercase letter
// or digit to an uppercase letter, which is used to split camelCase strings.
var camel = regexp.MustCompile(`([a-z0-9])([A-Z])`)

// splitCamel converts a camelCase string to a snake_case string.
// For example, "MyFieldName" becomes "my_field_name".
func splitCamel(s string) string {
	return strings.ToLower(
		camel.ReplaceAllString(s, "${1}_${2}"),
	)
}
