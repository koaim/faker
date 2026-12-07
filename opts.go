package faker

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

const (
	minContainersLen = 1
	maxContainersLen = 3
	strLen           = 6
	timeYearsBack    = 200
	timeYearsForward = 200
	urlQueryCount    = 2
	urlWithUserInfo  = true
	pathLen          = 3
	maxDepth         = 3
	minInt           = 1
	maxTimeYears     = math.MaxInt64 / (366 * 24 * 60 * 60)
)

var (
	allowedDomainZones = []string{"com", "net", "org", "en", "site"}
	allowedUrlSchemes  = []string{"http", "https"}
	allowedRunes       = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789123456789")
)

// Custom describes a user-defined generator for values of a specific type.
type Custom struct {
	// Type is the type whose values F generates.
	Type reflect.Type
	// F generates a value of Type.
	F func() any
}

// OptionFunc is a functional option that configures an Option.
type OptionFunc func(o *Option)

// Option holds the settings used when generating random values.
type Option struct {
	// MinContainersLen is the minimum requested length of containers (at least 1).
	// Map key collisions can reduce the resulting map length.
	MinContainersLen int
	// MaxContainersLen is the maximum length of slices, maps, and channels.
	MaxContainersLen int
	// StrLen is the length of generated strings in runes (at least 1).
	StrLen int
	// AllowedRunes are the characters used to build random strings.
	AllowedRunes []rune
	// IgnoreFields lists struct fields to skip when generating values.
	IgnoreFields []string
	// CloseChannels reports whether generated channels should be closed.
	CloseChannels bool
	// CustomFakers lists custom generators applied to values of the types
	// they specify, overriding the default generation rules.
	CustomFakers []Custom
	// MaxRecursiveDepth limits nesting through fields that refer to the
	// enclosing struct's own type via pointers, slices, arrays, maps, or
	// channels. The root counts as level 1; values beyond the limit remain
	// zero.
	MaxRecursiveDepth uint
	// MinIntValue is the minimum value for generated int values.
	MinIntValue int64
	// MinInt8Value is the minimum value for generated int8 values.
	MinInt8Value int8
	// MinInt16Value is the minimum value for generated int16 values.
	MinInt16Value int16
	// MinInt32Value is the minimum value for generated int32 values.
	MinInt32Value int32
	// MinInt64Value is the minimum value for generated int64 values.
	MinInt64Value int64
	// MinUintValue is the minimum value for generated uint values.
	MinUintValue uint
	// MinUint8Value is the minimum value for generated uint8 values.
	MinUint8Value uint8
	// MinUint16Value is the minimum value for generated uint16 values.
	MinUint16Value uint16
	// MinUint32Value is the minimum value for generated uint32 values.
	MinUint32Value uint32
	// MinUint64Value is the minimum value for generated uint64 values.
	MinUint64Value uint64
	// MinUintptrValue is the minimum value for generated uintptr values.
	MinUintptrValue uintptr
	// MaxIntValue is the maximum value for generated int values.
	MaxIntValue int64
	// MaxInt8Value is the maximum value for generated int8 values.
	MaxInt8Value int8
	// MaxInt16Value is the maximum value for generated int16 values.
	MaxInt16Value int16
	// MaxInt32Value is the maximum value for generated int32 values.
	MaxInt32Value int32
	// MaxInt64Value is the maximum value for generated int64 values.
	MaxInt64Value int64
	// MaxUintValue is the maximum value for generated uint values.
	MaxUintValue uint
	// MaxUint8Value is the maximum value for generated uint8 values.
	MaxUint8Value uint8
	// MaxUint16Value is the maximum value for generated uint16 values.
	MaxUint16Value uint16
	// MaxUint32Value is the maximum value for generated uint32 values.
	MaxUint32Value uint32
	// MaxUint64Value is the maximum value for generated uint64 values.
	MaxUint64Value uint64
	// MaxUintptrValue is the maximum value for generated uintptr values.
	MaxUintptrValue uintptr

	// Url is the setting for generating random URL values.
	Url UrlOption
	// Time is the setting for generating random time.Time values.
	Time TimeOption
}

