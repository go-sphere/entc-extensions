package inspect

import (
	"reflect"
	"slices"
	"testing"
)

type embedded struct{ ID int }

func TestFields(t *testing.T) {
	type message struct {
		embedded
		hidden    int
		IpV4      int32  `protobuf:"varint,1,opt,name=ip_v4,json=ipV4,proto3" json:"ipV4,omitempty"`
		HTTPURL   string `json:"http_url,omitempty"`
		Sensitive string `json:"-"`
		OmitOnly  string `json:",omitempty"`
		Untagged  string
	}
	_ = message{}.hidden
	var got []string
	for _, f := range Fields(reflect.TypeFor[message]()) {
		got = append(got, f.Name+"="+f.Key)
	}
	want := []string{"IpV4=ip_v4", "HTTPURL=http_url", "Sensitive=", "OmitOnly=", "Untagged="}
	if !slices.Equal(got, want) {
		t.Fatalf("Fields() = %v, want %v", got, want)
	}
}

func TestLookup(t *testing.T) {
	field := func(name, key string) Field {
		return Field{StructField: reflect.StructField{Name: name}, Key: key}
	}
	fields := []Field{
		field("IPV4Shadow", "shadow_ipv4"),
		field("IPV4", ""),
		field("AB", "a_b"),
		field("Ab", "ab"),
	}
	tests := []struct {
		names []string
		want  string
	}{
		{[]string{"ab"}, "Ab"},
		{[]string{"a_b"}, "AB"},
		{[]string{"AB"}, "AB"},
		{[]string{"ip_v4"}, "IPV4"},
		{[]string{"", "IpV4"}, "IPV4"},
		{[]string{"Shadow_IPV4"}, "IPV4Shadow"},
		{[]string{"missing", ""}, ""},
	}
	for _, tt := range tests {
		got, ok := Lookup(fields, tt.names...)
		if got.Name != tt.want || ok != (tt.want != "") {
			t.Errorf("Lookup(%q) = %q, %v; want %q", tt.names, got.Name, ok, tt.want)
		}
	}
}
