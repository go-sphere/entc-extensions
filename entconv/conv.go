package entconv

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"slices"
	"strings"

	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto"
	"github.com/go-sphere/entc-extensions/internal/genfile"
)

// GenerateConverterFile writes one converter file per ent schema that has a
// protobuf message, named after the lower-cased schema (user.go for User), into
// opts.OutDir, creating it if needed.
//
// It owns the files in OutDir that carry its "Code generated" header: it
// overwrites them and deletes the ones it no longer generates. Other files are
// kept, and GenerateConverterFile fails rather than overwrite one.
//
// GenerateConverterFile loads the ent schema (compiling it with go/packages),
// parses opts.ProtoFile, and checks that they match before it writes anything.
// Errors include [*RequiredOptionError], [*InvalidIDTypeError],
// [*IDTypeMismatchError], [*MissingProtoMessagesError],
// [*ProtoFieldContractError], [*EnumConstMissingError], and
// [*UnsupportedFieldError]; use errors.As to inspect them.
func GenerateConverterFile(opts *Options) error {
	files, err := generate(opts)
	if err != nil {
		return err
	}
	if err := (genfile.Kind{Header: header, Ext: ".go"}).Write(opts.OutDir, files); err != nil {
		return fmt.Errorf("entconv: %w", err)
	}
	return nil
}

// generate returns the converter files keyed by base name.
func generate(opts *Options) (map[string][]byte, error) {
	if err := opts.validate(); err != nil {
		return nil, err
	}
	graph, err := entc.LoadGraph(opts.SchemaPath, &gen.Config{
		Package: opts.EntPackagePath,
		IDType:  &field.TypeInfo{Type: idTypes[opts.IDType]},
	})
	if err != nil {
		return nil, fmt.Errorf("entconv: loading ent graph: %w", err)
	}
	if opts.AutoFill {
		if err := entproto.FixGraph(graph); err != nil {
			return nil, err
		}
	}
	if err := checkIDTypes(graph, opts.SchemaPath, opts.EntPackagePath); err != nil {
		return nil, err
	}
	pb, err := parseProtoFile(opts.ProtoFile)
	if err != nil {
		return nil, fmt.Errorf("entconv: parsing proto file: %w", err)
	}

	nodes, err := matchNodes(graph, pb)
	if missing, ok := errors.AsType[*MissingProtoMessagesError](err); ok && opts.MissingProtoPolicy == MissingProtoPolicyWarn {
		if opts.WarningHandler != nil {
			opts.WarningHandler(missing)
		} else {
			fmt.Fprintln(os.Stderr, missing)
		}
	} else if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		return nil, errors.New("entconv: no ent schema has a proto message")
	}

	adapter, err := entproto.LoadAdapter(graph)
	if err != nil {
		return nil, err
	}
	files := make(map[string][]byte, len(nodes))
	for _, node := range nodes {
		fields, err := adapter.FieldMap(node.Name)
		if err != nil {
			return nil, err
		}
		if err := checkProtoFields(node, fields, pb); err != nil {
			return nil, err
		}
		content, err := converterFile(opts, pb.name, node, fields.Fields())
		if err != nil {
			return nil, err
		}
		files[strings.ToLower(node.Name)+".go"] = content
	}
	return files, nil
}

// matchNodes returns the schemas that have a message in pb. If others should have
// one, it also returns a [*MissingProtoMessagesError].
func matchNodes(graph *gen.Graph, pb *protoFile) ([]*gen.Type, error) {
	var nodes []*gen.Type
	var missing []string
	for _, node := range graph.Nodes {
		skip, err := entproto.IsSkipGen(node)
		if err != nil {
			return nil, err
		}
		switch _, ok := pb.messages[node.Name]; {
		case skip:
		case ok:
			nodes = append(nodes, node)
		default:
			missing = append(missing, node.Name)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return nodes, &MissingProtoMessagesError{Missing: missing}
	}
	return nodes, nil
}

// protoFile holds the declarations of a .pb.go file.
type protoFile struct {
	name     string                       // package name
	messages map[string]map[string]string // struct name -> field name -> Go type
	consts   map[string]bool
}

func parseProtoFile(filePath string) (*protoFile, error) {
	file, err := parser.ParseFile(token.NewFileSet(), filePath, nil, 0)
	if err != nil {
		return nil, err
	}
	pb := &protoFile{
		name:     file.Name.Name,
		messages: structFieldTypes(file),
		consts:   make(map[string]bool),
	}
	for _, decl := range file.Decls {
		if decl, ok := decl.(*ast.GenDecl); ok && decl.Tok == token.CONST {
			for _, spec := range decl.Specs {
				for _, name := range spec.(*ast.ValueSpec).Names {
					pb.consts[name.Name] = true
				}
			}
		}
	}
	return pb, nil
}

// structFieldTypes returns the Go type of every named field of the top-level
// structs in file.
func structFieldTypes(file *ast.File) map[string]map[string]string {
	structs := make(map[string]map[string]string)
	for _, decl := range file.Decls {
		decl, ok := decl.(*ast.GenDecl)
		if !ok || decl.Tok != token.TYPE {
			continue
		}
		for _, spec := range decl.Specs {
			spec := spec.(*ast.TypeSpec)
			st, ok := spec.Type.(*ast.StructType)
			if !ok {
				continue
			}
			fields := make(map[string]string)
			for _, f := range st.Fields.List {
				for _, name := range f.Names {
					fields[name.Name] = types.ExprString(f.Type)
				}
			}
			structs[spec.Name.Name] = fields
		}
	}
	return structs
}

// checkProtoFields verifies that pb was generated from the current schema: the
// struct fields and enum constants the converter uses exist and have the
// expected types.
func checkProtoFields(node *gen.Type, fields entproto.FieldMap, pb *protoFile) error {
	actualFields := pb.messages[node.Name]
	for _, d := range fields.Fields() {
		name, expected := d.PbStructField(), d.PbGoType()
		if actual := actualFields[name]; unqualified(actual) != expected {
			return &ProtoFieldContractError{Message: node.Name, Field: name, Expected: expected, Actual: actual}
		}
		if !d.IsEntEnum() {
			continue
		}
		for _, v := range d.EntField.Enums {
			constName, err := d.PbEnumValueConstName(v.Value)
			if err != nil {
				return err
			}
			if !pb.consts[constName] {
				return &EnumConstMissingError{Message: node.Name, Field: name, Const: constName}
			}
		}
	}
	return nil
}

// unqualified removes the package from a type, keeping pointers and slices:
// "[]*pb.User" becomes "[]*User".
func unqualified(typ string) string {
	i := strings.LastIndexAny(typ, "*]") + 1
	return typ[:i] + typ[max(i, strings.LastIndex(typ, ".")+1):]
}
