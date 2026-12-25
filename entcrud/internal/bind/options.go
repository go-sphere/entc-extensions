package bind

// Options holds the settings of one bind call; see [Option].
type Options struct {
	skipZero   fieldSet
	clearOnNil fieldSet
	ignored    fieldSet
	kept       fieldSet // nil means every field
}

// Option changes how a bind function treats the fields it names. Fields are
// named by their ent field constants, such as user.FieldName.
type Option func(*Options)

// NewBindOptions returns the Options that result from options.
func NewBindOptions(options ...Option) *Options {
	o := &Options{}
	for _, opt := range options {
		opt(o)
	}
	return o
}

// IgnoreSetZeroField leaves the ent field unset when its protobuf value is zero.
// Without it a zero value is set, and a nil bytes or repeated field is set to an
// empty slice. A zero ID and an absent optional or message field are never set.
func IgnoreSetZeroField(fields ...string) Option {
	return func(o *Options) { o.skipZero = o.skipZero.with(fields) }
}

// ClearOnNilField clears the ent field when its protobuf value is nil. It
// applies to optional, message, bytes, and repeated fields whose ent builder
// can clear them.
func ClearOnNilField(fields ...string) Option {
	return func(o *Options) { o.clearOnNil = o.clearOnNil.with(fields) }
}

// IgnoreField leaves the fields out of the bind call. It takes precedence over
// [KeepFieldsOnly].
func IgnoreField(fields ...string) Option {
	return func(o *Options) { o.ignored = o.ignored.with(fields) }
}

// KeepFieldsOnly leaves all other fields out of the bind call. Several uses add
// up.
func KeepFieldsOnly(fields ...string) Option {
	return func(o *Options) { o.kept = o.kept.with(fields) }
}

// ClearOnNil reports whether a nil value clears field.
func (o *Options) ClearOnNil(field string) bool {
	return o.clearOnNil.has(field)
}

// CanSetZero reports whether field may be set to its zero value.
func (o *Options) CanSetZero(field string) bool {
	return !o.skipZero.has(field)
}

// CanSetField reports whether field takes part in the bind call.
func (o *Options) CanSetField(field string) bool {
	return !o.ignored.has(field) && (o.kept == nil || o.kept.has(field))
}

type fieldSet map[string]struct{}

func (s fieldSet) has(field string) bool {
	_, ok := s[field]
	return ok
}

func (s fieldSet) with(fields []string) fieldSet {
	if s == nil {
		s = make(fieldSet, len(fields))
	}
	for _, field := range fields {
		s[field] = struct{}{}
	}
	return s
}

// emptyIfNil returns s, or an empty non-nil slice when s is nil.
func emptyIfNil[S ~[]E, E any](s S) S {
	if s == nil {
		return S{}
	}
	return s
}
