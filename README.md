# entc-extensions

Utilities that streamline using [ent](https://entgo.io) with protobuf. The generators are packages of one Go module:

```bash
go get github.com/go-sphere/entc-extensions@latest
```

A program links only the packages it imports. To upgrade from v0.0.6 or earlier, where each directory was a module of its own, follow the steps in [CHANGELOG.md](CHANGELOG.md).

## Packages

| Package                  | Description                                                                                                                                                                   |
|--------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| [`entproto`](./entproto) | Fork of the original `entproto`. Strips out RPC/service generation and keeps only the schema-to-protobuf pipeline. Supports automatic annotations and proto3 optional fields. |
| [`entconv`](./entconv)   | Generates type-safe conversion functions between Ent structs and protobuf structs.                                                                                            |
| [`entcrud`](./entcrud)   | Specialized code generator for CRUD operations on Ent schemas.                                                                                                                |

## License

**entc-extensions** is released under the MIT license. [See LICENSE](LICENSE) for details.
