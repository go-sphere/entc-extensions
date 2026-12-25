package tests

import (
	"path/filepath"
	"strings"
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
	err := entcrud.BindFiles(cfg)
	if err == nil {
		t.Fatal("BindFiles accepted fields with incompatible types")
	}
	for _, field := range []string{"Post.IPV4", "Post.Visibility"} {
		if !strings.Contains(err.Error(), field) {
			t.Errorf("error %q does not name %s", err, field)
		}
	}
	if strings.Contains(err.Error(), "Post.Status") {
		t.Errorf("error %q names Post.Status, which has a converter", err)
	}
}
