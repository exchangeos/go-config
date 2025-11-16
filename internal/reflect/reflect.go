package reflect

import (
	"fmt"
	"reflect"
)

// UnmarshalStruct populates a struct from a map of data. It iterates over the
// fields of the provided struct spec and assigns values from the data map.
// The keys in the data map are derived from the `config` tag of each field,
// or the field name itself if the tag is not present. A prefix can be provided
// to scope the keys.
func UnmarshalStruct(prefix string, spec interface{}, data map[string]any) error {
	rv := reflect.ValueOf(spec)
	if rv.Kind() != reflect.Ptr || rv.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("spec must be pointer to struct")
	}
	rv = rv.Elem()
	rt := rv.Type()

	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		fv := rv.Field(i)

		if !fv.CanSet() {
			continue
		}

		key := field.Tag.Get("config")
		if key == "" {
			key = field.Name
		}
		if prefix != "" {
			key = prefix + "_" + key
		}

		val, ok := data[key]
		if !ok {
			continue
		}

		v := reflect.ValueOf(val)
		if v.Type().AssignableTo(fv.Type()) {
			fv.Set(v)
		} else if v.Kind() == reflect.String && fv.Kind() == reflect.String {
			fv.SetString(val.(string))
		}
	}
	return nil
}
