package main

import (
	"github.com/spf13/cobra"
	"iter"
)

type Flag uint8

func (f Flag) Is(b Flag) bool {
	return (f & b) == b
}

// AllSet returns an iterator of each set Option in this option
func (f Flag) AllSet() iter.Seq[Flag] {
	return func(yield func(Flag) bool) {
		i := Flag(1)
		for i < endOptionMarker {
			if f.Is(i) && !yield(i) {
				return
			}
			i = i << 1
		}
	}
}

const (
	// Type represents the -type flag
	Type Flag = 1 << iota
	endOptionMarker
)

var (
	flagType string
)

func SetFlags(required Flag, cmd *cobra.Command) {
	flags := cmd.Flags()
	for flag := range required.AllSet() {
		switch flag {
		case Type:
			flags.StringVar(&flagType, "type", "", "The type to generate against")
			_ = cobra.MarkFlagRequired(flags, "type")

		default:
		}
	}
}
