package entconv

import (
	"fmt"
	"path"
	"runtime/debug"

	"entgo.io/ent/schema/field"
)

// Options configures converter generation. Start from [DefaultOptions] and
// change what differs; a zero Options fails validation. Relative paths are
// resolved against the process working directory.
type Options struct {
	// SchemaPath is the ent schema directory passed to entc.LoadGraph.
	// Required.
	SchemaPath string
	// EntPackagePath is the import path of the generated ent package, for
	// example "example.com/app/ent". Required.
	EntPackagePath string
	// IDType is the Go type of ent ID fields: "int", "int64", "uint",
	// "uint64", or "string"; empty means "int64". It must match the
	// gen.Config.IDType used for ent code generation. When the generated ent
	// package is found on disk, a mismatch is an error.
	IDType string
	// ProtoFile is the path of the .pb.go file that declares the protobuf
	// message structs and enum constants. Required.
	ProtoFile string
	// ProtoPackagePath is the import path of the package containing
	// ProtoFile. Required.
	ProtoPackagePath string
	// ConvPackage is the package name of the generated converter code.
	// Required.
	ConvPackage string
	// OutDir is the directory of the generated converter code. Required.
	OutDir string
	// AllowMissingMessages leaves out ent schemas that have no message of the
	// same name in ProtoFile and lists them on standard error. By default they
	// fail generation.
	AllowMissingMessages bool
	// AutoFill must be set if the .proto files are generated with
	// entproto.WithAutoFill.
	AutoFill bool
}

// DefaultOptions returns a new Options for the go-sphere scaffold layout,
// relative to the working directory and the main module path M of the running
// binary (empty when build information is unavailable):
//
//	SchemaPath:         "./internal/pkg/database/schema"
//	EntPackagePath:     M + "/internal/pkg/database/ent"
//	IDType:             "int64"
//	ProtoFile:          "./api/entpb/entpb.pb.go"
//	ProtoPackagePath:   M + "/api/entpb"
//	ConvPackage:        "entmap"
//	OutDir:             "./internal/pkg/render/entmap"
//
// The module-derived paths are correct when the generator is a main package of
// the same module, run with go run from the module root.
func DefaultOptions() *Options {
	var modulePath string
	if info, ok := debug.ReadBuildInfo(); ok {
		modulePath = info.Main.Path
	}
	return &Options{
		SchemaPath:       "./internal/pkg/database/schema",
		EntPackagePath:   path.Join(modulePath, "internal/pkg/database/ent"),
		IDType:           "int64",
		ProtoFile:        "./api/entpb/entpb.pb.go",
		ProtoPackagePath: path.Join(modulePath, "api/entpb"),
		ConvPackage:      "entmap",
		OutDir:           "./internal/pkg/render/entmap",
	}
}

var idTypes = map[string]field.Type{
	"":       field.TypeInt64,
	"int":    field.TypeInt,
	"int64":  field.TypeInt64,
	"uint":   field.TypeUint,
	"uint64": field.TypeUint64,
	"string": field.TypeString,
}

func (o *Options) validate() error {
	for _, required := range []struct{ name, value string }{
		{"SchemaPath", o.SchemaPath},
		{"EntPackagePath", o.EntPackagePath},
		{"ProtoFile", o.ProtoFile},
		{"ProtoPackagePath", o.ProtoPackagePath},
		{"ConvPackage", o.ConvPackage},
		{"OutDir", o.OutDir},
	} {
		if required.value == "" {
			return fmt.Errorf("entconv: required option %s is empty", required.name)
		}
	}
	if _, ok := idTypes[o.IDType]; !ok {
		return fmt.Errorf("entconv: unsupported IDType %q; valid values are int, int64, uint, uint64, and string", o.IDType)
	}
	return nil
}
