package entproto

import (
	"errors"
	"strings"
	"testing"

	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto/annotation"
	"github.com/go-sphere/entc-extensions/entproto/internal/annot"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/typepb"
)

func annotatedField(name string, typ field.Type, ident string, annotations ...any) *gen.Field {
	f := &gen.Field{Name: name, Type: &field.TypeInfo{Type: typ, Ident: ident}, Annotations: map[string]any{}}
	for _, a := range annotations {
		switch a := a.(type) {
		case annot.Field:
			f.Annotations[FieldAnnotation] = a
		case *annot.Enum:
			f.Annotations[EnumAnnotation] = a
		}
	}
	return f
}

func TestLoadAdapter_EnumField(t *testing.T) {
	s := testType("S", annotation.Message(), []*gen.Field{
		annotatedField("null_marker", field.TypeInt32, "structpb.NullValue",
			annotation.EnumField(2, structpb.NullValue_NULL_VALUE)),
		annotatedField("kind", field.TypeInt32, "typepb.Field_Kind",
			annotation.EnumField(3, typepb.Field_TYPE_STRING)),
	}, nil)
	s.Fields[1].Nillable = true
	a := loadTestAdapter(t, s)

	md, err := a.GetMessageDescriptor("S")
	if err != nil {
		t.Fatalf("GetMessageDescriptor(S) failed: %v", err)
	}
	if got := fieldByName(t, md, "null_marker").Enum().FullName(); got != "google.protobuf.NullValue" {
		t.Fatalf("null_marker enum = %q, want google.protobuf.NullValue", got)
	}
	kind := fieldByName(t, md, "kind")
	if got := kind.Enum().FullName(); got != "google.protobuf.Field.Kind" {
		t.Fatalf("kind enum = %q, want google.protobuf.Field.Kind", got)
	}
	if !kind.HasOptionalKeyword() {
		t.Fatal("nillable external enum field is not proto3 optional")
	}

	deps := imports(t, a, "entpb/entpb.proto")
	if strings.Join(deps, ",") != "google/protobuf/struct.proto,google/protobuf/type.proto" {
		t.Fatalf("dependencies = %v, want struct.proto and type.proto", deps)
	}
	for _, stub := range []string{"google/protobuf/struct.proto", "google/protobuf/type.proto"} {
		if _, generated := a.GeneratedFileDescriptors()[stub]; generated {
			t.Fatalf("stub %s must not be generated", stub)
		}
	}

	fm, err := a.FieldMap("S")
	if err != nil {
		t.Fatalf("FieldMap(S) failed: %v", err)
	}
	m := mapping(t, fm, "null_marker")
	if m.PbField.Enum == nil || m.IsEntEnum() {
		t.Fatalf("null_marker: Enum=%v IsEntEnum=%v, want an enum and false", m.PbField.Enum, m.IsEntEnum())
	}
}

func TestEnumField_RejectsClosedEnum(t *testing.T) {
	defer func() {
		if r := recover(); r == nil || !strings.Contains(r.(string), "closed (proto2) enum") {
			t.Fatalf("recover() = %v, want closed enum panic", r)
		}
	}()
	annotation.EnumField(2, descriptorpb.FieldDescriptorProto_TYPE_INT32)
}

