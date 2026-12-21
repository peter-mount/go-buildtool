package examples

// TestBitMap provides a bit-mask representing a selection of options.
//
// We include:
//   - a stringer, not needed here except to ensure we don't collide with it,
//   - a lookup method
//   - bitmap methods
//   - marshalling and unmarshalling methods for json, xml and yaml as well as plain text
//
//go:generate stringer -type=TestBitMap
//go:generate go-buildtool lookup --type=TestBitMap --bitmap
//go:generate go-buildtool bitmap --type=TestBitMap
//go:generate go-buildtool marshal --type=TestBitMap --text --yaml --json --xml --xml-attr --bitmap
type TestBitMap uint8

const (
	// DisableTexSafe will cause TexSafeFormat to act like Text
	DisableTexSafe TestBitMap = 1 << iota

	// IncludeTimestamp will cause the builder to include a comment at the start with the
	// Timestamp of when the content was generated.
	//
	// This is disabled by default so that files which do not change can be easily detected
	// because setting this will change the files content every time it's built.
	IncludeTimestamp

	// DoNotCreateLineNumberMacros will prevent the line number macros from being created.
	// This only takes effect if they were enabled with the EnableLineNumbers method.
	//
	//    - If this is not set, then EnableLineNumbers will define the macros.
	//    - If this is set then the macros will not be defined, and it's up to the author to define them.
	//      The macro names must also be provided in the EnableLineNumbers method as you cannot use the default names
	//      if this is set.
	DoNotCreateLineNumberMacros

	// InlineLineNumbers will generate line numbers rather than use macros.
	// This only takes effect if they were enabled with the EnableLineNumbers method.
	//
	// Setting this option has the following effects:
	//   - DoNotCreateLineNumberMacros is implied as the macros are not required.
	//   - Ruled line numbers are not available. Any call to RuledLineNumber will generate plain line numbers as if
	//     LineNumber was called.
	//   - The size of the generates TeX will be larger
	InlineLineNumbers

	// Internal options after this point. They should be package private

	// enableLineNumbers will enable line number support
	enableLineNumbers
)
