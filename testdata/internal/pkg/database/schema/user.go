package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto/annotation"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/model"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/typepb"
)

type User struct {
	ent.Schema
}

func (User) Annotations() []schema.Annotation {
	return []schema.Annotation{
		annotation.Message(),
		schema.Comment("User is an account.\nIts password never leaves the server."),
	}
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			Annotations(annotation.Field(2)),
		field.Int("age").
			Annotations(annotation.Field(3)),
		field.Bool("active").
			Annotations(annotation.Field(4)),
		field.Float("score").
			Annotations(annotation.Field(5)),
		field.Time("birthday").
			Annotations(annotation.Field(6)),
		field.Bytes("avatar").
			Annotations(annotation.Field(7)),
		field.String("status").
			Annotations(annotation.Field(8)),
		field.String("email").
			Annotations(annotation.Field(9)),
		field.Int64("balance").
			Annotations(annotation.Field(10)),
		field.Uint("role").
			Annotations(annotation.Field(11)),
		field.Int8("rank").
			Annotations(annotation.Field(12)),
		field.Uint64("quota").
			Annotations(annotation.Field(13)),
		field.JSON("tags", []string{}).
			Annotations(annotation.Field(14)),
		field.JSON("points", []int64{}).
			Annotations(annotation.Field(15)),
		field.String("optional_note").
			Optional().
			Nillable().
			Annotations(annotation.Field(18)),
		field.Bytes("optional_blob").
			Optional().
			Nillable().
			Annotations(annotation.Field(19)),
		field.Int("optional_count").
			Optional().
			Nillable().
			Annotations(annotation.Field(20)),
		field.Time("optional_birthday").
			Optional().
			Nillable().
			Annotations(annotation.Field(21)),
		field.Enum("optional_level").
			Values("low", "high").
			Optional().
			Nillable().
			Annotations(
				annotation.Field(22),
				annotation.Enum(map[string]int32{
					"low":  1,
					"high": 2,
				}),
			),
		field.String("nickname").
			GoType(model.Nickname("")).
			Annotations(annotation.Field(23)),
		field.JSON("timestamps", []*timestamppb.Timestamp{}).
			Annotations(annotation.MessageField(24, &timestamppb.Timestamp{})),
		field.Int32("null_marker").
			GoType(structpb.NullValue(0)).
			Annotations(annotation.EnumField(25, structpb.NullValue_NULL_VALUE)),
		field.Int32("kind").
			GoType(typepb.Field_Kind(0)).
			Optional().
			Nillable().
			Annotations(annotation.EnumField(26, typepb.Field_TYPE_UNKNOWN)),
		// Ent generates neither a type nor constants for an enum with a GoType.
		field.Enum("tier").
			GoType(model.Tier("")).
			Annotations(
				annotation.Field(27),
				annotation.Enum(map[string]int32{
					"free": 1,
					"pro":  2,
				}),
			),
		field.UUID("token", uuid.UUID{}).
			Annotations(annotation.Field(28)),
		field.UUID("optional_token", uuid.UUID{}).
			Optional().
			Nillable().
			Annotations(annotation.Field(29)),
		field.String("password").
			Sensitive().
			Comment("Hash of the password.").
			Annotations(annotation.Field(30)),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("posts", Post.Type).
			Comment("Posts written by the user.").
			Annotations(annotation.Field(16)),
		edge.To("groups", Group.Type).
			Annotations(annotation.Field(17)),
	}
}