func (o Option) validate(t *testing.T) {
	t.Helper()

	if err := o.validationError(); err != nil {
		t.Fatal(err)
	}
}

func (o Option) validationError() error {
	var errs []error

	if o.MinContainersLen < 1 {
		errs = append(errs, fmt.Errorf("MinContainersLen must be >= 1"))
	}

	if o.MaxContainersLen < o.MinContainersLen {
		errs = append(errs, fmt.Errorf("MaxContainersLen must be >= MinContainersLen"))
	}

	if o.MaxContainersLen-o.MinContainersLen == math.MaxInt {
		errs = append(errs, fmt.Errorf("container length range is too large"))
	}

	if o.StrLen < 1 {
		errs = append(errs, fmt.Errorf("StrLen must be >= 1"))
	}

	if o.Time.YearsBack < 0 {
		errs = append(errs, fmt.Errorf("Time.YearsBack must be non-negative"))
	}
	if o.Time.YearsForward < 0 {
		errs = append(errs, fmt.Errorf("Time.YearsForward must be non-negative"))
	}
	if o.Time.YearsBack >= 0 && o.Time.YearsForward >= 0 && int64(o.Time.YearsBack) > maxTimeYears-int64(o.Time.YearsForward) {
		errs = append(errs, fmt.Errorf("time range is too large"))
	}

	if len(o.AllowedRunes) == 0 {
		errs = append(errs, fmt.Errorf("AllowedRunes must not be empty"))
	}

	for i, r := range o.AllowedRunes {
		if !utf8.ValidRune(r) {
			errs = append(errs, fmt.Errorf("AllowedRunes[%d] must be a valid Unicode rune", i))
		}
	}

	seenTypes := make(map[reflect.Type]int, len(o.CustomFakers))
	for i, f := range o.CustomFakers {
		if f.Type == nil {
			errs = append(errs, fmt.Errorf("CustomFakers[%d].Type must not be nil", i))
		} else if first, ok := seenTypes[f.Type]; ok {
			errs = append(errs, fmt.Errorf("CustomFakers[%d].Type duplicates CustomFakers[%d].Type (%v)", i, first, f.Type))
		} else {
			seenTypes[f.Type] = i
		}
		if f.F == nil {
			errs = append(errs, fmt.Errorf("CustomFakers[%d].F must not be nil", i))
		}
	}

	if o.Url.QueryCount < 0 {
		errs = append(errs, fmt.Errorf("Url.QueryCount must be non-negative"))
	}

	if o.Url.PathLen < 0 {
		errs = append(errs, fmt.Errorf("Url.PathLen must be non-negative"))
	}

	if len(o.Url.AllowedDomainZones) == 0 {
		errs = append(errs, fmt.Errorf("Url.AvailableDomainZones must not be empty"))
	}

	for i, zone := range o.Url.AllowedDomainZones {
		if strings.TrimSpace(zone) == "" {
			errs = append(errs, fmt.Errorf("Url.AvailableDomainZones[%d] must not be empty", i))
		}
	}

	if len(o.Url.AllowedSchemes) == 0 {
		errs = append(errs, fmt.Errorf("Url.AvailableSchemes must not be empty"))
	}

	for i, scheme := range o.Url.AllowedSchemes {
		if strings.TrimSpace(scheme) == "" {
			errs = append(errs, fmt.Errorf("Url.AllowedSchemes[%d] must not be empty", i))
		}
	}

	if o.MaxRecursiveDepth < 1 {
		errs = append(errs, fmt.Errorf("MaxRecursiveDeath must be >= 1"))
	}

	if o.MinIntValue < math.MinInt {
		errs = append(errs, fmt.Errorf("MinIntValue must be >= math.MinInt"))
	}

	if o.MinIntValue > o.MaxIntValue {
		errs = append(errs, fmt.Errorf("MinIntValue must be <= MaxIntValue"))
	}
	if o.MinInt8Value > o.MaxInt8Value {
		errs = append(errs, fmt.Errorf("MinInt8Value must be <= MaxInt8Value"))
	}
	if o.MinInt16Value > o.MaxInt16Value {
		errs = append(errs, fmt.Errorf("MinInt16Value must be <= MaxInt16Value"))
	}
	if o.MinInt32Value > o.MaxInt32Value {
		errs = append(errs, fmt.Errorf("MinInt32Value must be <= MaxInt32Value"))
	}
	if o.MinInt64Value > o.MaxInt64Value {
		errs = append(errs, fmt.Errorf("MinInt64Value must be <= MaxInt64Value"))
	}
	if o.MinUintValue > o.MaxUintValue {
		errs = append(errs, fmt.Errorf("MinUintValue must be <= MaxUintValue"))
	}
	if o.MinUint8Value > o.MaxUint8Value {
		errs = append(errs, fmt.Errorf("MinUint8Value must be <= MaxUint8Value"))
	}
	if o.MinUint16Value > o.MaxUint16Value {
		errs = append(errs, fmt.Errorf("MinUint16Value must be <= MaxUint16Value"))
	}
	if o.MinUint32Value > o.MaxUint32Value {
		errs = append(errs, fmt.Errorf("MinUint32Value must be <= MaxUint32Value"))
	}
	if o.MinUint64Value > o.MaxUint64Value {
		errs = append(errs, fmt.Errorf("MinUint64Value must be <= MaxUint64Value"))
	}
	if o.MinUintptrValue > o.MaxUintptrValue {
		errs = append(errs, fmt.Errorf("MinUintptrValue must be <= MaxUintptrValue"))
	}

	return errors.Join(errs...)
}

