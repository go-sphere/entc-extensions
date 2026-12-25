package entproto

import (
	"errors"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
	"entgo.io/ent/entc/load"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto/annotation"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// imports returns the imports of the file called name.
func imports(t *testing.T, a *Adapter, name string) []string {
	t.Helper()
	fd, ok := a.GeneratedFileDescriptors()[name]
	if !ok {
		t.Fatalf("no generated file %s", name)
	}
	var paths []string
	for i := range fd.Imports().Len() {
		paths = append(paths, fd.Imports().Get(i).Path())
	}
	return paths
}

// fieldByName returns the field of md called name.
func fieldByName(t *testing.T, md protoreflect.MessageDescriptor, name protoreflect.Name) protoreflect.FieldDescriptor {
	t.Helper()
	fd := md.Fields().ByName(name)
	if fd == nil {
		t.Fatalf("message %s has no field %s", md.Name(), name)
	}
	return fd
}

// mapping returns the mapping of the field called name.
func mapping(t *testing.T, m FieldMap, name string) *FieldMappingDescriptor {
	t.Helper()
	d, ok := m[name]
	if !ok {
		t.Fatalf("field map has no field %s", name)
	}
	return d
}

func loadGraph(t *testing.T, schemaPath string) *gen.Graph {
	t.Helper()
	g, err := entc.LoadGraph(schemaPath, &gen.Config{
		Target:  filepath.Join(t.TempDir(), "ent"),
		IDType:  &field.TypeInfo{Type: field.TypeInt64},
		Package: "github.com/go-sphere/entc-extensions/entproto/testdata/ent",
	})
	if err != nil {
		t.Fatalf("LoadGraph failed: %v", err)
	}
	return g
}

func TestLoadAdapter_DoesNotModifyGraph(t *testing.T) {
	node := testType("Demo", annotation.Message(), nil, nil)
	node.ID.Annotations = map[string]any{"ExistingKey": "keep-me"}
	md, err := loadTestAdapter(t, node).GetMessageDescriptor("Demo")
	if err != nil {
		t.Fatalf("GetMessageDescriptor failed: %v", err)
	}
	if got := fieldByName(t, md, "id").Number(); got != IDFieldNumber {
		t.Errorf("ID field number = %d, want %d", got, IDFieldNumber)
	}
	if len(node.ID.Annotations) != 1 || node.ID.Annotations["ExistingKey"] != "keep-me" {
		t.Errorf("ID annotations changed to %v", node.ID.Annotations)
	}
}

func TestLoadAdapter_NillableFieldIsProto3Optional(t *testing.T) {
	md, err := loadTestAdapter(t, testType("User", annotation.Message(), []*gen.Field{
		{
			Name: "nickname", Type: &field.TypeInfo{Type: field.TypeString}, Nillable: true,
			Annotations: map[string]any{FieldAnnotation: annotation.Field(2)},
		},
		{
			Name: "tags", Type: &field.TypeInfo{Type: field.TypeJSON, Ident: "[]string"}, Nillable: true,
			Annotations: map[string]any{FieldAnnotation: annotation.Field(3)},
		},
	}, nil)).GetMessageDescriptor("User")
	if err != nil {
		t.Fatalf("GetMessageDescriptor failed: %v", err)
	}
	if !fieldByName(t, md, "nickname").HasOptionalKeyword() {
		t.Error("nillable field is not proto3 optional")
	}
	if fieldByName(t, md, "tags").HasOptionalKeyword() {
		t.Error("repeated field is proto3 optional")
	}
}

func TestLoadAdapter_ImportsEachFileOnce(t *testing.T) {
	a, err := LoadAdapter(loadGraph(t, "./testdata/schema/multipkg"))
	if err != nil {
		t.Fatalf("LoadAdapter failed: %v", err)
	}
	if got, want := imports(t, a, "acme/group/v1/v1.proto"), []string{"acme/user/v1/v1.proto"}; !slices.Equal(got, want) {
		t.Errorf("imports = %v, want %v", got, want)
	}
}

func TestLoadAdapter_ImportCycle(t *testing.T) {
	a := testType("A", annotation.Message(annotation.PackageName("acme.a")), nil, nil)
	b := testType("B", annotation.Message(annotation.PackageName("acme.b")), nil, nil)
	a.Edges = []*gen.Edge{{Name: "b", Type: b, Annotations: map[string]any{FieldAnnotation: annotation.Field(2)}}}
	b.Edges = []*gen.Edge{{Name: "a", Type: a, Annotations: map[string]any{FieldAnnotation: annotation.Field(2)}}}
	_, err := LoadAdapter(&gen.Graph{Nodes: []*gen.Type{a, b}, Config: &gen.Config{Package: "example.com/app/ent"}})
	if want := "acme/a/a.proto -> acme/b/b.proto -> acme/a/a.proto"; err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("LoadAdapter error = %v, want it to contain %q", err, want)
	}
}

