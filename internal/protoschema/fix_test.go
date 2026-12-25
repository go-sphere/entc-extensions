package protoschema

import (
	"strings"
	"testing"

	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto/annotation"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestFixGraph_InvalidAnnotationReturnsError(t *testing.T) {
	g := &gen.Graph{
		Nodes: []*gen.Type{
			{
				Name: "User",
				ID: &gen.Field{
					Name: "id",
					Type: &field.TypeInfo{Type: field.TypeInt},
				},
				Fields: []*gen.Field{
					{
						Name:        "name",
						Type:        &field.TypeInfo{Type: field.TypeString},
						Annotations: map[string]any{FieldAnnotation: map[string]any{"Number": "bad"}},
					},
				},
			},
		},
	}

	err := FixGraph(g)
	if err == nil || !strings.Contains(err.Error(), `invalid annotation "ProtoField" on User.name`) {
		t.Fatalf("error = %v, want an invalid annotation on User.name", err)
	}
}

func TestFixGraph_AutoNumbersRemainStableAcrossInsertion(t *testing.T) {
	first := autoFillGraph("alpha", "beta")
	if err := FixGraph(first); err != nil {
		t.Fatalf("first FixGraph failed: %v", err)
	}
	firstNumbers := fieldNumbers(t, first.Nodes[0])

	second := autoFillGraph("new_field", "alpha", "beta")
	if err := FixGraph(second); err != nil {
		t.Fatalf("second FixGraph failed: %v", err)
	}
	secondNumbers := fieldNumbers(t, second.Nodes[0])

	for _, name := range []string{"alpha", "beta"} {
		if firstNumbers[name] != secondNumbers[name] {
			t.Fatalf("field %q number changed from %d to %d", name, firstNumbers[name], secondNumbers[name])
		}
	}
	if secondNumbers["new_field"] == firstNumbers["alpha"] || secondNumbers["new_field"] == firstNumbers["beta"] {
		t.Fatalf("new field reused an existing number: %v", secondNumbers)
	}
}

func TestFixGraph_ContinuesAfterExistingMessageAndIDAnnotations(t *testing.T) {
	g := autoFillGraph("name")
	node := g.Nodes[0]
	node.Annotations = map[string]any{MessageAnnotation: annotation.Message(annotation.PackageName("acme.user.v1"))}
	node.ID.Annotations = map[string]any{FieldAnnotation: annotation.Field(IDFieldNumber)}

	if err := FixGraph(g); err != nil {
		t.Fatalf("FixGraph failed: %v", err)
	}
	msg, _, err := messageAnnotation(node)
	if err != nil {
		t.Fatalf("extract message annotation: %v", err)
	}
	if msg.Package != "acme.user.v1" {
		t.Fatalf("message package = %q, want acme.user.v1", msg.Package)
	}
	numbers := fieldNumbers(t, node)
	if numbers["id"] != IDFieldNumber {
		t.Fatalf("ID number = %d, want %d", numbers["id"], IDFieldNumber)
	}
	if numbers["name"] == IDFieldNumber {
		t.Fatal("auto-filled field reused the ID number")
	}
}

func TestFixGraph_StableNumberCollisionRequiresExplicitAnnotation(t *testing.T) {
	collision := stableFieldNumber("User", "field", "name")
	g := autoFillGraph("existing", "name")
	g.Nodes[0].Fields[0].Annotations = map[string]any{FieldAnnotation: annotation.Field(collision)}

	if err := FixGraph(g); err == nil {
		t.Fatal("expected stable number collision to fail")
	}
}

