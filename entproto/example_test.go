package entproto_test

import (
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
