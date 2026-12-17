package util

import "go/ast"

type Constant struct {
	OriginalName string
	Name         string // Name once trimmed
	Value        uint64
	Signed       bool
	String       string
}

func (p *Package) Constants(typeName string) []Constant {
	var values []Constant
	for _, file := range p.Files {
		// Set the state for this run of the walker.
		file.TypeName = typeName
		file.Constants = nil
		if file.File != nil {
			ast.Inspect(file.File, file.genDecl)
			values = append(values, file.Constants...)
		}
	}
	return values
}

func (w *writer) Validate(constants []Constant) Writer {
	return w.Func("_", nil, "", func() {
		w.
			Comment("Verify the contant values have not changed.").
			Comment("If the compiler issues an \"invalid array index\" then you need to rerun the %q command", ToolName()).
			Comment("to regenerate this code").
			Append("var x [1]struct{}")
		for _, c := range constants {
			w.Appendf("_ = x[%s - %s]", c.OriginalName, c.String)
		}
	})
}
