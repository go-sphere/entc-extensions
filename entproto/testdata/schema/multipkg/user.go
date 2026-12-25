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
		annotation.Message(annotation.PackageName("acme.user.v1")),
	}
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").Annotations(annotation.Field(2)),
	}
}
