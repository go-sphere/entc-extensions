// Package model holds custom Go types used by the testdata ent schema.
package model

// Nickname is a named string stored through field.String(...).GoType.
type Nickname string

// Tier is a named string stored through field.Enum(...).GoType.
type Tier string

// Values returns the enum values; ent requires it of an enum's GoType.
func (Tier) Values() []string { return []string{"free", "pro"} }
