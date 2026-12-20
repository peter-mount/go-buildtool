package util

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Constant struct {
	kind         constant.Kind
	originalName string
	name         string // Name once trimmed
	value        uint64
	string       string
	public       bool
	generated    bool
}

func (c Constant) Kind() constant.Kind {
	return c.kind
}

func (c Constant) OriginalName() string {
	return c.originalName
}

func (c Constant) Name() string {
	return c.name
}

func (c Constant) Value() uint64 {
	return c.value
}

func (c Constant) String() string {
	return c.string
}

// IsPublic true if a public constant, false if package private
func (c Constant) IsPublic() bool {
	return c.public
}

// IsGenerated true if this constant was generated
func (c Constant) IsGenerated() bool {
	return c.generated
}

// IsVisible is true if public or --show-private enabled and not generated.
func (c Constant) IsVisible() bool {
	return c.public || (ShowPrivate && !c.generated)
}

func NewConstant(name, typeName string, obj types.Object) Constant {
	info := obj.Type().Underlying().(*types.Basic).Info()
	if info&types.IsInteger == 0 {
		Fatal("can't handle non-integer constant type %s", typeName)
	}

	value := obj.(*types.Const).Val() // Guaranteed to succeed as this is CONST.

	i64, isInt := constant.Int64Val(value)
	u64, isUint := constant.Uint64Val(value)
	if !isInt && !isUint {
		Fatal("internal error: value of %s is not an integer: %s", name, value.String())
	}

	if !isInt {
		u64 = uint64(i64)
	}

	firstRune, _ := utf8.DecodeRuneInString(name)

	return Constant{
		kind:         value.Kind(),
		originalName: name,
		name:         strings.TrimPrefix(name, TrimPrefix),
		value:        u64,
		string:       value.String(),
		public:       unicode.IsUpper(firstRune),
		generated:    IsGenerated(name),
	}
}

func (p *Package) Constants(typeName string) []Constant {
	var values []Constant
	_ = ForType(typeName, func() error {
		for _, file := range p.Files {
			// Set the state for this run of the walker.
			file.TypeName = typeName
			file.Constants = nil
			if file.File != nil {
				ast.Inspect(file.File, file.genDecl)
				values = append(values, file.Constants...)
			}
		}
		return nil
	})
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
			// Exclude any of our generated constants
			if !c.IsGenerated() {
				w.Appendf("_ = x[%s-%s]", c.OriginalName(), c.String())
			}
		}
	})
}

// DefaultConstant will return the Constant name which maps to 0.
// If none map to 0, e.g. a bitmap, then this returns "0"
func DefaultConstant(constants []Constant) string {
	for _, c := range constants {
		if c.Value() == 0 {
			return c.Name()
		}
	}
	return "0"
}
