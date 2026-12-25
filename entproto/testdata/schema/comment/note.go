package comment

import (
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto/annotation"
)

type Note struct {
	ent.Schema
}

func (Note) Annotations() []schema.Annotation {
	return []schema.Annotation{
		annotation.Message(),
		schema.Comment("A note.\n\nWith a second paragraph.\n"),
	}
}

func (Note) Fields() []ent.Field {
	return []ent.Field{
		field.String("title").
			Comment("Shown in lists.\n*/ syntax = \"proto2\";").
			Annotations(annotation.Field(2)),
		field.String("body").
			Annotations(annotation.Field(3)),
	}
}

func (Note) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("parent", Note.Type).
			Unique().
			Comment("The note this one answers.").
			Annotations(annotation.Field(4)),
	}
}
