package util

import (
	"github.com/spf13/cobra"
	"iter"
)

type Flag uint8

func (f Flag) Is(b Flag) bool {
	return (f & b) == b
}

// AllSet returns an iterator of each set Option in this option
func (f Flag) AllSet() iter.Seq[Flag] {
	return func(yield func(Flag) bool) {
		i := Flag(1)
		for i < endOptionMarker {
			if f.Is(i) && !yield(i) {
				return
			}
			i = i << 1
		}
	}
}

const (
	// TypeFlag represents the -type flag
	TypeFlag Flag = 1 << iota
	TrimPrefixFlag
	TagsFlag
	IncludeTestsFlag
	ShowPrivateFlag
	endOptionMarker
)

var (
	TypeNames    []string // The type names to operate on
	TrimPrefix   string   // Trim the Constant names
	Tags         []string // Build tags
	IncludeTests bool     // Include test files
	ShowPrivate  bool     // Expose package private constants
)

func SetFlags(required Flag, cmd *cobra.Command) {
	flags := cmd.Flags()
	for flag := range required.AllSet() {
		switch flag {
		case TypeFlag:
			flags.StringArrayVar(&TypeNames, "type", nil, "The type to generate against.")
			_ = cobra.MarkFlagRequired(flags, "type")

		case TrimPrefixFlag:
			flags.StringVar(&TrimPrefix, "trimprefix", "", "trim the prefix from generated names")

		case TagsFlag:
			flags.StringArrayVar(&Tags, "tags", nil, "Build tags to apply")

		case IncludeTestsFlag:
			flags.BoolVar(&IncludeTests, "include-tests", false, "include test files")

		case ShowPrivateFlag:
			flags.BoolVar(&ShowPrivate, "show-private", false, "expose package private constant names")

		default:
		}
	}
}
