package util

import (
	"fmt"
)

type Reference interface {
	// VisibleConstants is a slice of constants for a type which should be used.
	// This is filtered so non-public constants are excluded, unless --show-private is set.
	// In either case, generated constants are never included.
	VisibleConstants() []Constant

	DefaultValue() string

	// DecodeMap returns a Name pointing to a map that will handle string -> Constant.
	// The map wil be generated ony if the Name is used.
	DecodeMap() Name

	// EncodeMap returns a Name pointing to a map that will handle Constant -> string.
	// The map wil be generated ony if the Name is used.
	EncodeMap() Name

	// Decode returns a BlockWriter which will execute true if key is present in the DecodeMap, and false if not.
	// false may be nil.
	// value, exists and key are variable names.
	// value defaults to "v", but can be "_" if this is a check the key exists.
	// exists defaults to "e". It cannot be "_".
	// key defaults to "s" but can include any conversion to a string, e.g. "string(b)"
	Decode(value, exists, key string, true, false BlockWriter) BlockWriter

	Encode(value, exists, key string, true, false BlockWriter) BlockWriter

	// ValidateConstants returns a BlockWriter which will add a compile-time check for constant values being changed or
	// removed since the last time the code was generated.
	//
	// This works by:
	//   - Uses a 1 element array, and attempting to access element (Constant-Value) for each constant.
	//   - If the constant's value changes, then (Constant-Value)!=0 and causes the compiler to issue "invalid array index"
	//   - If a constant is deleted then the compiler fails with the value being unknown.
	//   - A new value is not detected
	//   - func _() {} is not callable by anything, but it is still compiled, which is how this trick works
	//   - Concept taken from the stringer generator
	ValidateConstants()
}

type reference struct {
	typeName         string     // type name
	pkg              *Package   // Package containing type
	constants        []Constant // All constants
	visibleConstants []Constant // Visible constants
	encodeMap        Name       // constant->string map
	decodeMap        Name       // string->constant map
	defaultValue     string     // The default constant value
}

func NewReference(typeName string, pkg *Package, constants []Constant) Reference {

	var visibleConstants []Constant
	for _, c := range constants {
		if c.IsVisible() {
			visibleConstants = append(visibleConstants, c)
		}
	}

	w := GetWriter(pkg)

	defaultValue := "0"
	for _, c := range constants {
		if c.Value() == 0 {
			defaultValue = c.originalName
			break
		}
	}

	return &reference{
		typeName:         typeName,
		pkg:              pkg,
		constants:        constants,
		visibleConstants: visibleConstants,
		defaultValue:     defaultValue,
		// Map used for value to name
		encodeMap: w.Var(func(n Name, w Writer) {
			w.KeyValueSet(
				fmt.Sprintf("%s = map[%s]string", n, typeName),
				"%s", "%q",
				func(kv KeyValues) {
					for _, c := range visibleConstants {
						kv.Add(c.OriginalName(), c.Name())
					}
				})
		}),
		// Map used for string to value
		decodeMap: w.Var(func(n Name, w Writer) {
			w.KeyValueSet(
				fmt.Sprintf("%s = map[string]%s", n, typeName),
				"%q", "%s",
				func(kv KeyValues) {
					for _, c := range visibleConstants {
						kv.Add(c.Name(), c.OriginalName())
					}
				})
		}),
	}
}

// Constants is the raw slice of constants for a type
func (r *reference) Constants() []Constant {
	return r.constants
}

// VisibleConstants is a slice of constants for a type which should be used.
// This is filtered so non-public constants are excluded, unless --show-private is set.
// In either case, generated constants are never included.
func (r *reference) VisibleConstants() []Constant {
	return r.visibleConstants
}

func (r *reference) DefaultValue() string {
	return r.defaultValue
}

func (r *reference) writer() Writer {
	return GetWriter(r.pkg)
}

// DecodeMap returns a Name pointing to a map that will handle string -> Constant.
// The map wil be generated ony if the Name is used.
func (r *reference) DecodeMap() Name {
	return r.decodeMap
}

// EncodeMap returns a Name pointing to a map that will handle Constant -> string.
// The map wil be generated ony if the Name is used.
func (r *reference) EncodeMap() Name {
	return r.encodeMap
}

func (r *reference) Decode(value, exists, key string, true, false BlockWriter) BlockWriter {
	if value == "" {
		value = "v"
	}
	if exists == "" {
		exists = "e"
	}
	if key == "" {
		key = "s"
	}
	if exists == "_" || key == "_" {
		panic("invalid variable names")
	}
	return func(w Writer) {
		w.If(fmt.Sprintf("%s, %s := %s[%s]; %s", value, exists, r.DecodeMap(), key, exists), true, false)
	}
}

func (r *reference) Encode(value, exists, key string, true, false BlockWriter) BlockWriter {
	if value == "" {
		value = "v"
	}
	if exists == "" {
		exists = "e"
	}
	if key == "" {
		key = "s"
	}
	if exists == "_" || key == "_" {
		panic("invalid variable names")
	}
	return func(w Writer) {
		w.If(fmt.Sprintf("%s, %s := %s[%s]; %s", value, exists, r.EncodeMap(), key, exists), true, false)
	}
}

// ValidateConstants returns a BlockWriter which will add a compile-time check for constant values being changed or
// removed since the last time the code was generated.
//
// This works by:
//   - Uses a 1 element array, and attempting to access element (Constant-Value) for each constant.
//   - If the constant's value changes, then (Constant-Value)!=0 and causes the compiler to issue "invalid array index"
//   - If a constant is deleted then the compiler fails with the value being unknown.
//   - A new value is not detected
//   - func _() {} is not callable by anything, but it is still compiled, which is how this trick works
//   - Concept taken from the stringer generator
func (r *reference) ValidateConstants() {
	r.writer().
		addFunc(FixedName("_"), func(n Name, w Writer) {
			w.Func(n.String(), nil, "", func(w Writer) {
				w.
					Comment("Verify the contant values have not changed.").
					Comment("If the compiler issues an \"invalid array index\" then you need to rerun the %q command to regenerate this code.", ToolName()).
					Append("var x [1]struct{}")
				for _, c := range r.constants {
					// Exclude any of our generated constants
					if !c.IsGenerated() {
						// This works by the Constant by name minus the actual value, if not 0 then it will fail to compile
						w.Appendf("_ = x[%s-%s]", c.OriginalName(), c.String())
					}
				}
			})
		})
}
