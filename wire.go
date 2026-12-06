package adsefid

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Success bodies are decoded into unexported wire structs whose required
// fields are pointers, so a field the service left out is told apart from a
// zero value. Each wire struct's build method turns it into the public type
// and collects every missing required field into one *TransportError.

// presence collects the required fields a response left out. Scopes created
// with scope share the same list and prefix the names they report.
type presence struct {
	prefix  string
	missing *[]string
}

func newPresence() *presence {
	return &presence{missing: new([]string)}
}

func (p *presence) scope(name string) *presence {
	return &presence{prefix: p.prefix + name, missing: p.missing}
}

func (p *presence) err() error {
	if len(*p.missing) == 0 {
		return nil
	}
	return &TransportError{Message: "the adsefid.com API response is missing required fields: " + strings.Join(*p.missing, ", ")}
}

// need returns *v, or records name as missing and returns the zero value when
// the field was absent or null.
func need[T any](p *presence, name string, v *T) T {
	if v == nil {
		*p.missing = append(*p.missing, p.prefix+name)
		var zero T
		return zero
	}
	return *v
}

// opt returns *v, or the zero value when an optional field was absent or null.
func opt[T any](v *T) T {
	if v == nil {
		var zero T
		return zero
	}
	return *v
}

// needList builds every element of a required list. A null element is built
// from an empty wire struct, so its own required fields are reported missing.
func needList[W, T any](p *presence, name string, items *[]W, build func(*W, *presence) T) []T {
	if items == nil {
		*p.missing = append(*p.missing, p.prefix+name)
		return nil
	}
	built := make([]T, len(*items))
	for i := range *items {
		built[i] = build(&(*items)[i], p.scope(fmt.Sprintf("%s[%d].", name, i)))
	}
	return built
}

// needMap unwraps a required object whose values must all be non-null.
func needMap[V any](p *presence, name string, m *map[string]*V) map[string]V {
	if m == nil {
		*p.missing = append(*p.missing, p.prefix+name)
		return nil
	}
	built := make(map[string]V, len(*m))
	for key, value := range *m {
		built[key] = need(p.scope(name+"."), key, value)
	}
	return built
}

// wireDecimal is a money value on the wire. It keeps the exact decimal text
// like json.Number but, unlike it, rejects a quoted number.
type wireDecimal json.Number

func (d *wireDecimal) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		return errors.New("adsefid: a decimal must be a JSON number, got a string")
	}
	var number json.Number
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}
	*d = wireDecimal(number)
	return nil
}

func (d *wireDecimal) number() *json.Number {
	if d == nil {
		return nil
	}
	number := json.Number(*d)
	return &number
}

// nullableString is a field that must be present but may be null, such as the
// message_id of a cancellation result.
type nullableString struct {
	present bool
	value   *string
}

func (n *nullableString) UnmarshalJSON(data []byte) error {
	n.present = true
	return json.Unmarshal(data, &n.value)
}

func needNullable(p *presence, name string, n nullableString) *string {
	if !n.present {
		*p.missing = append(*p.missing, p.prefix+name)
	}
	return n.value
}

// builder is implemented by a pointer to a wire type W that builds public R.
type builder[W, R any] interface {
	*W
	build() (R, error)
}
