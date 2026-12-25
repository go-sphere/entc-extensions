package genfile

import (
	"fmt"
	"go/format"
	"go/types"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// GoSource returns the formatted Go file of package pkg with imports and body.
func GoSource(header, pkg string, imports *Imports, body string) ([]byte, error) {
	source := fmt.Sprintf("%s\npackage %s\n\nimport (\n%s\n)\n\n%s", header, pkg, strings.Join(imports.specs(), "\n"), body)
	return format.Source([]byte(source))
}

// Imports names the packages that a generated Go file imports.
type Imports struct {
	names map[string]string // import path -> name
	used  map[string]bool
}

// NewImports returns an empty Imports that gives no package a reserved name,
// such as that of a local variable, or a predeclared one.
func NewImports(reserved ...string) *Imports {
	s := &Imports{names: make(map[string]string), used: make(map[string]bool)}
	for _, name := range slices.Concat(types.Universe.Names(), reserved) {
		s.used[name] = true
	}
	return s
}

// Add imports the package at pkgPath, whose package name is name, and returns
// the identifier the file must use for it: name, or name with a number if that
// is taken.
func (s *Imports) Add(pkgPath, name string) string {
	if existing, ok := s.names[pkgPath]; ok {
		return existing
	}
	unique := name
	for i := 2; s.used[unique]; i++ {
		unique = name + strconv.Itoa(i)
	}
	s.names[pkgPath] = unique
	s.used[unique] = true
	return unique
}

// majorVersion matches the last element of a path such as example.com/api/v2,
// whose package is usually named after the element before it.
var majorVersion = regexp.MustCompile(`^v[0-9]+$`)

// specs returns the lines of the import declaration, the standard library first.
func (s *Imports) specs() []string {
	var std, others []string
	for _, pkgPath := range slices.Sorted(maps.Keys(s.names)) {
		spec, name := strconv.Quote(pkgPath), s.names[pkgPath]
		if name != path.Base(pkgPath) || majorVersion.MatchString(name) {
			spec = name + " " + spec
		}
		if host, _, _ := strings.Cut(pkgPath, "/"); strings.Contains(host, ".") {
			others = append(others, spec)
		} else {
			std = append(std, spec)
		}
	}
	return slices.Concat(std, []string{""}, others)
}
