package protoschema

import (
	"strings"
	"testing"

	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto/annotation"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// sourceOf returns the generated source of the file at path.
func sourceOf(t *testing.T, a *Adapter, path string) string {
	t.Helper()
	fd := a.GeneratedFileDescriptors()[path]
	if fd == nil {
		t.Fatalf("no file %s", path)
	}
	return string(Source(fd))
}

func TestProtoSource_Comments(t *testing.T) {
	a, err := LoadAdapter(loadGraph(t, "./testdata/schema/comment"))
	if err != nil {
		t.Fatal(err)
	}
	want := Header + `
syntax = "proto3";

package entpb;

option go_package = "github.com/go-sphere/entc-extensions/internal/protoschema/testdata/ent/proto/entpb";

// A note.
//
// With a second paragraph.
message Note {
  int64 id = 1;

  // Shown in lists.
  // */ syntax = "proto2";
  string title = 2;

  string body = 3;

  // The note this one answers.
  Note parent = 4;
}
`
	if got := sourceOf(t, a, "entpb/entpb.proto"); got != want {
		t.Errorf("source =\n%s\nwant\n%s", got, want)
	}
}

func TestLoadAdapter_InvalidSchemaComment(t *testing.T) {
	node := testType("User", annotation.Message(), nil, nil)
	node.Annotations[schema.Comment("").Name()] = map[string]any{"Text": 1}
	_, err := loadTestAdapter(t, node).GetMessageDescriptor("User")
	if err == nil || !strings.Contains(err.Error(), "Comment") {
		t.Errorf("error = %v, want an invalid Comment annotation", err)
	}
}

// protobuf resolves a type name from the inside out, so a name that means
// something else in the message or a surrounding package needs a leading dot.
func TestProtoSource_ShadowedTypeNames(t *testing.T) {
	edgeTo := func(name string, target *gen.Type, number int) *gen.Edge {
		return &gen.Edge{Name: name, Type: target, Unique: true, Annotations: map[string]any{FieldAnnotation: annotation.Field(number)}}
	}
	enum := annotatedField("author", field.TypeEnum, "", annotation.Field(2), annotation.Enum(map[string]int32{"human": 1}))
	enum.Enums = []gen.Enum{{Name: "Human", Value: "human"}}
	timestamp := annotatedField("ts", field.TypeJSON, "*timestamppb.Timestamp", annotation.MessageField(3, &timestamppb.Timestamp{}))

	author := testType("Author", annotation.Message(annotation.PackageName("acme.google")), nil, nil)
	other := testType("Other", annotation.Message(annotation.PackageName("acme.user")), nil, nil)
	post := testType("Post", annotation.Message(annotation.PackageName("acme.google")),
		[]*gen.Field{enum, timestamp}, []*gen.Edge{edgeTo("writer", author, 4), edgeTo("other", other, 5)})

	source := sourceOf(t, loadTestAdapter(t, author, other, post), "acme/google/google.proto")
	for _, want := range []string{
		"  Author author = 2;",
		"  .google.protobuf.Timestamp ts = 3;",
		"  .acme.google.Author writer = 4;",
		"  acme.user.Other other = 5;",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("source does not contain %q", want)
		}
	}
	if t.Failed() {
		t.Log(source)
	}
}
