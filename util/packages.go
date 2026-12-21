package util

import (
	"fmt"
	"github.com/spf13/cobra"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
	"slices"
	"strings"
)

type Package struct {
	Name  string
	Defs  map[*ast.Ident]types.Object
	Files []*File
}

var (
	pkgs []*Package // The loaded packages
)

func LoadPackages(_ *cobra.Command, patterns []string) error {
	cfg := &packages.Config{
		Mode:       packages.NeedName | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedSyntax | packages.NeedFiles,
		Tests:      IncludeTests,
		BuildFlags: []string{fmt.Sprintf("-tags=%s", strings.Join(Tags, " "))},
		//Logf: func(format string, args ...any) {
		//	fmt.Printf(format, args...)
		//},
	}

	loadedPackages, err := packages.Load(cfg, pattern)
	if err != nil {
		return err
	}
	if len(loadedPackages) == 0 {
		return fmt.Errorf("no packages matching %s", pattern)
	}

	pkgs = make([]*Package, len(loadedPackages))
	for i, pkg := range loadedPackages {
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

		pkgs[i] = p
	}

	return nil
}

// TypeHandler is called by the Task returned by ForEachType to scan a package for any types
type TypeHandler func(string) error

// ForEachType will call a handler once per package, looking for the types specified by --type=
// It will fail if a type is not found in any package.
func ForEachType(handler TypeHandler) Task {
	return func(cmd *cobra.Command, args []string) error {
		// use a Clone, so we do not affect the backing slice for the --type flag
		typeNames := slices.Clone(TypeNames)

		for _, pkg := range pkgs {
			// remaining will hold the type's not found in this package
			var remaining []string

			for _, typeName := range typeNames {
				if constants := pkg.Constants(typeName); len(constants) > 0 {
					// Handle the found type and remove from the list
					err := ForType(typeName, func() error {
						newImports()
						newReference(typeName, pkg, constants)
						newWriter(pkg)
						return handler(typeName)
					})
					if err != nil {
						return err
					}
				} else {
					// not found so place in remaining queue
					remaining = append(remaining, typeName)
				}
			}

			// reset typeNames, removing the found type
			typeNames = remaining
		}

		// We fail big time if we have a type selected which was not found anywhere
		if len(typeNames) > 0 {
			Fatal("did not find the following types: %s", strings.Join(typeNames, ", "))
		}

		return nil
	}
}
