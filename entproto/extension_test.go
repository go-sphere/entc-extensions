package entproto

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto/annotation"
	"github.com/go-sphere/entc-extensions/internal/protoschema"
)

func TestSkippedSchemasWarning(t *testing.T) {
	got := skippedSchemasWarning([]string{"User", "Group"})
	if !strings.Contains(got, "Group, User") {
		t.Fatalf("warning does not list all schemas in sorted order: %s", got)
	}
	if !strings.Contains(got, "annotation.Message") {
		t.Fatalf("warning does not mention the missing annotation: %s", got)
	}
}

func TestSkippedSchemasWarning_SortsInput(t *testing.T) {
	got := skippedSchemasWarning([]string{"Zeta", "Alpha"})
	if !strings.Contains(got, "Alpha, Zeta") {
		t.Fatalf("warning is not sorted: %s", got)
	}
}

func TestGenerate_ReportsFailingSchemaAndWarnsOnlyForUnannotated(t *testing.T) {
	g := &gen.Graph{
		Nodes: []*gen.Type{
			testType("Bad", annotation.Message(), &gen.Field{
				Name: "blob", Type: &field.TypeInfo{Type: field.TypeJSON, Ident: "map[string]any"},
				Annotations: map[string]any{protoschema.FieldAnnotation: annotation.Field(2)},
			}),
		},
		Config: &gen.Config{Package: "example.com/app/ent", Target: t.TempDir()},
	}
	err := (&Extension{}).generate(g)
	if err == nil || !strings.Contains(err.Error(), "schema Bad") {
		t.Fatalf("generate error = %v, want it to name schema Bad", err)
	}

	unannotated := testType("Plain", nil)
	g = &gen.Graph{
		Nodes:  []*gen.Type{testType("Hidden", annotation.SkipGen()), unannotated},
		Config: &gen.Config{Package: "example.com/app/ent", Target: t.TempDir()},
	}
	stderr := captureStderr(t, func() {
		if err := (&Extension{}).generate(g); err != nil {
			t.Fatalf("generate failed: %v", err)
		}
	})
	if !strings.Contains(stderr, "Plain") || strings.Contains(stderr, "Hidden") {
		t.Fatalf("warning = %q, want it to list Plain but not the SkipGen schema Hidden", stderr)
	}
}

// Renaming a protobuf package must not leave the old file behind, where buf
// would still compile it.
func TestGenerate_DeletesStaleProtoFiles(t *testing.T) {
	dir := t.TempDir()
	generate := func(pkg string) error {
		node := testType("User", annotation.Message(annotation.PackageName(pkg)))
		g := &gen.Graph{Nodes: []*gen.Type{node}, Config: &gen.Config{Package: "example.com/app/ent"}}
		return (&Extension{protoDir: dir}).generate(g)
	}
	mine := filepath.Join(dir, "acme", "api", "api.proto")
	if err := os.MkdirAll(filepath.Dir(mine), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mine, []byte("syntax = \"proto3\";\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, pkg := range []string{"acme.old", "acme.new"} {
		if err := generate(pkg); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "acme", "old", "old.proto")); !os.IsNotExist(err) {
		t.Errorf("stale file: Stat error = %v, want not exist", err)
	}
	for _, name := range []string{mine, filepath.Join(dir, "acme", "new", "new.proto")} {
		if _, err := os.Stat(name); err != nil {
			t.Error(err)
		}
	}
	if err := generate("acme.api"); err == nil {
		t.Error("generate replaced a handwritten .proto file")
	}
}

func testType(name string, msg any, fields ...*gen.Field) *gen.Type {
	return &gen.Type{
		Name:        name,
		ID:          &gen.Field{Name: "id", Type: &field.TypeInfo{Type: field.TypeInt64}},
		Fields:      fields,
		Annotations: map[string]any{protoschema.MessageAnnotation: msg},
	}
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = orig }()
	fn()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}
