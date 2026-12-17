package util

import (
	"fmt"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
	"strings"
)

type Package struct {
	Name  string
	Defs  map[*ast.Ident]types.Object
	Files []*File
}

func LoadPackages(patterns []string) ([]*Package, error) {
	cfg := &packages.Config{
		Mode:       packages.NeedName | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedSyntax | packages.NeedFiles,
		Tests:      IncludeTests,
		BuildFlags: []string{fmt.Sprintf("-tags=%s", strings.Join(Tags, " "))},
		//Logf: func(format string, args ...any) {
		//	fmt.Printf(format, args...)
		//},
	}

	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, err
	}
	if len(pkgs) == 0 {
		return nil, fmt.Errorf("no packages matching %v", strings.Join(patterns, " "))
	}

	out := make([]*Package, len(pkgs))
	for i, pkg := range pkgs {
		p := &Package{
			Name:  pkg.Name,
			Defs:  pkg.TypesInfo.Defs,
			Files: make([]*File, len(pkg.Syntax)),
		}

		for j, file := range pkg.Syntax {
			p.Files[j] = &File{
				File: file,
				Pkg:  p,
			}
		}

		out[i] = p
	}
	return out, nil
}

// ForEachType will call a function for each type found in a slice of packages.
// This will return either an error or a slice of types not found in any of the packages.
func ForEachType(pkgs []*Package, types []string, f func(*Package, string, []Constant) error) ([]string, error) {
	var err error
	for _, pkg := range pkgs {
		types, err = pkg.ForEachType(types, f)
		if err != nil {
			return nil, err
		}
	}
	return types, nil
}

// ForEachType will call a function for each type found in a package.
// This will return either an error or a slice of types not found in this package.
func (p *Package) ForEachType(types []string, f func(*Package, string, []Constant) error) ([]string, error) {
	var remaining []string
	for _, typeName := range types {
		if constants := p.Constants(typeName); len(constants) > 0 {
			if err := f(p, typeName, constants); err != nil {
				return nil, err
			}
		} else {

			fmt.Printf("Not found %q in %q\n", typeName, p.Name)
			remaining = append(remaining, typeName)
		}
	}
	return remaining, nil
}
