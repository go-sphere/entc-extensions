package annotation

import (
	"entgo.io/ent/schema"
	"github.com/go-sphere/entc-extensions/entproto/internal/annot"
)

// EnumOption configures the annotation returned by [Enum].
type EnumOption func(*annot.Enum)

// Enum maps each value of an ent enum field to a protobuf enum number. Use it
// together with [Field] on the same field. vals must contain every ent enum
// value and nothing else.
//
// Number 0 is special: if the ent field has a default, the default value must
// map to 0; otherwise no value may use 0, and entproto emits
// <FIELD>_UNSPECIFIED = 0 itself. The generated enum is nested in the message
// and named after the field in PascalCase; value names are <FIELD>_<VALUE> in
// upper snake case, with other characters than letters and digits replaced by
// an underscore, and must be unique. See also [OmitFieldPrefix].
// Violations are reported when the schema is converted, not when Enum is
// called.
func Enum(vals map[string]int32, opts ...EnumOption) schema.Annotation {
	e := &annot.Enum{Options: vals}
	for _, op := range opts {
		op(e)
	}
	return e
}

// OmitFieldPrefix leaves the field name out of the enum value names. Such names
// must be unique among all enums of the message.
func OmitFieldPrefix() EnumOption {
	return func(e *annot.Enum) {
		e.OmitFieldPrefix = true
	}
}
