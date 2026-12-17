package lookup

import (
	"fmt"
	"github.com/peter-mount/go-buildtool/util"
	"github.com/spf13/cobra"
	"strings"
)

func NewLookup() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lookup",
		Short: "Generate lookup method on type",
		Long:  "Generates a lookup function to return a constant of a type based on it's name",
		Args:  cobra.MaximumNArgs(1), // either 0 or 1 arg
		RunE:  lookup,
	}
	util.SetFlags(util.TypeFlag|util.TrimPrefixFlag|util.TagsFlag|util.IncludeTestsFlag, cmd)

	return cmd
}

func lookup(cmd *cobra.Command, patterns []string) error {
	util.SetToolName(cmd)

	// Default to the current directory or use the first arg
	if len(patterns) == 0 {
		patterns = []string{"."}
	} else {
		patterns = []string{patterns[0]}
	}

	// use the first pattern only
	writers := util.NewWriters(patterns[0])

	pkgs, err := util.LoadPackages(patterns)

	if err == nil {
		var notFound []string
		notFound, err = util.ForEachType(pkgs, util.TypeNames, generate)

		if len(notFound) > 0 {
			err = fmt.Errorf("did not find the following types: %s", strings.Join(notFound, ", "))
		}
	}

	if err == nil {
		err = writers.Write()
	}

	return err
}

func generate(pkg *util.Package, typeName string, constants []util.Constant) error {
	w := util.NewWriter(pkg, typeName)
	w.Validate(constants)
	return nil
}
