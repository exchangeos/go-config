package reflect

import (
	"fmt"
	"reflect"
	"strings"
)

// Bind binds the provided data map to the given struct spec.
// The spec must be a pointer to a struct. The function recursively
// traverses the struct and assigns values from the data map based on
// `config` tags or snake_cased field names.
func Bind(prefix string, spec interface{}, data map[string]any, norm func(string) string) error {
	v := reflect.ValueOf(spec)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("spec must be pointer to struct")
	}
	return bindRecursive(prefix, v.Elem(), data, norm)
}

// bindRecursive is the core recursive function that traverses the struct fields.
// It handles nested structs, slices, and maps, constructing the full key for each field
// and assigning the corresponding value from the data map.
func bindRecursive(prefix string, structVal reflect.Value, data map[string]any, norm func(string) string) error {
	t := structVal.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fv := structVal.Field(i)
		if !fv.CanSet() {
			continue
		}

		key := field.Tag.Get("config")
		if key == "" {
			key = toSnakeCase(field.Name)
		}
		fullKey := key
		if prefix != "" {
			fullKey = prefix + "." + key
		}
		fullKey = norm(fullKey)

		// --- Handle nested structs ---
		if field.Type.Kind() == reflect.Struct && !isTimeDuration(field.Type) {
			if err := bindRecursive(fullKey, fv, data, norm); err != nil {
				return err
			}
			continue
		}

		// --- Handle slices ---
		if field.Type.Kind() == reflect.Slice {
			// Check if the slice element is a struct
			elemType := field.Type.Elem()
			if elemType.Kind() == reflect.Struct && !isTimeDuration(elemType) {
				if err := bindSlice(fv, fullKey, data, norm); err != nil {
					return err
				}
				continue
			}
		}

		// --- Handle maps ---
		if field.Type.Kind() == reflect.Map && field.Type.Key().Kind() == reflect.String {
			if err := bindMap(fv, fullKey, data, norm); err != nil {
				return err
			}
			continue
		}

		// --- Direct field match ---
		if raw, ok := data[fullKey]; ok {
			if err := Assign(fv, raw); err != nil {
				return fmt.Errorf("field %s (%s): %w", field.Name, fullKey, err)
			}
		}
	}
	return nil
}

// bindSlice handles binding slices, particularly slices of structs.
// For struct slices, it processes flattened keys with numeric indices (e.g., "users.0.id")
// to correctly populate the slice elements. For non-struct slices, it assigns the raw value directly.
func bindSlice(fv reflect.Value, fullKey string, data map[string]any, norm func(string) string) error {
	elemType := fv.Type().Elem()

	// If the slice element is a struct, we need to handle indexed access
	if elemType.Kind() == reflect.Struct {
		sliceMap := make(map[int]bool) // Track which indices we've already processed
		prefix := fullKey + "."

		for k := range data {
			if strings.HasPrefix(k, prefix) {
				// Extract the index from the flattened key
				// e.g., "users.0.id" -> "0.id"
				remainder := strings.TrimPrefix(k, prefix)

				// Split to get the index and the field path
				// e.g., "0.id" -> ["0", "id"]
				parts := strings.SplitN(remainder, ".", 2)
				if len(parts) == 0 {
					continue
				}

				// Parse the index
				indexStr := parts[0]
				var index int
				_, err := fmt.Sscanf(indexStr, "%d", &index)
				if err != nil {
					continue
				}

				// Expand slice if necessary
				if !sliceMap[index] {
					// Ensure slice is large enough
					for fv.Len() <= index {
						fv.Set(reflect.Append(fv, reflect.New(elemType).Elem()))
					}

					// Create a new struct instance for this slice index
					elemVal := fv.Index(index)

					// Recursively bind all fields for this struct
					if err := bindSliceStructValue(elemVal, fullKey+"."+indexStr, data, norm); err != nil {
						return fmt.Errorf("binding slice struct at index %d: %w", index, err)
					}

					sliceMap[index] = true
				}
			}
		}
	} else {
		// For non-struct slices, try to find raw value and use Assign
		if raw, ok := data[fullKey]; ok {
			if err := Assign(fv, raw); err != nil {
				return fmt.Errorf("slice value %s: %w", fullKey, err)
			}
		}
	}

	return nil
}

