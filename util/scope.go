package util

import (
	"fmt"
	"strings"
)

type typeScope struct {
	typeName  string    // type name of this scope
	ident     string    // Unique Ident
	format    string    // ident format
	seq       int       // The number of id's generated so far
	writer    Writer    // Writer for this type
	reference Reference // Reference for this type
	imports   Imports   // Imports for this type
}

var (
	typeScopes   map[string]*typeScope
	currentScope *typeScope
)

func init() {
	typeScopes = make(map[string]*typeScope)
}

// ForType calls a function with the internal state set to a specific typeName.
// Whenever the generator operates against a Type, it MUST wrap the content with this to ensure content goes in the
// correct place.
func ForType(typeName string, f func() error) error {
	old := currentScope
	defer func() {
		currentScope = old
	}()

	if state, exists := typeScopes[typeName]; exists {
		currentScope = state
	} else {
		ident := "_" + SimpleHash(typeName)
		currentScope = &typeScope{
			typeName: typeName,
			ident:    ident,
			format:   ident + toolId + "_%d",
		}
		typeScopes[typeName] = currentScope
	}

	return f()
}

func IsGenerated(id string) bool {
	return strings.HasPrefix(id, currentScope.ident)
}

func (s *typeScope) newIdent() string {
	s.seq++
	return fmt.Sprintf(s.format, s.seq)
}
