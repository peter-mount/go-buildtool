package stringer

import (
	"fmt"
	"github.com/peter-mount/go-buildtool/util"
)

func generate(typeName string) error {

	reference := util.GetReference()

	imports := util.GetImports()

	util.GetWriter().
		Func(
			fmt.Sprintf("(a %s) String", typeName),
			nil,
			"string",
			util.BlockWriterOf().
				ThenIfElse(util.BitMap,
					func(w util.Writer) {
						w.
							Append("var s []string").
							For("f := range a.AllSet()",
								reference.Encode("v", "e", "f", func(w util.Writer) {
									w.Appendf("s = append(s, v)")
								}, nil),
							).
							RemoveLastBlank().
							If("len(s)>0",
								func(w util.Writer) {
									w.Appendf("return %s.Join(s,%q)", imports.Get("strings"), util.Separator)
								},
								func(w util.Writer) {
									w.Appendf("return %s.Sprintf(\"%s(%%d)\",a)", imports.Get("fmt"), typeName)
								})
					},
					reference.Encode("v", "e", "a", func(w util.Writer) {
						w.Appendf("return v")
					}, func(w util.Writer) {
						w.Appendf("return %s.Sprintf(\"%s(%%d)\",a)", imports.Get("fmt"), typeName)
					}),
				),
		)

	return nil
}
