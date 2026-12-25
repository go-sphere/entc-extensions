package bind

import (
	_ "embed"
	"strings"
)

//go:embed options.go
var optionsSource string

// OptionsFile returns options.go of this package as a generated file of package
// pkgName.
func OptionsFile(pkgName string) []byte {
	return []byte(Header + "\npackage " + pkgName + strings.TrimPrefix(optionsSource, "package bind"))
}
