package stringer

import (
	"fmt"
	"github.com/peter-mount/go-buildtool/util"
)

func generate(pkg *util.Package, typeName string, constants []util.Constant) error {

	w := util.GetWriter(pkg)
	imports := w.Imports()

	var visibleConstants []util.Constant
	for _, c := range constants {
		if c.IsVisible() {
			visibleConstants = append(visibleConstants, c)
		}
	}

	// Map used for value to name
	encodeMap := w.Var(func(n util.Name, w util.Writer) {
		w.KeyValueSet(
			fmt.Sprintf("%s = map[%s]string", n, typeName),
			"%d", "%q",
			func(kv util.KeyValues) {
				for _, c := range visibleConstants {
					kv.Add(c.Value(), c.Name())
				}
			})
	})

	w.Func("String", nil, "string", func(w util.Writer) {
		if util.BitMap {
			w.
				Append("var s []string").
				Block("for f := range a.AllSet()", "{", "}", func(w util.Writer) {
					w.If("v, e := "+encodeMap.String()+"[f]; e", func(w util.Writer) {
						w.Appendf("s = append(s, v)")
					}, nil)
				}).
				Appendf("return %s.Join(s,\"|\")", imports.Get("strings"))
		} else {
			w.If("f, e := "+encodeMap.String()+"[a]; e", func(w util.Writer) {
				w.Appendf("return f")
			}, nil)
		}
		w.
			RemoveLastBlank().
			Append("return \"\"")
	})

	return nil
}
