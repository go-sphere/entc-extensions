package tests

import (
	"testing"

	"github.com/go-sphere/entc-extensions/testdata/api/entpb"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/database/ent"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/database/ent/post"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/database/ent/user"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/render/entbind"
)

// A nil slice would be stored as NULL (bytes) or JSON null (repeated), which a
// NOT NULL column rejects, so an empty protobuf value must reach ent non-nil.
func TestEntcrudBindsNilSlicesAsEmpty(t *testing.T) {
	client := ent.NewClient()
	mutations := map[string]*ent.UserMutation{
		"create": entbind.CreateUser(client.User.Create(), &entpb.User{}).Mutation(),
		"update": entbind.UpdateOneUser(client.User.UpdateOneID(1), &entpb.User{}).Mutation(),
	}
	for name, m := range mutations {
		t.Run(name, func(t *testing.T) {
			if v, ok := m.Avatar(); !ok || v == nil || len(v) != 0 {
				t.Errorf("Avatar() = %#v, %v; want empty non-nil bytes", v, ok)
			}
			if v, ok := m.Tags(); !ok || v == nil || len(v) != 0 {
				t.Errorf("Tags() = %#v, %v; want empty non-nil slice", v, ok)
			}
		})
	}

	m := entbind.UpdateOneUser(client.User.UpdateOneID(1), &entpb.User{},
		entbind.IgnoreSetZeroField(user.FieldAvatar, user.FieldTags)).Mutation()
	if _, ok := m.Avatar(); ok {
		t.Error("IgnoreSetZeroField did not skip nil bytes")
	}
	if _, ok := m.Tags(); ok {
		t.Error("IgnoreSetZeroField did not skip a nil repeated field")
	}
}

func TestEntcrudOptionalBytesPresence(t *testing.T) {
	client := ent.NewClient()
	bind := func(msg *entpb.User, options ...entbind.Option) *ent.UserMutation {
		return entbind.UpdateOneUser(client.User.UpdateOneID(1), msg, options...).Mutation()
	}

	m := bind(&entpb.User{})
	if v, ok := m.OptionalBlob(); ok {
		t.Errorf("absent optional bytes were set to %#v", v)
	}
	if m.OptionalBlobCleared() {
		t.Error("absent optional bytes were cleared without ClearOnNilField")
	}

	m = bind(&entpb.User{}, entbind.ClearOnNilField(user.FieldOptionalBlob))
	if !m.OptionalBlobCleared() {
		t.Error("ClearOnNilField did not clear absent optional bytes")
	}

	m = bind(&entpb.User{OptionalBlob: []byte{}}, entbind.ClearOnNilField(user.FieldOptionalBlob))
	if v, ok := m.OptionalBlob(); !ok || v == nil || len(v) != 0 {
		t.Errorf("present empty optional bytes = %#v, %v; want empty non-nil bytes", v, ok)
	}
}

func TestEntcrudCreateSkipsZeroID(t *testing.T) {
	client := ent.NewClient()

	m := entbind.CreatePost(client.Post.Create(), &entpb.Post{}).Mutation()
	if id, ok := m.ID(); ok {
		t.Errorf("zero protobuf ID was set to %d", id)
	}

	m = entbind.CreatePost(client.Post.Create(), &entpb.Post{Id: 7}).Mutation()
	if id, ok := m.ID(); !ok || id != 7 {
		t.Errorf("ID() = %d, %v; want 7, true", id, ok)
	}

	m = entbind.CreatePost(client.Post.Create(), &entpb.Post{Id: 7}, entbind.IgnoreField(post.FieldID)).Mutation()
	if _, ok := m.ID(); ok {
		t.Error("IgnoreField did not skip the ID")
	}
}
