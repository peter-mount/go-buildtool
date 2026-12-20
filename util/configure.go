package util

import (
	"github.com/spf13/cobra"
	"slices"
	"strings"
)

var (
	pattern        string   // The current pattern
	currentWriters *writers // writers in use
)

// ConfigureTool configures to the specified tool which is executing.
// It also ensures that the flags are configured in the required state.
func ConfigureTool(cmd *cobra.Command, patterns []string) error {
	typeScopes = make(map[string]*typeScope)
	// Default pattern to the current directory or use the first arg.
	// This will also serve as the current directory path
	if len(patterns) == 0 {
		pattern = "."
	} else {
		pattern = patterns[0]
	}

	// commandName is the current tool being executed
	commandName = cmd.Use

	// The tool name in full, e.g. "go-buildtool lookup"
	var a []string
	for tool := cmd; tool != nil; tool = tool.Parent() {
		a = append(a, tool.Use)
	}
	slices.Reverse(a)
	toolName = strings.Join(a, " ")

	// format for defining variables and functions, as they share the same namespace
	// varFormat takes the typeName as the first parameter and sequence second.
	uniqueId := strings.Map(varMapper, toolName)
	uniqueId = SimpleHash(uniqueId)
	varFormat = "_%s_" + uniqueId + "_%d"

	// methodFormat is tied to the type so only needs method sequence
	methodFormat = "_" + uniqueId + "_%d"

	// ensure we have a writers available
	currentWriters = &writers{dir: pattern}

	// If neither --marshal nor --unmarshal are set, then imply we want both
	if !Marshal && !Unmarshal {
		Marshal = true
		Unmarshal = true
	}

	// --xml implies both --xml-attr and --xml-element
	if Xml {
		XmlElement = true
		XmlAttr = true
	}

	return nil
}
