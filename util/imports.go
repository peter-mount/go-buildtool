package util

import (
	"fmt"
	"go/token"
	"go/types"
	"iter"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type Imports interface {
	// Get will return the package alias for the provided path.
	//
	// The alias is usually the last name in the path, but of another path has already had the same alias, then this
	// returns a new one.
	//
	// Similarly, if the alias would be a go keyword, then this makes it safe.
	Get(path string) string

	// IsEmpty returns true if there are no Imports
	IsEmpty() bool

	// Imports returns an iterator of (alias,path) pairs, orderd by path.
	// If alias is "" then the path is used as-is, otherwise it is the alias used.
	Imports() iter.Seq2[string, string]
}

type imports struct {
	packages map[string]string // map of path to alias
	aliases  map[string]bool   // map of defined aliases
}

// NewImports returns a new Imports
func NewImports() Imports {
	return &imports{
		packages: make(map[string]string),
		aliases:  make(map[string]bool),
	}
}

func (i *imports) IsEmpty() bool {
	return len(i.packages) == 0
}

func (i *imports) Get(path string) string {
	// We have the package
	if alias, exists := i.packages[path]; exists {
		return alias
	}

	alias := i.genAlias(path)
	i.aliases[alias] = true
	i.packages[path] = alias
	return alias
}

// genAlias returns a unique alias.
// The alias will be the provided alias, or one with a number appended to it.
//
// Note: If the alias resolves to a value that IsNotGoSafe returns true then it will automatically get a number to make it a valid package name.
func (i *imports) genAlias(path string) string {
	// Form the base alias, striping anything from the first "."
	baseAlias := filepath.Base(path)
	if idx := strings.Index(baseAlias, "."); idx > 0 {
		// strip up to the first "."
		baseAlias = baseAlias[:idx]
	} else if idx == 0 {
		// we start with a ".", so the initial alias cannot be "" so panic
		panic(fmt.Errorf("path %q would get a blank alias", path))
	}

	// Now generate the final alias, ensuring it's both unique and is go safe
	alias := baseAlias
	for count := 1; i.aliases[alias] || IsNotGoSafe(alias); count++ {
		alias = baseAlias + strconv.Itoa(count)
	}

	return alias
}

// IsNotGoSafe returns true if s is not "go" safe. Specifically if one of the following matches:
//   - Go keyword's like const, var, if, func, etc.
//   - Go builtin kike make, append etc.
func IsNotGoSafe(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}
	return token.Lookup(s).IsKeyword() || types.Universe.Lookup(s) != nil
}

func (i *imports) Imports() iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for _, path := range slices.SortedStableFunc(maps.Keys(i.packages), strings.Compare) {
			alias := i.packages[path]
			if alias == filepath.Base(path) {
				alias = ""
			}
			if !yield(alias, path) {
				return
			}
		}
	}
}
