package entconv

import (
	"fmt"
	"strings"
)

// RequiredOptionError reports a required [Options] field that is empty.
type RequiredOptionError struct {
	Field string // field name, such as "ProtoFile"
}

func (e *RequiredOptionError) Error() string {
	return fmt.Sprintf("entconv: required option %s is empty", e.Field)
}

// InvalidIDTypeError reports an unsupported [Options.IDType].
type InvalidIDTypeError struct {
	Value string
}

func (e *InvalidIDTypeError) Error() string {
	return fmt.Sprintf("entconv: unsupported IDType %q; valid values are int, int64, uint, uint64, and string", e.Value)
}

// MissingProtoMessagesError lists ent schemas that have no protobuf message of
// the same name in [Options.ProtoFile].
type MissingProtoMessagesError struct {
	Missing []string // ent schema names, sorted
}

func (e *MissingProtoMessagesError) Error() string {
	return "entconv: missing proto messages for ent types: " + strings.Join(e.Missing, ", ")
}

// IDTypeMismatchError reports that the generated ent package has a different ID
// type than [Options.IDType]. It is returned only when the generated ent package
// is found on disk.
type IDTypeMismatchError struct {
	Entity       string
	ExpectedType string // ID type assumed by entconv
	ActualType   string // ID type of the generated ent struct
}

func (e *IDTypeMismatchError) Error() string {
	return fmt.Sprintf("entconv: ent type %s has an ID of Go type %s, but the converter would be generated for %s; set the IDType option to match",
		e.Entity, e.ActualType, e.ExpectedType)
}

// ProtoFieldContractError reports that a message struct in [Options.ProtoFile]
// does not match what the ent schema and its entproto annotations imply:
// Field is missing (Actual is empty) or has Go type Actual instead of Expected.
// It usually means the .pb.go file is stale; regenerate it from the current
// .proto files.
type ProtoFieldContractError struct {
	Message  string
	Field    string // Go name of the struct field
	Expected string
	Actual   string
}

func (e *ProtoFieldContractError) Error() string {
	if e.Actual == "" {
		return fmt.Sprintf("entconv: proto message %s is missing field %s (expected Go type %s)", e.Message, e.Field, e.Expected)
	}
	return fmt.Sprintf("entconv: proto message %s field %s has Go type %s; expected %s", e.Message, e.Field, e.Actual, e.Expected)
}

// EnumConstMissingError reports that the generated converter would reference a
// protobuf enum constant that [Options.ProtoFile] does not declare. Like
// [ProtoFieldContractError] it usually means that file is stale.
type EnumConstMissingError struct {
	Message string
	Field   string
	Const   string
}

func (e *EnumConstMissingError) Error() string {
	return fmt.Sprintf("entconv: proto message %s field %s references enum constant %s, which is not declared in the .pb.go file",
		e.Message, e.Field, e.Const)
}

// UnsupportedFieldError reports an ent field that cannot be converted to and
// from its protobuf field.
type UnsupportedFieldError struct {
	Entity    string
	Field     string
	EntType   string // Go type of the ent field
	ProtoType string // Go type of the protobuf field
}

func (e *UnsupportedFieldError) Error() string {
	return fmt.Sprintf("entconv: cannot convert between ent field %s.%s of Go type %s and protobuf type %s;"+
		" change one of the types or annotate the field with annotation.Skip", e.Entity, e.Field, e.EntType, e.ProtoType)
}
