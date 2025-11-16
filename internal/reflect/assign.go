package reflect

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Assign assigns the value of `raw` to the target reflect.Value.
// It handles various types, including primitives, slices, and maps,
// and attempts to decode custom types if a decoder is registered.
func Assign(target reflect.Value, raw any) error {
	if err := tryCustomDecode(target, raw); err != nil {
		return err
	}

	// Dereference pointer if necessary
	target = derefPtr(target)
	if !target.CanSet() {
		return nil
	}

	switch target.Kind() {
	case reflect.String:
		target.SetString(fmt.Sprint(raw))
	case reflect.Bool:
		b, err := strconv.ParseBool(fmt.Sprint(raw))
		if err != nil {
			return fmt.Errorf("invalid boolean value: %w", err)
		}
		target.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if target.Type() == reflect.TypeOf(time.Duration(0)) {
			d, err := time.ParseDuration(fmt.Sprint(raw))
			if err != nil {
				return fmt.Errorf("invalid duration: %w", err)
			}
			target.SetInt(int64(d))
			return nil
		}
		i, err := strconv.ParseInt(fmt.Sprint(raw), 0, target.Type().Bits())
		if err != nil {
			return fmt.Errorf("invalid int value: %w", err)
		}
		target.SetInt(i)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u, err := strconv.ParseUint(fmt.Sprint(raw), 0, target.Type().Bits())
		if err != nil {
			return fmt.Errorf("invalid uint value: %w", err)
		}
		target.SetUint(u)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(fmt.Sprint(raw), target.Type().Bits())
		if err != nil {
			return fmt.Errorf("invalid float value: %w", err)
		}
		target.SetFloat(f)
	case reflect.Slice:
		return assignSlice(target, raw)
	case reflect.Map:
		return assignMap(target, raw)
	default:
		return fmt.Errorf("unsupported target kind: %v", target.Kind())
	}
	return nil
}

// assignMap assigns a map value from a raw `any` type to a `reflect.Value`.
// The raw value can be a comma-separated string of key-value pairs (e.g., "k1:v1,k2:v2")
// or a `map[string]any`. If the raw value is an empty string, an empty map is assigned.
func assignMap(v reflect.Value, raw any) error {
	// Handle if raw is a map, no need to process strings.
	switch raw := raw.(type) {
	case string:
		if raw == "" {
			v.Set(reflect.MakeMap(v.Type())) // ✅ v is reflect.Value
			return nil
		}
		out := reflect.MakeMap(v.Type())
		pairs := strings.Split(raw, ",")
		for _, pair := range pairs {
			kv := strings.SplitN(pair, ":", 2)
			if len(kv) != 2 {
				continue
			}
			k := reflect.New(v.Type().Key()).Elem()
			val := reflect.New(v.Type().Elem()).Elem()
			if err := Assign(k, strings.TrimSpace(kv[0])); err != nil {
				return err
			}
			if err := Assign(val, strings.TrimSpace(kv[1])); err != nil {
				return err
			}
			out.SetMapIndex(k, val)
		}
		v.Set(out)

	case map[string]any:
		// If raw is already a map, we process it directly
		out := reflect.MakeMap(v.Type())
		for _, key := range v.MapKeys() {
			kVal := reflect.New(v.Type().Key()).Elem()
			val := reflect.New(v.Type().Elem()).Elem()

			// Assign the key and value correctly
			if err := Assign(kVal, key.Interface()); err != nil {
				return fmt.Errorf("error assigning map key: %w", err)
			}
			if err := Assign(val, v.MapIndex(key).Interface()); err != nil {
				return fmt.Errorf("error assigning map value: %w", err)
			}

			// Set map key-value pair
			out.SetMapIndex(kVal, val)
		}
		v.Set(out)

	default:
		return fmt.Errorf("expected string or map for map assignment, but got %T", raw)
	}

	return nil
}

// assignSlice assigns a slice value from a raw `any` type to a `reflect.Value`.
// The raw value can be a comma-separated string (e.g., "v1,v2,v3") or a `[]any`.
// If the raw value is an empty string, an empty slice is assigned.
func assignSlice(v reflect.Value, raw any) error {
	// If raw is a string, split into slice
	switch raw := raw.(type) {
	case string:
		if raw == "" {
			v.Set(reflect.MakeSlice(v.Type(), 0, 0))
			return nil
		}
		parts := strings.Split(raw, ",")
		slice := reflect.MakeSlice(v.Type(), len(parts), len(parts))
		for i, p := range parts {
			if err := Assign(slice.Index(i), strings.TrimSpace(p)); err != nil {
				return err
			}
		}
		v.Set(slice)

	case []any:
		// Handle if raw is a slice of any type.
		slice := reflect.MakeSlice(v.Type(), len(raw), len(raw))
		for i, item := range raw {
			if err := Assign(slice.Index(i), item); err != nil {
				return err
			}
		}
		v.Set(slice)

	default:
		return fmt.Errorf("expected string or slice for slice assignment, but got %T", raw)
	}

	return nil
}