// UrlOption holds the settings used when generating random URL values.
type UrlOption struct {
	// QueryCount is the number of query parameters to add to generated URLs.
	QueryCount int
	// WithUserInfo reports whether generated URLs include user info (login and password).
	WithUserInfo bool
	// AllowedDomainZones lists the domain zones used to build URL hosts.
	AllowedDomainZones []string
	// AllowedSchemes lists the URL schemes used when generating URLs.
	AllowedSchemes []string
	// PathLen is the length of the generated URL path in runes.
	PathLen int
}

// TimeOption sets the calendar-year range around now for time.Time values.
// Both zero means the current Unix second, with random nanoseconds.
// Negative years and ranges that risk Unix-second overflow are rejected.
type TimeOption struct {
	// YearsBack is the number of calendar years before now (inclusive).
	YearsBack int
	// YearsForward is the number of calendar years after now (inclusive).
	YearsForward int
}

// DefaultOption returns an Option with the default generation settings.
func DefaultOption() Option {
	return Option{
		MinContainersLen:  minContainersLen,
		MaxContainersLen:  maxContainersLen,
		AllowedRunes:      slices.Clone(allowedRunes),
		StrLen:            strLen,
		MaxRecursiveDepth: maxDepth,
		Time: TimeOption{
			YearsBack:    timeYearsBack,
			YearsForward: timeYearsForward,
		},
		Url: UrlOption{
			QueryCount:         urlQueryCount,
			WithUserInfo:       urlWithUserInfo,
			AllowedDomainZones: slices.Clone(allowedDomainZones),
			AllowedSchemes:     slices.Clone(allowedUrlSchemes),
			PathLen:            pathLen,
		},
		MinIntValue:     minInt,
		MinInt8Value:    minInt,
		MinInt16Value:   minInt,
		MinInt32Value:   minInt,
		MinInt64Value:   minInt,
		MinUintValue:    minInt,
		MinUint8Value:   minInt,
		MinUint16Value:  minInt,
		MinUint32Value:  minInt,
		MinUint64Value:  minInt,
		MinUintptrValue: minInt,
		MaxIntValue:     math.MaxInt,
		MaxInt8Value:    math.MaxInt8,
		MaxInt16Value:   math.MaxInt16,
		MaxInt32Value:   math.MaxInt32,
		MaxInt64Value:   math.MaxInt64,
		MaxUintValue:    math.MaxUint,
		MaxUint8Value:   math.MaxUint8,
		MaxUint16Value:  math.MaxUint16,
		MaxUint32Value:  math.MaxUint32,
		MaxUint64Value:  math.MaxUint64,
		MaxUintptrValue: math.MaxUint,
	}
}

