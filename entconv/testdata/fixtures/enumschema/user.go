package enumschema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto/annotation"
)

// Tier is the Go type of an enum field that ent generates no type for.
type Tier string

func (Tier) Values() []string { return []string{"free"} }

// UserProfile has enum fields whose names differ between ent and protobuf, and
// a package name that differs from its package directory in case only.
type UserProfile struct {
	ent.Schema
}

func (UserProfile) Annotations() []schema.Annotation {
	return []schema.Annotation{annotation.Message()}
}

func (UserProfile) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("ip_v4").
			Values("low", "high").
			Annotations(
				annotation.Field(2),
				annotation.Enum(map[string]int32{"low": 1, "high": 2}),
			),
		field.Enum("state").
			NamedValues("Draft", "d").
			Annotations(
				annotation.Field(3),
				annotation.Enum(map[string]int32{"d": 1}),
			),
		field.Enum("tier").
			GoType(Tier("")).
			Optional().
			Nillable().
			Annotations(
				annotation.Field(4),
				annotation.Enum(map[string]int32{"free": 1}),
			),
	}
}
