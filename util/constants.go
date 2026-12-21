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