func TestLoadAdapter_MessageField(t *testing.T) {
	a, err := LoadAdapter(loadGraph(t, "./testdata/schema/customtype"))
	if err != nil {
		t.Fatalf("LoadAdapter failed: %v", err)
	}
	md, err := a.GetMessageDescriptor("Admin")
	if err != nil {
		t.Fatalf("GetMessageDescriptor(Admin) failed: %v", err)
	}
	const external = "google/protobuf/timestamp.proto"
	if got := imports(t, a, "entpb/entpb.proto"); !slices.Equal(got, []string{external}) {
		t.Errorf("imports = %v, want %v", got, external)
	}
	if got := fieldByName(t, md, "ts").Message().FullName(); got != "google.protobuf.Timestamp" {
		t.Errorf("type of ts = %q, want google.protobuf.Timestamp", got)
	}
	if _, generated := a.GeneratedFileDescriptors()[external]; generated {
		t.Errorf("GeneratedFileDescriptors contains %s, which entproto does not own", external)
	}
}

func TestLoadAdapter_FailedSchemaReferencedByFieldReturnsRootCause(t *testing.T) {
	b := testType("B", annotation.Message(), []*gen.Field{{
		Name: "blob", Type: &field.TypeInfo{Type: field.TypeJSON, Ident: "map[string]any"},
		Annotations: map[string]any{FieldAnnotation: annotation.Field(2)},
	}}, nil)
	a := testType("A", annotation.Message(), []*gen.Field{{
		Name: "bref", Type: &field.TypeInfo{Type: field.TypeInt},
		Annotations: map[string]any{FieldAnnotation: annotation.Field(3,
			annotation.Type(descriptorpb.FieldDescriptorProto_TYPE_MESSAGE),
			annotation.TypeName("entpb.B"),
		)},
	}}, nil)
	_, err := LoadAdapter(&gen.Graph{Nodes: []*gen.Type{a, b}, Config: &gen.Config{Package: "example.com/app/ent"}})
	dangling, ok := errors.AsType[*DanglingReferenceError](err)
	if !ok {
		t.Fatalf("LoadAdapter error = %v, want *DanglingReferenceError", err)
	}
	if dangling.Schema != "A" || dangling.Field != "bref" || dangling.RefSchema != "B" {
		t.Fatalf("dangling = %+v, want A.bref -> B", dangling)
	}
}

func testType(name string, msg any, fields []*gen.Field, edges []*gen.Edge) *gen.Type {
	return &gen.Type{
		Name:        name,
		ID:          &gen.Field{Name: "id", Type: &field.TypeInfo{Type: field.TypeInt64}},
		Fields:      fields,
		Edges:       edges,
		Annotations: map[string]any{MessageAnnotation: msg},
	}
}

func loadTestAdapter(t *testing.T, nodes ...*gen.Type) *Adapter {
	t.Helper()
	a, err := LoadAdapter(&gen.Graph{Nodes: nodes, Config: &gen.Config{Package: "example.com/app/ent"}})
	if err != nil {
		t.Fatalf("LoadAdapter failed: %v", err)
	}
	return a
}

// ent's pascal rewrites acronyms (Api -> API), so edge targets must be looked
// up by their schema name as-is.
func TestLoadAdapter_EdgeToAcronymNamedSchema(t *testing.T) {
	api := testType("Api", annotation.Message(), nil, nil)
	src := testType("Src", annotation.Message(), nil, []*gen.Edge{{
		Name: "api", Type: api, Unique: true,
		Annotations: map[string]any{FieldAnnotation: annotation.Field(2)},
	}})
	a := loadTestAdapter(t, api, src)
	md, err := a.GetMessageDescriptor("Src")
	if err != nil {
		t.Fatalf("GetMessageDescriptor(Src) failed: %v", err)
	}
	if got := fieldByName(t, md, "api").Message().FullName(); got != "entpb.Api" {
		t.Fatalf("api edge type = %q, want entpb.Api", got)
	}
}

