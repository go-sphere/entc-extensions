package entproto_test

import (
	"fmt"
	"log"

	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
	"github.com/go-sphere/entc-extensions/entproto"
)

// This example wires the extension into an entc program. It is compile-only
// because entc.Generate writes the ent package and .proto files to disk.
func ExampleNewExtension() {
	ext, err := entproto.NewExtension(
		entproto.WithProtoDir("./proto"),
		entproto.WithAutoFill(),
	)
	if err != nil {
		log.Fatal(err)
	}
	err = entc.Generate("./ent/schema", &gen.Config{
		Target:  "./ent",
		Package: "example.com/app/ent",
	}, entc.Extensions(ext))
	if err != nil {
		log.Fatal("running ent codegen: ", err)
	}
}

// This example builds descriptors from a schema directory without writing
// files, and inspects how protobuf fields map back to the ent schema.
func ExampleLoadAdapter() {
	graph, err := entc.LoadGraph("./testdata/schema/multipkg", &gen.Config{
		Package: "example.com/app/ent",
	})
	if err != nil {
		log.Fatal(err)
	}
	adapter, err := entproto.LoadAdapter(graph)
	if err != nil {
		log.Fatal(err)
	}
	message, err := adapter.GetMessageDescriptor("Group")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(message.FullName())

	fields, err := adapter.FieldMap("Group")
	if err != nil {
		log.Fatal(err)
	}
	for _, f := range fields.Fields() {
		fmt.Println("field:", f.PbStructField())
	}
	for _, e := range fields.Edges() {
		fmt.Println("edge:", e.PbStructField(), "->", e.PbField.Message.Desc.FullName())
	}
	// Output:
	// acme.group.v1.Group
	// field: Id
	// field: Name
	// edge: Members -> acme.user.v1.User
	// edge: Owner -> acme.user.v1.User
}
