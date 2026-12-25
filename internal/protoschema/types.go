package protoschema

import (
	"entgo.io/ent/schema/field"
	"google.golang.org/protobuf/types/descriptorpb"
)

// scalarTypes maps ent field types to the protobuf type they become. Types that
// are missing need a type from the annotation.
var scalarTypes = map[field.Type]descriptorpb.FieldDescriptorProto_Type{
	field.TypeBool:    descriptorpb.FieldDescriptorProto_TYPE_BOOL,
	field.TypeTime:    descriptorpb.FieldDescriptorProto_TYPE_INT64,
	field.TypeUUID:    descriptorpb.FieldDescriptorProto_TYPE_STRING,
	field.TypeBytes:   descriptorpb.FieldDescriptorProto_TYPE_BYTES,
	field.TypeString:  descriptorpb.FieldDescriptorProto_TYPE_STRING,
	field.TypeInt:     descriptorpb.FieldDescriptorProto_TYPE_INT64,
	field.TypeInt8:    descriptorpb.FieldDescriptorProto_TYPE_INT32,
	field.TypeInt16:   descriptorpb.FieldDescriptorProto_TYPE_INT32,
	field.TypeInt32:   descriptorpb.FieldDescriptorProto_TYPE_INT32,
	field.TypeInt64:   descriptorpb.FieldDescriptorProto_TYPE_INT64,
	field.TypeUint:    descriptorpb.FieldDescriptorProto_TYPE_UINT64,
	field.TypeUint8:   descriptorpb.FieldDescriptorProto_TYPE_UINT32,
	field.TypeUint16:  descriptorpb.FieldDescriptorProto_TYPE_UINT32,
	field.TypeUint32:  descriptorpb.FieldDescriptorProto_TYPE_UINT32,
	field.TypeUint64:  descriptorpb.FieldDescriptorProto_TYPE_UINT64,
	field.TypeFloat32: descriptorpb.FieldDescriptorProto_TYPE_FLOAT,
	field.TypeFloat64: descriptorpb.FieldDescriptorProto_TYPE_DOUBLE,
}

// repeatedJSONTypes maps the Go type of a JSON field to the element type of
// the repeated protobuf field it becomes.
var repeatedJSONTypes = map[string]descriptorpb.FieldDescriptorProto_Type{
	"[]bool":    descriptorpb.FieldDescriptorProto_TYPE_BOOL,
	"[]string":  descriptorpb.FieldDescriptorProto_TYPE_STRING,
	"[]int32":   descriptorpb.FieldDescriptorProto_TYPE_INT32,
	"[]int64":   descriptorpb.FieldDescriptorProto_TYPE_INT64,
	"[]uint32":  descriptorpb.FieldDescriptorProto_TYPE_UINT32,
	"[]uint64":  descriptorpb.FieldDescriptorProto_TYPE_UINT64,
	"[]float32": descriptorpb.FieldDescriptorProto_TYPE_FLOAT,
	"[]float64": descriptorpb.FieldDescriptorProto_TYPE_DOUBLE,
}
