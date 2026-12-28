# go-buildtool

go-buildtool provides a set of tools useful during the development of applications using go,
usually via the `go generate` command. 

## Installation
To install, simply run:

    go install github.com/peter-mount/go-buildtool@latest 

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

This is covered in full in [FAQ](FAQ.md).
