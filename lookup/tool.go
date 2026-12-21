package lookup

import (
	"github.com/peter-mount/go-buildtool/util"
	"github.com/spf13/cobra"
)

func NewLookup() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lookup",
		Short: "Generate lookup method on type",
		Long: `
Generates a lookup function to return a constant of a type based on it's name.
The type this attaches to must be an integer, ideally a uint, uint8, uint16,
uint32 or uint64.

Example: We have an option with a series of values, so we add a directive just before the option:

type Option uint8

We can then add this to the comment for Option:

go:generate go-buildtool lookup --type=Option

Then, when go generate is run it will generate a file called option_lookup.go
with the following function defined:

    LookupOption(key string) Option

You can then use this to lookup an Option with the constant name.
If the value passed to th 

Note: The filename is the option name converted into lowercase with
_lookup.go appended to it.

Flags:
    --type=TypeName
        Defines the type to add the method to. This is the only required flag.

    --show-private
        If set, this will include non-public constants to be included in the
        lookup. By default, only public constants are included.
`,
		Args: cobra.MaximumNArgs(1), // either 0 or 1 arg
		RunE: util.Of().
			Then(util.ConfigureTool).
			Then(util.LoadPackages).
			Then(util.ForEachType(generate)).
			Then(util.WriteFiles),
	}

	(util.TypeFlag | util.LookupFlag | util.ShowPrivateFlag | util.BitMapFlag | util.SeparatorFlag).SetFlags(cmd)

	return cmd
}
