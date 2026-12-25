// Package protoschema converts an ent graph with entproto annotations into
// protobuf descriptors, .proto source, and the names that protoc-gen-go gives to
// the result. entproto and entconv share it.
package protoschema

import (
	"errors"
	"fmt"

	"entgo.io/ent/entc/gen"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// ErrSchemaSkipped is returned by [Adapter.GetMessageDescriptor] for a schema
// that has no annotation.Message or is annotated with annotation.SkipGen.
var ErrSchemaSkipped = errors.New("entproto: schema not annotated with annotation.Message")

// Adapter holds the protobuf descriptors built from an ent graph by
// [LoadAdapter]. It is not modified after LoadAdapter returns.
type Adapter struct {
	graph *gen.Graph
	// packages holds the protobuf package of every schema to generate, whether
	// or not its conversion succeeds.
	packages map[string]string
	files    map[string]protoreflect.FileDescriptor
	messages map[string]*protogen.Message
	errors   map[string]error
}

// LoadAdapter converts every schema in graph into protobuf descriptors without
// writing files. It reads annotations as they are; call [FixGraph] first to add
// missing ones. It does not modify graph.
//
// Per-schema conversion failures do not fail LoadAdapter; they are reported
// later by [Adapter.GetMessageDescriptor] for that schema. LoadAdapter returns an
// error when descriptors cannot be linked, for example because a converted schema
// references one that failed.
func LoadAdapter(graph *gen.Graph) (*Adapter, error) {
	a := &Adapter{
		graph:    graph,
		packages: make(map[string]string, len(graph.Nodes)),
		files:    make(map[string]protoreflect.FileDescriptor),
		messages: make(map[string]*protogen.Message, len(graph.Nodes)),
		errors:   make(map[string]error),
	}
	for _, node := range graph.Nodes {
		msg, ok, err := messageAnnotation(node)
		switch {
		case err != nil:
			a.errors[node.Name] = err
		case !ok || !msg.Generate:
			a.errors[node.Name] = ErrSchemaSkipped
		case msg.Package == "":
			a.packages[node.Name] = DefaultProtoPackageName
		default:
			a.packages[node.Name] = msg.Package
		}
	}

	var converted []*convertedMessage
	for _, node := range graph.Nodes {
		if _, ok := a.packages[node.Name]; !ok {
			continue
		}
		msg, err := a.convertSchema(node)
		if err != nil {
			a.errors[node.Name] = err
			continue
		}
		converted = append(converted, msg)
	}
	if err := a.link(converted); err != nil {
		return nil, err
	}
	return a, nil
}

// GeneratedFileDescriptors returns the descriptors of the .proto files to write,
// keyed by file name, such as "entpb/entpb.proto".
func (a *Adapter) GeneratedFileDescriptors() map[string]protoreflect.FileDescriptor {
	return a.files
}

// GetMessageDescriptor returns the protobuf message descriptor for the schema
// named schemaName (the ent type name, for example "User"). If the schema could
// not be converted, it returns that conversion error, such as [ErrSchemaSkipped].
func (a *Adapter) GetMessageDescriptor(schemaName string) (protoreflect.MessageDescriptor, error) {
	msg, err := a.message(schemaName)
	if err != nil {
		return nil, err
	}
	return msg.Desc, nil
}

func (a *Adapter) message(schemaName string) (*protogen.Message, error) {
	if err, ok := a.errors[schemaName]; ok {
		return nil, err
	}
	msg, ok := a.messages[schemaName]
	if !ok {
		return nil, fmt.Errorf("entproto: could not find schema %q in graph", schemaName)
	}
	return msg, nil
}
