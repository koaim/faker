# faker

[![Go version](https://img.shields.io/github/go-mod/go-version/koaim/faker)](https://github.com/koaim/faker/blob/main/go.mod)
[![GoDoc](https://godoc.org/github.com/koaim/faker?status.svg)](https://godoc.org/github.com/koaim/faker) [![license](http://img.shields.io/badge/license-MIT-green.svg?style=flat)](https://raw.githubusercontent.com/koaim/faker/main/LICENSE)
[![codecov](https://codecov.io/gh/koaim/faker/branch/main/graph/badge.svg)](https://codecov.io/gh/koaim/faker)

A lightweight random value generator **for tests**.

## Installation

```bash
go get github.com/koaim/faker
```

## Why?

I wanted a simple way to populate Go structs with random data for tests. Libraries like [gofakeit](https://github.com/brianvoe/gofakeit) offer much more functionality than I needed, while I only used `gofakeit.Struct()`.

This library focuses on that single use case: generating random values and populating structs, with a small API and no external dependencies.

## Features

- Generic helpers for generating values and applying overrides
- Supports built-in signed and unsigned integers (including `byte`, `rune`, and `uintptr`), floats, complex numbers, strings, and booleans
- Recursively fills structs, slices, arrays, maps, buffered bidirectional channels, and pointers
- Supports self-referential structs (such as trees and linked lists) with a configurable recursion depth
- Special generators for `time.Time`, `uuid.UUID`, `url.URL`, `net.IP`, `net.IPNet`, `net.IPMask`, `net.HardwareAddr` and `error`
- Custom generators matched by exact type

## Usage

```go
package example_test

import (
    "testing"

    "github.com/koaim/faker"
)

type User struct {
    ID      int
    Name    string
    Email   string
    IsAdmin bool
}

func TestUser(t *testing.T) {
    // generate a value using the default options
    u := faker.Make[User](t)

    // apply overrides after generating the value
    u = faker.MakeWithOverrides(func(v *User) {
        v.Email = "test@example.com"
    })

    // apply functional options to the default options
    u = faker.Make[User](t,
        faker.WithIgnoreFields("IsAdmin", "Email"),
        faker.WithStrLen(8),
        faker.WithAllowedRunes([]rune("abc123")),
    )

    // override generation for an exact type, including nested fields
    u = faker.Make[User](t,
        faker.WithBuilder(func() int { return 42 }),
    )
}
```

## Recursive types

Direct self-references through struct pointer fields are supported. The root struct counts as depth 1, and pointers beyond `MaxRecursiveDepth` remain `nil`.

For example, this generates a linked list with three nodes:

```go
type Node struct {
    Value int
    Next  *Node
}

node := faker.Make[Node](t) //ok
```

Trees with direct self-references work the same way:

```go
type TreeNode struct {
    Value       int
    Left, Right *TreeNode
}

tree := faker.Make[TreeNode](t) //ok
```

Only direct `*T` fields inside `T` respect `MaxRecursiveDepth`. Recursion hidden behind slices, maps, channels, arrays, additional pointers, or another type is not depth-limited. Such types can recurse indefinitely and cause a stack overflow:

```go
// not supported: the self-reference is hidden behind a slice
type Node struct {
    Children []*Node
}

// not supported: the recursion passes through another type
type A struct {
    B *B
}

type B struct {
    A *A
}
```

For these types, provide a custom generator with `WithBuilder` or skip the recursive fields with `WithIgnoreFields`.

## Options

Default values returned by `DefaultOption()`:

| Field | Description | Default value |
| --- | --- | --- |
| `MinContainersLen` | Minimum requested length of slices, maps, and channels | `1` |
| `MaxContainersLen` | Maximum length of slices, maps, and channels | `3` |
| `StrLen` | Length of generated strings in runes | `6` |
| `AllowedRunes` | Characters used to generate random strings | `[]rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789123456789")` |
| `IgnoreFields` | Names of struct fields to skip | `nil` |
| `CloseChannels` | Whether to close generated channels after filling them | `false` |
| `CustomFakers` | Custom generators matched by exact type, overriding default generation | `nil` |
| `MaxRecursiveDepth` | Maximum depth of self-referential struct pointers, including the root struct; configure with `WithRecursiveDepth` | `3` |
| `MinIntValue` | Minimum generated `int` value; configure with `WithMinIntValue` | `1` |
| `MinInt8Value` | Minimum generated `int8` value; configure with `WithMinInt8Value` | `1` |
| `MinInt16Value` | Minimum generated `int16` value; configure with `WithMinInt16Value` | `1` |
| `MinInt32Value` | Minimum generated `int32` value; configure with `WithMinInt32Value` | `1` |
| `MinInt64Value` | Minimum generated `int64` value; configure with `WithMinInt64Value` | `1` |
| `MinUintValue` | Minimum generated `uint` value; configure with `WithMinUintValue` | `1` |
| `MinUint8Value` | Minimum generated `uint8` value; configure with `WithMinUint8Value` | `1` |
| `MinUint16Value` | Minimum generated `uint16` value; configure with `WithMinUint16Value` | `1` |
| `MinUint32Value` | Minimum generated `uint32` value; configure with `WithMinUint32Value` | `1` |
| `MinUint64Value` | Minimum generated `uint64` value; configure with `WithMinUint64Value` | `1` |
| `MinUintptrValue` | Minimum generated `uintptr` value; configure with `WithMinUintptrValue` | `1` |
| `MaxIntValue` | Maximum generated `int` value; configure with `WithMaxIntValue` | `math.MaxInt` |
| `MaxInt8Value` | Maximum generated `int8` value; configure with `WithMaxInt8Value` | `math.MaxInt8` |
| `MaxInt16Value` | Maximum generated `int16` value; configure with `WithMaxInt16Value` | `math.MaxInt16` |
| `MaxInt32Value` | Maximum generated `int32` value; configure with `WithMaxInt32Value` | `math.MaxInt32` |
| `MaxInt64Value` | Maximum generated `int64` value; configure with `WithMaxInt64Value` | `math.MaxInt64` |
| `MaxUintValue` | Maximum generated `uint` value; configure with `WithMaxUintValue` | `math.MaxUint` |
| `MaxUint8Value` | Maximum generated `uint8` value; configure with `WithMaxUint8Value` | `math.MaxUint8` |
| `MaxUint16Value` | Maximum generated `uint16` value; configure with `WithMaxUint16Value` | `math.MaxUint16` |
| `MaxUint32Value` | Maximum generated `uint32` value; configure with `WithMaxUint32Value` | `math.MaxUint32` |
| `MaxUint64Value` | Maximum generated `uint64` value; configure with `WithMaxUint64Value` | `math.MaxUint64` |
| `MaxUintptrValue` | Maximum generated `uintptr` value; configure with `WithMaxUintptrValue` | `math.MaxUint` |
| `Url.QueryCount` | Number of query parameters to generate for URLs | `2` |
| `Url.WithUserInfo` | Whether generated URLs include a username and password | `true` |
| `Url.AllowedDomainZones` | Domain zones used for URL hosts | `[]string{"com", "net", "org", "en", "site"}` |
| `Url.AllowedSchemes` | Schemes used for generated URLs | `[]string{"http", "https"}` |
| `Url.PathLen` | Length of the generated URL path in runes | `3` |
| `Time.YearsBack` | Number of calendar years before now included in the time range | `200` |
| `Time.YearsForward` | Number of calendar years after now included in the time range | `200` |

## License

[MIT](LICENSE)
