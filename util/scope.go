package util

import (
	"fmt"
)

type typeScope struct {
	typeName       string // type name of this scope
	varSequence    int    // number of variables created so far
	methodSequence int    // number of methods created so far against the type
	writer         Writer // Writer for this type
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
		currentScope = &typeScope{typeName: typeName}
		typeScopes[typeName] = currentScope
	}

	return f()
}

func (s *typeScope) newVariable() string {
	s.varSequence++
	return fmt.Sprintf(varFormat, s.typeName, s.varSequence)
}

func (s *typeScope) newMethod() string {
	s.methodSequence++
	return fmt.Sprintf(methodFormat, s.methodSequence)
}

// NewVariable returns a name which should, hopefully, not collide with any name in user code.
// Although this is primarily for variables, it can also be used for any custom types, functions or constants.
//
// For Methods which are attached to the Type, use MethodName()
//
// Note that the name is not allocated until it's String() method is called for the first time.
// This allows for name's to be declared but not used, and they will not take up space in the output for the type.
func NewVariable() Name {
	return NewName(currentScope.newVariable)
}

// NewMethod creates a method name for attachment to the current type.
// The method name should be unique, so the probability of a name collision with another generator should be very low.
//
// Note that the Method is not allocated until it's String() method is called for the first time.
// This allows for Method's to be declared but not used, and they will not take up space in the output for the type.
func NewMethod() Name {
	return NewName(currentScope.newMethod)
}
