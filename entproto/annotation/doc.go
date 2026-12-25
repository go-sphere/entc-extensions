// Package annotation provides the annotations that tell entproto
// ([github.com/go-sphere/entc-extensions/entproto]) how to turn an ent schema
// into protobuf messages.
//
// Import it from ent schema packages. The code ent generates imports the schema
// package, so whatever a schema imports is linked into the application; this
// package therefore depends only on ent's schema types and the protobuf runtime,
// not on ent's code generator.
//
//	func (User) Annotations() []schema.Annotation {
//		return []schema.Annotation{annotation.Message()}
//	}
//
//	func (User) Fields() []ent.Field {
//		return []ent.Field{
//			field.String("name").Annotations(annotation.Field(2)),
//		}
//	}
package annotation
