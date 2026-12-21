package main

import (
	"fmt"
	"github.com/peter-mount/go-buildtool/bitmap"
	"github.com/peter-mount/go-buildtool/lookup"
	"github.com/peter-mount/go-buildtool/marshal"
	"github.com/peter-mount/go-buildtool/stringer"
	"github.com/spf13/cobra"
	"os"
	"path/filepath"
)

func main() {
	rootCmd := &cobra.Command{
		Use: filepath.Base(os.Args[0]), // This sets the command name we executed as
	}

	rootCmd.AddCommand(bitmap.NewLookup())
	rootCmd.AddCommand(lookup.NewLookup())
	rootCmd.AddCommand(marshal.NewMarshal())
	rootCmd.AddCommand(stringer.NewLookup())

	if err := rootCmd.Execute(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

}
