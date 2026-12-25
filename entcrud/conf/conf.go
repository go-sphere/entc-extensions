package conf

// FilesConf describes one generated bind package for
// [github.com/go-sphere/entc-extensions/entcrud.BindFiles].
type FilesConf struct {
	// Dir is the output directory, created if missing. Required; a relative
	// path is resolved against the working directory, and a symlink is
	// rejected.
	Dir string
	// Package is the Go package name of the generated files. Empty means
	// "bind".
	Package string
	// Entities lists the entities to generate, one file each.
	Entities []*EntityConf
}

// NewFilesConf returns a FilesConf for dir and package pkg containing
// entities.
func NewFilesConf(dir string, pkg string, entities ...*EntityConf) *FilesConf {
	return &FilesConf{Dir: dir, Package: pkg, Entities: entities}
}

// EntityConf describes the bind functions generated for one ent entity.
type EntityConf struct {
	// Source is a value of the ent entity struct, such as ent.User{} (a
	// pointer is also accepted). Its struct fields decide which protobuf
	// fields are bound, and its type name names the output file. Required.
	Source any
	// Target is a value of the protobuf message struct, such as
	// entpb.User{} (a pointer is also accepted). Required.
	Target any
	// Actions are values of ent builder types, such as ent.UserCreate{} and
	// ent.UserUpdateOne{}; one function is generated per action. An entity
	// with no actions produces no file.
	Actions []any
	// IgnoreFields lists the fields to leave out; see [WithIgnoreFields].
	IgnoreFields []string
	// CustomFieldConverters maps field names to converter functions; see
	// [WithCustomFieldConverter].
	CustomFieldConverters map[string]any
}

// NewEntity returns an EntityConf for source, target, and actions with opts
// applied in order. Package names and import paths are derived from the
// values' types by reflection.
func NewEntity(source, target any, actions []any, opts ...Option) *EntityConf {
	ctx := &EntityConf{Source: source, Target: target, Actions: actions}
	for _, opt := range opts {
		opt(ctx)
	}
	return ctx
}

// Option modifies an [EntityConf]; see [NewEntity].
type Option func(*EntityConf)

// WithIgnoreFields leaves fields out of the generated code, in addition to those
// of earlier uses. A field is named by its schema name, such as "password_hash",
// or its Go name; a name that neither the entity nor the message has is an error.
func WithIgnoreFields(fields ...string) Option {
	return func(c *EntityConf) {
		c.IgnoreFields = append(c.IgnoreFields, fields...)
	}
}

// WithCustomFieldConverter makes the generated code pass the protobuf value of
// field through converter before calling the ent setter. field is the ent field
// name, normally the ent field constant such as user.FieldBirthday; an unknown
// name is an error, and a later call for the same name wins.
//
// converter must be an exported top-level function (not a closure or method)
// with one parameter that accepts the protobuf field value, or the pointed-to
// value for pointer fields, and one result assignable to the setter argument,
// for example func(int64) time.Time. Anything else is reported in a
// [*TypeMismatchListError]. It is not called for an absent value.
func WithCustomFieldConverter(field string, converter any) Option {
	return func(c *EntityConf) {
		if c.CustomFieldConverters == nil {
			c.CustomFieldConverters = make(map[string]any)
		}
		c.CustomFieldConverters[field] = converter
	}
}
