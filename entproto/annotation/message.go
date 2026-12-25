package annotation

import (
	"entgo.io/ent/schema"
	"github.com/go-sphere/entc-extensions/entproto/internal/annot"
)

// MessageOption configures the annotation returned by [Message].
type MessageOption func(msg *annot.Message)

// Message annotates an ent schema so a protobuf message named after the schema
// is generated for it. Return it from the schema's Annotations method. The
// message is placed in proto package "entpb" unless [PackageName] is given.
//
// Without entproto.WithAutoFill, schemas lacking this annotation are not
// generated, and every non-ID field and edge of an annotated schema needs a
// [Field] or [Skip] annotation.
func Message(opts ...MessageOption) schema.Annotation {
	m := annot.Message{
		Generate: true,
		Package:  annot.DefaultPackage,
	}
	for _, apply := range opts {
		apply(&m)
	}
	return m
}

// SkipGen annotates an ent schema so no protobuf message is generated for it,
// even with entproto.WithAutoFill. Use it to override a [Message] annotation
// inherited from a mixin. Edges from generated schemas to a SkipGen schema must
// be annotated with [Skip], otherwise generation fails; entproto.WithAutoFill
// adds Skip to such edges that have no [Field] annotation.
func SkipGen() schema.Annotation {
	return annot.Message{
		Generate: false,
	}
}

// PackageName sets the protobuf package of the message, for example
// "acme.user.v1", which is written to acme/user/v1/v1.proto. An empty pkg
// falls back to "entpb". Messages that share a package share one file;
// references across packages add the matching import.
func PackageName(pkg string) MessageOption {
	return func(msg *annot.Message) {
		msg.Package = pkg
	}
}