func TestAdapter_DuplicateFieldNumberReturnsError(t *testing.T) {
	node := &gen.Type{
		Name: "User",
		ID: &gen.Field{
			Name:        "id",
			Type:        &field.TypeInfo{Type: field.TypeInt64},
			UserDefined: true,
			Annotations: map[string]any{FieldAnnotation: annotation.Field(1)},
		},
		Fields: []*gen.Field{
			{
				Name:        "name",
				Type:        &field.TypeInfo{Type: field.TypeString},
				Annotations: map[string]any{FieldAnnotation: annotation.Field(2)},
			},
			{
				Name:        "email",
				Type:        &field.TypeInfo{Type: field.TypeString},
				Annotations: map[string]any{FieldAnnotation: annotation.Field(2)},
			},
		},
		Annotations: map[string]any{MessageAnnotation: annotation.Message()},
	}
	_, err := loadTestAdapter(t, node).GetMessageDescriptor("User")
	if err == nil || !strings.Contains(err.Error(), "duplicate field number 2") {
		t.Fatalf("error = %v, want a duplicate field number 2", err)
	}
}

func TestLoadAdapter_FailedSchemaReferencedByEdgeReturnsRootCause(t *testing.T) {
	// User fails to parse because of an unsupported JSON map field.
	user := &gen.Type{
		Name: "User",
		ID: &gen.Field{
			Name:        "id",
			Type:        &field.TypeInfo{Type: field.TypeInt64},
			UserDefined: true,
			Annotations: map[string]any{FieldAnnotation: annotation.Field(1)},
		},
		Fields: []*gen.Field{
			{
				Name: "profile",
				Type: &field.TypeInfo{
					Type:  field.TypeJSON,
					Ident: "map[string]interface{}",
				},
				Annotations: map[string]any{FieldAnnotation: annotation.Field(2)},
			},
		},
		Annotations: map[string]any{MessageAnnotation: annotation.Message()},
	}
	post := &gen.Type{
		Name: "Post",
		ID: &gen.Field{
			Name:        "id",
			Type:        &field.TypeInfo{Type: field.TypeInt64},
			UserDefined: true,
			Annotations: map[string]any{FieldAnnotation: annotation.Field(1)},
		},
		Fields: []*gen.Field{
			{
				Name:        "title",
				Type:        &field.TypeInfo{Type: field.TypeString},
				Annotations: map[string]any{FieldAnnotation: annotation.Field(2)},
			},
		},
		Edges: []*gen.Edge{
			{
				Name:   "author",
				Type:   user,
				Unique: true,
				Annotations: map[string]any{
					FieldAnnotation: annotation.Field(3),
				},
			},
		},
		Annotations: map[string]any{MessageAnnotation: annotation.Message()},
	}
	g := &gen.Graph{
		Nodes: []*gen.Type{user, post},
		Config: &gen.Config{
			Package: "example.com/project/ent",
		},
	}

	_, err := LoadAdapter(g)
	if err == nil || !strings.Contains(err.Error(), `Post.author references schema "User"`) || !strings.Contains(err.Error(), "profile") {
		t.Fatalf("error = %v, want it to name Post.author, User and the cause User.profile", err)
	}
}

func autoFillGraph(fieldNames ...string) *gen.Graph {
	fields := make([]*gen.Field, 0, len(fieldNames))
	for _, name := range fieldNames {
		fields = append(fields, &gen.Field{
			Name: name,
			Type: &field.TypeInfo{Type: field.TypeString},
		})
	}
	return &gen.Graph{Nodes: []*gen.Type{{
		Name: "User",
		ID: &gen.Field{
			Name: "id",
			Type: &field.TypeInfo{Type: field.TypeInt64},
		},
		Fields: fields,
	}}}
}

func fieldNumbers(t *testing.T, node *gen.Type) map[string]int {
	t.Helper()
	result := make(map[string]int, len(node.Fields)+1)
	fields := append([]*gen.Field{node.ID}, node.Fields...)
	for _, fld := range fields {
		ann, _, err := fieldAnnotation(node, fld)
		if err != nil {
			t.Fatalf("extract field annotation for %s: %v", fld.Name, err)
		}
		result[fld.Name] = ann.Number
	}
	return result
}

