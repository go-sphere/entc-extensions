package protoschema

import (
	"testing"

	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto/annotation"
	"google.golang.org/protobuf/types/descriptorpb"
)

func TestFieldMap_GoNamesFollowProtocGenGo(t *testing.T) {
	want := map[string]string{
		"id":               "Id",
		"user_name":        "UserName",
		"ip_v4":            "IpV4",
		"field9name":       "Field9Name",
		"abc123xyz":        "Abc123Xyz",
		"_my_field_name_2": "XMyFieldName_2",
		"descriptor":       "Descriptor_", // a method of every generated message
	}
	var fields []*gen.Field
	for name := range want {
		if name != "id" {
			fields = append(fields, &gen.Field{
				Name: name, Type: &field.TypeInfo{Type: field.TypeString},
				Annotations: map[string]any{FieldAnnotation: annotation.Field(len(fields) + 2)},
			})
		}
	}
	fm, err := loadTestAdapter(t, testType("S", annotation.Message(), fields, nil)).FieldMap("S")
	if err != nil {
		t.Fatalf("FieldMap failed: %v", err)
	}
	if len(fm) != len(want) {
		t.Errorf("field map has %d fields, want %d", len(fm), len(want))
	}
	for name, goName := range want {
		if got := mapping(t, fm, name).PbStructField(); got != goName {
			t.Errorf("PbStructField(%q) = %q, want %q", name, got, goName)
		}
	}
}

func TestFieldMap_GoTypes(t *testing.T) {
	tests := []struct {
		name     string
		info     *field.TypeInfo
		override descriptorpb.FieldDescriptorProto_Type
		nillable bool
		want     string
	}{
		{"scalar", &field.TypeInfo{Type: field.TypeInt8}, 0, false, "int32"},
		{"optional scalar", &field.TypeInfo{Type: field.TypeString}, 0, true, "*string"},
		{"uuid", &field.TypeInfo{Type: field.TypeUUID}, 0, false, "string"},
		{"bytes", &field.TypeInfo{Type: field.TypeBytes}, 0, false, "[]byte"},
		{"optional bytes", &field.TypeInfo{Type: field.TypeBytes}, 0, true, "[]byte"},
		{"repeated bool", &field.TypeInfo{Type: field.TypeJSON, Ident: "[]bool"}, 0, false, "[]bool"},
		{"repeated float", &field.TypeInfo{Type: field.TypeJSON, Ident: "[]float32"}, 0, false, "[]float32"},
		{"repeated double", &field.TypeInfo{Type: field.TypeJSON, Ident: "[]float64"}, 0, false, "[]float64"},
		{"repeated bytes", &field.TypeInfo{Type: field.TypeJSON, Ident: "[][]byte"}, descriptorpb.FieldDescriptorProto_TYPE_BYTES, false, "[][]byte"},
		{"sint32", &field.TypeInfo{Type: field.TypeInt}, descriptorpb.FieldDescriptorProto_TYPE_SINT32, false, "int32"},
		{"sint64", &field.TypeInfo{Type: field.TypeInt}, descriptorpb.FieldDescriptorProto_TYPE_SINT64, false, "int64"},
		{"fixed32", &field.TypeInfo{Type: field.TypeInt}, descriptorpb.FieldDescriptorProto_TYPE_FIXED32, false, "uint32"},
		{"fixed64", &field.TypeInfo{Type: field.TypeInt}, descriptorpb.FieldDescriptorProto_TYPE_FIXED64, false, "uint64"},
		{"sfixed32", &field.TypeInfo{Type: field.TypeInt}, descriptorpb.FieldDescriptorProto_TYPE_SFIXED32, false, "int32"},
		{"sfixed64", &field.TypeInfo{Type: field.TypeInt}, descriptorpb.FieldDescriptorProto_TYPE_SFIXED64, false, "int64"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := testType("S", annotation.Message(), []*gen.Field{{
				Name: "f", Type: tt.info, Nillable: tt.nillable,
				Annotations: map[string]any{FieldAnnotation: annotation.Field(2, annotation.Type(tt.override))},
			}}, nil)
			fm, err := loadTestAdapter(t, s).FieldMap("S")
			if err != nil {
				t.Fatalf("FieldMap failed: %v", err)
			}
			if got := mapping(t, fm, "f").PbGoType(); got != tt.want {
				t.Errorf("PbGoType() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFieldMap_EnumValueConstNames(t *testing.T) {
	status := &gen.Field{
		Name: "api_status", Type: &field.TypeInfo{Type: field.TypeEnum},
		Enums: []gen.Enum{{Name: "InProgress", Value: "in-progress"}, {Name: "ApiV2", Value: "api v2"}},
		Annotations: map[string]any{
			FieldAnnotation: annotation.Field(2),
			EnumAnnotation:  annotation.Enum(map[string]int32{"in-progress": 1, "api v2": 2}),
		},
	}
	name := &gen.Field{
		Name: "name", Type: &field.TypeInfo{Type: field.TypeString},
		Annotations: map[string]any{FieldAnnotation: annotation.Field(3)},
	}
	fm, err := loadTestAdapter(t, testType("Job", annotation.Message(), []*gen.Field{status, name}, nil)).FieldMap("Job")
	if err != nil {
		t.Fatalf("FieldMap failed: %v", err)
	}
	for value, want := range map[string]string{
		"in-progress": "Job_API_STATUS_IN_PROGRESS",
		"api v2":      "Job_API_STATUS_API_V2",
	} {
		if got, err := mapping(t, fm, "api_status").PbEnumValueConstName(value); err != nil || got != want {
			t.Errorf("PbEnumValueConstName(%q) = %q, %v; want %q", value, got, err, want)
		}
	}
	if _, err := mapping(t, fm, "api_status").PbEnumValueConstName("done"); err == nil {
		t.Error("PbEnumValueConstName accepted an unknown value")
	}
	if _, err := mapping(t, fm, "name").PbEnumValueConstName("done"); err == nil {
		t.Error("PbEnumValueConstName accepted a field that is not an enum")
	}
}
