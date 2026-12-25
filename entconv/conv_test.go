package entconv

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const enumProto = `package entpb

type UserProfile_IPV4 int32
type UserProfile_State int32
type UserProfile_Tier int32

const (
	UserProfile_IP_V4_LOW  UserProfile_IPV4  = 1
	UserProfile_IP_V4_HIGH UserProfile_IPV4  = 2
	UserProfile_STATE_D    UserProfile_State = 1
	UserProfile_TIER_FREE  UserProfile_Tier  = 1
)

type UserProfile struct {
	Id    int64
	IpV4  UserProfile_IPV4
	State UserProfile_State
	Tier  *UserProfile_Tier
}
`

// fixtureOptions returns options for the schema package testdata/fixtures/name
// and a .pb.go file with the given source.
func fixtureOptions(t *testing.T, name, proto string) *Options {
	t.Helper()
	protoFile := filepath.Join(t.TempDir(), "fixture.pb.go")
	if err := os.WriteFile(protoFile, []byte(proto), 0o644); err != nil {
		t.Fatal(err)
	}
	return &Options{
		SchemaPath:       "./testdata/fixtures/" + name,
		EntPackagePath:   "example.com/project/ent",
		ProtoFile:        protoFile,
		ProtoPackagePath: "example.com/project/entpb",
		ConvPackage:      "entmap",
		OutDir:           filepath.Join(t.TempDir(), "entmap"),
	}
}

func generateFiles(t *testing.T, opts *Options) map[string]string {
	t.Helper()
	if err := GenerateConverterFile(opts); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(opts.OutDir)
	if err != nil {
		t.Fatal(err)
	}
	files := make(map[string]string)
	for _, entry := range entries {
		content, err := os.ReadFile(filepath.Join(opts.OutDir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name()] = string(content)
	}
	return files
}

func assertContains(t *testing.T, code string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(code, want) {
			t.Errorf("generated code does not contain %q", want)
		}
	}
	if t.Failed() {
		t.Log(code)
	}
}

func TestGenerateConverterFile_Enums(t *testing.T) {
	code := generateFiles(t, fixtureOptions(t, "enumschema", enumProto))["userprofile.go"]
	assertContains(t, code,
		`"example.com/project/ent/userprofile"`,
		// Constants are named after the enum value, not its type.
		"userprofile.IPV4Low:  entpb.UserProfile_IP_V4_LOW",
		// Ent names the constant of a named value after the name.
		"userprofile.StateDraft: entpb.UserProfile_STATE_D",
		// Ent declares no type or constants for an enum with a GoType.
		`"github.com/go-sphere/entc-extensions/entconv/testdata/fixtures/enumschema"`,
		"map[enumschema.Tier]entpb.UserProfile_Tier{\n\t\t\"free\": entpb.UserProfile_TIER_FREE",
		"v.Tier = new(ToProtoUserProfile_Tier(*e.Tier))",
		"e.Tier = new(ToEntUserProfile_Tier(*v.Tier))",
	)
}

func TestGenerateConverterFile_MissingEnumConst(t *testing.T) {
	proto := strings.Replace(enumProto, "UserProfile_STATE_D ", "UserProfile_STATE_X ", 1)
	err := GenerateConverterFile(fixtureOptions(t, "enumschema", proto))
	missing, ok := errors.AsType[*EnumConstMissingError](err)
	if !ok || missing.Message != "UserProfile" || missing.Field != "State" || missing.Const != "UserProfile_STATE_D" {
		t.Fatalf("got %v, want a missing UserProfile_STATE_D", err)
	}
}

func TestGenerateConverterFile_ImportNameCollisions(t *testing.T) {
	proto := strings.Replace(enumProto, "package entpb", "package ent", 1)
	opts := fixtureOptions(t, "enumschema", proto)
	opts.EntPackagePath = "example.com/project/database"
	code := generateFiles(t, opts)["userprofile.go"]
	assertContains(t, code,
		`ent "example.com/project/database"`,
		`ent2 "example.com/project/entpb"`,
		"func ToProtoUserProfile(e *ent.UserProfile) (*ent2.UserProfile, error)",
	)
}

const messageProto = `package pb

type User struct {
	Id       int64
	Name     string
	Nickname *string
}
`

