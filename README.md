# go-buildtool

go-buildtool provides a set of tools useful during the development of applications using go,
usually via the `go generate` command. 


## Code generation tools
The code generation tools are designed to run with `go generate`. For example, by annotating a type

    //go:generate go-buildtool toolName --type MyBitMap [toolParameters...]
    type MyBitMap uint8

This would then run the tool called *toolName* against a specific type.

The following subcommands generate code against a type which implements either a 'constant' or a 'bitmap' type.

### Constant types
A 'constant' type is just that, a type which has a constant value.
Typically, the type is an integer like uint or int, but can also be a string, float, complex etc.

It cannot be a struct, array or slice as those values are not constants.

The tools available for these types are:

* [go-build lookup](lookup/README.md) generate a string to constant lookup function for a type.
* [go-build marshal](marshal/README.md) generate methods for marshalling and unmarshalling a type with json, xml or yaml.

### Bitmap types
A `bitmap` type is one where the type is an integer, usually one of uint8, uint16, uint32 or uint64.
Each constant is then defined with a single bit set using `1 << iota`, or as a bitmask where multiple bits are set.

The tools available for these types are:

* [go-build lookup](lookup/README.md) generate a string to constant lookup function for a type.
* [go-build bitmap](bitmap/README.md) generate methods for a type which implements a bitmap.
* [go-build marshal](marshal/README.md) generate methods for marshalling and unmarshalling a type with json, xml or yaml.

## Common issues

### Methods not being generated as expected
This is covered in full in [Pitfalls](PITFALLS.md).

### Errors during compiling
Most of these are down to changing the constants of the type and not regenerating the code.
The fix is just to run `go generate` again.

Many of these apply to other generators like [stringer](https://pkg.go.dev/golang.org/x/tools/cmd/stringer) -- the same rules apply here.

#### "invalid array index" or "ConstantName overflows type"
This happens when you have changed the value of a constant.
If the constant was formed with `iota`, then adding, removing or moving the constant will cause this error.
The error is usually *invalid array index*, but *overflows type* happens when the underlying type is an unsigned-integer and the constant value is now lower than before.

#### undefined: ConstantName
This happens if you have removed the constant *ConstantName* from the type and did not regenerate the code.
