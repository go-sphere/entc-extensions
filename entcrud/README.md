# entcrud

`entcrud` generates typed bind helpers between protobuf request structs and Ent mutation builders (for example `ent.UserCreate` / `ent.UserUpdateOne`).

> **Scope note.** Generated bind helpers map scalar / enum / optional fields that
> have a matching setter on the mutation builder. **Edge (association) fields are
> not bound**: protobuf fields such as `repeated Post posts` or `User author`
> have no `SetXxx` builder call emitted for them. Entity fields without a
> matching protobuf field (and vice versa) are skipped — see `WithIgnoreFields`
> when you want to make the omission explicit.

## Install

```bash
go get github.com/go-sphere/entc-extensions/entcrud
```

## Quick Start

```go
package main

import (
	"log"

	entgen "github.com/go-sphere/entc-extensions/entcrud"
	"github.com/go-sphere/entc-extensions/entcrud/conf"
	"github.com/example/project/api/entpb"
	"github.com/example/project/internal/pkg/database/ent"
	"github.com/example/project/internal/pkg/database/ent/post"
	"github.com/example/project/internal/pkg/render/entmap"
)

func main() {
	cfg := conf.NewFilesConf(
		"./internal/pkg/render/entbind",
		"entbind",
		conf.NewEntity(
			ent.Post{},
			entpb.Post{},
			[]any{ent.PostCreate{}, ent.PostUpdateOne{}},
			conf.WithCustomFieldConverter(post.FieldStatus, entmap.ToEntPost_Status),
		),
	)
	if err := entgen.BindFiles(cfg); err != nil {
		log.Fatal(err)
	}
}
```

## Strict Type Check (Default On)

`entcrud` now fails fast on known incompatible field pairs (for example `time.Time <- int64`) unless you provide a custom converter.

- Default: strict checking is enabled.
- Disable (optional): `conf.NewFilesConf(...).Apply(conf.WithStrictTypeCheck(false))`

When strict checking fails, `BindFiles` returns `*conf.TypeMismatchListError` with per-field details:

- `Entity`
- `Field`
- `SourceType`
- `TargetType`
- `Suggestion`

## Custom Field Converter

Use `conf.WithCustomFieldConverter(fieldConst, converterFunc)` to handle non-trivial mappings.

Requirements:

- converter input type must match target protobuf field type
- converter return type must match Ent field type

Example:

```go
conf.WithCustomFieldConverter(user.FieldBirthday, conv.ToEntUserBirthday)
```

## Empty Values

| Protobuf value | Default | With an option |
|---|---|---|
| Zero scalar | set | `IgnoreSetZeroField`: skipped |
| Nil `bytes` / `repeated` | set to an empty, non-nil slice | `IgnoreSetZeroField`: skipped; `ClearOnNilField`: cleared |
| Absent proto3 `optional`, including `optional bytes` | skipped | `ClearOnNilField`: cleared |
| Zero ID | skipped, so the Ent default applies | call `SetID` on the returned builder to force it |

`ClearOnNilField` needs a `ClearXxx` method on the builder, which Ent generates
for optional fields on update builders. A field with a custom converter passes
the converter's result to Ent unchanged.

## Output

`BindFiles` generates:

- `options.go` (shared bind options)
- one file per entity (for example `user.go`, `post.go`)

Generated files are `goimports` + `gofmt` formatted.

## Failure Modes

`BindFiles` returns errors for:

- missing source/target type in `EntityConf`
- template/render/write failures
- strict type mismatch without converter (`*conf.TypeMismatchListError`)

No invalid placeholder code is generated for mismatches anymore.

