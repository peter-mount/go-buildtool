package lookup

import (
	"fmt"
	"github.com/peter-mount/go-buildtool/util"
)

func generate(pkg *util.Package, typeName string, constants []util.Constant) error {

	// Function to generate, either use the provided function name or use a default one
	lookupFuncName := util.Lookup
	if lookupFuncName == "" {
		lookupFuncName = "Lookup" + typeName
	}

	// Default value to return if no value
	defaultValue := util.DefaultConstant(constants)

	w := util.GetWriter(pkg)

	// variable name for our map
	lookupMapName := w.Var(func(n util.Name, w util.Writer) {
		w.KeyValueSet(
			fmt.Sprintf("%s = map[string]%s", n, typeName),
			"%q", "%d",
			func(kv util.KeyValues) {
				for _, c := range constants {
					if c.IsPublic() || util.ShowPrivate {
						kv.Add(c.Name, c.Value)
					}
				}
			})
	})

	w.
		Validate(constants).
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
