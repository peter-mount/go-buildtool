# go-build bitmap
The [go-build](../README.md) bitmap tool generates methods attached to a specific type which represents a `bitmap`.

Types which represent a `bitmap` are those whose constants represent a single bit in the value,
and the value can have multiple bits set, each one representing a value.

Bit maps usually use one of the following types:

*Note, that the combinations column is of bits set, so excludes 0*

| type   | max number of options | Combinations         |
|--------|-----------------------|----------------------|
| uint8  | 8                     | 255                  |
| uint16 | 16                    | 65535                |
| uint32 | 32                    | 4294967295           |   
| uint64 | 64                    | 18446744073709551615 |

For example, here we have a type which is an uint8, which has the capacity of up to 8 different options,
and 256 possible combinations of those options.

    //go:generate go-buildtool bitmap --type=MyBitMap
    type MyBitMap uint8
    
    const (
        Option1 MyBitMap = 1 << iota
        Option2
        Option3
        Option4
        Option5
        privateOption  // package private option
        Option7
    )

When `go generate` runs, it creates the file `mybitmap_bitmap.go` with the following methods defined.

## Is() and Not()

    func (a MyBitMap) Is(b MyBitMap) bool
    func (a MyBitMap) Not(b MyBitMap) bool

This returns true if a contains the bits in b.

In most instances, b is a single bit so here Is() returns true if b is set in a.
However, if b is multiple values then this is effectively an and operation,
so it only returns true if all the bits in b are set in a.

e,g, in the above example:

    options := Option2|Option3|Option4

    if options.Is(Option2) {
        // Will execute as options contains Option2
    }

    if options.Is(Option2|Option3) {
        // Will execute as options contains Option2 and Option3
    }

    if options.Is(Option2|Option7) {
        // Will NOT execute as options contains Option2 but not Option7
    }

Not is the inverse of Is, in that it returns true when Is returns false.
It's provided so that it's clearer what you are intending,
rather than using !Is() which could easily get the ! removed and break code unexpectedly.

    options := Option2|Option3|Option4

    if options.Is(Option2) {
        // Will execute as options contains Option2
    }

    if options.Not(Option2) {
        // Will NOT execute as options contains Option2
    }

    if !options.Is(Option2) {
        // Same as Not() but it's not easily clear what the condition is
    }

    if options.Not(Option7) {
        // Will execute as options does not contain Option7
    }

## Mask()

    func (a MyBitMap) Mask(b MyBitMap) MyBitMap

Mask will take the current value and mask any bits which are not set in b.

If no bits in the requested mask were set then this returns `0`, or more specifically `MyType(0)`.

    options := Option2|Option3|Option4

    // This will have just Option2 set as Option7 wasn't set in the above
    newOptions := options.Mask(Option2|Option7)

    // This will have both Option2 and Option3 set as they are both set in options
    newOptions := options.Mask(Option2|Option3)

    // This will be 0 as Option7 is not set
    newOptions := options.Mask(Option7)

## Set() and Clear()

    func (a MyBitMap) Clear(b MyBitMap) MyBitMap
    func (a MyBitMap) Set(b MyBitMap) MyBitMap

The `Clear()` and `Set()` methods will set or clear the bits in a by those in b.

Specifically, Set() will return a new value with the bits set in b set.
This is effectively the same as `return a|b`.

However, Clear() will clear the bits set in b from a. Any bit not set in b is ignored.

    options := Option2|Option3|Option4

    // This will have newOptions contain Option2|Option3|Option4|Option7
    newOptions := options.Set(Option7)

    // This will have Option2|Option4 as we cleared Option3.
    // Option5 is cleared, but was originally clear that bit was unchanged.
    newOptions := options.Clear(Option3|Option5)

## IsValid()

    func (a MyBitMap) IsValid() bool {

`IsValid()` returns true if the value of the type is valid, or specifically it only has the bits set which equate to those defined by a publicly visible constant.

If you have a bit defined in a constant which is package private, then if that bit is set then this will return false.

Similarly, any bit set which is not defined by a constant will also cause this method to return false.

## AllSet()

    func (a MyBitMap) AllSet() iter.Seq[MyBitMap] {

`AllSet()` will return an iterator of every bit set which has a public constant defined, in ascending numerical order.

For example, in the following code, the Println line will be called three times, once each for Option2, Option3, Option4 and Option7,
as those bits are set in options.
However, privateOption is not passed, even though it is set as it's not public.

    options := Option2|Option3|Option4|privateOption|Option7

    for option := range options.AllSet() {
        fmt.Println(option)
    }

## exposing private bit's

All the methods generated operate on all bits available in the underlying type.
The only exceptions are `IsValid()` and `AllSet()` which operate on bits which have a publicly visible constant defined.

You can get those methods to use all bits which have a constant defined, but using the `--show-private` flag.
When that flag is set, then `IsValid()` and `AllSet()` will use bits which have package private constants defined.

However, any bits without a constant defined, will still be ignored.

## Syntax

This tool is usually executed by `go generate`, as `go-buildtool bitmap` and the following flags defined:

| flag           | action                                         | Required |
|----------------|------------------------------------------------|----------|
| --type         | Defines the Type to associate the methods with | Yes      |
| --show-private | If set then include non-public constant values | Optional |
