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
	"github.com/go-sphere/entc-extensions/internal/genfile"
	"github.com/go-sphere/entc-extensions/internal/protoschema"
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
// Errors name the schema and field that need a change.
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
		if err := protoschema.FixGraph(graph); err != nil {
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

	nodes, missing, err := matchNodes(graph, pb)
	if err != nil {
		return nil, err
	}
	if len(missing) > 0 {
		err := fmt.Errorf("entconv: missing proto messages for ent types: %s", strings.Join(missing, ", "))
		if !opts.AllowMissingMessages {
			return nil, err
		}
		fmt.Fprintln(os.Stderr, err)
	}
	if len(nodes) == 0 {
		return nil, errors.New("entconv: no ent schema has a proto message")
	}

	adapter, err := protoschema.LoadAdapter(graph)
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

// matchNodes returns the schemas that have a message in pb, and the names of the
// others that should have one, sorted.
func matchNodes(graph *gen.Graph, pb *protoFile) (nodes []*gen.Type, missing []string, err error) {
	for _, node := range graph.Nodes {
		skip, err := protoschema.IsSkipGen(node)
		if err != nil {
			return nil, nil, err
		}
		switch _, ok := pb.messages[node.Name]; {
		case skip:
		case ok:
			nodes = append(nodes, node)
		default:
			missing = append(missing, node.Name)
		}
	}
	slices.Sort(missing)
	return nodes, missing, nil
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
func checkProtoFields(node *gen.Type, fields protoschema.FieldMap, pb *protoFile) error {
	actualFields := pb.messages[node.Name]
	for _, d := range fields.Fields() {
		name, expected := d.PbStructField(), d.PbGoType()
		if actual := actualFields[name]; unqualified(actual) != expected {
			if actual == "" {
				actual = "none"
			}
			return fmt.Errorf("entconv: field %s of proto message %s has Go type %s, expected %s; regenerate the .pb.go file if it is stale",
				name, node.Name, actual, expected)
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
				return fmt.Errorf("entconv: enum constant %s of field %s of proto message %s is not declared in the .pb.go file; regenerate it if it is stale",
					constName, name, node.Name)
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
