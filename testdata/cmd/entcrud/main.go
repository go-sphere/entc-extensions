package main

import (
	"log"

	"github.com/go-sphere/entc-extensions/entcrud"
	"github.com/go-sphere/entc-extensions/entcrud/conf"
	"github.com/go-sphere/entc-extensions/testdata/api/entpb"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/conv"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/database/ent"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/database/ent/post"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/database/ent/user"
	"github.com/go-sphere/entc-extensions/testdata/internal/pkg/render/entmap"
)

func main() {
	config := conf.NewFilesConf(
		"./internal/pkg/render/entbind",
		"entbind",
		conf.NewEntity(
			ent.User{},
			entpb.User{},
			[]any{ent.UserCreate{}, ent.UserUpdateOne{}},
			conf.WithCustomFieldConverter(user.FieldBirthday, conv.ToEntUserBirthday),
			conf.WithCustomFieldConverter(user.FieldOptionalBirthday, conv.ToEntUserBirthday),
			conf.WithCustomFieldConverter(user.FieldOptionalLevel, entmap.ToEntUser_OptionalLevel),
			conf.WithCustomFieldConverter(user.FieldTier, entmap.ToEntUser_Tier),
			conf.WithCustomFieldConverter(user.FieldToken, conv.ToEntUUID),
			conf.WithCustomFieldConverter(user.FieldOptionalToken, conv.ToEntUUID),
		),
		conf.NewEntity(
			ent.Post{},
			entpb.Post{},
			[]any{ent.PostCreate{}, ent.PostUpdateOne{}},
			conf.WithCustomFieldConverter(post.FieldStatus, entmap.ToEntPost_Status),
			conf.WithCustomFieldConverter(post.FieldIPV4, entmap.ToEntPost_IPV4),
			conf.WithCustomFieldConverter(post.FieldVisibility, entmap.ToEntPost_Visibility),
		),
		conf.NewEntity(
			ent.Group{},
			entpb.Group{},
			[]any{ent.GroupCreate{}, ent.GroupUpdateOne{}},
			conf.WithIgnoreFields("users"),
		),
	)
	if err := entcrud.BindFiles(config); err != nil {
		log.Fatal(err)
	}
}
