package util

import (
	"fmt"
	"github.com/spf13/cobra"
	"slices"
	"strings"
)

var (
	commandName  string // Command name in use, e.g. "lookup"
	toolName     string // Tool name in use, e.g. "go-buildtool lookup"
	varFormat    string // Var prefix, e.g. "_%s_gobuildtool_lookup_"
	methodFormat string // Method prefix, e.g. "_gobuildtool_lookup_"
)

// ToolName the full name of the tool, e.g. "some tool name" if the command "name" has two
func ToolName() string {
	return toolName
}

// CommandName the full name of the tool, e.g. "some tool name" if the command "name" has two
func CommandName() string {
	return commandName
}

// GeneratedFileName returns a suitable filename for the type.
// It's formed as typeName_commandName.go
func GeneratedFileName(typeName string) string {
	return fmt.Sprintf("%s_%s.go", strings.ToLower(typeName), commandName)
}

func SetToolName(cmd *cobra.Command) {
	commandName = cmd.Use

	var a []string
	for tool := cmd; tool != nil; tool = tool.Parent() {
		a = append(a, tool.Use)
	}
	slices.Reverse(a)

	toolName = strings.Join(a, " ")

	varFormat = "_%s_" + strings.Map(varMapper, toolName) + "_"
	methodFormat = "_" + strings.Map(varMapper, toolName) + "_"
}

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

// VarName returns a variable name which should, hopefully, not collide with any variable name in user code.
// Although this is primarily for variables, it can also be used for any custom type, function, method or constant.
//
// The returned name as the format:
//
//	_TYPE_COMMAND_TOOL_NAME
//
// where:
//   - TYPE the type this is attached to via typeName
//   - COMMAND the command name, e.g. gobuildtool when invoked as go-buildtool as this takes the name of the binary when it was executed.
//   - TOOL the name of the tool here which generated it.
//   - NAME the requested variable name.
//
// name can be a format specifier, with any arguments in the varargs a
func VarName(typeName, name string, a ...any) string {
	var args []any
	args = append(args, typeName)
	args = append(args, a...)
	return fmt.Sprintf(varFormat+name, args...)
}

// MethodName creates a method name similar to VarName.
// The main difference is that we don't include the typename as its usually part of the type, so it's overkill.
func MethodName(name string, a ...any) string {
	return fmt.Sprintf(methodFormat+name, a...)
}

func GetPattern(patterns []string) string {
	// Default to the current directory or use the first arg
	if len(patterns) == 0 {
		return "."
	} else {
		return patterns[0]
	}
}
