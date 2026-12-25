package protoschema

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// link groups messages into one file per protobuf package and resolves the
// references between them. It hands the files to protogen, the library behind
// protoc-gen-go, which also knows the Go names protoc-gen-go will generate.
func (a *Adapter) link(messages []*convertedMessage) error {
	files := make(map[string]*descriptorpb.FileDescriptorProto)
	for _, msg := range messages {
		pkg := a.packages[msg.schema]
		file := a.file(files, protoFileName(pkg), pkg)
		addComments(file, msg)
		file.MessageType = append(file.MessageType, msg.desc)
		for _, ref := range msg.refs {
			if cause := a.errors[ref.schema]; cause != nil {
				return fmt.Errorf("entproto: %s.%s references schema %q which failed to generate: %w", msg.schema, ref.member, ref.schema, cause)
			}
			addImport(file, protoFileName(a.packages[ref.schema]))
		}
		for _, ext := range msg.externals {
			declareExternalType(a.file(files, ext.ProtoFile, ext.ProtoPackage), ext)
			addImport(file, ext.ProtoFile)
		}
	}

	req := &pluginpb.CodeGeneratorRequest{}
	for _, name := range sortedKeys(files) {
		if err := appendWithImports(req, files, name, []string{}); err != nil {
			return err
		}
	}
	plugin, err := protogen.Options{}.New(req)
	if err != nil {
		return fmt.Errorf("entproto: linking descriptors: %w", err)
	}
	for _, file := range plugin.Files {
		for _, msg := range file.Messages {
			schema := string(msg.Desc.Name())
			if protoFileName(a.packages[schema]) != file.Desc.Path() {
				continue // a stub of an external type
			}
			a.files[file.Desc.Path()] = file.Desc
			a.messages[schema] = msg
		}
	}
	return nil
}

// addComments records the comments of msg, the next message of file, the way
// protoc does.
func addComments(file *descriptorpb.FileDescriptorProto, msg *convertedMessage) {
	const messageTypeNumber, fieldNumber = 4, 2 // of FileDescriptorProto and DescriptorProto
	add := func(comment string, path ...int32) {
		comment = strings.TrimSpace(comment)
		if comment == "" {
			return
		}
		var b strings.Builder
		for line := range strings.SplitSeq(comment, "\n") {
			b.WriteString(strings.TrimRight(" "+line, " \t\r") + "\n")
		}
		if file.SourceCodeInfo == nil {
			file.SourceCodeInfo = &descriptorpb.SourceCodeInfo{}
		}
		file.SourceCodeInfo.Location = append(file.SourceCodeInfo.Location, &descriptorpb.SourceCodeInfo_Location{
			Path:            path,
			Span:            []int32{0, 0, 0},
			LeadingComments: proto.String(b.String()),
		})
	}
	index := int32(len(file.MessageType)) //nolint:gosec // bounded by the number of schemas.
	add(msg.comment, messageTypeNumber, index)
	for i, comment := range msg.fieldComments {
		add(comment, messageTypeNumber, index, fieldNumber, int32(i)) //nolint:gosec // bounded by the number of fields.
	}
}

// file returns the file called name in files, adding it if needed.
func (a *Adapter) file(files map[string]*descriptorpb.FileDescriptorProto, name, pkg string) *descriptorpb.FileDescriptorProto {
	file, ok := files[name]
	if !ok {
		file = &descriptorpb.FileDescriptorProto{
			Name:    &name,
			Package: &pkg,
			Syntax:  proto.String("proto3"),
			Options: &descriptorpb.FileOptions{
				GoPackage: proto.String(path.Join(a.graph.Package, "proto", strings.ReplaceAll(pkg, ".", "/"))),
			},
		}
		files[name] = file
	}
	return file
}

// protoFileName returns the path of the file for the protobuf package pkg:
// a.b.c is written to a/b/c/c.proto.
func protoFileName(pkg string) string {
	dir := strings.ReplaceAll(pkg, ".", "/")
	return path.Join(dir, path.Base(dir)+".proto")
}

func addImport(file *descriptorpb.FileDescriptorProto, name string) {
	if name != file.GetName() && !slices.Contains(file.Dependency, name) {
		file.Dependency = append(file.Dependency, name)
		slices.Sort(file.Dependency)
	}
}

// appendWithImports appends the file called name to req after the files it
// imports, as protogen requires. importers is the chain of files that led to it.
func appendWithImports(req *pluginpb.CodeGeneratorRequest, files map[string]*descriptorpb.FileDescriptorProto, name string, importers []string) error {
	file, ok := files[name]
	if !ok || slices.Contains(req.ProtoFile, file) {
		return nil
	}
	if i := slices.Index(importers, name); i >= 0 {
		return fmt.Errorf("entproto: .proto files import each other, which protobuf does not allow: %s;"+
			" put the schemas in one package or annotate an edge with annotation.Skip",
			strings.Join(append(importers[i:], name), " -> "))
	}
	importers = append(importers, name)
	for _, dep := range file.Dependency {
		if err := appendWithImports(req, files, dep, importers); err != nil {
			return err
		}
	}
	req.ProtoFile = append(req.ProtoFile, file)
	return nil
}

// declareExternalType declares ext in file, a stub for the .proto file of the
// user that exists only so that references to ext resolve.
func declareExternalType(file *descriptorpb.FileDescriptorProto, ext externalRef) {
	names := strings.Split(ext.Path, ".")
	outer, name := names[:len(names)-1], names[len(names)-1]
	messages, enums := &file.MessageType, &file.EnumType
	for _, n := range outer {
		parent := declareMessage(messages, n)
		messages, enums = &parent.NestedType, &parent.EnumType
	}
	if !ext.enum {
		declareMessage(messages, name)
		return
	}
	if slices.ContainsFunc(*enums, func(e *descriptorpb.EnumDescriptorProto) bool { return e.GetName() == name }) {
		return
	}
	// proto3 enums need a zero value whose name is unique within its scope.
	zero := "ENTPROTO_STUB_" + strings.ToUpper(strings.Join(names, "_")) + "_ZERO"
	*enums = append(*enums, &descriptorpb.EnumDescriptorProto{
		Name:  &name,
		Value: []*descriptorpb.EnumValueDescriptorProto{{Name: &zero, Number: proto.Int32(0)}},
	})
}

func declareMessage(messages *[]*descriptorpb.DescriptorProto, name string) *descriptorpb.DescriptorProto {
	for _, m := range *messages {
		if m.GetName() == name {
			return m
		}
	}
	m := &descriptorpb.DescriptorProto{Name: &name}
	*messages = append(*messages, m)
	return m
}

func sortedKeys[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}
