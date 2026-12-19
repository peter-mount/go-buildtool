# Common issues

## Errors during compiling
Most of these are down to changing the constants of the type and not regenerating the code.
The fix is just to run `go generate` again.

Many of these apply to other generators like [stringer](https://pkg.go.dev/golang.org/x/tools/cmd/stringer) -- the same rules apply here.

### "invalid array index" or "ConstantName overflows type"
This happens when you have changed the value of a constant.
If the constant was formed with `iota`, then adding, removing or moving the constant will cause this error.
The error is usually *invalid array index*, but *overflows type* happens when the underlying type is an unsigned-integer and the constant value is now lower than before.

### undefined: ConstantName
This happens if you have removed the constant *ConstantName* from the type and did not regenerate the code.

## Common pitfalls

### Running a generator multiple times against the same type
If you run a generator against the same type, then only the last one executed will take effect.
Even if you run the generator with different parameters, the output file is the same, so only the last run will be preserved.

For example the following tries to generate two different lookup methods:

    //go:generate stringer -type=MyType
    //go:generate go-buildtool lookup --type=MyType
    //go:generate go-buildtool lookup --type=MyType --lookup=internalLookupMyType --show-private
    //go:generate go-buildtool marshal --type=MyType --text --yaml --json --xml --xml-attr
    type MyType uint8

The `stringer` and `go-buildtool marshal` tools are fine, as they run only once each.

However, the `go-buildtool lookup` tool is run twice:
1. The first one generates `LookupMyType(string) MyType`
2. The second one generates `internalLookupMyType(string) MyType` which also looks up non-public constant names.

As the second one writes over the output of the first one, it's the one which takes effect.