func TestGenerateConverterFile_MissingMessages(t *testing.T) {
	opts := fixtureOptions(t, "schema", messageProto)
	err := GenerateConverterFile(opts)
	missing, ok := errors.AsType[*MissingProtoMessagesError](err)
	if !ok || !slices.Equal(missing.Missing, []string{"Post"}) {
		t.Fatalf("got %v, want a missing Post", err)
	}

	opts.MissingProtoPolicy = MissingProtoPolicyWarn
	var warning error
	opts.WarningHandler = func(err error) { warning = err }
	files := generateFiles(t, opts)
	if _, ok := files["user.go"]; !ok || len(files) != 1 {
		t.Errorf("generated %d files, want only user.go", len(files))
	}
	if _, ok := errors.AsType[*MissingProtoMessagesError](warning); !ok {
		t.Errorf("warning = %v, want a MissingProtoMessagesError", warning)
	}
}

func TestGenerateConverterFile_ProtoFieldContract(t *testing.T) {
	for _, tc := range []struct {
		name, old, new string
		want           ProtoFieldContractError
	}{
		{"missing", "Name     string", "", ProtoFieldContractError{Message: "User", Field: "Name", Expected: "string"}},
		{"type", "*string", "string", ProtoFieldContractError{Message: "User", Field: "Nickname", Expected: "*string", Actual: "string"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := fixtureOptions(t, "schema", strings.Replace(messageProto, tc.old, tc.new, 1))
			opts.MissingProtoPolicy = MissingProtoPolicyWarn
			opts.WarningHandler = func(error) {}
			err := GenerateConverterFile(opts)
			if got, ok := errors.AsType[*ProtoFieldContractError](err); !ok || *got != tc.want {
				t.Fatalf("got %v, want %v", err, &tc.want)
			}
		})
	}
}

func TestGenerateConverterFile_AutoFill(t *testing.T) {
	opts := fixtureOptions(t, "autofillschema", "package pb\n\ntype Item struct {\n\tId int64\n\tTitle string\n}\n")
	if err := GenerateConverterFile(opts); err == nil {
		t.Fatal("generation without annotations succeeded")
	}
	opts.AutoFill = true
	files := generateFiles(t, opts)
	assertContains(t, files["item.go"], "v.Title = e.Title")
	if len(files) != 1 {
		t.Errorf("generated %d files, want only item.go: Hidden is annotated with SkipGen", len(files))
	}
}

func TestGenerateConverterFile_InvalidOptions(t *testing.T) {
	opts := fixtureOptions(t, "schema", messageProto)
	opts.OutDir = ""
	if err, ok := errors.AsType[*RequiredOptionError](GenerateConverterFile(opts)); !ok || err.Field != "OutDir" {
		t.Errorf("empty OutDir: got %v", err)
	}
	opts = fixtureOptions(t, "schema", messageProto)
	opts.IDType = "uint32"
	if err, ok := errors.AsType[*InvalidIDTypeError](GenerateConverterFile(opts)); !ok || err.Value != "uint32" {
		t.Errorf("IDType uint32: got %v", err)
	}
	opts = fixtureOptions(t, "schema", messageProto)
	opts.MissingProtoPolicy = "WARN"
	if err := GenerateConverterFile(opts); err == nil {
		t.Error("unknown MissingProtoPolicy was accepted")
	}
}

func TestParseProtoFile_TopLevelDeclarationsOnly(t *testing.T) {
	opts := fixtureOptions(t, "schema", `package pb

type User struct{ Tags []*sub.Tag }

const User_OK = 1

var File_test = ""

func _() {
	type local struct{ X int }
	const localConst = 2
}
`)
	pb, err := parseProtoFile(opts.ProtoFile)
	if err != nil {
		t.Fatal(err)
	}
	if pb.name != "pb" || len(pb.messages) != 1 || pb.messages["User"]["Tags"] != "[]*sub.Tag" {
		t.Errorf("package %s, messages %v", pb.name, pb.messages)
	}
	if len(pb.consts) != 1 || !pb.consts["User_OK"] {
		t.Errorf("consts = %v, want only User_OK", pb.consts)
	}
}

func TestUnqualified(t *testing.T) {
	for in, want := range map[string]string{
		"":              "",
		"int64":         "int64",
		"*string":       "*string",
		"pb.Status":     "Status",
		"*pb.Status":    "*Status",
		"[]*pb.User":    "[]*User",
		"[][]byte":      "[][]byte",
		"[]*User":       "[]*User",
		"json.RawValue": "RawValue",
	} {
		if got := unqualified(in); got != want {
			t.Errorf("unqualified(%q) = %q, want %q", in, got, want)
		}
	}
}
