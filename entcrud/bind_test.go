package entcrud

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/go-sphere/entc-extensions/entcrud/conf"
	"github.com/go-sphere/entc-extensions/entcrud/internal/bind"
)

type nameTarget struct {
	Name string
}

type nameCreate struct{}

func (nameCreate) SetName(string) {}

type Option struct{ Name string }

// A schema named HostLinux must not produce host_linux.go, which the go command
// builds only on Linux, nor LoadTest load_test.go.
type (
	HostLinux struct{ Name string }
	LoadTest  struct{ Name string }
)

func TestBindFiles_Output(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "entbind")
	cfg := conf.NewFilesConf(dir, "entbind",
		conf.NewEntity(HostLinux{}, nameTarget{}, []any{nameCreate{}}),
		conf.NewEntity(LoadTest{}, nameTarget{}, []any{nameCreate{}}),
		conf.NewEntity(LoadTest{}, nameTarget{}, []any{nameCreate{}}),
		conf.NewEntity(Option{}, nameTarget{}, nil),
	)
	if err := BindFiles(cfg); err != nil {
		t.Fatalf("BindFiles failed: %v", err)
	}
	want := []string{"hostlinux.go", "loadtest.go", "loadtest_1.go", "options.go"}
	if got := slices.Sorted(maps.Keys(readDir(t, dir))); !slices.Equal(got, want) {
		t.Fatalf("files = %v, want %v", got, want)
	}

	cfg.Entities = cfg.Entities[:1]
	if err := BindFiles(cfg); err != nil {
		t.Fatalf("BindFiles failed: %v", err)
	}
	want = []string{"hostlinux.go", "options.go"}
	if got := slices.Sorted(maps.Keys(readDir(t, dir))); !slices.Equal(got, want) {
		t.Fatalf("files after removing an entity = %v, want %v", got, want)
	}
}

func TestBindFiles_FailureLeavesOutputAlone(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "old.go"), []byte(bind.Header+"\npackage entbind\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	type badTarget struct{ Name []int }
	err := BindFiles(conf.NewFilesConf(dir, "entbind",
		conf.NewEntity(HostLinux{}, badTarget{}, []any{nameCreate{}, nameCreate{}}),
		conf.NewEntity(LoadTest{}, badTarget{}, []any{nameCreate{}}),
	))
	list, ok := errors.AsType[*conf.TypeMismatchListError](err)
	if !ok {
		t.Fatalf("error = %v, want *conf.TypeMismatchListError", err)
	}
	if len(list.Items) != 2 || list.Items[0].Entity != "HostLinux" || list.Items[1].Entity != "LoadTest" {
		t.Errorf("items = %+v, want one for each entity", list.Items)
	}
	if got := slices.Collect(maps.Keys(readDir(t, dir))); !slices.Equal(got, []string{"old.go"}) {
		t.Errorf("files = %v, want only old.go", got)
	}
}

func TestBindFiles_ImportAliasDoesNotShadowLocals(t *testing.T) {
	dir := t.TempDir()
	if err := BindFiles(conf.NewFilesConf(dir, "entbind",
		conf.NewEntity(Option{}, nameTarget{}, []any{nameCreate{}}),
	)); err != nil {
		t.Fatalf("BindFiles failed: %v", err)
	}
	if src := readDir(t, dir)["option.go"]; !strings.Contains(src, "option2.FieldName") {
		t.Fatalf("package option is not imported as option2:\n%s", src)
	}
}

func readDir(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := make(map[string]string, len(entries))
	for _, entry := range entries {
		content, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name()] = string(content)
	}
	return files
}
