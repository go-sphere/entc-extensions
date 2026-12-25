# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This repository extends [ent](https://entgo.io) with Protocol Buffers support. It has two Go modules: the root module `github.com/go-sphere/entc-extensions`, which users require, and `testdata`, an unpublished example project that replaces the root module with `../`.

## Packages

| Package | Purpose |
|--------|---------|
| `entproto` | Generates `.proto` files from Ent schemas. Fork of `ent/contrib/entproto` with RPC/service generation stripped, native proto3 `optional` support added, and `WithAutoFill()` for automatic annotations. |
| `entproto/annotation` | The annotations that Ent schemas import. The only package that applications link. |
| `entconv` | Generates bidirectional `ToProto*`/`ToEnt*` converter functions between Ent entities and protobuf messages. |
| `entcrud` | Generates typed bind helpers between protobuf request structs and Ent mutation builders (e.g. `ent.UserCreate`, `ent.UserUpdateOne`). |
| `internal/protoschema` | Shared by `entproto` and `entconv`: converts an Ent graph to protobuf descriptors and maps the fields of the two. |
| `internal/genfile` | Shared by the generators: formats Go source, assigns import names, and writes a directory of generated files. |
| `testdata` | Drives all three generators end-to-end. Also the place where E2E assertions live. |

## Common Commands

```bash
# Update direct dependencies and tidy both modules.
make deps-update

# Run non-mutating format, vet, golangci-lint, and nilaway checks.
make lint

# Verify dependencies, lint, regenerate testdata, and run all tests.
make check

# Regenerate testdata artifacts (proto, ent, conv, crud) and run tests.
make test

# Regenerate testdata artifacts only (no verification).
make regen

# Verify only — run unit tests + testdata E2E assertions.
make verify

# Run a single test:
go test -run TestAdapter ./entproto
```

CI runs the steps of `make check` and `make build`. It pins `golangci-lint` and `nilaway` to the versions that `sphere` uses; update both together.

The `testdata` module has its own Makefile with `init` (installs `buf` + `protoc-gen-go` at pinned versions), `deps-update`, `clean`, `generate`, `verify`, `test`, and `update-golden`. `make test` at the repo root delegates to `testdata/Makefile generate` then `verify`.

## Versioning

One tag releases all generators. `testdata` is never tagged.

```bash
make tag TAG=v0.0.1   # creates and pushes v0.0.1
make tag-delete TAG=v0.0.1
```

`make tag` checks local and `origin` refs and aborts if the tag exists; overwriting is allowed only with `FORCE=1` when `TAG` contains a `-` pre-release suffix.

The module requirements of the generators reach the applications that use `entproto/annotation`, and can raise their dependency versions. Add a dependency only with a good reason; `jhump/protoreflect` was removed because of it.

## Public API

Only what a generator program or an Ent schema needs is exported: the extension and its options, the annotations, `entconv.Options`, `entcrud.BindFiles` and `entcrud/conf`. Everything else belongs in `internal/`. Errors are plain: a generator program prints them, so they name the schema and field and say what to change, and no error type is exported.

## Architecture

### Generation pipeline (testdata as reference)

The canonical end-to-end flow lives in `testdata/Makefile`'s `generate` target and runs **in order**:

1. `go run ./cmd/entproto` — runs `entc.Generate` with the `entproto.Extension`, emitting both the Ent code under `internal/pkg/database/ent` and `.proto` files under `proto/entpb`.
2. `buf generate` — compiles `.proto` → `api/entpb/*.pb.go`.
3. `go run ./cmd/entconv` — reads the `.pb.go` AST + Ent schema and emits converter code.
4. `go run ./cmd/entcrud` — emits bind helpers wiring proto request structs to Ent mutation builders.
5. `go mod tidy` — the requirements of `testdata` follow the generated code.

When debugging a generator change, run only the relevant step from `testdata/` rather than the full `make test`.

### entproto

- `extension.go` — `NewExtension` returns the `entc.Extension`; its hook runs after Ent's own codegen and writes one `.proto` file per protobuf package.
- `annotation/` — the public schema annotations (`annotation.Message()`, `Field()`, `Enum()`, `Skip()`, ...). Ent schemas, and so application binaries, link this package: it must not import `entgo.io/ent/entc`, and a test enforces that. The data types it shares with `internal/protoschema` are in `internal/annot`.

### internal/protoschema

- `adapter.go` — `LoadAdapter(graph)` holds the result: descriptors and, through `fieldmap.go`, the mapping between Ent fields and protobuf fields.
- `convert.go`, `enum.go`, `types.go` — translate each `gen.Type` into a `descriptorpb` message.
- `link.go` — puts the messages into files and links them with `compiler/protogen`, so Go names (`PbStructField`, enum constants) are exactly those of `protoc-gen-go`. Never derive them by hand.
- `print.go` — prints a linked file descriptor as `.proto` source. It covers only what `convert.go` produces.
- `annotations.go` — decodes the annotations of a loaded graph.
- `fix.go` — `FixGraph`, behind `WithAutoFill()`: adds the missing annotations to a graph before conversion. ID → field 1; other fields and edges → deterministic FNV-1a hash-derived numbers. `SkipGen()` schemas stay untouched, and unannotated edges to them are marked `Skip()`.

### entconv

- Pure code generator (no `entc.Extension` integration). Entry point: `GenerateConverterFile(opts)` in `conv.go`, which loads the Ent graph, parses the `.pb.go` file with `go/ast`, and checks that the two match before writing anything.
- `field.go` — decides how each field is converted; unsupported pairs are an error. `converter.tmpl` and `generate.go` render the files.
- `idcheck.go` — compares `Options.IDType` with the generated Ent package on disk.

### entcrud

- Pure code generator, no dependency on `entproto` or `entconv`. It reflects on real types, so its program imports the generated Ent and protobuf packages.
- Entry point: `entcrud.BindFiles(cfg)` in `bind.go`; the configuration is in `conf/`.
- `internal/inspect` — type and import information from reflection. `internal/bind` — matches fields with setters and renders the functions.
- Incompatible field pairs (e.g. `time.Time ← int64`) fail generation, all listed in one error, unless the field has a `conf.WithCustomFieldConverter` or is ignored.

### Generated files

Each generator recognises its own files by the first line, and overwrites or deletes only those (`internal/genfile`). Changing a header text makes generation fail in existing projects until they delete their old files.

## Editing Tips

- After modifying a generator, you usually need to run the **full testdata pipeline** (`make regen`) because each generator consumes the previous one's output. Running only the affected package's `go test` will miss integration regressions.
- `make lint` (and its `make lint-all` compatibility alias) runs `nilaway` excluding only ent-generated files listed in `NILAWAY_EXCLUDE`; new nil-safety findings in hand-written code should be fixed, not excluded.
