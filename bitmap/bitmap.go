package bitmap

import (
	"fmt"
	"github.com/peter-mount/go-buildtool/util"
	"math/bits"
	"slices"
	"strconv"
	"strings"
)

func generate(pkg *util.Package, typeName string, constants []util.Constant) error {
	typeDef := fmt.Sprintf("(a %s) ", typeName)
	bArgs := []string{"b " + typeName}

	allBits := util.NewVariable()
	validBitMask := util.NewVariable()
	allBitsDef, validBitMaskDef := compileBits(constants)

	w := util.GetWriter(pkg)
	imports := w.Imports()

	w.
		Validate(constants).
		Var(allBits,
			func(w util.Writer) {
				w.
					Comment("The bits which have a public constant defined").
					Appendf("%s = [...]%s{%s}", allBits, typeName, allBitsDef)
			}).
		Const(validBitMask,
			func(w util.Writer) {
				w.
					Comment("Bit mask of all bits which have a public constant defined").
					Appendf("%s = %s(%d)", validBitMask, typeName, validBitMaskDef)
			}).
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
				w.Appendf("return a.Mask(%s) == a", validBitMask)
			}).
		Comment("AllSet returns an iterator of each %s bit which is set in this %s.", typeName, typeName).
		Func(
			typeDef+"AllSet", nil, fmt.Sprintf("%s.Seq[%s]", imports.Get("iter"), typeName),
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
