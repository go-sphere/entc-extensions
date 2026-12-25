package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto/annotation"
)

type User struct {
	ent.Schema
}

func (User) Annotations() []schema.Annotation {
	return []schema.Annotation{
		annotation.Message(),
	}
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").
			Annotations(annotation.Field(1)),
		field.String("name").
			Annotations(annotation.Field(2)),
		field.String("nickname").
			Optional().
			Nillable().
			Annotations(annotation.Field(3)),
	}
}
