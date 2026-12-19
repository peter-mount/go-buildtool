# go-build lookup
The [go-build](../README.md) lookup tool generates a lookup function which will convert a string to a type.
The string's it uses are the public constant names for the values whose values are of that type.

For example, if we have a simple type with a couple of constants defined then we could just add the go:generate declaration against the type like below:

    //go:generate go-buildtool lookup --type=MyType
    type MyType uint8
    
    const (
        Unknown     MyType = iota
        Whitespace
    )

When `go generate` is run it will then create a new file called `mytype_lookup.go` in the same directory as the type defining the following function:

    func LookupMyType(key string) MyType {...}

You can then use that function to convert a string value to a type.
If the string is not recognised then it returns 0, or `MyType(0)`.

    // true
    isWhitespace := LookupMyType("Whitespace") == Whitespace
    
    // false
    notWhitespace := LookupMyType("Other") == Whitespace

    // true as Unknown == 0 in this instance
    isUnknown := LookupMyType("Other") == Unknown

## package private constants
By default, any constant that's not public, e.g. starts with an upper case letter, is not included in the lookup.

    //go:generate go-buildtool lookup --type=MyType
    type MyType uint8
    
    const (
        Unknown     MyType = iota
        Whitespace
        myPrivate
    )

In this instance, LookupMyType("myPrivate") will not work and return Unknown instead as that's 0.

If you do want the package private constants to be exposed then you can use the `--show-private` flag.
If that flag is set then the lookup function will include the package private constant names.

**Tip:** If you do not need the zero value publically defined, that value can be package private.
That way, the constant is not exposed as a potential match i the function.

## Defining the lookup function's name
By default, the generated function name is LookupTYPE, where TYPE is the type name defined in the `--type` flag.

You can, however, choose another one with the `--lookup` flag.

For example, here we generate a package private `lookupMyType` function which also includes package private constants.

    //go:generate go-buildtool lookup --type=MyType --lookup=lookupMyType --show-private
    type MyType uint8
    
    const (
        Unknown     MyType = iota
        Whitespace
        myPrivate
    )

The generated function would have this signature:

    // generates this:
    func lookupMyType(key string) MyType {...}

## Syntax

This tool is usually executed by `go generate`, as `go-buildtool lookup` and the following flags defined:

| flag           | action                                                | Required |
|----------------|-------------------------------------------------------|----------|
| --type         | Defines the Type to associate the lookup function to. | Yes      |
| --lookup       | Define the function name to generate.                 | Optional |
| --show-private | If set then include non-public constant values        | Optional |

If `--lookup` is not provided then the function name will be LookupTYPE where TYPE is that in the `--type` flag.
