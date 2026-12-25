package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto/annotation"
)

type Post struct {
	ent.Schema
}

func (Post) Annotations() []schema.Annotation {
	return []schema.Annotation{
		annotation.Message(),
	}
}

func (Post) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").
			Annotations(annotation.Field(1)),
		field.String("title").
			Annotations(annotation.Field(2)),
		field.Text("content").
			Annotations(annotation.Field(3)),
		field.Int("view_count").
			Annotations(annotation.Field(4)),
		field.Bool("published").
			Annotations(annotation.Field(5)),
		field.Enum("status").
			Values("pending", "in_progress", "done").
			Annotations(
				annotation.Field(6),
				annotation.Enum(map[string]int32{
					"pending":     1,
					"in_progress": 2,
					"done":        3,
				}),
			),
		field.Int64("likes").
			Annotations(annotation.Field(7)),
		field.Uint32("shares").
			Annotations(annotation.Field(8)),
		// Divergent-name enum: entproto derives the enum type as IPV4 (pascal)
		// but its proto values as IP_V4_* (snake). protoc-gen-go therefore emits
		// Post_IP_V4_*, not Post_IPV4_*.
		field.Enum("ip_v4").
			Values("low", "high").
			Annotations(
				annotation.Field(10),
				annotation.Enum(map[string]int32{
					"low":  1,
					"high": 2,
				}),
			),
		// Ent names the constants after the names (VisibilityPublic); protobuf
		// enum values and annotation.Enum use the stored values.
		field.Enum("visibility").
			NamedValues("Public", "all", "Private", "me").
			Annotations(
				annotation.Field(11),
				annotation.Enum(map[string]int32{
					"all": 1,
					"me":  2,
				}),
			),
	}
}

func (Post) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("author", User.Type).
			Ref("posts").
			Unique().
			Annotations(annotation.Field(9)),
	}
}
