package bitmap

import (
	"github.com/peter-mount/go-buildtool/util"
	"github.com/spf13/cobra"
)

func NewLookup() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "bitmap",
		Short: "Generate bitmap accessors on type",
		Long: `
Generates a series of functions which manipulate bitmap types.
The type this attaches to must be an integer, ideally a uint, uint8, uint16,
uint32 or uint64.

Example: We have an option with a series of values which are mapped to
individual bits, so we add a directive just before the option:

type Option uint8

We can then add this to the comment for Option:

go:generate go-buildtool bitmap --type=Option

Them, when go generate is run it will generate a file called bitmap.go with
the following methods are defined:

(a Option) Is(b Option) bool
(a Option) Not(b Option) bool
(a Option) Mask(b Option) Option
(a Option) Clear(b Option) Option
(a Option) Set(b Option) Option
(a Option) IsValid() bool
(a Option) AllSet() iter.Seq[Option]

Note: The filename is the option name converted into lowercase with
_bitmap.go appended to it.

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

	(util.TypeFlag | util.ShowPrivateFlag).SetFlags(cmd)

	return cmd
}
