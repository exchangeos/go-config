package reflect

import (
	"encoding"
	"fmt"
	"reflect"
)

// Decoder is an interface for types that can decode a string value into themselves.
type Decoder interface{ Decode(string) error }

// Setter is an interface for types that can set their value from a string.
// This is an alternative to Decoder for simpler use cases.
type Setter interface{ Set(string) error }

// tryCustomDecode attempts to use custom decoding methods if the target value
// implements any of the following interfaces in order of precedence:
//  1. Decoder
//  2. Setter
//  3. encoding.TextUnmarshaler
// If the value implements one of these, it is used to decode the raw string,
// and the function returns. If not, it returns nil to indicate that
// standard decoding should proceed.
func tryCustomDecode(v reflect.Value, raw any) error {
	s, ok := raw.(string)
	if !ok {
		s = fmt.Sprint(raw)
	}

	if v.CanInterface() {
		if x, ok := v.Interface().(Decoder); ok {
			return x.Decode(s)
		}
		if x, ok := v.Interface().(Setter); ok {
			return x.Set(s)
		}
		if x, ok := v.Interface().(encoding.TextUnmarshaler); ok {
			return x.UnmarshalText([]byte(s))
		}
	}
	if v.CanAddr() {
		p := v.Addr()
		if x, ok := p.Interface().(Decoder); ok {
			return x.Decode(s)
		}
		if x, ok := p.Interface().(Setter); ok {
			return x.Set(s)
		}
		if x, ok := p.Interface().(encoding.TextUnmarshaler); ok {
			return x.UnmarshalText([]byte(s))
		}
	}
	return nil
}
