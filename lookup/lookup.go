package lookup

import (
	"fmt"
	"github.com/peter-mount/go-buildtool/util"
	"github.com/spf13/cobra"
	"strings"
)

func lookup(cmd *cobra.Command, patterns []string) error {
	util.SetToolName(cmd)

	pattern := util.GetPattern(patterns)
	writers := util.NewWriters(pattern)

	pkgs, err := util.LoadPackages(pattern)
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
	// variable name for our map
	lookupMapName := util.VarName(typeName, "m")

	// Function to generate, either use the provided function name or use a default one
	lookupFuncName := util.Lookup
	if lookupFuncName == "" {
		lookupFuncName = "Lookup" + typeName
	}

	// Default value to return if no value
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