func TestMessageField_RejectsFileWithoutPackage(t *testing.T) {
	file, err := protodesc.NewFile(&descriptorpb.FileDescriptorProto{
		Name:        proto.String("bare.proto"),
		Syntax:      proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("Bare")}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	msg := dynamicpb.NewMessage(file.Messages().Get(0))
	defer func() {
		if r := recover(); r == nil || !strings.Contains(r.(string), "has no package statement") {
			t.Fatalf("recover() = %v, want missing package panic", r)
		}
	}()
	annotation.MessageField(2, msg)
}

func TestLoadAdapter_TypeNameMustMatchFullName(t *testing.T) {
	timestamp := testType("Timestamp", annotation.Message(), nil, nil)
	ref := testType("Ref", annotation.Message(), []*gen.Field{
		annotatedField("ts", field.TypeJSON, "*timestamppb.Timestamp", annotation.Field(2,
			annotation.Type(descriptorpb.FieldDescriptorProto_TYPE_MESSAGE),
			annotation.TypeName("google.protobuf.Timestamp"),
		)),
	}, nil)
	a := loadTestAdapter(t, timestamp, ref)
	_, err := a.GetMessageDescriptor("Ref")
	if err == nil || !strings.Contains(err.Error(), `unknown protobuf type "google.protobuf.Timestamp"`) {
		t.Fatalf("error = %v, want unknown type instead of matching schema Timestamp", err)
	}
}

func TestLoadAdapter_TypeNameReferencesSchemaEnumAcrossPackages(t *testing.T) {
	owner := testType("Owner", annotation.Message(annotation.PackageName("acme.owner.v1")), []*gen.Field{
		annotatedField("status", field.TypeEnum, "", annotation.Field(2), annotation.Enum(map[string]int32{"on": 1})),
	}, nil)
	owner.Fields[0].Enums = []gen.Enum{{Name: "On", Value: "on"}}
	ref := testType("Ref", annotation.Message(), []*gen.Field{
		annotatedField("status", field.TypeInt32, "", annotation.Field(2,
			annotation.Type(descriptorpb.FieldDescriptorProto_TYPE_ENUM),
			annotation.TypeName("acme.owner.v1.Owner.Status"),
		)),
	}, nil)
	deps := imports(t, loadTestAdapter(t, owner, ref), "entpb/entpb.proto")
	if len(deps) != 1 || deps[0] != "acme/owner/v1/v1.proto" {
		t.Fatalf("dependencies = %v, want acme/owner/v1/v1.proto", deps)
	}
}

func TestLoadAdapter_JSONSliceOverrideIsRepeated(t *testing.T) {
	s := testType("S", annotation.Message(), []*gen.Field{
		annotatedField("times", field.TypeJSON, "[]*timestamppb.Timestamp", annotation.MessageField(2, &timestamppb.Timestamp{})),
		annotatedField("ids", field.TypeJSON, "[]int64", annotation.Field(3, annotation.Type(descriptorpb.FieldDescriptorProto_TYPE_SINT64))),
		annotatedField("raw", field.TypeJSON, "[]byte", annotation.Field(4, annotation.Type(descriptorpb.FieldDescriptorProto_TYPE_BYTES))),
		annotatedField("one", field.TypeJSON, "*timestamppb.Timestamp", annotation.MessageField(5, &timestamppb.Timestamp{})),
	}, nil)
	md, err := loadTestAdapter(t, s).GetMessageDescriptor("S")
	if err != nil {
		t.Fatalf("GetMessageDescriptor(S) failed: %v", err)
	}
	for name, want := range map[string]bool{"times": true, "ids": true, "raw": false, "one": false} {
		if got := fieldByName(t, md, protoreflect.Name(name)).IsList(); got != want {
			t.Errorf("%s repeated = %v, want %v", name, got, want)
		}
	}
}

func TestLoadAdapter_OmitFieldPrefixCollisionAcrossFields(t *testing.T) {
	enumField := func(name string, num int) *gen.Field {
		f := annotatedField(name, field.TypeEnum, "", annotation.Field(num), annotation.Enum(map[string]int32{"active": 1}, annotation.OmitFieldPrefix()))
		f.Enums = []gen.Enum{{Name: "Active", Value: "active"}}
		return f
	}
	bad := testType("Bad", annotation.Message(), []*gen.Field{enumField("state", 2), enumField("phase", 3)}, nil)
	good := testType("Good", annotation.Message(), nil, nil)
	a := loadTestAdapter(t, bad, good)
	_, err := a.GetMessageDescriptor("Bad")
	if err == nil || !strings.Contains(err.Error(), `collides with a value of field "state"`) {
		t.Fatalf("error = %v, want a cross-field enum value collision", err)
	}
	if errors.Is(err, ErrSchemaSkipped) {
		t.Fatal("collision must not be reported as a skipped schema")
	}
}

func TestLoadAdapter_EnumOverrideSkipsNestedEnumAndIsEntEnumIsFalse(t *testing.T) {
	owner := testType("Owner", annotation.Message(annotation.PackageName("acme.owner.v1")), []*gen.Field{
		func() *gen.Field {
			f := annotatedField("status", field.TypeEnum, "", annotation.Field(2), annotation.Enum(map[string]int32{"on": 1}))
			f.Enums = []gen.Enum{{Name: "On", Value: "on"}}
			return f
		}(),
	}, nil)

	enumWithOpts := func(name string, ann annot.Field) *gen.Field {
		f := annotatedField(name, field.TypeEnum, "", ann)
		f.Enums = []gen.Enum{{Name: "A", Value: "a"}, {Name: "B", Value: "b"}}
		return f
	}
	s := testType("S", annotation.Message(), []*gen.Field{
		enumWithOpts("ext", annotation.EnumField(2, structpb.NullValue_NULL_VALUE).(annot.Field)),
		enumWithOpts("str", annotation.Field(3, annotation.Type(descriptorpb.FieldDescriptorProto_TYPE_STRING)).(annot.Field)),
		enumWithOpts("cross", annotation.Field(4, annotation.Type(descriptorpb.FieldDescriptorProto_TYPE_ENUM), annotation.TypeName("acme.owner.v1.Owner.Status")).(annot.Field)),
	}, nil)

	a := loadTestAdapter(t, owner, s)
	md, err := a.GetMessageDescriptor("S")
	if err != nil {
		t.Fatalf("GetMessageDescriptor(S) failed: %v", err)
	}
	if got := md.Enums().Len(); got != 0 {
		t.Fatalf("nested enum count = %d, want 0", got)
	}
	fm, err := a.FieldMap("S")
	if err != nil {
		t.Fatalf("FieldMap(S) failed: %v", err)
	}
	for _, name := range []string{"ext", "str", "cross"} {
		if mapping(t, fm, name).IsEntEnum() {
			t.Fatalf("field %q: IsEntEnum() = true, want false", name)
		}
	}
}

func TestLoadAdapter_RejectsExternalProtoFileCollidingWithGeneratedProto(t *testing.T) {
	colliding := annotation.MessageField(2, &timestamppb.Timestamp{}).(annot.Field)
	colliding.External.ProtoFile = "acme/target/v1/v1.proto"

	target := testType("Target", annotation.Message(annotation.PackageName("acme.target.v1")), nil, nil)
	bad := testType("Bad", annotation.Message(), []*gen.Field{
		annotatedField("ts", field.TypeJSON, "*timestamppb.Timestamp", colliding),
	}, nil)
	good := testType("Good", annotation.Message(annotation.PackageName("acme.good.v1")), nil, nil)

	a := loadTestAdapter(t, bad, target, good)
	_, err := a.GetMessageDescriptor("Bad")
	if err == nil || !strings.Contains(err.Error(), "collides with generated proto file") {
		t.Fatalf("GetMessageDescriptor(Bad) error = %v, want collision error", err)
	}
	if _, err := a.GetMessageDescriptor("Target"); err != nil {
		t.Fatalf("GetMessageDescriptor(Target) failed: %v", err)
	}
	if _, ok := a.GeneratedFileDescriptors()["acme/target/v1/v1.proto"]; !ok {
		t.Fatal("Target's generated file descriptor missing after collision rejection on Bad")
	}

	// Also reject uncleaned relative paths colliding with own package file.
	selfCollide := annotation.MessageField(2, &timestamppb.Timestamp{}).(annot.Field)
	selfCollide.External.ProtoFile = "./entpb/entpb.proto"
	badSelf := testType("BadSelf", annotation.Message(), []*gen.Field{
		annotatedField("ts", field.TypeJSON, "*timestamppb.Timestamp", selfCollide),
	}, nil)
	a2 := loadTestAdapter(t, badSelf, good)
	if _, err := a2.GetMessageDescriptor("BadSelf"); err == nil || !strings.Contains(err.Error(), "collides with generated proto file") {
		t.Fatalf("GetMessageDescriptor(BadSelf) error = %v, want collision error", err)
	}
}

// Types from one external file, nested ones included, share one stub.
func TestLoadAdapter_ExternalTypesFromOneFile(t *testing.T) {
	s := testType("S", annotation.Message(), []*gen.Field{
		annotatedField("options", field.TypeJSON, "*descriptorpb.FieldOptions", annotation.MessageField(2, &descriptorpb.FieldOptions{})),
		annotatedField("name", field.TypeJSON, "*descriptorpb.UninterpretedOption_NamePart", annotation.MessageField(3, &descriptorpb.UninterpretedOption_NamePart{})),
		annotatedField("file", field.TypeJSON, "*descriptorpb.FileOptions", annotation.MessageField(4, &descriptorpb.FileOptions{})),
	}, nil)
	fm, err := loadTestAdapter(t, s).FieldMap("S")
	if err != nil {
		t.Fatalf("FieldMap(S) failed: %v", err)
	}
	for name, want := range map[string]string{
		"options": "*FieldOptions",
		"name":    "*UninterpretedOption_NamePart",
		"file":    "*FileOptions",
	} {
		if got := mapping(t, fm, name).PbGoType(); got != want {
			t.Errorf("Go type of %s = %q, want %q", name, got, want)
		}
	}
}
