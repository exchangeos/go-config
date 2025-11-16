package reflect

import (
	"errors"
	r "reflect"
	"strings"
)

// ErrInvalidSpec indicates that the provided spec is not a pointer to a struct.
var ErrInvalidSpec = errors.New("spec must be a struct pointer")

// FieldInfo holds information about a struct field, including its name,
// configuration key, value, and tags.
type FieldInfo struct {
	Name  string
	Key   string
	Value r.Value
	Tags  r.StructTag
}

// Gather gathers field information from a struct spec. It recursively processes
// nested structs to create a flat list of fields. The `prefix` is used to
// construct the full configuration key for each field.
func Gather(prefix string, spec interface{}) ([]FieldInfo, error) {
	v := r.ValueOf(spec)
	if v.Kind() != r.Ptr {
		return nil, ErrInvalidSpec
	}
	v = v.Elem()
	if v.Kind() != r.Struct {
		return nil, ErrInvalidSpec
	}

	var out []FieldInfo
	t := v.Type()

	for i := 0; i < t.NumField(); i++ {
		ft := t.Field(i)
		fv := v.Field(i)

		if !fv.CanSet() {
			continue
		}

		tag := ft.Tag.Get("env")
		if tag == "-" {
			continue
		}

		key := buildKey(prefix, ft, tag)
		val := derefStructPtr(fv)

		if val.Kind() == r.Struct {
			sub, err := Gather(key, val.Addr().Interface())
			if err != nil {
				return nil, err
			}
			out = append(out, sub...)
			continue
		}

		out = append(out, FieldInfo{
			Name:  ft.Name,
			Key:   key,
			Value: val,
			Tags:  ft.Tag,
		})
	}

	return out, nil
}

// buildKey constructs the configuration key for a field. It uses the `env` tag
// if present, otherwise it converts the field name to snake_case. The provided
// prefix is prepended to the key, and the result is converted to uppercase.
func buildKey(prefix string, f r.StructField, tag string) string {
	key := tag
	if key == "" {
		key = splitCamel(f.Name)
	}
	if prefix != "" {
		return strings.ToUpper(prefix + "." + key)
	}
	return strings.ToUpper(key)
}
