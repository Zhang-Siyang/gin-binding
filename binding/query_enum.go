package binding

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// ProtoEnum constrains T to protobuf enum concrete types.
type ProtoEnum interface {
	~int32
	protoreflect.Enum
}

// QueryEnum parses protobuf enums from query parameters.
// Supported input forms: numeric value and enum name (case-insensitive).
type QueryEnum[T ProtoEnum] struct {
	v   T
	set bool
	raw string
}

// UnmarshalParam integrates with Gin custom form/query parameter binding.
func (e *QueryEnum[T]) UnmarshalParam(param string) error {
	return e.UnmarshalText([]byte(param))
}

// Enum returns the parsed enum value.
func (e QueryEnum[T]) Enum() T {
	return e.v
}

// Setted reports whether the query parameter was explicitly set.
func (e QueryEnum[T]) Setted() bool {
	return e.set
}

// Raw returns the raw text before normalization.
func (e QueryEnum[T]) Raw() string {
	return e.raw
}

// String returns enum name when known, otherwise decimal number text.
// It returns empty string for unset values.
func (e QueryEnum[T]) String() string {
	if !e.set {
		return ""
	}

	var zero T
	vals := zero.Descriptor().Values()
	if ev := vals.ByNumber(protoreflect.EnumNumber(int32(e.v))); ev != nil {
		return string(ev.Name())
	}

	return strconv.FormatInt(int64(e.v), 10)
}

func (e QueryEnum[T]) MarshalJSON() ([]byte, error) {
	if !e.set {
		return []byte("null"), nil
	}
	return json.Marshal(e.String())
}

func (e QueryEnum[T]) MarshalText() ([]byte, error) {
	return []byte(e.String()), nil
}

func (e *QueryEnum[T]) UnmarshalText(text []byte) error {
	e.raw = string(text)
	s := strings.TrimSpace(e.raw)
	if s == "" {
		e.set = false
		var zero T
		e.v = zero
		return nil
	}

	if n, err := strconv.ParseInt(s, 10, 32); err == nil {
		e.v = T(n)
		e.set = true
		return nil
	}

	var zero T
	vals := zero.Descriptor().Values()
	if ev := vals.ByName(protoreflect.Name(s)); ev != nil {
		e.v = T(ev.Number())
		e.set = true
		return nil
	}

	for i := 0; i < vals.Len(); i++ {
		ev := vals.Get(i)
		if strings.EqualFold(string(ev.Name()), s) {
			e.v = T(ev.Number())
			e.set = true
			return nil
		}
	}

	return fmt.Errorf("invalid enum value: %q", s)
}

// Set manually sets enum value and marks it as set.
func (e *QueryEnum[T]) Set(v T) {
	e.v = v
	e.set = true
	e.raw = "<manual-set>"
}