func TestFixGraph_SkipsUnannotatedEdgesToSkipGenSchemas(t *testing.T) {
	hidden := &gen.Type{
		Name:        "Hidden",
		ID:          &gen.Field{Name: "id", Type: &field.TypeInfo{Type: field.TypeInt64}},
		Annotations: map[string]any{MessageAnnotation: annotation.SkipGen()},
	}
	g := autoFillGraph("name")
	user := g.Nodes[0]
	user.Edges = []*gen.Edge{
		{Name: "hidden", Type: hidden},
		{Name: "pinned", Type: hidden, Annotations: map[string]any{FieldAnnotation: annotation.Field(5)}},
	}
	g.Nodes = append(g.Nodes, hidden)

	if err := FixGraph(g); err != nil {
		t.Fatalf("FixGraph failed: %v", err)
	}
	if _, skipped := user.Edges[0].Annotations[SkipAnnotation]; !skipped {
		t.Fatal("unannotated edge to a SkipGen schema was not marked Skip")
	}
	if _, numbered := user.Edges[0].Annotations[FieldAnnotation]; numbered {
		t.Fatal("unannotated edge to a SkipGen schema was numbered")
	}
	if _, skipped := user.Edges[1].Annotations[SkipAnnotation]; skipped {
		t.Fatal("explicitly numbered edge must keep its annotation")
	}
}

func TestFixGraphAndLoadAdapter_SchemasWithoutIDField(t *testing.T) {
	g, err := entc.LoadGraph("./testdata/schema/noid", &gen.Config{Package: "example.com/app/ent"})
	if err != nil {
		t.Fatalf("LoadGraph failed: %v", err)
	}
	if err := FixGraph(g); err != nil {
		t.Fatalf("FixGraph failed: %v", err)
	}
	a, err := LoadAdapter(g)
	if err != nil {
		t.Fatalf("LoadAdapter failed: %v", err)
	}
	for name, fields := range map[string][]string{
		"Friendship": {"user_id", "friend_id"},
		"UserView":   {"name"},
	} {
		md, err := a.GetMessageDescriptor(name)
		if err != nil {
			t.Fatalf("GetMessageDescriptor(%s) failed: %v", name, err)
		}
		if md.Fields().ByName("id") != nil {
			t.Fatalf("%s has an id field, want none", name)
		}
		for _, f := range fields {
			if md.Fields().ByName(protoreflect.Name(f)) == nil {
				t.Fatalf("%s is missing field %s", name, f)
			}
		}
		fm, err := a.FieldMap(name)
		if err != nil {
			t.Fatalf("FieldMap(%s) failed: %v", name, err)
		}
		if fm["id"] != nil {
			t.Fatalf("FieldMap(%s) has an id: %v", name, fm["id"])
		}
	}
	fm, err := a.FieldMap("User")
	if err != nil {
		t.Fatalf("FieldMap(User) failed: %v", err)
	}
	friendships := fm["friendships"]
	if friendships == nil || friendships.EntEdge == nil {
		t.Fatalf("User.friendships edge missing from field map: %v", fm)
	}
}

func TestFixGraph_InvalidMessageAnnotation(t *testing.T) {
	t.Run("node", func(t *testing.T) {
		g := &gen.Graph{
			Nodes: []*gen.Type{
				{
					Name:        "User",
					Annotations: map[string]any{MessageAnnotation: map[string]any{"Generate": "yes"}},
				},
			},
		}
		err := FixGraph(g)
		if err == nil || !strings.Contains(err.Error(), `invalid annotation "ProtoMessage" on User`) {
			t.Fatalf("error = %v, want an invalid annotation on User", err)
		}
	})

	t.Run("edge target", func(t *testing.T) {
		target := &gen.Type{
			Name:        "Target",
			Annotations: map[string]any{MessageAnnotation: map[string]any{"Generate": "yes"}},
		}
		user := &gen.Type{
			Name:  "User",
			Edges: []*gen.Edge{{Name: "target", Type: target}},
		}
		g := &gen.Graph{Nodes: []*gen.Type{user, target}}
		err := FixGraph(g)
		if err == nil || !strings.Contains(err.Error(), `invalid annotation "ProtoMessage" on Target`) {
			t.Fatalf("error = %v, want an invalid annotation on Target", err)
		}
	})
}
