package entproto

import (
	"fmt"
	"math"
	"path"
	"strings"

	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto/internal/annot"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

const (
	// DefaultProtoPackageName is the protobuf package used when an
	// annotation.Message sets no annotation.PackageName.
	DefaultProtoPackageName = annot.DefaultPackage
	// IDFieldNumber is the protobuf field number reserved for the ID field.
	IDFieldNumber = 1

	maxFieldNumber           = 1<<29 - 1
	reservedFieldNumberStart = 19000
	reservedFieldNumberEnd   = 19999
)

// convertedMessage is the message of one schema before linking.
type convertedMessage struct {
	schema string
	desc   *descriptorpb.DescriptorProto
	// comment and fieldComments, parallel to desc.Field, hold the comments of the
	// ent schema.
	comment       string
	fieldComments []string
	// refs lists the fields and edges that use a type of a generated schema.
	refs []schemaRef
	// externals lists the types from .proto files that entproto does not own.
	externals []externalRef
}

type schemaRef struct {
	member string
	schema string
}

type externalRef struct {
	annot.ExternalType
	enum bool
}

func (a *Adapter) convertSchema(node *gen.Type) (*convertedMessage, error) {
	comment, err := schemaComment(node)
	if err != nil {
		return nil, err
	}
	msg := &convertedMessage{schema: node.Name, desc: &descriptorpb.DescriptorProto{Name: &node.Name}, comment: comment}
	// Nested enum values share the message's scope, so values of different
	// enum fields may collide when OmitFieldPrefix drops the field prefix.
	enumValueFields := make(map[string]string)
	for _, f := range fieldsWithID(node) {
		if isSkipped(f.Annotations) {
			continue
		}
		ann, ok, err := fieldAnnotation(node, f)
		if err != nil {
			return nil, err
		}
		if !ok {
			if f != node.ID || f.UserDefined {
				return nil, fmt.Errorf("entproto: field %q has neither an annotation.Field nor an annotation.Skip", f.Name)
			}
			ann.Number = IDFieldNumber
		}
		fd, err := a.convertField(msg, node, f, ann)
		if err != nil {
			return nil, err
		}
		if f.Nillable && fd.GetLabel() != descriptorpb.FieldDescriptorProto_LABEL_REPEATED &&
			fd.GetType() != descriptorpb.FieldDescriptorProto_TYPE_MESSAGE {
			fd.Proto3Optional = new(true)
			fd.OneofIndex = new(int32(len(msg.desc.OneofDecl))) //nolint:gosec // bounded by the number of message fields.
			msg.desc.OneofDecl = append(msg.desc.OneofDecl, &descriptorpb.OneofDescriptorProto{Name: new("_" + f.Name)})
		}
		msg.desc.Field = append(msg.desc.Field, fd)
		msg.fieldComments = append(msg.fieldComments, f.Comment())

		if f.Type.Type != field.TypeEnum || ann.Type != 0 {
			continue
		}
		enum, err := enumDescriptor(f)
		if err != nil {
			return nil, err
		}
		for _, v := range enum.Value {
			if other, dup := enumValueFields[v.GetName()]; dup {
				return nil, fmt.Errorf("entproto: enum value %s of field %q collides with a value of field %q in message %q;"+
					" remove annotation.OmitFieldPrefix from one of them", v.GetName(), f.Name, other, node.Name)
			}
			enumValueFields[v.GetName()] = f.Name
		}
		msg.desc.EnumType = append(msg.desc.EnumType, enum)
	}

	for _, e := range node.Edges {
		if isSkipped(e.Annotations) {
			continue
		}
		fd, err := a.convertEdge(node, e)
		if err != nil {
			return nil, err
		}
		msg.refs = append(msg.refs, schemaRef{member: e.Name, schema: e.Type.Name})
		msg.desc.Field = append(msg.desc.Field, fd)
		msg.fieldComments = append(msg.fieldComments, e.Comment())
	}

	seen := make(map[int32]bool)
	for _, fd := range msg.desc.Field {
		if seen[fd.GetNumber()] {
			return nil, &DuplicateFieldNumberError{Message: node.Name, Number: fd.GetNumber()}
		}
		seen[fd.GetNumber()] = true
	}
	return msg, nil
}

// convertField returns the protobuf field for f and records in msg the types it
// refers to.
func (a *Adapter) convertField(msg *convertedMessage, node *gen.Type, f *gen.Field, ann annot.Field) (*descriptorpb.FieldDescriptorProto, error) {
	number, err := checkFieldNumber(node.Name, "field", f.Name, ann.Number, f == node.ID)
	if err != nil {
		return nil, err
	}
	fd := &descriptorpb.FieldDescriptorProto{Name: &f.Name, Number: &number}
	switch ann.Type {
	case 0:
		return fd, setDerivedType(fd, "."+a.packages[node.Name]+"."+node.Name, f)
	case descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, descriptorpb.FieldDescriptorProto_TYPE_ENUM:
		typeName := strings.TrimPrefix(ann.TypeName, ".")
		isEnum := ann.Type == descriptorpb.FieldDescriptorProto_TYPE_ENUM
		if typeName == "" {
			return nil, fmt.Errorf("entproto: field %q uses annotation.Type(%s) without annotation.TypeName", f.Name, ann.Type)
		}
		if ann.External != nil {
			if err := a.checkExternalFile(f, ann.External.ProtoFile); err != nil {
				return nil, err
			}
			msg.externals = append(msg.externals, externalRef{ExternalType: *ann.External, enum: isEnum})
		} else {
			schema := a.schemaOfType(typeName, isEnum)
			if schema == "" {
				return nil, fmt.Errorf("entproto: field %q references unknown protobuf type %q; use the full name of a generated"+
					" schema (such as %q), or annotation.MessageField or annotation.EnumField for external types",
					f.Name, typeName, a.packages[node.Name]+"."+node.Name)
			}
			msg.refs = append(msg.refs, schemaRef{member: f.Name, schema: schema})
		}
		fd.TypeName = new("." + typeName)
	}
	fd.Type = &ann.Type
	if isJSONSlice(f) {
		fd.Label = descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum()
	}
	return fd, nil
}

// setDerivedType sets the type of fd, a field of messageName, from the ent type
// of f.
func setDerivedType(fd *descriptorpb.FieldDescriptorProto, messageName string, f *gen.Field) error {
	if f.Type.Type == field.TypeEnum {
		fd.Type = descriptorpb.FieldDescriptorProto_TYPE_ENUM.Enum()
		fd.TypeName = new(messageName + "." + pascal(f.Name))
		return nil
	}
	if elem, ok := repeatedJSONTypes[f.Type.Ident]; ok && f.Type.Type == field.TypeJSON {
		fd.Type = &elem
		fd.Label = descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum()
		return nil
	}
	typ, ok := scalarTypes[f.Type.Type]
	if !ok {
		return fmt.Errorf("entproto: field %q has unsupported type %s (%s); set annotation.Type or annotation.MessageField, or annotate it with annotation.Skip",
			f.Name, f.Type.ConstName(), f.Type)
	}
	fd.Type = &typ
	return nil
}

// schemaOfType returns the generated schema that defines the protobuf type
// typeName: the message itself or, for an enum, the message it is nested in. It
// returns "" if there is none.
func (a *Adapter) schemaOfType(typeName string, isEnum bool) string {
	if isEnum {
		typeName = typeName[:max(strings.LastIndex(typeName, "."), 0)]
	}
	i := strings.LastIndex(typeName, ".")
	if i < 0 || a.packages[typeName[i+1:]] != typeName[:i] {
		return ""
	}
	return typeName[i+1:]
}

// checkExternalFile rejects an external type from a file that entproto writes:
// the two would overwrite each other.
func (a *Adapter) checkExternalFile(f *gen.Field, protoFile string) error {
	for _, pkg := range a.packages {
		if path.Clean(protoFile) == protoFileName(pkg) {
			return fmt.Errorf("entproto: field %q references external proto file %q, which collides with generated proto file for package %q",
				f.Name, protoFile, pkg)
		}
	}
	return nil
}

func (a *Adapter) convertEdge(node *gen.Type, e *gen.Edge) (*descriptorpb.FieldDescriptorProto, error) {
	ann, ok, err := edgeAnnotation(node, e)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("entproto: edge %q has neither an annotation.Field nor an annotation.Skip", e.Name)
	}
	number, err := checkFieldNumber(node.Name, "edge", e.Name, ann.Number, false)
	if err != nil {
		return nil, err
	}
	pkg, ok := a.packages[e.Type.Name]
	if !ok {
		return nil, fmt.Errorf("entproto: edge %q references schema %q, which is not generated; annotate the edge with annotation.Skip",
			e.Name, e.Type.Name)
	}
	fd := &descriptorpb.FieldDescriptorProto{
		Name:     &e.Name,
		Number:   &number,
		Type:     descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum(),
		TypeName: proto.String("." + pkg + "." + e.Type.Name),
	}
	if !e.Unique {
		fd.Label = descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum()
	}
	return fd, nil
}

