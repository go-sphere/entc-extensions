package tests

import (
	"reflect"
	"testing"
	"time"

	"github.com/go-sphere/entc-extensions/testdata/api/entpb"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/database/ent"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/database/ent/post"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/database/ent/user"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/model"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/render/entmap"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/typepb"
)

// assertConverts checks that toProto turns entity into message and toEnt turns
// message back into entity.
func assertConverts[E any, M proto.Message](t *testing.T, toProto func(*E) (M, error), toEnt func(M) (*E, error), entity *E, message M) {
	t.Helper()
	gotMessage, err := toProto(entity)
	if err != nil {
		t.Fatalf("to protobuf: %v", err)
	}
	if !proto.Equal(gotMessage, message) {
		t.Errorf("to protobuf: got %v, want %v", gotMessage, message)
	}
	gotEntity, err := toEnt(message)
	if err != nil {
		t.Fatalf("to ent: %v", err)
	}
	if !reflect.DeepEqual(gotEntity, entity) {
		t.Errorf("to ent: got %+v, want %+v", gotEntity, entity)
	}
}

func TestEntconvConvertsEveryField(t *testing.T) {
	now := time.Unix(1_723_456_789, 0)
	timestamps := []*timestamppb.Timestamp{timestamppb.New(now)}
	token := uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	assertConverts(t, entmap.ToProtoUser, entmap.ToEntUser, &ent.User{
		ID:               42,
		Name:             "alice",
		Age:              30,
		Active:           true,
		Score:            98.5,
		Birthday:         now,
		Avatar:           []byte{1, 2, 3},
		Status:           "ok",
		Email:            "alice@example.com",
		Balance:          128,
		Role:             7,
		Rank:             3,
		Quota:            4096,
		Tags:             []string{"staff", "beta"},
		Points:           []int64{9, 8, 7},
		OptionalBlob:     new([]byte{4, 5, 6}),
		OptionalCount:    new(12),
		OptionalBirthday: new(now),
		OptionalLevel:    new(user.OptionalLevelHigh),
		OptionalNote:     new("memo"),
		Nickname:         "ali",
		Timestamps:       timestamps,
		NullMarker:       structpb.NullValue_NULL_VALUE,
		Kind:             new(typepb.Field_TYPE_STRING),
		Tier:             model.Tier("pro"),
		Token:            token,
		OptionalToken:    new(token),
	}, &entpb.User{
		Id:               42,
		Name:             "alice",
		Age:              30,
		Active:           true,
		Score:            98.5,
		Birthday:         now.Unix(),
		Avatar:           []byte{1, 2, 3},
		Status:           "ok",
		Email:            "alice@example.com",
		Balance:          128,
		Role:             7,
		Rank:             3,
		Quota:            4096,
		Tags:             []string{"staff", "beta"},
		Points:           []int64{9, 8, 7},
		OptionalBlob:     []byte{4, 5, 6},
		OptionalCount:    new(int64(12)),
		OptionalBirthday: new(now.Unix()),
		OptionalLevel:    new(entpb.User_OPTIONAL_LEVEL_HIGH),
		OptionalNote:     new("memo"),
		Nickname:         "ali",
		Timestamps:       timestamps,
		NullMarker:       structpb.NullValue_NULL_VALUE,
		Kind:             new(typepb.Field_TYPE_STRING),
		Tier:             entpb.User_TIER_PRO,
		Token:            token.String(),
		OptionalToken:    new(token.String()),
	})
	assertConverts(t, entmap.ToProtoPost, entmap.ToEntPost, &ent.Post{
		ID:         10,
		Title:      "hello",
		Content:    "world",
		ViewCount:  99,
		Published:  true,
		Status:     post.StatusInProgress,
		Likes:      7,
		Shares:     11,
		IPV4:       post.IPV4High,
		Visibility: post.VisibilityPrivate,
	}, &entpb.Post{
		Id:         10,
		Title:      "hello",
		Content:    "world",
		ViewCount:  99,
		Published:  true,
		Status:     entpb.Post_STATUS_IN_PROGRESS,
		Likes:      7,
		Shares:     11,
		IpV4:       entpb.Post_IP_V4_HIGH,
		Visibility: entpb.Post_VISIBILITY_ME,
	})
}

func TestEntconvKeepsZeroAndAbsentValues(t *testing.T) {
	assertConverts(t, entmap.ToProtoUser, entmap.ToEntUser, nil, nil)
	assertConverts(t, entmap.ToProtoUser, entmap.ToEntUser, &ent.User{}, &entpb.User{})
	// An optional field tells its zero value from an absent one.
	assertConverts(t, entmap.ToProtoUser, entmap.ToEntUser, &ent.User{
		OptionalBirthday: new(time.Unix(0, 0)),
		OptionalToken:    new(uuid.Nil),
	}, &entpb.User{
		OptionalBirthday: new(int64(0)),
		OptionalToken:    new(uuid.Nil.String()),
	})
}

func TestEntconvLeavesSensitiveFieldsOutOfProtobuf(t *testing.T) {
	message, err := entmap.ToProtoUser(&ent.User{Password: "hash"})
	if err != nil || message.GetPassword() != "" {
		t.Errorf("ToProtoUser: password %q, error %v; want no password", message.GetPassword(), err)
	}
	entity, err := entmap.ToEntUser(&entpb.User{Password: "hash"})
	if err != nil || entity == nil || entity.Password != "hash" {
		t.Errorf("ToEntUser = %v, %v; want password hash", entity, err)
	}
}

func TestEntconvRejectsInvalidUUIDs(t *testing.T) {
	for name, message := range map[string]*entpb.User{
		"required": {Token: "nope"},
		"optional": {OptionalToken: new("")},
	} {
		if got, err := entmap.ToEntUser(message); err == nil {
			t.Errorf("%s: ToEntUser = %v, want an error", name, got)
		}
	}
}

func TestEntconvRejectsUnknownEnumValues(t *testing.T) {
	for name, entity := range map[string]*ent.User{
		"required": {Tier: "gold"},
		"optional": {OptionalLevel: new(user.OptionalLevel("medium"))},
	} {
		if got, err := entmap.ToProtoUser(entity); err == nil {
			t.Errorf("%s: ToProtoUser = %v, want an error", name, got)
		}
	}
	for name, message := range map[string]*entpb.User{
		"required": {Tier: 9},
		"optional": {OptionalLevel: new(entpb.User_OptionalLevel(9))},
	} {
		if got, err := entmap.ToEntUser(message); err == nil {
			t.Errorf("%s: ToEntUser = %v, want an error", name, got)
		}
	}
}
