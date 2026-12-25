package annot

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// ExternalType locates an externally-defined protobuf message or enum. The
// proto file at ProtoFile is owned by the user and is never written by entproto.
type ExternalType struct {
	ProtoFile    string
	ProtoPackage string
	Path         string // name relative to ProtoPackage, such as "Outer.Inner"
}

// DescribeMessage locates msg's type and returns its full name. caller names
// the exported function in panic messages.
func DescribeMessage(caller string, msg proto.Message) (string, *ExternalType) {
	if msg == nil {
		panic("entproto: " + caller + " called with nil message")
	}
	return describeType(caller, msg, msg.ProtoReflect().Descriptor())
}

// DescribeEnum locates enum's type and returns its full name. caller names the
// exported function in panic messages.
func DescribeEnum(caller string, enum protoreflect.Enum) (string, *ExternalType) {
	if enum == nil {
		panic("entproto: " + caller + " called with nil enum")
	}
	d := enum.Descriptor()
	if d != nil && d.IsClosed() {
		panic(fmt.Sprintf("entproto: %s(%T): %s is a closed (proto2) enum, which proto3 messages cannot use",
			caller, enum, d.FullName()))
	}
	return describeType(caller, enum, d)
}

func describeType(caller string, goValue any, d protoreflect.Descriptor) (string, *ExternalType) {
	if d == nil {
		panic(fmt.Sprintf("entproto: %s(%T) returned nil descriptor", caller, goValue))
	}
	parent := d.ParentFile()
	if parent == nil {
		panic(fmt.Sprintf("entproto: %s(%T) descriptor has no parent file", caller, goValue))
	}
	pkg := string(parent.Package())
	if pkg == "" {
		panic(fmt.Sprintf("entproto: %s(%T): %s is declared in %q, which has no package statement;"+
			" types from .proto files without a package are not supported", caller, goValue, d.FullName(), parent.Path()))
	}
	fullName := string(d.FullName())
	return fullName, &ExternalType{
		ProtoFile:    parent.Path(),
		ProtoPackage: pkg,
		Path:         strings.TrimPrefix(fullName, pkg+"."),
	}
}
