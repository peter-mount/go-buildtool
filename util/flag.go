package util

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Flag is a bitmap of the available command line flags which are shared amongst various tools.
//
// Although I could use Cobra to manage the shared flags, the requirements differ between each tool,
// it's simpler to do it this way.
//
//go:generate go-buildtool bitmap --type=Flag
type Flag uint16

// Name returns the name of the Flag or "" if it has more than one bit set or none.
func (f Flag) Name() string {
	return flagNames[f]
}

// Names returns a slice of names for each bit set in Flag
func (f Flag) Names() []string {
	var names []string
	for flag := range f.AllSet() {
		names = append(names, flag.Name())
	}
	return names
}

func (f Flag) stringArray(flags *pflag.FlagSet, p *[]string, value []string, usage string) Flag {
	flags.StringArrayVar(p, f.Name(), value, usage)
	return f
}

func (f Flag) string(flags *pflag.FlagSet, p *string, value string, usage string) Flag {
	flags.StringVar(p, f.Name(), value, usage)
	return f
}

func (f Flag) bool(flags *pflag.FlagSet, p *bool, value bool, usage string) Flag {
	flags.BoolVar(p, f.Name(), value, usage)
	return f
}

func (f Flag) SetFlags(cmd *cobra.Command) {
	flags := cmd.Flags()
	for flag := range f.AllSet() {
		switch flag {
		case TypeFlag:
			flag.
				stringArray(flags, &TypeNames, nil, "The type to generate against.").
				MarkRequired(flags)

		case TrimPrefixFlag:
			flag.string(flags, &TrimPrefix, "", "trim the prefix from generated names")

		case TagsFlag:
			flag.stringArray(flags, &Tags, nil, "Build tags to apply")

		case IncludeTestsFlag:
			flag.bool(flags, &IncludeTests, false, "include test files")

		case LookupFlag:
			flag.string(flags, &Lookup, "", "function name to lookup a type from a string")

		case ShowPrivateFlag:
			flag.bool(flags, &ShowPrivate, false, "expose package private constant names")

		case TextFlag:
			flag.bool(flags, &Text, false, "Text support")

		case JsonFlag:
			flag.bool(flags, &Json, false, "JSON support")

		case XmlFlag:
			flag.bool(flags, &Xml, false, "XML element support")

		case XmlElementFlag:
			flag.bool(flags, &XmlElement, false, "XML element support")

		case XmlAttrFlag:
			flag.bool(flags, &XmlAttr, false, "XML attribute support")

		case YamlFlag:
			flag.bool(flags, &Yaml, false, "YAML support")

		case MarshalFlag:
			flag.bool(flags, &Marshal, false, "Generate marshalling methods")

		case UnmarshalFlag:
			flag.bool(flags, &Unmarshal, false, "Generate unmarshalling methods")

		case BitMapFlag:
			flag.bool(flags, &BitMap, false, "Type is a bitmap")

		case SeparatorFlag:
			flag.string(flags, &Separator, "|", "Separator character of values when --bitmap")

		default:
		}
	}
}

func (f Flag) MarkRequired(flags *pflag.FlagSet) Flag {
	for flag := range f.AllSet() {
		_ = cobra.MarkFlagRequired(flags, flag.Name())
	}
	return f
}

func (f Flag) MarkFlagsOneRequired(cmd *cobra.Command) Flag {
	cmd.MarkFlagsOneRequired(f.Names()...)
	return f
}

const (
	// Common flags

	// TypeFlag defines thet type to target
	TypeFlag Flag = 1 << iota

	// LookupFlag defines the lookup function
	LookupFlag

	// TrimPrefixFlag trim a prefix from a constant name
	TrimPrefixFlag

	// TagsFlag build tags
	TagsFlag

	// IncludeTestsFlag include test sources
	IncludeTestsFlag

	// ShowPrivateFlag if set exposes package private information
	ShowPrivateFlag

	// File format types

	TextFlag
	JsonFlag
	XmlFlag
	XmlElementFlag
	XmlAttrFlag
	YamlFlag

	// Marshal/Unmarshal modes

	MarshalFlag
	UnmarshalFlag

	// BitMapFlag indicate type is a bitmap rather than sequential
	BitMapFlag

	// SeparatorFlag indicate the type of separator between constants in a bitmap
	SeparatorFlag
)

const (
	// XmlFlags has three flags
	XmlFlags = XmlFlag | XmlElementFlag | XmlAttrFlag

	// FileFormatsFlag represents all json, xml and yaml file types
	FileFormatsFlag = TextFlag | JsonFlag | XmlFlags | YamlFlag
)

var (
	flagNames = map[Flag]string{
		TypeFlag:         "type",
		TrimPrefixFlag:   "trimprefix",
		TagsFlag:         "tags",
		IncludeTestsFlag: "include-tests",
		LookupFlag:       "lookup",
		ShowPrivateFlag:  "show-private",
		TextFlag:         "text",
		JsonFlag:         "json",
		XmlFlag:          "xml",
		XmlElementFlag:   "xml-element",
		XmlAttrFlag:      "xml-attr",
		YamlFlag:         "yaml",
		MarshalFlag:      "marshal",
		UnmarshalFlag:    "unmarshal",
		BitMapFlag:       "bitmap",
		SeparatorFlag:    "separator",
	}
)

var (
	TypeNames    []string // The type names to operate on
	TrimPrefix   string   // Trim the Constant names
	Tags         []string // Build tags
	IncludeTests bool     // Include test files
	Lookup       string   // Lookup method
	ShowPrivate  bool     // Expose package private constants
	Text         bool     // Generic text encoding
	Json         bool     // json
	Xml          bool     // true then imply XmlElement and XmlAttr
	XmlElement   bool     // xml elements
	XmlAttr      bool     // xml attributes
	Yaml         bool     // yaml
	Marshal      bool     // Marshal methods
	Unmarshal    bool     // Unmarshal methods
	BitMap       bool     // Type is a bitmap
	Separator    string   // Separator between bitmap values
)
