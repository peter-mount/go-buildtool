package lookup

import (
	"fmt"
	"github.com/peter-mount/go-buildtool/util"
	"github.com/spf13/cobra"
	"strings"
)

func NewLookup() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lookup",
		Short: "Generate lookup method on type",
		Long:  "Generates a lookup function to return a constant of a type based on it's name",
		Args:  cobra.MaximumNArgs(1), // either 0 or 1 arg
		RunE:  lookup,
	}
	util.SetFlags(util.TypeFlag|util.TrimPrefixFlag|util.TagsFlag|util.IncludeTestsFlag, cmd)

	return cmd
}

func lookup(cmd *cobra.Command, patterns []string) error {
	util.SetToolName(cmd)

	// Default to the current directory or use the first arg
	if len(patterns) == 0 {
		patterns = []string{"."}
	} else {
		patterns = []string{patterns[0]}
	}

	// use the first pattern only
	writers := util.NewWriters(patterns[0])

	pkgs, err := util.LoadPackages(patterns)
	if err == nil {
		var notFound []string
		notFound, err = util.ForEachType(pkgs, util.TypeNames, generate)

		if len(notFound) > 0 {
			util.Fatal("did not find the following types: %s", strings.Join(notFound, ", "))
		}
	}

	if err == nil {
		err = writers.Write()
	}

	return err
}

func generate(pkg *util.Package, typeName string, constants []util.Constant) error {
	lookupMapName := util.VarName(typeName, "lookup"+typeName)
	lookupFuncName := "Lookup" + typeName
	defaultValue := util.DefaultConstant(constants)

	util.NewWriter(pkg, typeName).
		Validate(constants).
		Var(func(w util.Writer) {
			w.Block(
				fmt.Sprintf("%s = map[string]%s", lookupMapName, typeName),
				"{", "}",
				func(w util.Writer) {
					for _, c := range constants {
						if c.IsPublic() || util.ShowPrivate {
							w.Appendf("%q:%d,", c.Name, c.Value)
						}
					}
				})
		}).
		Comment("%s will return the %s for the provided string.", lookupFuncName, typeName).
		Comment("The keys this supports are those of the constant definitions.").
		Comment("If they key does not map to a constant value, then this returns %s", defaultValue).
		Func(lookupFuncName, []string{"key string"}, typeName, func(w util.Writer) {
			w.If(
				fmt.Sprintf("val, exists := %s[key]; exists", lookupMapName),
				func(w util.Writer) {
					w.Append("return val")
				},
				func(w util.Writer) {
					w.Appendf("return %s", defaultValue)
				},
			)
		})

	return nil
}
