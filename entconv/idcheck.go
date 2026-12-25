package entconv

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"entgo.io/ent/entc/gen"
	"golang.org/x/mod/modfile"
)

// checkIDTypes compares the ID types of graph with the generated ent package
// entPackage, which the converters are compiled against. It checks nothing if
// that package is not generated yet or belongs to another module than
// schemaDir.
func checkIDTypes(graph *gen.Graph, schemaDir, entPackage string) error {
	entDir, err := packageDir(schemaDir, entPackage)
	if err != nil || entDir == "" {
		return err
	}
	files, err := filepath.Glob(filepath.Join(entDir, "*.go"))
	if err != nil {
		return err
	}
	idTypes := make(map[string]string)
	for _, name := range files {
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			return fmt.Errorf("entconv: parsing generated ent package: %w", err)
		}
		for structName, fields := range structFieldTypes(file) {
			idTypes[structName] = fields["ID"]
		}
	}
	for _, node := range graph.Nodes {
		if node.ID == nil { // view or edge schema with a composite ID
			continue
		}
		expected, actual := node.ID.Type.String(), idTypes[node.Name]
		if actual != "" && unqualified(actual) != unqualified(expected) {
			return fmt.Errorf("entconv: ent type %s has an ID of Go type %s, but the converter would be generated for %s; set the IDType option to match",
				node.Name, actual, expected)
		}
	}
	return nil
}

// packageDir returns the directory of the package importPath, or "" if it is
// not in the module that contains dir.
func packageDir(dir, importPath string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil {
			rel, ok := strings.CutPrefix(importPath+"/", modfile.ModulePath(mod)+"/")
			if !ok {
				return "", nil
			}
			return filepath.Join(dir, filepath.FromSlash(rel)), nil
		}
		parent := filepath.Dir(dir)
		if !os.IsNotExist(err) || parent == dir {
			return "", fmt.Errorf("entconv: finding the module of %s: %w", dir, err)
		}
		dir = parent
	}
}
