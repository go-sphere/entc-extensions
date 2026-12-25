// Package entconv generates Go functions that convert between ent entities and
// the protobuf messages produced from them by
// [github.com/go-sphere/entc-extensions/entproto].
//
// For every ent schema T that has a message of the same name in the compiled
// .pb.go file, the generated code provides
//
//	func ToProtoT(e *ent.T) (*pb.T, error)
//	func ToEntT(v *pb.T) (*ent.T, error)
//
// and, for each enum field, the helpers ToProtoT_Field and ToEntT_Field.
//
// entconv is a plain code generator, not an entc extension. Run it from its own
// program after the ent code and the .pb.go file exist; the entry point is
// [GenerateConverterFile].
//
// # Usage
//
// With the scaffold layout described at [DefaultOptions], run from the module
// root:
//
//	func main() {
//		if err := entconv.GenerateConverterFile(entconv.DefaultOptions()); err != nil {
//			log.Fatal(err)
//		}
//	}
//
// For any other layout, change the options that differ:
//
//	opts := entconv.DefaultOptions()
//	opts.SchemaPath = "./ent/schema"
//	opts.EntPackagePath = "example.com/app/ent"
//	err := entconv.GenerateConverterFile(opts)
//
// # Conversions
//
//   - Numbers, strings, and bytes use a Go conversion, also for a GoType with
//     such an underlying type.
//   - time.Time is converted to and from Unix seconds, and
//     [github.com/google/uuid.UUID] to and from its text form. The zero value of
//     either converts to 0 or "" and back. ToEntT fails for an invalid UUID.
//   - A nillable ent field maps to a proto3 optional field: nil converts to an
//     absent value and back, and a zero value stays present.
//   - Enum values are looked up in a table. An empty ent value and the
//     protobuf value 0 convert to each other; any other value that is not in the
//     schema makes ToProtoT and ToEntT fail. The enum helpers return the empty
//     value for it instead.
//   - JSON slices and the types of annotation.MessageField and
//     annotation.EnumField are assigned as they are, so both structs share them.
//
// ToProtoT leaves out fields marked Sensitive; ToEntT converts them. Edges are not
// converted. Fields of other types, such as those that implement driver.Valuer,
// fail generation with [*UnsupportedFieldError] unless
// they are annotated with annotation.Skip.
//
// # Requirements
//
//   - The schema must carry the entproto annotations that the .proto file was
//     generated from; see [Options.AutoFill].
//   - [Options.IDType] must match the gen.Config.IDType used for ent.
//   - [Options.ProtoFile] must declare the message structs and enum constants of
//     all schemas. It is parsed, not type-checked. For a schema with several
//     protobuf packages, run the generator once per package, with
//     [MissingProtoPolicyWarn] and a separate [Options.OutDir].
//   - The generated code needs Go 1.26.
//
// # Related packages
//
// [github.com/go-sphere/entc-extensions/entcrud] generates helpers that copy
// protobuf request messages into ent create/update builders instead of
// converting whole entities.
package entconv
