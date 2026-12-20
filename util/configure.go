package util

import (
	"github.com/spf13/cobra"
	"hash/fnv"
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
	varSequence = 0

	// methodFormat is tied to the type so only needs method sequence
	methodFormat = "_" + uniqueId + "_%d"
	methodSequence = 0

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

const alphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

// SimpleHash takes one or more strings and returns a short,
// reproducible, alphanumeric hash.
func SimpleHash(parts ...string) string {
	h := fnv.New64a()
	for _, part := range parts {
		_, _ = h.Write([]byte(part))
		// Use a null byte as a separator to prevent collisions
		// between ("a", "bc") and ("ab", "c").
		_, _ = h.Write([]byte{0})
	}
	sum := h.Sum64()

	// Handle the zero case
	if sum == 0 {
		return string(alphabet[0])
	}

	// Encode the uint64 into Base36
	res := make([]byte, 0, 14)
	for sum > 0 {
		res = append(res, alphabet[sum%uint64(len(alphabet))])
		sum /= uint64(len(alphabet))
	}

	return string(res)
}
