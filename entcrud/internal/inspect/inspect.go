// Package inspect extracts names, fields, and import paths from Go types for
// entcrud.
package inspect

import (
	"reflect"
	"strings"
)

// TypeOf returns the type of val without its pointers, or nil if val is nil.
func TypeOf(val any) reflect.Type {
	t := reflect.TypeOf(val)
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

// PackageName returns the name of the package that declares the named type t.
func PackageName(t reflect.Type) string {
	name, _, _ := strings.Cut(t.String(), ".")
	return name
}

// Field is an exported struct field.
type Field struct {
	reflect.StructField
	// Key is the protobuf name from the struct tag, or else the JSON name.
	Key string
}

// Fields returns the exported, non-embedded fields of the struct type t.
func Fields(t reflect.Type) []Field {
	fields := make([]Field, 0, t.NumField())
	for field := range t.Fields() {
		if field.IsExported() && !field.Anonymous {
			fields = append(fields, Field{StructField: field, Key: fieldKey(field)})
		}
	}
	return fields
}

func fieldKey(field reflect.StructField) string {
	for part := range strings.SplitSeq(field.Tag.Get("protobuf"), ",") {
		if name, ok := strings.CutPrefix(part, "name="); ok {
			return name
		}
	}
	name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
	if name == "-" {
		return ""
	}
	return name
}

// Lookup finds the field that goes by one of names: by key, then by Go name,
// then by either one ignoring case and underscores. The last step matches names
// that ent and protoc-gen-go spell differently, such as IPV4 and ip_v4, when
// there is no key to go by.
func Lookup(fields []Field, names ...string) (Field, bool) {
	matchers := []func(f Field, name string) bool{
		func(f Field, name string) bool { return f.Key == name },
		func(f Field, name string) bool { return f.Name == name },
		func(f Field, name string) bool {
			return fold(f.Key) == fold(name) || fold(f.Name) == fold(name)
		},
	}
	for _, match := range matchers {
		for _, name := range names {
			if name == "" {
				continue
			}
			for _, f := range fields {
				if match(f, name) {
					return f, true
				}
			}
		}
	}
	return Field{}, false
}

func fold(name string) string {
	return strings.ToLower(strings.ReplaceAll(name, "_", ""))
}
