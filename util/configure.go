package util

import (
	"fmt"
	"github.com/spf13/cobra"
	"slices"
	"strings"
)

var (
	commandName    string   // Command name in use, e.g. "lookup"
	toolName       string   // Tool name in use, e.g. "go-buildtool lookup"
	toolId         string   // unique id of the tool
	pattern        string   // The current pattern
	currentWriters *writers // writers in use
)

// ToolName the full name of the tool, e.g. "some tool name" if the command "name" has two
func ToolName() string {
	return toolName
}

// GeneratedFileName returns a suitable filename for the type.
// It's formed as typeName_commandName.go
func GeneratedFileName(typeName string) string {
	suffix := commandName
	if suffix == "stringer" {
		suffix = "string"
	}
	return fmt.Sprintf("%s_%s.go", strings.ToLower(typeName), suffix)
}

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

	// Also use for the hash
	toolId = SimpleHash(a...)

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
