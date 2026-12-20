package util

import (
	"fmt"
	"strings"
)

var (
	commandName    string // Command name in use, e.g. "lookup"
	toolName       string // Tool name in use, e.g. "go-buildtool lookup"
	varFormat      string // Var prefix, e.g. "_%s_gobuildtool_lookup_"
	methodFormat   string // Method prefix, e.g. "_gobuildtool_lookup_"
	varSequence    int
	methodSequence int
	currentType    string
)

// ToolName the full name of the tool, e.g. "some tool name" if the command "name" has two
func ToolName() string {
	return toolName
}

// GeneratedFileName returns a suitable filename for the type.
// It's formed as typeName_commandName.go
func GeneratedFileName(typeName string) string {
	return fmt.Sprintf("%s_%s.go", strings.ToLower(typeName), commandName)
}

// varMapper is used to sanitise the tool name into a go safe identifier
func varMapper(r rune) rune {
	switch r {
	// Remove these
	case '.', '-', '+', '$', ':', '\\', '/':
		return -1

	// Change these to '_'
	case ' ':
		return '_'

	// Leave alone
	default:
		return r
	}
}
