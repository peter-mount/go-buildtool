package marshal

import (
	"github.com/peter-mount/go-buildtool/util"
	"github.com/spf13/cobra"
	"strings"
)

func marshal(cmd *cobra.Command, patterns []string) error {
	util.SetToolName(cmd)

	pattern := util.GetPattern(patterns)
	writers := util.NewWriters(pattern)

	cmd.MarkFlagsOneRequired()
	pkgs, err := util.LoadPackages(pattern)
	if err == nil {
		var notFound []string
		notFound, err = util.ForEachType(pkgs, util.TypeNames, generate)

		if len(notFound) > 0 {
			util.Fatal("did not find the following types: %s", strings.Join(notFound, ", "))
		}
	}

	if err == nil {
		err = writers.Write()
	}

	return err
}

func generate(pkg *util.Package, typeName string, constants []util.Constant) error {
	return nil
}
