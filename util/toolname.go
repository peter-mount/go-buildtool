package util

import (
	"fmt"
	"github.com/spf13/cobra"
	"slices"
	"strings"
)

var (
	commandName string
	toolName    string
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

	var cmdName []string
	for tool := cmd; tool != nil; tool = tool.Parent() {
		cmdName = append(cmdName, tool.Use)
	}
	slices.Reverse(cmdName)
	toolName = strings.Join(cmdName, " ")
}

func VarName(typeName, f string, a ...any) string {
	var args []any
	args = append(args, typeName)
	args = append(args, a...)
	return fmt.Sprintf("_%s_goBuildTool_"+f, args...)
}

func GetPattern(patterns []string) string {
	// Default to the current directory or use the first arg
	if len(patterns) == 0 {
		return "."
	} else {
		return patterns[0]
	}
}
