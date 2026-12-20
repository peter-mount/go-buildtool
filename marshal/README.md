# go-build marshal
The [go-build](../README.md) marshal tool generates methods attached to a type which represents either a `constant` or a `bitmap`.

It supports the following interfaces for specific file types:

| flag          | file type  | --marshal     | --unmarshal     | package          |
|---------------|------------|---------------|-----------------|------------------|
| --text        | any        | TextMarshaler | TextUnmarshaler | encoding         |         
| --json        | json       | Marshaler     | Unmarshaler     | encoding/json    |
| --xml         | xml        |               |                 |                  |
| --xml-attr    | xml        | MarshalerAttr | UnmarshalerAttr | encoding/xml     |
| --xml-element | xml        | Marshaler     | Unmarshaler     | encoding/xml     |
| --yaml        | yaml       | MarshalYAML   | Unmarshaler     | gopkg.in/yaml.v3 |
Here:
* `--marshal` and `--unmarshal` columns show the interfaces implemented.
* The interfaces are contained in the package listed in the package column.
* `--xml` is shorthand for both `--xml-attr` and `--xml-element` options

By default, this will generate both a marshal and an unmarshal method specific for each type.
You can, however, request just one. e.g.
* `--marshal` will generate only the marshal method.
* `--unmarshal` will generate only the unmarshal method.
* `--marshal --unmarshal` is the same as if neither were present, both methods are generated.

## Syntax

This tool is usually executed by `go generate`, as `go-buildtool marshal` and the following flags defined in addition to those already mentioned.

| flag           | action                                         | Required |
|----------------|------------------------------------------------|----------|
| --type         | Defines the Type to associate the methods with | Yes      |
| --show-private | If set then include non-public constant values | Optional |

For example, to support both yaml and json files you would use:

    //go:generate go-buildtool marshal --type=TestSequential --yaml --json
    type TestSequential uint8
