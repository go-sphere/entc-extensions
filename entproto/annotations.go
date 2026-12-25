package entproto

import (
	"fmt"

	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema"
	"github.com/go-sphere/entc-extensions/entproto/internal/annot"
	"github.com/go-viper/mapstructure/v2"
)

// Names under which ent stores the annotations of package annotation, such as
// in gen.Type.Annotations.
const (
	MessageAnnotation = annot.MessageName // annotation.Message and annotation.SkipGen
	FieldAnnotation   = annot.FieldName   // annotation.Field, MessageField and EnumField
	EnumAnnotation    = annot.EnumName    // annotation.Enum
	SkipAnnotation    = annot.SkipName    // annotation.Skip
)

// IsSkipGen reports whether node is annotated with annotation.SkipGen, which
// excludes it from generation on purpose, unlike a missing annotation.
func IsSkipGen(node *gen.Type) (bool, error) {
	msg, ok, err := messageAnnotation(node)
	return ok && !msg.Generate, err
}

// The functions below decode annotations. ent passes schemas to the generator as
// JSON, so an annotation is a map there and its Go type only in graphs built by
// hand. ok is false if there is no annotation; errors are
// [*InvalidAnnotationError].

func messageAnnotation(node *gen.Type) (msg annot.Message, ok bool, err error) {
	ok, err = decodeAnnotation(node.Annotations, MessageAnnotation, &msg)
	if err != nil {
		return msg, false, &InvalidAnnotationError{Schema: node.Name, Annotation: MessageAnnotation, Cause: err}
	}
	return msg, ok, nil
}

func fieldAnnotation(node *gen.Type, f *gen.Field) (ann annot.Field, ok bool, err error) {
	ok, err = decodeAnnotation(f.Annotations, FieldAnnotation, &ann)
	if err != nil {
		return ann, false, &InvalidAnnotationError{Schema: node.Name, Field: f.Name, Annotation: FieldAnnotation, Cause: err}
	}
	return ann, ok, nil
}

func edgeAnnotation(node *gen.Type, e *gen.Edge) (ann annot.Field, ok bool, err error) {
	ok, err = decodeAnnotation(e.Annotations, FieldAnnotation, &ann)
	if err != nil {
		return ann, false, &InvalidAnnotationError{Schema: node.Name, Edge: e.Name, Annotation: FieldAnnotation, Cause: err}
	}
	return ann, ok, nil
}

func enumAnnotation(f *gen.Field) (annot.Enum, error) {
	var ann annot.Enum
	ok, err := decodeAnnotation(f.Annotations, EnumAnnotation, &ann)
	if err != nil {
		return ann, fmt.Errorf("entproto: field %q: invalid annotation %q: %w", f.Name, EnumAnnotation, err)
	}
	if !ok {
		return ann, fmt.Errorf("entproto: enum field %q does not have an annotation.Enum", f.Name)
	}
	return ann, nil
}

// schemaComment returns the text of the schema.Comment annotation of node.
func schemaComment(node *gen.Type) (string, error) {
	var comment schema.CommentAnnotation
	if _, err := decodeAnnotation(node.Annotations, comment.Name(), &comment); err != nil {
		return "", &InvalidAnnotationError{Schema: node.Name, Annotation: comment.Name(), Cause: err}
	}
	return comment.Text, nil
}

func decodeAnnotation(annotations map[string]any, name string, out any) (bool, error) {
	value := annotations[name]
	if value == nil {
		return false, nil
	}
	return true, mapstructure.Decode(value, out)
}

func isSkipped(annotations map[string]any) bool {
	return annotations[SkipAnnotation] != nil
}
