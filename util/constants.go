package util

import (
	"go/ast"
	"unicode"
	"unicode/utf8"
)

type Constant struct {
	OriginalName string
	Name         string // Name once trimmed
	TypeName     string
	Value        uint64
	Signed       bool
	String       string
}

func (c Constant) IsPublic() bool {
	r, _ := utf8.DecodeRuneInString(c.OriginalName)
	return unicode.IsUpper(r)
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
	return w.Func("_", nil, "", func(w Writer) {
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

// DefaultConstant will return the Constant name which maps to 0.
// If none map to 0, e.g. a bitmap, then this returns "0"
func DefaultConstant(constants []Constant) string {
	for _, c := range constants {
		if c.Value == 0 {
			return c.Name
		}
	}
	return "0"
}
