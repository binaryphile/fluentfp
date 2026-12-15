package slice

import "github.com/binaryphile/fluentfp/internal/base"

// Mapper is an alias of base.Mapper, a defined type over []T, and has all of
// its methods. They are listed here because go doc on this alias and a grep of
// package slice do not show methods declared in internal/base. Float64, Int and
// String in the signatures are this package's types of those names, and option
// and either are github.com/binaryphile/fluentfp/option and
// github.com/binaryphile/fluentfp/either.
//
// Methods of base.Mapper:
//
//	Any(fn func(T) bool) bool
//	Clone() Mapper[T]
//	Drop(n int) Mapper[T]
//	DropLast(n int) Mapper[T]
//	DropLastWhile(fn func(T) bool) Mapper[T]
//	DropWhile(fn func(T) bool) Mapper[T]
//	Each(fn func(T)) Mapper[T]
//	EachIndexed(fn func(int, T)) Mapper[T]
//	Every(fn func(T) bool) bool
//	Find(fn func(T) bool) option.Option[T]
//	FindLast(fn func(T) bool) option.Option[T]
//	First() option.Option[T]
//	FlatMap(fn func(T) []T) Mapper[T]
//	IndexWhere(fn func(T) bool) option.Option[int]
//	Intersperse(sep T) Mapper[T]
//	IsSorted(cmp func(T, T) int) bool
//	KeepIf(fn func(T) bool) Mapper[T]
//	KeepIfWhen(cond bool, fn func(T) bool) Mapper[T]
//	KeyByInt(fn func(T) int) map[int]T
//	KeyByString(fn func(T) string) map[string]T
//	Last() option.Option[T]
//	LastIndexWhere(fn func(T) bool) option.Option[int]
//	Len() int
//	None(fn func(T) bool) bool
//	PEach(workers int, fn func(T))
//	PKeepIf(workers int, fn func(T) bool) Mapper[T]
//	Partition(fn func(T) bool) (Mapper[T], Mapper[T])
//	RemoveIf(fn func(T) bool) Mapper[T]
//	RemoveIfWhen(cond bool, fn func(T) bool) Mapper[T]
//	Reverse() Mapper[T]
//	Sample() option.Option[T]
//	Samples(count int) Mapper[T]
//	Shuffle() Mapper[T]
//	Single() either.Either[int, T]
//	Sort(cmp func(T, T) int) Mapper[T]
//	Take(n int) Mapper[T]
//	TakeLast(n int) Mapper[T]
//	TakeWhile(fn func(T) bool) Mapper[T]
//	ToAny(fn func(T) any) Mapper[any]
//	ToBool(fn func(T) bool) Mapper[bool]
//	ToByte(fn func(T) byte) Mapper[byte]
//	ToError(fn func(T) error) Mapper[error]
//	ToFloat32(fn func(T) float32) Mapper[float32]
//	ToFloat64(fn func(T) float64) Float64
//	ToInt(fn func(T) int) Int
//	ToInt32(fn func(T) int32) Mapper[int32]
//	ToInt64(fn func(T) int64) Mapper[int64]
//	ToRune(fn func(T) rune) Mapper[rune]
//	ToString(fn func(T) string) String
//	Transform(fn func(T) T) Mapper[T]
type Mapper[T any] = base.Mapper[T]

// Entries is an alias of base.Entries, a defined type over map[K]V, and has
// all of its methods. They are listed here because go doc on this alias and a
// grep of package slice do not show methods declared in internal/base. Mapper,
// Float64, Int and String in the signatures are this package's types of those
// names.
//
// Methods of base.Entries:
//
//	KeepIf(fn func(K, V) bool) Entries[K, V]
//	Keys() Mapper[K]
//	RemoveIf(fn func(K, V) bool) Entries[K, V]
//	ToAny(fn func(K, V) any) Mapper[any]
//	ToBool(fn func(K, V) bool) Mapper[bool]
//	ToByte(fn func(K, V) byte) Mapper[byte]
//	ToError(fn func(K, V) error) Mapper[error]
//	ToFloat32(fn func(K, V) float32) Mapper[float32]
//	ToFloat64(fn func(K, V) float64) Float64
//	ToInt(fn func(K, V) int) Int
//	ToInt32(fn func(K, V) int32) Mapper[int32]
//	ToInt64(fn func(K, V) int64) Mapper[int64]
//	ToRune(fn func(K, V) rune) Mapper[rune]
//	ToString(fn func(K, V) string) String
//	Values() Mapper[V]
type Entries[K comparable, V any] = base.Entries[K, V]

// Float64 is an alias of base.Float64, a defined type over []float64, and has
// all of its methods. They are listed here because go doc on this alias and a
// grep of package slice do not show methods declared in internal/base. option is
// github.com/binaryphile/fluentfp/option.
//
// Methods of base.Float64:
//
//	Max() option.Option[float64]
//	Min() option.Option[float64]
//	Sum() float64
type Float64 = base.Float64

// Int is an alias of base.Int, a defined type over []int, and has all of its
// methods. They are listed here because go doc on this alias and a grep of
// package slice do not show methods declared in internal/base. option is
// github.com/binaryphile/fluentfp/option.
//
// Methods of base.Int:
//
//	Max() option.Option[int]
//	Min() option.Option[int]
//	Sum() int
type Int = base.Int

// String is an alias of base.String, a defined type over []string, and has all
// of its methods. They are listed here because go doc on this alias and a grep
// of package slice do not show methods declared in internal/base. It shares
// Each and Len with Mapper but lacks Find, KeepIf, Any and Mapper's other
// methods; see docs/design.md, D3.
//
// Methods of base.String:
//
//	Contains(target string) bool
//	ContainsAny(targets []string) bool
//	Each(fn func(string)) String
//	Join(sep string) string
//	Len() int
//	Matches(filter []string) bool
//	NonEmpty() String
//	ToSet() map[string]bool
//	Unique() String
type String = base.String

// Any is Mapper[any] and has all of Mapper's methods.
type Any = Mapper[any]

// Bool is Mapper[bool] and has all of Mapper's methods.
type Bool = Mapper[bool]

// Byte is Mapper[byte] and has all of Mapper's methods.
type Byte = Mapper[byte]

// Error is Mapper[error] and has all of Mapper's methods.
type Error = Mapper[error]

// Float32 is Mapper[float32] and has all of Mapper's methods.
type Float32 = Mapper[float32]

// Rune is Mapper[rune] and has all of Mapper's methods.
type Rune = Mapper[rune]
