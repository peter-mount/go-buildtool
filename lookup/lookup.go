package main

import "github.com/spf13/cobra"

func newLookup() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lookup",
		Short: "Generate lookup method on type",
	}
	Set

	return
}