// WithIgnoreFields adds the given fields to the
// list of struct fields to skip when generating values.
func WithIgnoreFields(fields ...string) OptionFunc {
	return func(o *Option) {
		o.IgnoreFields = append(o.IgnoreFields, fields...)
	}
}

// WithAllowedRunes sets the runes used when generating random strings.
func WithAllowedRunes(r []rune) OptionFunc {
	return func(o *Option) {
		o.AllowedRunes = r
	}
}

// WithAllowedDomainZones sets the domain zones used to build URL hosts.
func WithAllowedDomainZones(z []string) OptionFunc {
	return func(o *Option) {
		o.Url.AllowedDomainZones = z
	}
}

// WithAllowedUrlSchemes sets the schemes used when generating URLs.
func WithAllowedUrlSchemes(s []string) OptionFunc {
	return func(o *Option) {
		o.Url.AllowedSchemes = s
	}
}

// WithUrlUserInfo sets whether generated URLs include
// user info (login and password).
func WithUrlUserInfo(val bool) OptionFunc {
	return func(o *Option) {
		o.Url.WithUserInfo = val
	}
}

// WithUrlQueryCount sets the number of query parameters to add to generated URLs.
func WithUrlQueryCount(c uint) OptionFunc {
	return func(o *Option) {
		o.Url.QueryCount = int(c)
	}
}

// WithUrlPathLen sets the length of generated URL paths in runes.
func WithUrlPathLen(l uint) OptionFunc {
	return func(o *Option) {
		o.Url.PathLen = int(l)
	}
}

// WithContainersLen sets the min and max length of
// slices, maps, and channels. The bounds must satisfy 1 <= min <= max.
func WithContainersLen(min, max uint) OptionFunc {
	return func(o *Option) {
		o.MinContainersLen = int(min)
		o.MaxContainersLen = int(max)
	}
}

// WithStrLen sets the length of generated strings in runes. l must be at least 1.
func WithStrLen(l uint) OptionFunc {
	return func(o *Option) {
		o.StrLen = int(l)
	}
}

// WithCloseChannels enables closing generated channels.
func WithCloseChannels() OptionFunc {
	return func(o *Option) {
		o.CloseChannels = true
	}
}

// WithTimeYearsBack sets the non-negative number of calendar years before now.
func WithTimeYearsBack(years uint) OptionFunc {
	return func(o *Option) {
		o.Time.YearsBack = int(years)
	}
}

// WithTimeYearsForward sets the non-negative number of calendar years after now.
func WithTimeYearsForward(years uint) OptionFunc {
	return func(o *Option) {
		o.Time.YearsForward = int(years)
	}
}

// WithMinIntValue sets the minimum value for generated int values.
func WithMinIntValue(min int64) OptionFunc {
	return func(o *Option) {
		o.MinIntValue = min
	}
}

// WithMinInt8Value sets the minimum value for generated int8 values.
func WithMinInt8Value(min int8) OptionFunc {
	return func(o *Option) {
		o.MinInt8Value = min
	}
}

// WithMinInt16Value sets the minimum value for generated int16 values.
func WithMinInt16Value(min int16) OptionFunc {
	return func(o *Option) {
		o.MinInt16Value = min
	}
}

// WithMinInt32Value sets the minimum value for generated int32 values.
func WithMinInt32Value(min int32) OptionFunc {
	return func(o *Option) {
		o.MinInt32Value = min
	}
}

// WithMinInt64Value sets the minimum value for generated int64 values.
func WithMinInt64Value(min int64) OptionFunc {
	return func(o *Option) {
		o.MinInt64Value = min
	}
}

// WithMinUintValue sets the minimum value for generated uint values.
func WithMinUintValue(min uint) OptionFunc {
	return func(o *Option) {
		o.MinUintValue = min
	}
}

