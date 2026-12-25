package annotation

import (
	"entgo.io/ent/schema"
	"github.com/go-sphere/entc-extensions/entproto/internal/annot"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// FieldOption configures the annotation returned by [Field].
type FieldOption func(*annot.Field)

// Field annotates an ent field or edge with its protobuf field number num.
// Numbers must be unique within the message and lie in the protobuf range
// 1-536870911 outside 19000-19999; number 1 is reserved for the ID field and
// is rejected on other fields and edges. The default ent ID gets number 1
// implicitly; an id field declared in the schema's Fields needs Field(1) (or
// entproto.WithAutoFill).
//
// Without options, the protobuf type follows the ent type: bool, string, and
// numeric types map to the matching scalar (int, int64 -> int64; int8-int32 ->
// int32; uint8-uint32 -> uint32; uint, uint64 -> uint64; float32 -> float;
// float64 -> double), time.Time -> int64, UUID -> string, bytes -> bytes, enum -> a
// nested enum configured by [Enum], and JSON []bool, []string, []int32, []int64,
// []uint32, []uint64, []float32, or []float64 -> the matching repeated scalar. Other JSON and Other
// fields fail unless [Type], [MessageField] or [EnumField] supplies the type;
// with one of those, a JSON field whose Go type is a slice (other than
// []byte) becomes a repeated field of the given type. Nillable
// fields that are neither repeated nor messages become proto3 optional fields.
// An edge becomes a message reference to the target schema, repeated unless
// the edge is unique.
func Field(num int, options ...FieldOption) schema.Annotation {
	f := annot.Field{Number: num}
	for _, apply := range options {
		apply(&f)
	}
	return f
}

// Type overrides the protobuf type that [Field] would derive from the ent type.
// TYPE_ENUM and TYPE_MESSAGE also require [TypeName]. The override only
// affects the .proto output; the ent field's Go type must still be compatible
// with the Go type protoc-gen-go generates. Example:
//
//	field.Uint8("custom_pb").
//		Annotations(
//			annotation.Field(2,
//				annotation.Type(descriptorpb.FieldDescriptorProto_TYPE_UINT64),
//			),
//		)
func Type(typ descriptorpb.FieldDescriptorProto_Type) FieldOption {
	return func(p *annot.Field) {
		p.Type = typ
	}
}

// TypeName sets the fully-qualified protobuf type name (for example
// "google.protobuf.Timestamp"; a leading dot is optional) used with [Type]
// TYPE_ENUM or TYPE_MESSAGE. TypeName has no effect without [Type].
//
// The name must be the full name of a generated schema message (such as
// "entpb.User") or of an enum nested in one (such as "entpb.User.Status"). Any
// other name is reported as an error; use [MessageField] and [EnumField] for
// types that entproto does not generate.
func TypeName(n string) FieldOption {
	return func(p *annot.Field) {
		p.TypeName = n
	}
}

// MessageField annotates an ent field that should be emitted as a protobuf
// message reference to an externally-defined type. It reads the full type name
// and the .proto file to import from the supplied generated Go message. A JSON
// field whose Go type is a slice becomes a repeated field. MessageField panics
// if msg is nil, has no file descriptor, or is declared in a .proto file without
// a package statement.
//
// Typical usage on a JSON-backed column:
//
//	field.JSON("user", &sharedv1.User{}).
//		Annotations(annotation.MessageField(3, &sharedv1.User{}))
//
// The generator will emit `import "shared/v1/user.proto";` and reference the
// field as `shared.v1.User user = 3;`.
func MessageField(num int, msg proto.Message) schema.Annotation {
	fullName, external := annot.DescribeMessage("MessageField", msg)
	return externalTypeField(num, descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, fullName, external)
}

// EnumField is the enum counterpart of [MessageField]: it annotates an ent
// field that should be emitted as a reference to an externally-defined
// protobuf enum, given any value of the enum's generated Go type. Use it on an
// integer field whose GoType is that enum, so ent and protobuf share one Go
// type:
//
//	field.Int32("status").
//		GoType(sharedv1.Status(0)).
//		Annotations(annotation.EnumField(4, sharedv1.Status(0)))
//
// The generator will emit `import "shared/v1/status.proto";` and reference
// the field as `shared.v1.Status status = 4;`. EnumField panics under the same
// conditions as MessageField, and if the enum is closed (declared in a proto2
// file), because proto3 messages cannot use closed enums.
func EnumField(num int, enum protoreflect.Enum) schema.Annotation {
	fullName, external := annot.DescribeEnum("EnumField", enum)
	return externalTypeField(num, descriptorpb.FieldDescriptorProto_TYPE_ENUM, fullName, external)
}

func externalTypeField(num int, typ descriptorpb.FieldDescriptorProto_Type, fullName string, external *annot.ExternalType) annot.Field {
	return annot.Field{Number: num, Type: typ, TypeName: fullName, External: external}
}
