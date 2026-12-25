package entproto

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"entgo.io/ent/entc/gen"
	"github.com/go-sphere/entc-extensions/entproto/internal/annot"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

// ErrEnumFieldsNotAnnotated matches, with errors.Is, the error reported when an
// annotation.Enum does not list exactly as many values as the ent enum field
// defines.
var ErrEnumFieldsNotAnnotated = errors.New("entproto: all enum values must be numbered by annotation.Enum")

var (
	snake  = gen.Funcs["snake"].(func(string) string)
	pascal = gen.Funcs["pascal"].(func(string) string)

	nonIdentifier = regexp.MustCompile(`[^a-zA-Z0-9_]+`)
)

// enumDescriptor returns the enum generated for the ent enum field f. If f has a
// default value, that value must have number 0; if not, 0 is the generated
// <FIELD>_UNSPECIFIED value.
func enumDescriptor(f *gen.Field) (*descriptorpb.EnumDescriptorProto, error) {
	ann, err := enumAnnotation(f)
	if err != nil {
		return nil, err
	}
	if len(ann.Options) != len(f.Enums) {
		return nil, fmt.Errorf("%w: field %q has %d values, the annotation lists %d",
			ErrEnumFieldsNotAnnotated, f.Name, len(f.Enums), len(ann.Options))
	}

	enum := &descriptorpb.EnumDescriptorProto{Name: proto.String(pascal(f.Name))}
	add := func(name string, number int32) {
		enum.Value = append(enum.Value, &descriptorpb.EnumValueDescriptorProto{Name: &name, Number: &number})
	}
	prefix := strings.ToUpper(snake(f.Name)) + "_"
	names := make(map[string]bool, len(f.Enums)+1)
	values := make(map[int32]string, len(f.Enums))
	if !f.Default {
		add(prefix+"UNSPECIFIED", 0)
		names[prefix+"UNSPECIFIED"] = true
	}
	for _, opt := range f.Enums {
		number, ok := ann.Options[opt.Value]
		if !ok {
			return nil, fmt.Errorf("entproto: value %q of enum field %q is not numbered by its annotation.Enum",
				opt.Value, f.Name)
		}
		if other, dup := values[number]; dup {
			return nil, fmt.Errorf("entproto: value %q of enum field %q maps to protobuf enum number %d, which is already used by %q",
				opt.Value, f.Name, number, other)
		}
		values[number] = opt.Value
		name := enumValueName(ann, prefix, opt.Value)
		if names[name] {
			return nil, fmt.Errorf("entproto: value %q of enum field %q produces the protobuf enum value name %q, which is already in use",
				opt.Value, f.Name, name)
		}
		names[name] = true
		add(name, number)
	}

	zero, hasZero := values[0]
	switch {
	case !f.Default && hasZero:
		return nil, fmt.Errorf("entproto: enum field %q has no default value but its annotation.Enum numbers %q as 0", f.Name, zero)
	case f.Default && !hasZero:
		return nil, fmt.Errorf("entproto: enum field %q has a default value but its annotation.Enum doesn't number any value 0", f.Name)
	case f.Default && f.DefaultValue() != zero:
		return nil, fmt.Errorf("entproto: default value of enum field %q is %q, but its annotation.Enum numbers %q as 0",
			f.Name, f.DefaultValue(), zero)
	}
	return enum, nil
}

func enumValueName(ann annot.Enum, prefix, value string) string {
	name := strings.ToUpper(snake(strings.ToUpper(nonIdentifier.ReplaceAllString(value, "_"))))
	if ann.OmitFieldPrefix {
		return name
	}
	return prefix + name
}