// WithMinUint8Value sets the minimum value for generated uint8 values.
func WithMinUint8Value(min uint8) OptionFunc {
	return func(o *Option) {
		o.MinUint8Value = min
	}
}

// WithMinUint16Value sets the minimum value for generated uint16 values.
func WithMinUint16Value(min uint16) OptionFunc {
	return func(o *Option) {
		o.MinUint16Value = min
	}
}

// WithMinUint32Value sets the minimum value for generated uint32 values.
func WithMinUint32Value(min uint32) OptionFunc {
	return func(o *Option) {
		o.MinUint32Value = min
	}
}

// WithMinUint64Value sets the minimum value for generated uint64 values.
func WithMinUint64Value(min uint64) OptionFunc {
	return func(o *Option) {
		o.MinUint64Value = min
	}
}

// WithMinUintptrValue sets the minimum value for generated uintptr values.
func WithMinUintptrValue(min uintptr) OptionFunc {
	return func(o *Option) {
		o.MinUintptrValue = min
	}
}

// WithMaxIntValue sets the maximum value for generated int values.
func WithMaxIntValue(max int64) OptionFunc {
	return func(o *Option) {
		o.MaxIntValue = max
	}
}

// WithMaxInt8Value sets the maximum value for generated int8 values.
func WithMaxInt8Value(max int8) OptionFunc {
	return func(o *Option) {
		o.MaxInt8Value = max
	}
}

// WithMaxInt16Value sets the maximum value for generated int16 values.
func WithMaxInt16Value(max int16) OptionFunc {
	return func(o *Option) {
		o.MaxInt16Value = max
	}
}

// WithMaxInt32Value sets the maximum value for generated int32 values.
func WithMaxInt32Value(max int32) OptionFunc {
	return func(o *Option) {
		o.MaxInt32Value = max
	}
}

// WithMaxInt64Value sets the maximum value for generated int64 values.
func WithMaxInt64Value(max int64) OptionFunc {
	return func(o *Option) {
		o.MaxInt64Value = max
	}
}

// WithMaxUintValue sets the maximum value for generated uint values.
func WithMaxUintValue(max uint) OptionFunc {
	return func(o *Option) {
		o.MaxUintValue = max
	}
}

// WithMaxUint8Value sets the maximum value for generated uint8 values.
func WithMaxUint8Value(max uint8) OptionFunc {
	return func(o *Option) {
		o.MaxUint8Value = max
	}
}

// WithMaxUint16Value sets the maximum value for generated uint16 values.
func WithMaxUint16Value(max uint16) OptionFunc {
	return func(o *Option) {
		o.MaxUint16Value = max
	}
}

// WithMaxUint32Value sets the maximum value for generated uint32 values.
func WithMaxUint32Value(max uint32) OptionFunc {
	return func(o *Option) {
		o.MaxUint32Value = max
	}
}

// WithMaxUint64Value sets the maximum value for generated uint64 values.
func WithMaxUint64Value(max uint64) OptionFunc {
	return func(o *Option) {
		o.MaxUint64Value = max
	}
}

// WithMaxUintptrValue sets the maximum value for generated uintptr values.
func WithMaxUintptrValue(max uintptr) OptionFunc {
	return func(o *Option) {
		o.MaxUintptrValue = max
	}
}

// WithRecursiveDepth sets the maximum depth for fields that recurse into the
// enclosing struct's own type via pointers, slices, arrays, maps, or channels.
// The root counts as level 1. depth must be at least 1.
func WithRecursiveDepth(depth uint) OptionFunc {
	return func(o *Option) {
		o.MaxRecursiveDepth = depth
	}
}

// WithBuilder appends a Custom generator for
// values of type T. When a value of that exact type is generated, f is
// called and its result is used instead of the default generation rules.
func WithBuilder[T any](f func() T) OptionFunc {
	return func(o *Option) {
		if f == nil {
			return
		}

		o.CustomFakers = append(o.CustomFakers, Custom{
			Type: reflect.TypeFor[T](),
			F:    func() any { return f() },
		})
	}
}
