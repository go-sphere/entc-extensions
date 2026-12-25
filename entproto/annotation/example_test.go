package annotation_test

import (
	"fmt"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"github.com/go-sphere/entc-extensions/entproto/annotation"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// This example shows the annotations a schema's Fields method returns when
// WithAutoFill is not used.
func ExampleField() {
	fields := []ent.Field{
		field.String("name").
			Annotations(annotation.Field(2)),
		field.String("nickname").
			Optional().
			Nillable(). // emitted as a proto3 optional field
			Annotations(annotation.Field(3)),
		field.Enum("status").
			Values("active", "banned").
			Annotations(
				annotation.Field(4),
				annotation.Enum(map[string]int32{"active": 1, "banned": 2}),
			),
		field.JSON("created", &timestamppb.Timestamp{}).
			Annotations(annotation.MessageField(5, &timestamppb.Timestamp{})),
		field.String("password_hash").
			Annotations(annotation.Skip()),
	}
	fmt.Println(len(fields))
	// Output: 5
}
