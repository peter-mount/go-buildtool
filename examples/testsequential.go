package examples

// TestSequential provides a type a section of options whose values are sequential.
//
// We include:
//   - a stringer, not needed here except to ensure we don't collide with it,
//   - a lookup method
//   - marshalling and unmarshalling methods for json, xml and yaml as well as plain text
//
// We do not include bitmap here as this is a sequential type. See TestBitMap for bitmaps.
//
//go:generate stringer -type=TestSequential
//go:generate go-buildtool lookup --type=TestSequential
//go:generate go-buildtool marshal --type=TestSequential --text --yaml --json --xml --xml-attr
type TestSequential uint8

// IsValid returns true if the Token is valid.
// Invalid tokens can be returned when no valid Token is available.
func (k TestSequential) IsValid() bool {
	return k > invalidTokenKind && k < endTokenMarker
}

const (
	// invalidTokenKind represents an invalid token.
	// Tokens of this kind are returned by Cursor and List when no Token is available
	invalidTokenKind TestSequential = iota

	// Unknown represents plain text not matched by any other TestSequential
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

	// endTokenMarker marks the end of valid TestSequential's
	endTokenMarker
)
