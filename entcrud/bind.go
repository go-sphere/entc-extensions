package entcrud

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-sphere/entc-extensions/entcrud/conf"
	"github.com/go-sphere/entc-extensions/entcrud/internal/bind"
	"github.com/go-sphere/entc-extensions/entcrud/internal/inspect"
	"github.com/go-sphere/entc-extensions/internal/genfile"
)

// BindFiles writes the bind helper package described by c into c.Dir,
// creating the directory if needed: options.go, then one file per entity with
// at least one action, named after the lower-case Source type (user.go for
// ent.User; a repeated name gets a numeric suffix such as user_1.go).
//
// For each action type A on entity E, the generated function is named by
// moving the E prefix of A to the end (UserCreate -> CreateUser) and has the
// form
//
//	func CreateUser(source *ent.UserCreate, target *pb.User, options ...Option) *ent.UserCreate
//
// BindFiles owns the files in c.Dir that carry its "Code generated" header: it
// overwrites them and deletes the ones it no longer generates. Other files are
// kept, and BindFiles fails rather than overwrite one.
//
// It also fails if c.Dir is empty, if an entity has a Source or Target that is not
// a struct, if an option names an unknown field, or if fields have incompatible
// types. The error for incompatible types lists all of them, one per line, with a
// suggested fix. Nothing is written unless every file could be generated.
func BindFiles(c *conf.FilesConf) error {
	if c.Dir == "" {
		return errors.New("entcrud: output directory is required")
	}
	pkgName := c.Package
	if pkgName == "" {
		pkgName = "bind"
	}

	files := map[string][]byte{"options.go": bind.OptionsFile(pkgName)}
	var mismatches []bind.TypeMismatchError
	for _, entity := range c.Entities {
		if len(entity.Actions) == 0 {
			continue
		}
		content, err := bind.EntityFile(pkgName, entity)
		if list, ok := errors.AsType[*bind.TypeMismatchListError](err); ok {
			mismatches = append(mismatches, list.Items...)
			continue
		}
		if err != nil {
			return fmt.Errorf("entcrud: %w", err)
		}
		files[uniqueFileName(files, strings.ToLower(inspect.TypeOf(entity.Source).Name()))] = content
	}
	if len(mismatches) > 0 {
		return &bind.TypeMismatchListError{Items: mismatches}
	}
	if err := (genfile.Kind{Header: bind.Header, Ext: ".go"}).Write(c.Dir, files); err != nil {
		return fmt.Errorf("entcrud: %w", err)
	}
	return nil
}

func uniqueFileName(files map[string][]byte, base string) string {
	name := base + ".go"
	for i := 1; ; i++ {
		if _, used := files[name]; !used {
			return name
		}
		name = base + "_" + strconv.Itoa(i) + ".go"
	}
}
