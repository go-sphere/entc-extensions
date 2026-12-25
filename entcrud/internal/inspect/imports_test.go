package inspect

import (
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/go-sphere/entc-extensions/internal/genfile"
)

func TestGetFuncInfo_AndFallbacks(t *testing.T) {
	info := GetFuncInfo(TestGetFuncInfo_AndFallbacks)
	if info.Package != "inspect" || info.Name != "TestGetFuncInfo_AndFallbacks" {
		t.Fatalf("unexpected GetFuncInfo: %+v", info)
	}
	if !strings.HasSuffix(info.ImportPath, "/entcrud/internal/inspect") {
		t.Fatalf("unexpected ImportPath: %+v", info)
	}

	p, sym, ok := splitFuncFullName("example.com/my-pkg/v2.Convert")
	if !ok || p != "example.com/my-pkg/v2" || sym != "Convert" {
		t.Fatalf("splitFuncFullName(/v2) = (%q, %q, %v)", p, sym, ok)
	}
	p, sym, ok = splitFuncFullName("gopkg.in/foo%2ev2.Convert")
	if !ok || p != "gopkg.in/foo.v2" || sym != "Convert" {
		t.Fatalf("splitFuncFullName(escaped) = (%q, %q, %v)", p, sym, ok)
	}
	p, sym, ok = splitFuncFullName("example.com/pkg.Convert[example.com/other/sub.T]")
	if !ok || p != "example.com/pkg" || sym != "Convert[example.com/other/sub.T]" {
		t.Fatalf("splitFuncFullName(generic) = (%q, %q, %v)", p, sym, ok)
	}

	if got := fallbackPackageName("example.com/my-conv/v2"); got != "my_conv" {
		t.Fatalf("fallbackPackageName(/my-conv/v2) = %q, want my_conv", got)
	}
	if got := fallbackPackageName("example.com/pkg/v12"); got != "pkg" {
		t.Fatalf("fallbackPackageName(/pkg/v12) = %q, want pkg", got)
	}
	if got := fallbackPackageName("gopkg.in/yaml.v3"); got != "yaml" {
		t.Fatalf("fallbackPackageName(yaml.v3) = %q, want yaml", got)
	}
}

func TestTypeExpr(t *testing.T) {
	imports := genfile.NewImports("url")
	tests := []struct {
		typ  reflect.Type
		want string
	}{
		{reflect.TypeFor[int32](), "int32"},
		{reflect.TypeFor[[]byte](), "[]uint8"},
		{reflect.TypeFor[url.URL](), "url2.URL"},
		{reflect.TypeFor[[]*strings.Builder](), "[]*strings.Builder"},
	}
	for _, tt := range tests {
		if got := TypeExpr(imports, tt.typ); got != tt.want {
			t.Errorf("TypeExpr(%v) = %q, want %q", tt.typ, got, tt.want)
		}
	}
}