// bindSliceStructValue recursively binds struct fields within a slice element.
// It iterates over the fields of the provided struct value and assigns the corresponding
// values from the data map.
func bindSliceStructValue(structVal reflect.Value, prefix string, data map[string]any, norm func(string) string) error {
	t := structVal.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fv := structVal.Field(i)
		if !fv.CanSet() {
			continue
		}

		key := field.Tag.Get("config")
		if key == "" {
			key = toSnakeCase(field.Name)
		}
		fullKey := prefix + "." + key
		fullKey = norm(fullKey)

		// Try to find this key in the data
		if raw, ok := data[fullKey]; ok {
			if err := Assign(fv, raw); err != nil {
				return fmt.Errorf("field %s (%s): %w", field.Name, fullKey, err)
			}
		}
	}
	return nil
}

// bindMap binds map fields to the struct. It handles both struct and non-struct
// map values. For struct values, it recursively binds the fields. For non-struct
// values, it performs a direct assignment.
func bindMap(fv reflect.Value, fullKey string, data map[string]any, norm func(string) string) error {
	m := reflect.MakeMap(fv.Type())
	prefix := fullKey + "."
	mapKeyStrs := make(map[string]bool) // Track which map keys we've already processed

	for k, v := range data {
		if strings.HasPrefix(k, prefix) {
			// Extract the map key from the flattened key
			// e.g., "services.payment.enabled" -> "payment.enabled"
			remainder := strings.TrimPrefix(k, prefix)

			// Split to get the map key and the field path
			// e.g., "payment.enabled" -> ["payment", "enabled"]
			parts := strings.SplitN(remainder, ".", 2)
			if len(parts) == 0 {
				continue
			}
			mapKeyStr := parts[0]

			// If the map value type is a struct, we need to handle it recursively
			if fv.Type().Elem().Kind() == reflect.Struct {
				if !mapKeyStrs[mapKeyStr] {
					// Create a new struct instance for this map key
					mapVal := reflect.New(fv.Type().Elem()).Elem()

					// Recursively bind all fields for this struct
					if err := bindMapStructValue(mapVal, fullKey+"."+mapKeyStr, data, norm); err != nil {
						return fmt.Errorf("binding map struct %s: %w", mapKeyStr, err)
					}

					mapKey := reflect.ValueOf(mapKeyStr)
					m.SetMapIndex(mapKey, mapVal)
					mapKeyStrs[mapKeyStr] = true
				}
			} else {
				// For non-struct map values, use direct assignment
				mapKey := reflect.ValueOf(mapKeyStr)
				mapVal := reflect.New(fv.Type().Elem()).Elem()
				if err := Assign(mapVal, v); err != nil {
					return fmt.Errorf("map value %s: %w", k, err)
				}
				m.SetMapIndex(mapKey, mapVal)
			}
		}
	}
	fv.Set(m)
	return nil
}

// bindMapStructValue recursively binds struct fields within a map value.
// It iterates over the fields of the provided struct value and assigns the corresponding
// values from the data map.
func bindMapStructValue(structVal reflect.Value, prefix string, data map[string]any, norm func(string) string) error {
	t := structVal.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fv := structVal.Field(i)
		if !fv.CanSet() {
			continue
		}

		key := field.Tag.Get("config")
		if key == "" {
			key = toSnakeCase(field.Name)
		}
		fullKey := prefix + "." + key
		fullKey = norm(fullKey)

		// Try to find this key in the data
		if raw, ok := data[fullKey]; ok {
			if err := Assign(fv, raw); err != nil {
				return fmt.Errorf("field %s (%s): %w", field.Name, fullKey, err)
			}
		}
	}
	return nil
}

// toSnakeCase converts a string from CamelCase to snake_case.
// For example, "MyFieldName" becomes "my_field_name".
func toSnakeCase(s string) string {
	var out strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				out.WriteByte('_')
			}
			out.WriteRune(r + 32) // convert to lowercase
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

// isTimeDuration checks if a reflect.Type is a time.Duration.
// This is used to prevent the binder from incorrectly treating it as a nested struct.
func isTimeDuration(t reflect.Type) bool {
	return t.PkgPath() == "time" && t.Name() == "Duration"
}
