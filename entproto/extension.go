package entproto

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"slices"
	"strings"

	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
	"github.com/go-sphere/entc-extensions/internal/genfile"
)

// ExtensionOption configures an [Extension] created by [NewExtension].
type ExtensionOption func(*Extension)

// NewExtension returns an [Extension] configured by opts, applied in order;
// when an option is repeated, the last one wins. With no options, .proto files
// are written to <gen.Config.Target>/proto and only schemas annotated with
// annotation.Message are generated.
//
// The returned error is currently always nil; callers should still check it.
// Pass the extension to [entgo.io/ent/entc.Extensions].
func NewExtension(opts ...ExtensionOption) (*Extension, error) {
	e := &Extension{}
	for _, opt := range opts {
		opt(e)
	}
	return e, nil
}

// Extension is an [entgo.io/ent/entc.Extension] that generates .proto files
// from an ent schema. Create it with [NewExtension]; the zero value behaves
// like NewExtension() with no options.
//
// Its hook first runs the wrapped ent generator, so ent's own code is written
// before any .proto file. It then, in order: applies [FixGraph] when
// [WithAutoFill] is set, builds descriptors with [LoadAdapter], and writes one
// .proto file per protobuf package. Schemas without an annotation.Message (or
// with annotation.SkipGen) are omitted; unless AutoFill is enabled, those without
// any Message annotation are listed in a warning on standard error. Any schema
// that fails to convert aborts generation with an error prefixed "entproto:";
// files written by ent itself are not rolled back.
//
// The extension owns the files under the proto directory that carry its "Code
// generated" header: it overwrites them and deletes the ones it no longer
// generates, for example after a package was renamed. Two ent schemas therefore
// need separate proto directories. Other files are kept, and generation fails
// rather than overwrite one.
//
// Use within an entc.go file:
//
//	func main() {
//		ext, err := entproto.NewExtension()
//		if err != nil {
//			log.Fatal(err)
//		}
//		if err := entc.Generate("./schema",
//			&gen.Config{},
//			entc.Extensions(ext),
//		); err != nil {
//			log.Fatal("running ent codegen:", err)
//		}
//	}
type Extension struct {
	entc.DefaultExtension
	protoDir string
	autoFill bool
}

// WithProtoDir sets the root directory for generated .proto files. A relative
// dir is resolved against the process working directory. An empty dir keeps
// the default, path.Join(gen.Config.Target, "proto"). Package a.b.c is written
// to <dir>/a/b/c/c.proto. See [Extension] for the files it deletes from dir.
func WithProtoDir(dir string) ExtensionOption {
	return func(e *Extension) {
		e.protoDir = dir
	}
}

// WithAutoFill makes the extension call [FixGraph] before generating, so
// schemas and members without entproto annotations are annotated
// automatically: every schema without a annotation.Message annotation gets one
// (proto package "entpb"), the ID gets field number 1, and each other field or
// edge without annotation.Field or annotation.Skip gets a number derived from a stable hash of
// its schema, kind, and name. Existing annotations are kept; schemas marked
// with annotation.SkipGen are left untouched. A hash collision with an existing number
// fails generation and must be resolved by annotating the colliding members
// explicitly. Unannotated edges to annotation.SkipGen schemas are marked with annotation.Skip.
// AutoFill also suppresses the warning about unannotated schemas.
func WithAutoFill() ExtensionOption {
	return func(e *Extension) {
		e.autoFill = true
	}
}

// Hooks implements [entgo.io/ent/entc.Extension]. It returns a single hook
// that performs the generation described on [Extension].
func (e *Extension) Hooks() []gen.Hook {
	return []gen.Hook{e.hook()}
}

func (e *Extension) hook() gen.Hook {
	return func(next gen.Generator) gen.Generator {
		return gen.GenerateFunc(func(g *gen.Graph) error {
			// Because Generate has side effects (it is writing to the filesystem under gen.Config.Target),
			// we first run all generators, and only then invoke our code. This isn't great, and there's an
			// [open issue](https://github.com/ent/ent/issues/1311) to support this use-case better.
			err := next.Generate(g)
			if err != nil {
				return err
			}
			if e.autoFill {
				if err := FixGraph(g); err != nil {
					return err
				}
			}
			return e.generate(g)
		})
	}
}

func (e *Extension) generate(g *gen.Graph) error {
	entProtoDir := path.Join(g.Target, "proto")
	if e.protoDir != "" {
		entProtoDir = e.protoDir
	}
	adapter, err := LoadAdapter(g)
	if err != nil {
		return fmt.Errorf("entproto: failed parsing ent graph: %w", err)
	}
	var errs []error
	var unannotated []string
	for _, node := range g.Nodes {
		_, err := adapter.GetMessageDescriptor(node.Name)
		switch {
		case err == nil:
		case !errors.Is(err, ErrSchemaSkipped):
			errs = append(errs, fmt.Errorf("schema %s: %w", node.Name, err))
		case !e.autoFill && node.Annotations[MessageAnnotation] == nil:
			// Without AutoFill a schema lacking an annotation.Message
			// is silently absent from every .proto file; warn so a forgotten
			// annotation does not go unnoticed. SkipGen is deliberate.
			unannotated = append(unannotated, node.Name)
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("entproto: failed parsing some schemas: %w", errors.Join(errs...))
	}
	if len(unannotated) > 0 {
		fmt.Fprintln(os.Stderr, skippedSchemasWarning(unannotated))
	}
	files := make(map[string][]byte)
	for name, fd := range adapter.GeneratedFileDescriptors() {
		files[name] = protoSource(fd)
	}
	if err := (genfile.Kind{Header: protoHeader, Ext: ".proto", Recursive: true}).Write(entProtoDir, files); err != nil {
		return fmt.Errorf("entproto: failed writing .proto files: %w", err)
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}

// skippedSchemasWarning renders the stderr warning listing schemas that will not
// appear in any generated .proto file because they lack an entproto.Message
// annotation (AutoFill disabled).
func skippedSchemasWarning(skipped []string) string {
	slices.Sort(skipped)
	return "entproto: warning: schema(s) " + strings.Join(skipped, ", ") +
		" have no annotation.Message and will not appear in any generated .proto file"
}
