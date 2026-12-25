package inspect

import (
	"go/parser"
	"go/token"
	"path"
	"reflect"
	"runtime"
	"strconv"
	"strings"

	"github.com/go-sphere/entc-extensions/internal/genfile"
)

// TypeExpr returns the Go expression for t in a file with imports, adding the
// packages of its element types.
func TypeExpr(imports *genfile.Imports, t reflect.Type) string {
	switch {
	case t.PkgPath() != "":
		return imports.Add(t.PkgPath(), PackageName(t)) + "." + t.Name()
	case t.Kind() == reflect.Pointer:
		return "*" + TypeExpr(imports, t.Elem())
	case t.Kind() == reflect.Slice:
		return "[]" + TypeExpr(imports, t.Elem())
	default:
		return t.String()
	}
}

// FuncInfo locates a top-level function.
type FuncInfo struct {
	ImportPath string // e.g., github.com/xxx/project/entconv
	Package    string // e.g., entconv
	Name       string // e.g., ToEntUser, or ToEntUser.func1 for a closure in it
}

// GetFuncInfo returns the location of fn, or the zero FuncInfo if fn is not a
// function.
func GetFuncInfo(fn any) FuncInfo {
	v := reflect.ValueOf(fn)
	if v.Kind() != reflect.Func {
		return FuncInfo{}
	}
	pc := v.Pointer()
	rf := runtime.FuncForPC(pc)
	if rf == nil {
		return FuncInfo{}
	}
	importPath, symbol, ok := splitFuncFullName(rf.Name())
	if !ok {
		return FuncInfo{}
	}
	pkg := packageNameFromSource(rf, pc)
	if pkg == "" {
		pkg = fallbackPackageName(importPath)
	}
	return FuncInfo{ImportPath: importPath, Package: pkg, Name: symbol}
}

func splitFuncFullName(full string) (importPath, symbol string, ok bool) {
	head := full
	if idx := strings.IndexAny(head, "[("); idx != -1 {
		head = head[:idx]
	}
	lastSlash := strings.LastIndex(head, "/")
	searchFrom := 0
	if lastSlash != -1 {
		searchFrom = lastSlash + 1
	}
	dotRel := strings.Index(head[searchFrom:], ".")
	if dotRel == -1 {
		return "", "", false
	}
	dot := searchFrom + dotRel
	return unescapeSymbolPath(full[:dot]), full[dot+1:], true
}

func packageNameFromSource(rf *runtime.Func, pc uintptr) string {
	file, _ := rf.FileLine(pc)
	if file == "" {
		return ""
	}
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.PackageClauseOnly)
	if err != nil || f.Name == nil {
		return ""
	}
	return f.Name.Name
}

func fallbackPackageName(importPath string) string {
	seg := path.Base(importPath)
	if isMajorVersionSuffix(seg) {
		dir := path.Dir(importPath)
		if dir != "." && dir != "/" {
			seg = path.Base(dir)
		}
	}
	if i := strings.LastIndex(seg, ".v"); i > 0 && isDigits(seg[i+2:]) {
		seg = seg[:i]
	}
	return sanitizeIdent(seg)
}

func isMajorVersionSuffix(seg string) bool {
	if len(seg) < 2 || seg[0] != 'v' || !isDigits(seg[1:]) {
		return false
	}
	n, err := strconv.Atoi(seg[1:])
	return err == nil && n >= 2
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func sanitizeIdent(s string) string {
	if s == "" {
		return ""
	}
	var b strings.Builder
	for i, r := range s {
		isLetter := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_'
		isDigit := r >= '0' && r <= '9'
		switch {
		case isLetter || (i > 0 && isDigit):
			b.WriteRune(r)
		case i == 0 && isDigit:
			b.WriteByte('_')
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	ident := b.String()
	if ident == "" || ident == "_" || token.Lookup(ident).IsKeyword() {
		return "pkg_" + ident
	}
	return ident
}

// unescapeSymbolPath reverses cmd/internal/objabi.PathToPrefix %xx escaping.
func unescapeSymbolPath(s string) string {
	if !strings.ContainsRune(s, '%') {
		return s
	}
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); {
		if s[i] == '%' && i+2 < len(s) {
			if b, err := strconv.ParseUint(s[i+1:i+3], 16, 8); err == nil {
				out = append(out, byte(b))
				i += 3
				continue
			}
		}
		out = append(out, s[i])
		i++
	}
	return string(out)
}