func TestLoadAdapter_SkippedEdgeToSkipGenSchema(t *testing.T) {
	hidden := testType("Hidden", annotation.SkipGen(), nil, nil)
	src := testType("Src", annotation.Message(), nil, []*gen.Edge{{
		Name: "hidden", Type: hidden,
		Annotations: map[string]any{SkipAnnotation: annotation.Skip()},
	}})
	a := loadTestAdapter(t, hidden, src)
	if _, err := a.GetMessageDescriptor("Src"); err != nil {
		t.Fatalf("GetMessageDescriptor(Src) failed: %v", err)
	}
	if _, err := a.GetMessageDescriptor("Hidden"); !errors.Is(err, ErrSchemaSkipped) {
		t.Fatalf("GetMessageDescriptor(Hidden) error = %v, want ErrSchemaSkipped", err)
	}
}

func TestLoadAdapter_UnskippedEdgeToSkipGenSchemaFails(t *testing.T) {
	hidden := testType("Hidden", annotation.SkipGen(), nil, nil)
	src := testType("Src", annotation.Message(), nil, []*gen.Edge{{
		Name: "hidden", Type: hidden,
		Annotations: map[string]any{FieldAnnotation: annotation.Field(2)},
	}})
	a := loadTestAdapter(t, hidden, src)
	_, err := a.GetMessageDescriptor("Src")
	if err == nil || !strings.Contains(err.Error(), "annotation.Skip") {
		t.Fatalf("GetMessageDescriptor(Src) error = %v, want a hint to annotate the edge with annotation.Skip", err)
	}
}

func TestLoadAdapter_EmptyPackageNameSharesDefaultPackage(t *testing.T) {
	u := testType("U", annotation.Message(annotation.PackageName("")), nil, nil)
	src := testType("Src", annotation.Message(), nil, []*gen.Edge{{
		Name: "u", Type: u, Unique: true,
		Annotations: map[string]any{FieldAnnotation: annotation.Field(2)},
	}})
	a := loadTestAdapter(t, u, src)
	md, err := a.GetMessageDescriptor("Src")
	if err != nil {
		t.Fatalf("GetMessageDescriptor(Src) failed: %v", err)
	}
	if got := fieldByName(t, md, "u").Message().FullName(); got != "entpb.U" {
		t.Fatalf("u edge type = %q, want entpb.U", got)
	}
}

func TestLoadAdapter_InvalidFieldNumbersArePerSchemaErrors(t *testing.T) {
	tests := []struct {
		number int
		want   string
	}{
		{number: 0, want: "outside the protobuf range"},
		{number: -3, want: "outside the protobuf range"},
		{number: 19500, want: "reserved by protobuf"},
		{number: maxFieldNumber + 1, want: "outside the protobuf range"},
	}
	for _, tc := range tests {
		bad := testType("Bad", annotation.Message(), []*gen.Field{{
			Name: "f", Type: &field.TypeInfo{Type: field.TypeString},
			Annotations: map[string]any{FieldAnnotation: annotation.Field(tc.number)},
		}}, nil)
		good := testType("Good", annotation.Message(), nil, nil)
		a := loadTestAdapter(t, bad, good)
		if _, err := a.GetMessageDescriptor("Good"); err != nil {
			t.Fatalf("number %d: GetMessageDescriptor(Good) failed: %v", tc.number, err)
		}
		_, err := a.GetMessageDescriptor("Bad")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("number %d: error = %v, want it to contain %q", tc.number, err, tc.want)
		}
	}
}

func TestLoadAdapter_FieldNumberOverflowIsTyped(t *testing.T) {
	if strconv.IntSize < 64 {
		t.Skip("int cannot exceed int32 on this platform")
	}
	bad := testType("Bad", annotation.Message(), []*gen.Field{{
		Name: "f", Type: &field.TypeInfo{Type: field.TypeString},
		Annotations: map[string]any{FieldAnnotation: annotation.Field(math.MaxInt32 + 1)},
	}}, nil)
	_, err := loadTestAdapter(t, bad).GetMessageDescriptor("Bad")
	var overflow *FieldNumberOverflowError
	if !errors.As(err, &overflow) || overflow.Schema != "Bad" || overflow.Field != "f" {
		t.Fatalf("error = %v, want *FieldNumberOverflowError for Bad.f", err)
	}
}

func TestLoadAdapter_TypeOverrideRequiresTypeName(t *testing.T) {
	bad := testType("Bad", annotation.Message(), []*gen.Field{{
		Name: "f", Type: &field.TypeInfo{Type: field.TypeString},
		Annotations: map[string]any{FieldAnnotation: annotation.Field(2, annotation.Type(descriptorpb.FieldDescriptorProto_TYPE_MESSAGE))},
	}}, nil)
	_, err := loadTestAdapter(t, bad).GetMessageDescriptor("Bad")
	if err == nil || !strings.Contains(err.Error(), "without annotation.TypeName") {
		t.Fatalf("error = %v, want missing TypeName error", err)
	}
}

