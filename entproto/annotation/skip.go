package annotation

import (
	"entgo.io/ent/schema"
	"github.com/go-sphere/entc-extensions/entproto/internal/annot"
)

// Skip annotates an ent field or edge so it is left out of the generated
// protobuf message. entproto.WithAutoFill does not number skipped members. To
// omit a whole schema, use [SkipGen] instead.
func Skip() schema.Annotation {
	return annot.Skip{}
}
