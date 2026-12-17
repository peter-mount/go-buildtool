package util

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// File holds a single parsed file and associated data.
type File struct {
	Pkg  *Package  // Package to which this file belongs.
	File *ast.File // Parsed AST.

	// These fields are reset for each type being generated.
	TypeName  string     // Name of the constant type.
	Constants []Constant // Accumulator for constant values of that type.
}

func (f *File) genDecl(node ast.Node) bool {
	decl, ok := node.(*ast.GenDecl)
	if !ok || decl.Tok != token.CONST {
		// We only care about const declarations.
		return true
	}

	typ := ""
	for _, spec := range decl.Specs {
		vspec := spec.(*ast.ValueSpec)
		if vspec.Type == nil && len(vspec.Values) > 0 {
			typ = ""

			ce, ok := vspec.Values[0].(*ast.CallExpr)
			if !ok {
				continue
			}
			id, ok := ce.Fun.(*ast.Ident)
			if !ok {
				continue
			}
			typ = id.Name
		}

		if vspec.Type != nil {
			ident, ok := vspec.Type.(*ast.Ident)
			if !ok {
				continue
			}
			typ = ident.Name
		}

		if typ != f.TypeName {
			// This is not the type we're looking for.
			continue
		}

		for _, name := range vspec.Names {
			if name.Name == "_" {
				continue
			}
			// This dance lets the type checker find the values for us. It's a
			// bit tricky: look up the object declared by the name, find its
			// types.Const, and extract its value.
			obj, ok := f.Pkg.Defs[name]
			if !ok {
				Fatal("no value for constant %s", name)
			}

			info := obj.Type().Underlying().(*types.Basic).Info()
			if info&types.IsInteger == 0 {
				Fatal("can't handle non-integer constant type %s", typ)
			}

			value := obj.(*types.Const).Val() // Guaranteed to succeed as this is CONST.
			if value.Kind() != constant.Int {
				Fatal("can't happen: constant is not an integer %s", name)
			}

			i64, isInt := constant.Int64Val(value)
			u64, isUint := constant.Uint64Val(value)
			if !isInt && !isUint {
				Fatal("internal error: value of %s is not an integer: %s", name, value.String())
			}

			if !isInt {
				u64 = uint64(i64)
			}

			v := Constant{
				OriginalName: name.Name,
				TypeName:     f.TypeName,
				Value:        u64,
				Signed:       info&types.IsUnsigned == 0,
				String:       value.String(),
			}

			v.Name = strings.TrimPrefix(v.OriginalName, TrimPrefix)

			f.Constants = append(f.Constants, v)
		}
	}
	return false
}
