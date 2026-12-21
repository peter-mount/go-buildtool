package util

import (
	"errors"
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

	// AliasExists returns true if the alias exists, either to a path, reservation or used by go
	AliasExists(alias string) bool

	// Reserve allows for a word to be reserved, that is cannot be used as a package alias.
	// Reservations are usually types within the source code.
	//
	// The behaviour is:
	//   - If the word is already in use by a package then this will panic.
	//   - If empty or just whitespace, then this panics
	//   - If the word is a go keyword or builtin then this will panic.
	//   - Once the word has been reserved, then any package that would use this word will get an alias defined.
	Reserve(s string)

	// Imports returns an iterator of (path,alias) pairs, ordered by path.
	// If alias is "" then the path is used as-is, otherwise it is the alias used.
	Imports() iter.Seq2[string, string]

	append(lines []string) []string
}

type imports struct {
	packages map[string]string // map of path to alias
	aliases  map[string]string // map of aliases to path. "" means reserved
}

// newImports returns a new Imports
func newImports() {
	currentScope.imports = &imports{
		packages: make(map[string]string),
		aliases:  make(map[string]string),
	}
}

func GetImports() Imports {
	return currentScope.imports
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
	i.aliases[alias] = path
	i.packages[path] = alias
	return alias
}

// AliasExists returns true if the alias exists, either to a path, reservation or used by go
func (i *imports) AliasExists(alias string) bool {
	_, exists := i.aliases[alias]
	return exists || IsNotGoSafe(alias)
}

// IsNotGoSafe returns true if s is not "go" safe. Specifically if one of the following matches:
//   - Go keyword's like const, var, if, func, etc.
//   - Go builtin kike make, append etc.
func IsNotGoSafe(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	return token.Lookup(s).IsKeyword() || types.Universe.Lookup(s) != nil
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
	for count := 1; i.AliasExists(alias); count++ {
		alias = baseAlias + strconv.Itoa(count)
	}

	return alias
}

func (i *imports) Imports() iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for _, path := range slices.SortedStableFunc(maps.Keys(i.packages), strings.Compare) {
			alias := i.packages[path]
			if alias == filepath.Base(path) {
				alias = ""
			}
			if !yield(path, alias) {
				return
			}
		}
	}
}

func (i *imports) Reserve(s string) {
	s = strings.TrimSpace(s)
	path, exists := i.aliases[s]
	switch {
	case s == "":
		panic(errors.New("cannot reserve empty string"))

	case IsNotGoSafe(s):
		panic(fmt.Errorf("cannot reserve %q as it's a go keyword or builtin", s))

	// Alias exists and is a package
	case exists && path != "":
		panic(fmt.Errorf("cannot reserve as alias %q already defined by %q", s, path))

	// it's already a reservation so ignore
	case exists:

	// reserve the alias
	default:
		i.aliases[s] = ""
	}
}

func (i *imports) append(lines []string) []string {
	if !i.IsEmpty() {
		lines = append(lines, "import (")
		for path, alias := range i.Imports() {
			line := `"` + path + `"`
			if alias != "" {
				line = alias + " " + line
			}
			lines = append(lines, "\t"+line)
		}
		lines = append(lines, ")", "")
	}
	return lines
}
