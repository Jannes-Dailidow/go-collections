package collections

import (
	"bytes"
	"encoding"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
)

// [Set] implements [json.Marshaler]
var _ json.Marshaler = (Set[any])(nil)

// [*Set] implements [json.Unmarshaler]
var _ json.Unmarshaler = (*Set[any])(nil)

// [*OrderedSet] implements [json.Marshaler]
var _ json.Marshaler = (*OrderedSet[any])(nil)

// [*OrderedSet] implements [json.Unmarshaler]
var _ json.Unmarshaler = (*OrderedSet[any])(nil)

// [*OrderedMap] implements [json.Marshaler]
var _ json.Marshaler = (*OrderedMap[any, any])(nil)

// [*OrderedMap] implements [json.Unmarshaler]
var _ json.Unmarshaler = (*OrderedMap[any, any])(nil)

// MarshalJSON encodes the set as a JSON array. A set has no order, so neither does
// the array; use an [OrderedSet], or sort first, when the output has to be stable.
func (s Set[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.Slice())
}

// UnmarshalJSON replaces the contents with a JSON array, collapsing duplicates. A
// JSON null leaves the set as it is.
func (s *Set[T]) UnmarshalJSON(data []byte) error {
	if isNull(data) {
		return nil
	}
	var values []T
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	result := make(Set[T], len(values))
	for _, value := range values {
		result[value] = struct{}{}
	}
	*s = result
	return nil
}

// MarshalJSON encodes the set as a JSON array in first-seen order. A nil set encodes
// as null.
func (s *OrderedSet[T]) MarshalJSON() ([]byte, error) {
	if s == nil {
		return []byte("null"), nil
	}
	values := s.order
	if values == nil {
		values = []T{}
	}
	return json.Marshal(values)
}

// UnmarshalJSON replaces the contents with a JSON array, in array order. A repeated
// value keeps its first position, as with [OrderedSet.Add]. A JSON null leaves the set
// as it is.
func (s *OrderedSet[T]) UnmarshalJSON(data []byte) error {
	if isNull(data) {
		return nil
	}
	var values []T
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	result := OrderedSet[T]{index: make(map[T]int, len(values))}
	for _, value := range values {
		result.Add(value)
	}
	*s = result
	return nil
}

// MarshalJSON encodes the map as a JSON object in insertion order, which a plain map
// cannot do. A nil map encodes as null.
//
// Keys follow encoding/json's rules for map keys: a string kind is used as is, then a
// TextMarshaler is asked for its text, then an integer is written in decimal. Any
// other key type is an error.
func (m *OrderedMap[K, V]) MarshalJSON() ([]byte, error) {
	if m == nil {
		return []byte("null"), nil
	}
	var buf bytes.Buffer
	buf.WriteByte('{')
	for n, e := range m.order {
		if n > 0 {
			buf.WriteByte(',')
		}
		name, err := encodeKey(e.Key)
		if err != nil {
			return nil, err
		}
		quoted, err := json.Marshal(name)
		if err != nil {
			return nil, err
		}
		buf.Write(quoted)
		buf.WriteByte(':')
		value, err := json.Marshal(e.Value)
		if err != nil {
			return nil, err
		}
		buf.Write(value)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// UnmarshalJSON replaces the contents with a JSON object, in document order. A
// repeated member keeps its first position and takes the last value, as with
// [OrderedMap.Put]. A JSON null leaves the map as it is.
//
// Keys are read by the rules [OrderedMap.MarshalJSON] writes them with, except that a
// TextUnmarshaler is tried first, as encoding/json does.
func (m *OrderedMap[K, V]) UnmarshalJSON(data []byte) error {
	if isNull(data) {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if tok != json.Delim('{') {
		return fmt.Errorf("collections: cannot unmarshal %v into an OrderedMap", tok)
	}
	result := OrderedMap[K, V]{index: make(map[K]int)}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		key, err := decodeKey[K](tok.(string))
		if err != nil {
			return err
		}
		var value V
		if err := dec.Decode(&value); err != nil {
			return err
		}
		result.Put(key, value)
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	*m = result
	return nil
}

// isNull reports whether data is the JSON literal null, which by encoding/json's
// convention an UnmarshalJSON treats as a no-op.
func isNull(data []byte) bool {
	return string(bytes.TrimSpace(data)) == "null"
}

// encodeKey turns a map key into an object member name, by the rules on
// [OrderedMap.MarshalJSON].
func encodeKey[K any](key K) (string, error) {
	rv := reflect.ValueOf(&key).Elem()
	if rv.Kind() == reflect.String {
		return rv.String(), nil
	}
	if tm, ok := any(key).(encoding.TextMarshaler); ok {
		if rv.Kind() == reflect.Pointer && rv.IsNil() {
			return "", nil
		}
		text, err := tm.MarshalText()
		return string(text), err
	}
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(rv.Uint(), 10), nil
	}
	return "", fmt.Errorf("collections: unsupported OrderedMap key type %s", rv.Type())
}

// decodeKey is the inverse of encodeKey.
func decodeKey[K any](name string) (K, error) {
	var key K
	if tu, ok := any(&key).(encoding.TextUnmarshaler); ok {
		err := tu.UnmarshalText([]byte(name))
		return key, err
	}
	rv := reflect.ValueOf(&key).Elem()
	switch rv.Kind() {
	case reflect.String:
		rv.SetString(name)
		return key, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(name, 10, rv.Type().Bits())
		if err != nil {
			return key, fmt.Errorf("collections: OrderedMap key %q: %w", name, err)
		}
		rv.SetInt(n)
		return key, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		n, err := strconv.ParseUint(name, 10, rv.Type().Bits())
		if err != nil {
			return key, fmt.Errorf("collections: OrderedMap key %q: %w", name, err)
		}
		rv.SetUint(n)
		return key, nil
	}
	return key, fmt.Errorf("collections: unsupported OrderedMap key type %s", rv.Type())
}
