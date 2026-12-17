package bitmap

import (
	"fmt"
	"github.com/peter-mount/go-buildtool/util"
	"github.com/spf13/cobra"
	"math/bits"
	"slices"
	"strconv"
	"strings"
)

func NewLookup() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "bitmap",
		Short: "Generate bitmap accessors on type",
		Long:  "Generates methods on a type which represent a bitmap.",
		Args:  cobra.MaximumNArgs(1), // either 0 or 1 arg
		RunE:  bitmap,
	}
	util.SetFlags(util.TypeFlag|util.TrimPrefixFlag|util.TagsFlag|util.IncludeTestsFlag, cmd)

	return cmd
}

func bitmap(cmd *cobra.Command, patterns []string) error {
	util.SetToolName(cmd)

	pattern := util.GetPattern(patterns)
	writers := util.NewWriters(pattern)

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
	typeDef := fmt.Sprintf("(a %s) ", typeName)
	bArgs := []string{"b " + typeName}

	allBits := util.VarName(typeName, "allBits")
	allBitsDef, validBitMask := compileBits(constants)

	util.NewWriter(pkg, typeName).
		Import("", "iter").
		Validate(constants).
		Comment("Is returns true if this %s has the required bits set.", typeName).
		Func(
			typeDef+"Is", bArgs, "bool",
			func(w util.Writer) {
				w.Append("return (a & b) == b")
			}).
		Comment("Not returns true if this %s does not have the required bits set.", typeName).
		Func(
			typeDef+"Not", bArgs, "bool",
			func(w util.Writer) {
				w.Append("return !a.Is(b)")
			}).
		Comment("Mask masks the bits in this %s with those requested so that the returned value", typeName).
		Comment("will only have bits set from this one, if the associated bit provided was set.").
		Func(
			typeDef+"Mask", bArgs, typeName,
			func(w util.Writer) {
				w.Append("return a & b")
			}).
		Comment("Clear returns a new %s with the requested bits cleared.", typeName).
		Func(
			typeDef+"Clear", bArgs, typeName,
			func(w util.Writer) {
				w.Append("return a &^ b")
			}).
		Comment("Set returns a new %s with the requested bits set.", typeName).
		Func(
			typeDef+"Set", bArgs, typeName,
			func(w util.Writer) {
				w.Append("return a | b")
			}).
		Comment("IsValid returns true if this %s has a valid value.", typeName).
		Func(
			typeDef+"IsValid", nil, "bool",
			func(w util.Writer) {
				w.Appendf("return a.Mask(%s(%d)) == a", typeName, validBitMask)
			}).
		Comment("AllSet returns an iterator of each %s which is set in this %s.").
		Func(
			typeDef+"AllSet", nil, fmt.Sprintf("iter.Seq[%s]", typeName),
			func(w util.Writer) {
				w.Block(
					fmt.Sprintf("return func(yield func(%s) bool)", typeName),
					"{", "}",
					func(w util.Writer) {
						w.
							Block(
								fmt.Sprintf("for _, i := range %s", allBits),
								"{", "}",
								func(w util.Writer) {
									w.If("a.Is(i) && !yield(i)", func(w util.Writer) {
										w.Append("return")
									}, nil)
								})
					})
			}).
		Var(func(w util.Writer) {
			w.Appendf("%s = [...]%s{%s}", allBits, typeName, allBitsDef)
		})

	return nil
}

func compileBits(constants []util.Constant) (string, uint64) {
	// Form the available bits, removing any value with more than 1 bit set
	var bitSet []uint64
	for _, c := range constants {
		if bits.OnesCount64(c.Value) == 1 && (c.IsPublic() || util.ShowPrivate) {
			bitSet = append(bitSet, c.Value)
		}
	}

	// sort and remove any duplicates
	slices.Sort(bitSet)
	bitSet = slices.Compact(bitSet)

	var bitStr []string // the valid bits, comma separated
	var bitMask uint64  // bitmask of all valid bits
	for _, bit := range bitSet {
		bitStr = append(bitStr, strconv.FormatUint(bit, 10))
		bitMask |= bit
	}

	return strings.Join(bitStr, ", "), bitMask
}
