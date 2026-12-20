package util

import (
	"fmt"
)

type typeScope struct {
	typeName string // type name of this scope
	ident    string // Unique Ident
	seq      int    // The number of id's generated so far
	writer   Writer // Writer for this type
}

var (
	typeScopes   map[string]*typeScope
	currentScope *typeScope
)

func init() {
	typeScopes = make(map[string]*typeScope)
}

// ForType calls a functin with the internal state set to a specific typeName.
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
		currentScope = &typeScope{
			typeName: typeName,
			ident:    "_" + SimpleHash(typeName, toolName) + "_%d",
		}
		typeScopes[typeName] = currentScope
	}

	return f()
}

func (s *typeScope) newIdent() string {
	s.seq++
	return fmt.Sprintf(s.ident, s.seq)
}
