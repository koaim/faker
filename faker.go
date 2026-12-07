// Package faker generates fake data for arbitrary Go types.
//
// It fills structs, slices, maps, and primitive values with random
// values using reflection. See the Make function for details.
package faker

import (
	"errors"
	"math/rand/v2"
	"net"
	"net/url"
	"reflect"
	"slices"
	"testing"
	"time"
	"uuid"
)

// Make returns fake data of type T, applying opts to defaults in order.
// Invalid options fail the test via t.Fatal.
//
// Supports all built-in integers (including byte, rune, uintptr), floats,
// complex numbers, string, bool, uuid.UUID, time.Time, url.URL, net.IP,
// net.IPMask, net.IPNet, net.HardwareAddr, and error by exact type.
// Distinct defined types such as type ID int need a CustomFaker.
//
// Recursively fills structs, slices, arrays, maps, buffered bidirectional
// channels, and pointers (non-nil by default). Skips fields in IgnoreFields
// or that cannot be set.
func Make[T any](t *testing.T, opts ...OptionFunc) T {
	t.Helper()

	o := DefaultOption()
	for _, v := range opts {
		v(&o)
	}
	o.validate(t)

	var v T
	fill(&v, o)

	return v
}

// MakeWithOverrides generates a value with default options, then applies funcs
// in order before returning the value. Each function receives a pointer
// to the value and can modify any part of it.
func MakeWithOverrides[T any](funcs ...func(v *T)) T {
	o := DefaultOption()

	var v T
	fill(&v, o)

	for _, f := range funcs {
		f(&v)
	}

	return v
}

// MakeWithOption returns fake data of type T using opt as given, without
// merging defaults. It validates opt first and calls t.Fatal if invalid.
func MakeWithOption[T any](t *testing.T, opt Option) T {
	t.Helper()

	opt.validate(t)

	var v T
	fill(&v, opt)

	return v
}

func fill(v any, opt Option) {
	rv := reflect.ValueOf(v).Elem()
	rvType := rv.Type()
	rvKind := rv.Kind()

	for _, f := range opt.CustomFakers {
		if f.Type == rvType {
			value := reflect.ValueOf(f.F())
			if !value.IsValid() && rvKind == reflect.Interface {
				rv.SetZero()
			} else {
				rv.Set(value)
			}
			return
		}
	}

	switch rvType {
	case reflect.TypeFor[string]():
		fillString(rv, opt)
	case reflect.TypeFor[int](), reflect.TypeFor[int8](), reflect.TypeFor[int16](), reflect.TypeFor[int32](), reflect.TypeFor[int64]():
		fillInt(rv, opt)
	case reflect.TypeFor[uint](), reflect.TypeFor[uint8](), reflect.TypeFor[uint16](), reflect.TypeFor[uint32](), reflect.TypeFor[uint64](), reflect.TypeFor[uintptr]():
		fillUint(rv, opt)
	case reflect.TypeFor[uuid.UUID]():
		rv.Set(reflect.ValueOf(uuid.NewV7()))
	case reflect.TypeFor[time.Time]():
		fillTime(rv, opt)
	case reflect.TypeFor[url.URL]():
		fillURL(rv, opt)
	case reflect.TypeFor[net.IPNet]():
		fillIPNet(rv)
	case reflect.TypeFor[net.IP]():
		fillIP(rv)
	case reflect.TypeFor[net.IPMask]():
		fillIPMask(rv)
	case reflect.TypeFor[net.HardwareAddr]():
		fillHardwareAddr(rv)
	case reflect.TypeFor[bool]():
		rv.SetBool(true)
	case reflect.TypeFor[error]():
		rv.Set(reflect.ValueOf(errors.New(randStr(opt.AllowedRunes, opt.StrLen))))
	case reflect.TypeFor[float64](), reflect.TypeFor[float32]():
		rv.SetFloat(rand.NormFloat64())
	case reflect.TypeFor[complex64](), reflect.TypeFor[complex128]():
		rv.SetComplex(complex(rand.NormFloat64(), rand.NormFloat64()))
	default:
		switch rvKind {
		case reflect.Struct:
			fillStruct(rv, opt)
		case reflect.Slice:
			fillSlice(rv, opt)
		case reflect.Array:
			fillArray(rv, opt)
		case reflect.Map:
			fillMap(rv, opt)
		case reflect.Chan:
			fillChan(rv, opt)
		case reflect.Pointer:
			fillPointer(rv, opt)
		}
	}
}