func TestLoadAdapter_MalformedMessageAnnotationIsAnError(t *testing.T) {
	bad := testType("Bad", map[string]any{"Generate": "yes"}, nil, nil)
	_, err := loadTestAdapter(t, bad).GetMessageDescriptor("Bad")
	if err == nil || errors.Is(err, ErrSchemaSkipped) {
		t.Fatalf("error = %v, want a decode error rather than ErrSchemaSkipped", err)
	}
}

func TestLoadAdapter_UnsupportedFieldTypeNamesField(t *testing.T) {
	bad := testType("Bad", annotation.Message(), []*gen.Field{{
		Name: "blob", Type: &field.TypeInfo{Type: field.TypeJSON, Ident: "map[string]any"},
		Annotations: map[string]any{FieldAnnotation: annotation.Field(2)},
	}}, nil)
	_, err := loadTestAdapter(t, bad).GetMessageDescriptor("Bad")
	if err == nil || !strings.Contains(err.Error(), `"blob"`) {
		t.Fatalf("error = %v, want it to name the field", err)
	}
}

func TestLoadAdapter_EnumValueCollidingWithUnspecified(t *testing.T) {
	bad := testType("Bad", annotation.Message(), []*gen.Field{{
		Name:  "status",
		Type:  &field.TypeInfo{Type: field.TypeEnum},
		Enums: []gen.Enum{{Name: "Unspecified", Value: "unspecified"}, {Name: "On", Value: "on"}},
		Annotations: map[string]any{
			FieldAnnotation: annotation.Field(2),
			EnumAnnotation:  annotation.Enum(map[string]int32{"unspecified": 1, "on": 2}),
		},
	}}, nil)
	good := testType("Good", annotation.Message(), nil, nil)
	a := loadTestAdapter(t, bad, good)
	_, err := a.GetMessageDescriptor("Bad")
	if err == nil || !strings.Contains(err.Error(), "STATUS_UNSPECIFIED") {
		t.Fatalf("error = %v, want a STATUS_UNSPECIFIED collision", err)
	}
}

func TestLoadAdapter_InvalidEnumAnnotation(t *testing.T) {
	enumField := func(defaultValue any, values ...string) *load.Field {
		f := &load.Field{Name: "status", Info: &field.TypeInfo{Type: field.TypeEnum}, Default: defaultValue != nil, DefaultValue: defaultValue}
		for _, v := range values {
			f.Enums = append(f.Enums, struct{ N, V string }{N: v, V: v})
		}
		return f
	}
	tests := []struct {
		name    string
		field   *load.Field
		numbers map[string]int32
		want    string
	}{
		{"value missing", enumField(nil, "on", "off"), map[string]int32{"on": 1}, "has 2 values, the annotation lists 1"},
		{"unknown value", enumField(nil, "on"), map[string]int32{"off": 1}, "is not numbered"},
		{"duplicate number", enumField(nil, "on", "off"), map[string]int32{"on": 1, "off": 1}, "already used"},
		{"duplicate zero with default", enumField("on", "on", "off"), map[string]int32{"on": 0, "off": 0}, "already used"},
		{"duplicate name", enumField(nil, "a-b", "a b"), map[string]int32{"a-b": 1, "a b": 2}, "STATUS_A_B"},
		{"zero without default", enumField(nil, "on"), map[string]int32{"on": 0}, "has no default value"},
		{"default without zero", enumField("on", "on"), map[string]int32{"on": 1}, "doesn't number any value 0"},
		{"default is not zero", enumField("on", "on", "off"), map[string]int32{"on": 1, "off": 0}, "numbers \"off\" as 0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.field.Annotations = map[string]any{
				FieldAnnotation: annotation.Field(2),
				EnumAnnotation:  annotation.Enum(tt.numbers),
			}
			node, err := gen.NewType(&gen.Config{}, &load.Schema{
				Name: "Item", Fields: []*load.Field{tt.field},
				Annotations: map[string]any{MessageAnnotation: annotation.Message()},
			})
			if err != nil {
				t.Fatalf("gen.NewType: %v", err)
			}
			node.ID = testType("", nil, nil, nil).ID
			_, err = loadTestAdapter(t, node).GetMessageDescriptor("Item")
			if err == nil || !strings.Contains(err.Error(), tt.want) || !strings.Contains(err.Error(), `"status"`) {
				t.Errorf("error = %v, want it to name status and contain %q", err, tt.want)
			}
			if mismatch := tt.name == "value missing"; errors.Is(err, ErrEnumFieldsNotAnnotated) != mismatch {
				t.Errorf("errors.Is(err, ErrEnumFieldsNotAnnotated) = %v, want %v", !mismatch, mismatch)
			}
		})
	}
}
