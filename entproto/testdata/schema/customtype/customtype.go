package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto/annotation"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Admin struct {
	ent.Schema
}

func (Admin) Annotations() []schema.Annotation {
	return []schema.Annotation{
		annotation.Message(),
	}
}

func (Admin) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			Annotations(annotation.Field(2)),
		field.JSON("ts", &timestamppb.Timestamp{}).
			Annotations(annotation.MessageField(3, &timestamppb.Timestamp{})),
	}
}
