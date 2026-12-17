package examples

// Kind of a Token
//
//go:generate stringer -type=Kind
//go:generate go-buildtool lookup --type=Kind
type Kind uint8

// IsValid returns true if the Token is valid.
// Invalid tokens can be returned when no valid Token is available.
func (k Kind) IsValid() bool {
	return k > invalidTokenKind && k < endTokenMarker
}

const (
	// invalidTokenKind represents an invalid token.
	// Tokens of this kind are returned by Cursor and List when no Token is available
	invalidTokenKind Kind = iota

	// Unknown represents plain text not matched by any other Kind
	Unknown

	// Whitespace token is a whitespace, value is the content
	Whitespace

	// GoType is a valid Go type
	GoType

	// String represents any string, e.g. "text", `text` or 'text'.
	String

	// Macro token represents a LaTeX macro, e.g. would have \ prefixed on output.
	//
	// The Value would be the macro name without the leading \
	Macro

	// Paren representing a pair of ( ) with tokens within them.
	Paren

	// Brace representing a pair of { } with tokens within them.
	Brace

	// Brack representing a pair of [ ] with tokens within them.
	Brack

	// endTokenMarker marks the end of valid Kind's
	endTokenMarker
)
