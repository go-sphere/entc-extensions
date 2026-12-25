package tests

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/go-sphere/entc-extensions/entcrud"
	"github.com/go-sphere/entc-extensions/entcrud/conf"
	"github.com/go-sphere/entc-extensions/testdata/api/entpb"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/database/ent"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/database/ent/post"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/render/entmap"
)

func TestEntcrudReportsEveryTypeMismatch(t *testing.T) {
	cfg := conf.NewFilesConf(
		filepath.Join(t.TempDir(), "out"),
		"bind",
		conf.NewEntity(
			ent.Post{},
			entpb.Post{},
			[]any{ent.PostCreate{}},
			conf.WithCustomFieldConverter(post.FieldStatus, entmap.ToEntPost_Status),
		),
	)
	mismatch, ok := errors.AsType[*conf.TypeMismatchListError](entcrud.BindFiles(cfg))
	if !ok {
		t.Fatal("BindFiles did not return a TypeMismatchListError")
	}
	var fields []string
	for _, item := range mismatch.Items {
		fields = append(fields, item.Field)
	}
	slices.Sort(fields)
	if want := []string{"IPV4", "Visibility"}; !slices.Equal(fields, want) {
		t.Errorf("mismatched fields = %v, want %v", fields, want)
	}
}