func fillUint(rv reflect.Value, opt Option) {
	switch rv.Kind() {
	case reflect.Uint8:
		rv.SetUint(randInRange(uint64(opt.MinUint8Value), uint64(opt.MaxUint8Value)))
	case reflect.Uint16:
		rv.SetUint(randInRange(uint64(opt.MinUint16Value), uint64(opt.MaxUint16Value)))
	case reflect.Uint32:
		rv.SetUint(randInRange(uint64(opt.MinUint32Value), uint64(opt.MaxUint32Value)))
	case reflect.Uint64:
		rv.SetUint(randInRange(opt.MinUint64Value, opt.MaxUint64Value))
	case reflect.Uint:
		rv.SetUint(randInRange(uint64(opt.MinUintValue), uint64(opt.MaxUintValue)))
	case reflect.Uintptr:
		rv.SetUint(randInRange(uint64(opt.MinUintptrValue), uint64(opt.MaxUintptrValue)))
	}
}

func fillInt(rv reflect.Value, opt Option) {
	switch rv.Kind() {
	case reflect.Int8:
		rv.SetInt(randInRange(int64(opt.MinInt8Value), int64(opt.MaxInt8Value)))
	case reflect.Int16:
		rv.SetInt(randInRange(int64(opt.MinInt16Value), int64(opt.MaxInt16Value)))
	case reflect.Int32:
		rv.SetInt(randInRange(int64(opt.MinInt32Value), int64(opt.MaxInt32Value)))
	case reflect.Int64:
		rv.SetInt(randInRange(opt.MinInt64Value, opt.MaxInt64Value))
	case reflect.Int:
		rv.SetInt(randInRange(opt.MinIntValue, opt.MaxIntValue))
	}
}

func fillArray(rv reflect.Value, opt Option) {
	for i := 0; i < rv.Cap(); i++ {
		fill(rv.Index(i).Addr().Interface(), opt)
	}
}

func fillSlice(rv reflect.Value, opt Option) {
	length := randLen(opt)
	rv.Set(reflect.MakeSlice(rv.Type(), length, length))

	for i := 0; i < rv.Len(); i++ {
		fill(rv.Index(i).Addr().Interface(), opt)
	}
}

func fillRecursiveField(rv reflect.Value, opt Option) {
	var fillField func(reflect.Value, uint)
	fillField = func(rv reflect.Value, depth uint) {
		if depth == 0 {
			rv.SetZero()
			return
		}

		rv.Set(reflect.New(rv.Type().Elem()))

		for i := 0; i < rv.Elem().NumField(); i++ {
			field := rv.Elem().Field(i)
			if !field.CanSet() || slices.Contains(opt.IgnoreFields, rv.Elem().Type().Field(i).Name) {
				continue
			}

			if field.Kind() == reflect.Pointer && field.Type().Elem() == rv.Elem().Type() {
				fillField(field, depth-1)
			} else {
				fill(field.Addr().Interface(), opt)
			}
		}
	}

	fillField(rv, opt.MaxRecursiveDepth-1)
}

func fillStruct(rv reflect.Value, opt Option) {
	for i := 0; i < rv.NumField(); i++ {
		field := rv.Field(i)

		if !field.CanSet() || slices.Contains(opt.IgnoreFields, rv.Type().Field(i).Name) {
			continue
		}

		if field.Kind() == reflect.Pointer && field.Type().Elem() == rv.Type() {
			fillRecursiveField(field, opt)
		} else {
			fill(field.Addr().Interface(), opt)
		}
	}
}

func fillMap(rv reflect.Value, opt Option) {
	length := randLen(opt)
	rv.Set(reflect.MakeMapWithSize(rv.Type(), length))

	kType := rv.Type().Key()
	vType := rv.Type().Elem()

	for rv.Len() != length {
		k := reflect.New(kType).Elem()
		v := reflect.New(vType).Elem()

		fill(k.Addr().Interface(), opt)
		fill(v.Addr().Interface(), opt)

		rv.SetMapIndex(k, v)
	}
}

func fillChan(rv reflect.Value, opt Option) {
	if opt.CloseChannels {
		defer rv.Close()
	}

	length := randLen(opt)
	rv.Set(reflect.MakeChan(rv.Type(), length))

	elemType := rv.Type().Elem()

	for range length {
		elem := reflect.New(elemType).Elem()

		fill(elem.Addr().Interface(), opt)

		rv.Send(elem)
	}
}

func fillPointer(rv reflect.Value, opt Option) {
	ptr := reflect.New(rv.Type().Elem())
	fill(ptr.Interface(), opt)

	rv.Set(ptr)
}

func fillString(rv reflect.Value, opt Option) {
	rv.SetString(randStr(opt.AllowedRunes, opt.StrLen))
}
