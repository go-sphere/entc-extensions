package entconv

import (
	"database/sql"
	"database/sql/driver"
	"net"
	"net/url"
	"testing"

	"entgo.io/ent"
	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type (
	namedString string
	namedInt    int
	valuerInt   int32
	otherUUID   [16]byte
)

func (valuerInt) Value() (driver.Value, error) { return nil, nil }

func (otherUUID) Value() (driver.Value, error) { return nil, nil }

func (*otherUUID) Scan(any) error { return nil }

func TestConvertible(t *testing.T) {
	for _, tc := range []struct {
		field  ent.Field
		pbType string
		want   bool
	}{
		{field.Bool("f"), "bool", true},
		{field.Bool("f"), "int64", false},
		{field.String("f"), "string", true},
		{field.String("f"), "[]byte", true},
		{field.String("f"), "int64", false},
		{field.String("f"), "bool", false},
		{field.String("f").GoType(namedString("")), "string", true},
		{field.String("f").GoType(&url.URL{}), "string", false},
		{field.String("f").GoType(sql.NullString{}), "string", false},
		{field.Bytes("f"), "[]byte", true},
		{field.Bytes("f"), "uint32", false},
		{field.Bytes("f").GoType(net.IP(nil)), "[]byte", true},
		{field.Int8("f"), "int32", true},
		{field.Float32("f"), "float64", true},
		{field.Int("f"), "string", false},
		{field.Int("f").GoType(namedInt(0)), "int64", true},
		{field.Int32("f").GoType(valuerInt(0)), "int32", false},
		{field.Float("f").GoType(sql.NullFloat64{}), "float64", false},
		{field.Time("f"), "int64", true},
		{field.Time("f"), "string", false},
		{field.Time("f").GoType(sql.NullTime{}), "int64", false},
		{field.UUID("f", uuid.UUID{}), "string", true},
		{field.UUID("f", uuid.UUID{}), "[]byte", false},
		{field.UUID("f", otherUUID{}), "string", false},
		{field.Enum("f").Values("a"), "string", true},
		{field.Enum("f").Values("a"), "int32", false},
	} {
		info := tc.field.Descriptor().Info
		if got := convertible(&gen.Field{Name: "f", Type: info}, tc.pbType); got != tc.want {
			t.Errorf("convertible(%s %s, %s) = %v, want %v", info.ConstName(), info, tc.pbType, got, tc.want)
		}
	}
}
