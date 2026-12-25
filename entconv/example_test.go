package entconv_test

import (
	"fmt"
	"log"
	"os"

	"github.com/go-sphere/entc-extensions/entconv"
)

// This example generates converter files for a small fixture schema into a
// temporary directory, the same way an entconv main program would.
func ExampleGenerateConverterFile() {
	outDir, err := os.MkdirTemp("", "entmap")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(outDir) }()

	opts := entconv.DefaultOptions()
	opts.SchemaPath = "./testdata/fixtures/schema"
	opts.EntPackagePath = "example.com/project/ent"
	opts.ProtoFile = "./testdata/fixtures/pb/fixture.pb.go"
	opts.ProtoPackagePath = "github.com/go-sphere/entc-extensions/entconv/testdata/fixtures/pb"
	opts.OutDir = outDir
	if err := entconv.GenerateConverterFile(opts); err != nil {
		log.Fatal(err)
	}

	entries, err := os.ReadDir(outDir)
	if err != nil {
		log.Fatal(err)
	}
	for _, entry := range entries {
		fmt.Println(entry.Name())
	}
	// Output:
	// post.go
	// user.go
}
