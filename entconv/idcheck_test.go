package entconv

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema/field"
)

func TestCheckIDTypes(t *testing.T) {
	root := t.TempDir()
	for name, content := range map[string]string{
		"go.mod": "module example.com/proj\n",
		// The file name does not matter.
		"ent/models.go": "package ent\n\ntype User struct{ ID int64 }\n\ntype Post struct{ ID int }\n",
	} {
		name = filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	schemaDir := filepath.Join(root, "ent", "schema")
	graph := func(schemas ...string) *gen.Graph {
		g := &gen.Graph{}
		for _, name := range schemas {
			g.Nodes = append(g.Nodes, &gen.Type{Name: name, ID: &gen.Field{Type: &field.TypeInfo{Type: field.TypeInt64}}})
		}
		g.Nodes = append(g.Nodes, &gen.Type{Name: "View"})
		return g
	}

	if err := checkIDTypes(graph("User", "NotGenerated"), schemaDir, "example.com/proj/ent"); err != nil {
		t.Errorf("matching ID types: %v", err)
	}
	err := checkIDTypes(graph("User", "Post"), schemaDir, "example.com/proj/ent")
	want := IDTypeMismatchError{Entity: "Post", ExpectedType: "int64", ActualType: "int"}
	if got, ok := errors.AsType[*IDTypeMismatchError](err); !ok || *got != want {
		t.Errorf("got %v, want %v", err, &want)
	}
	for _, pkg := range []string{"example.com/proj/missing", "example.com/project/ent"} {
		if err := checkIDTypes(graph("Post"), schemaDir, pkg); err != nil {
			t.Errorf("package %s: %v", pkg, err)
		}
	}
}
