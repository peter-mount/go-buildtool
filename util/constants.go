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

// Validate adds a function to verify that the constant values have not changed since the last time go generate was run.
//
// This works by:
//   - Uses a 1 element array, and attempting to access element (Constant-Value) for each constant.
//   - If the constant's value changes, then (Constant-Value)!=0 and causes the compiler to issue "invalid array index"
//   - If a constant is deleted then the compiler fails with the value being unknown.
//   - A new value is not detected
//   - func _() {} is not callable by anything, but it is still compiled, which is how this trick works
//   - Concept taken from the stringer generator
func (w *writer) Validate(constants []Constant) Writer {
	return w.Func("_", nil, "", func(w Writer) {
		w.
			Comment("Verify the contant values have not changed.").
			Comment("If the compiler issues an \"invalid array index\" then you need to rerun the %q command to regenerate this code.", ToolName()).
			Append("var x [1]struct{}")
		for _, c := range constants {
			w.Appendf("_ = x[%s-%s]", c.OriginalName, c.String)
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
