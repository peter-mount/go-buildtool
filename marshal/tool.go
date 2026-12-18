package marshal

import (
	"github.com/peter-mount/go-buildtool/util"
	"github.com/spf13/cobra"
)

func NewMarshal() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "marshal",
		Short: "Generate marshal/unmarshal handlers on a type",
		Long: `
Generates a series of functions and methods on a type which assist in
marshalling and unmarshalling the type in json, xml and yaml documents.

Required Flags:
    --type=TypeName
        Defines the type to add the method to.

    --lookup=Function
        Defines the function name to use to convert a string value to the type.

Options:
    --yaml     Generate YAML handlers.
    --json     Generate JSON handlers.
    --xml      Generate XML handlers with the value contained in an element
    --xml-attr Generate XML handlers where the value is in an attribute
`,
		Args: cobra.MaximumNArgs(1), // either 0 or 1 arg
		RunE: marshal,
	}

	(util.TypeFlag | util.LookupFlag | util.ShowPrivateFlag | util.FileFormatsFlag | util.MarshalFlag | util.UnmarshalFlag | util.BitMapFlag).SetFlags(cmd)

	// We need at least one file type declared
	util.FileFormatsFlag.MarkFlagsOneRequired(cmd)

	return cmd
}
