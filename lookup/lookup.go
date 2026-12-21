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

	reference := util.NewReference(typeName, pkg, constants)

	w := util.GetWriter(pkg)
	imports := w.Imports()

	w.
		Use(reference.ValidateConstants()).
		Comment("%s will return the %s for the provided string.", lookupFuncName, typeName).
		Comment("The keys this supports are those of the constant definitions.").
		Comment("If they key does not map to a constant value, then this returns %s", reference.DefaultValue()).
		Func(lookupFuncName, []string{"key string"}, typeName,
			util.BlockWriterOf().
				ThenIfElse(util.BitMap,
					func(w util.Writer) {
						w.
							Appendf("var r %s", typeName).
							For(
								fmt.Sprintf("_, s := range %s.Split(key,%q)", imports.Get("strings"), util.Separator),
								reference.Decode("v", "e", "s",
									func(w util.Writer) {
										w.Append("r|=v")
									},
									nil,
								),
							).
							RemoveLastBlank().
							Append("return r")
					},
					// Lookup for just the name
					reference.Decode("v", "e", "key",
						func(w util.Writer) {
							w.Append("return v")
						},
						func(w util.Writer) {
							w.
								Appendf("return %s", reference.DefaultValue())
						}),
				),
		)

	return nil
}