// isJSONSlice reports whether f is a JSON field holding a Go slice, which maps
// to a repeated protobuf field. []byte is a scalar bytes value instead.
func isJSONSlice(f *gen.Field) bool {
	return f.Type.Type == field.TypeJSON && strings.HasPrefix(f.Type.Ident, "[]") && f.Type.Ident != "[]byte"
}

// checkFieldNumber validates n as the protobuf number of the field or edge
// (kind) named member in schema and returns it as an int32.
func checkFieldNumber(schema, kind, member string, n int, isID bool) (int32, error) {
	if int64(n) > math.MaxInt32 || int64(n) < math.MinInt32 {
		return 0, &FieldNumberOverflowError{Schema: schema, Field: member, Number: n}
	}
	switch {
	case n == IDFieldNumber && !isID:
		return 0, fmt.Errorf("entproto: %s %q has number 1 which is reserved for id", kind, member)
	case n < 1 || n > maxFieldNumber:
		return 0, fmt.Errorf("entproto: %s %q of schema %q has number %d, outside the protobuf range 1-%d",
			kind, member, schema, n, maxFieldNumber)
	case n >= reservedFieldNumberStart && n <= reservedFieldNumberEnd:
		return 0, fmt.Errorf("entproto: %s %q of schema %q has number %d, inside the range %d-%d reserved by protobuf",
			kind, member, schema, n, reservedFieldNumberStart, reservedFieldNumberEnd)
	}
	return int32(n), nil
}

// fieldsWithID returns t's ID field, when it has a single-field ID, followed by
// its other fields. Views and edge schemas with a composite ID have no ID
// field.
func fieldsWithID(t *gen.Type) []*gen.Field {
	out := make([]*gen.Field, 0, len(t.Fields)+1)
	if t.ID != nil {
		out = append(out, t.ID)
	}
	return append(out, t.Fields...)
}
