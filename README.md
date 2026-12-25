# entc-extensions

Utilities that streamline using [ent](https://entgo.io) with protobuf. The generators are packages of one Go module:

```bash
go get github.com/go-sphere/entc-extensions@latest
```

A program links only the packages it imports. Versions before the merge published each directory as its own module; remove those `require` lines (`entc-extensions/entproto`, `entc-extensions/entconv`, `entc-extensions/entcrud`) from `go.mod`, or Go reports an ambiguous import.

## Packages

| Package                  | Description                                                                                                                                                                   |
|--------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| [`entproto`](./entproto) | Fork of the original `entproto`. Strips out RPC/service generation and keeps only the schema-to-protobuf pipeline. Supports automatic annotations and proto3 optional fields. |
| [`entconv`](./entconv)   | Generates type-safe conversion functions between Ent structs and protobuf structs.                                                                                            |
| [`entcrud`](./entcrud)   | Specialized code generator for CRUD operations on Ent schemas.                                                                                                                |

## License

MIT License - see [LICENSE](LICENSE) for details.