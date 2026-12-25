package entproto

import (
	"cmp"
	"fmt"
	"slices"

	"entgo.io/ent/entc/gen"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// FieldMap returns the mapping between the protobuf fields of the message for
// schemaName and the ent fields and edges they came from. It returns the same
// errors as [Adapter.GetMessageDescriptor].
func (a *Adapter) FieldMap(schemaName string) (FieldMap, error) {
	msg, err := a.message(schemaName)
	if err != nil {
		return nil, err
	}
	node := a.graph.Nodes[slices.IndexFunc(a.graph.Nodes, func(n *gen.Type) bool { return n.Name == schemaName })]
	pbFields := make(map[string]*protogen.Field, len(msg.Fields))
	for _, f := range msg.Fields {
		pbFields[string(f.Desc.Name())] = f
	}
	// Fields and edges annotated with annotation.Skip have no protobuf field.
	m := make(FieldMap, len(msg.Fields))
	for _, f := range fieldsWithID(node) {
		if pb, ok := pbFields[f.Name]; ok {
			m[f.Name] = &FieldMappingDescriptor{EntField: f, PbField: pb}
		}
	}
	for _, e := range node.Edges {
		if pb, ok := pbFields[e.Name]; ok {
			m[e.Name] = &FieldMappingDescriptor{EntEdge: e, PbField: pb}
		}
	}
	return m, nil
}

// FieldMap maps protobuf field names (equal to the ent field or edge names) to
// their [FieldMappingDescriptor]. Use its methods for sorted, filtered views.
type FieldMap map[string]*FieldMappingDescriptor

// Fields returns the descriptors of all non-edge fields, including the ID,
// sorted by [FieldMappingDescriptor.PbStructField].
func (m FieldMap) Fields() []*FieldMappingDescriptor {
	return m.sorted(func(d *FieldMappingDescriptor) bool { return d.EntField != nil })
}

// Edges returns the descriptors of all edge fields, sorted by
// [FieldMappingDescriptor.PbStructField].
func (m FieldMap) Edges() []*FieldMappingDescriptor {
	return m.sorted(func(d *FieldMappingDescriptor) bool { return d.EntEdge != nil })
}

func (m FieldMap) sorted(keep func(*FieldMappingDescriptor) bool) []*FieldMappingDescriptor {
	var out []*FieldMappingDescriptor
	for _, d := range m {
		if keep(d) {
			out = append(out, d)
		}
	}
	slices.SortFunc(out, func(a, b *FieldMappingDescriptor) int {
		return cmp.Compare(a.PbStructField(), b.PbStructField())
	})
	return out
}

// FieldMappingDescriptor describes how one protobuf field maps to an ent field
// or edge. Exactly one of EntField and EntEdge is set.
type FieldMappingDescriptor struct {
	EntField *gen.Field
	EntEdge  *gen.Edge
	// PbField is the protobuf field with its descriptor and the names
	// protoc-gen-go generates for it.
	PbField *protogen.Field
}

// PbStructField returns the Go struct field name protoc-gen-go generates for
// the protobuf field, for example "created_at" -> "CreatedAt".
func (d *FieldMappingDescriptor) PbStructField() string {
	return d.PbField.GoName
}

// PbGoType returns the type of that struct field, with the name of a message or
// enum type not qualified by its package, for example "*int64" or "[]*User".
func (d *FieldMappingDescriptor) PbGoType() string {
	var name string
	switch kind := d.PbField.Desc.Kind(); kind {
	case protoreflect.BoolKind, protoreflect.StringKind:
		name = kind.String()
	case protoreflect.BytesKind:
		name = "[]byte"
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		name = "int32"
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		name = "int64"
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		name = "uint32"
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		name = "uint64"
	case protoreflect.FloatKind:
		name = "float32"
	case protoreflect.DoubleKind:
		name = "float64"
	case protoreflect.EnumKind:
		name = d.PbField.Enum.GoIdent.GoName
	case protoreflect.MessageKind, protoreflect.GroupKind:
		name = "*" + d.PbField.Message.GoIdent.GoName
	}
	if d.PbField.Desc.IsList() {
		return "[]" + name
	}
	if d.IsProto3OptionalPointer() {
		return "*" + name
	}
	return name
}

// IsEntEnum reports whether the field maps an ent enum field to the nested
// protobuf enum entproto generates for it, as opposed to an external enum
// referenced with annotation.EnumField or annotation.TypeName. Only such fields
// have values numbered by an annotation.Enum.
func (d *FieldMappingDescriptor) IsEntEnum() bool {
	return d.EntField != nil && d.EntField.IsEnum() && d.PbField.Enum != nil &&
		d.PbField.Enum.Desc.Parent() == d.PbField.Desc.Parent()
}

// IsProto3Optional reports whether the protobuf field is a proto3 optional
// field, which entproto emits for nillable ent fields.
func (d *FieldMappingDescriptor) IsProto3Optional() bool {
	return d.PbField.Desc.HasOptionalKeyword()
}

// IsProto3OptionalPointer reports whether protoc-gen-go represents this
// proto3 optional field with a pointer. Optional bytes retain their native
// []byte representation and use nil for absence.
func (d *FieldMappingDescriptor) IsProto3OptionalPointer() bool {
	return d.IsProto3Optional() && d.PbField.Desc.Kind() != protoreflect.BytesKind
}

// PbEnumValueConstName returns the name of the Go constant protoc-gen-go
// generates for the protobuf enum value that corresponds to the ent enum value.
// It fails if value has no such constant or [FieldMappingDescriptor.IsEntEnum]
// is false.
func (d *FieldMappingDescriptor) PbEnumValueConstName(value string) (string, error) {
	if !d.IsEntEnum() {
		return "", fmt.Errorf("entproto: field %q has no enum generated by entproto", d.PbField.Desc.Name())
	}
	ann, err := enumAnnotation(d.EntField)
	if err != nil {
		return "", err
	}
	if number, ok := ann.Options[value]; ok {
		for _, v := range d.PbField.Enum.Values {
			if int32(v.Desc.Number()) == number {
				return v.GoIdent.GoName, nil
			}
		}
	}
	return "", fmt.Errorf("entproto: ent enum value %q of field %q has no protobuf enum value", value, d.EntField.Name)
}
