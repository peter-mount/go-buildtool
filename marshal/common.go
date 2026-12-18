package marshal

import (
	"fmt"
	"github.com/peter-mount/go-buildtool/util"
	"github.com/spf13/cobra"
	"strings"
)

func marshal(cmd *cobra.Command, patterns []string) error {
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

const (
	jsonPackage          = "encoding/json"
	reflectPackage       = "reflect"
	stringsPackage       = "strings"
	xmlPackage           = "encoding/xml"
	yamlPackage          = "gopkg.in/yaml.v3"
	byteReturn           = "[]byte"
	byteErrorReturn      = "([]byte, error)"
	errorReturn          = "error"
	interfaceErrorReturn = "(interface{}, error)"
)

var (
	byteArgs = []string{"b []byte"}
)

func generate(pkg *util.Package, typeName string, constants []util.Constant) error {

	// If neither are set, then imply we want both
	if !util.Marshal && !util.Unmarshal {
		util.Marshal = true
		util.Unmarshal = true
	}

	typePtr := "*" + typeName
	typeDef := "(a " + typePtr + ") "
	typeArgs := []string{"s " + typePtr}
	typeRet := "(" + typeName + ", bool)"

	// Lookup function
	decodeMap := util.VarName(typeName, "decode_m")
	decodeFunc := util.VarName(typeName, "decode_f")
	encodeMap := util.VarName(typeName, "encode_m")
	encodeFunc := util.VarName(typeName, "encode_f")

	util.NewWriter(pkg, typeName).
		Validate(constants).
		Var(func(w util.Writer) {
			if util.Unmarshal {
				w.Block(
					fmt.Sprintf("%s = map[string]%s", decodeMap, typeName),
					"{", "}",
					func(w util.Writer) {
						for _, c := range constants {
							if c.IsPublic() || util.ShowPrivate {
								w.Appendf("%q:%d,", c.Name, c.Value)
							}
						}
					})
			}

			if util.Marshal {
				w.Block(
					fmt.Sprintf("%s = map[%s]string", encodeMap, typeName),
					"{", "}",
					func(w util.Writer) {
						for _, c := range constants {
							if c.IsPublic() || util.ShowPrivate {
								w.Appendf("%d:%q,", c.Value, c.Name)
							}
						}
					})
			}
		}).
		// Encode the type
		FuncWhen(util.Marshal, encodeFunc, typeArgs, byteReturn, func(w util.Writer) {
			w.
				If("s!=nil", func(w util.Writer) {
					if util.BitMap {
						w.
							Append("var a []string").
							Block("for f := range s.AllSet()", "{", "}", func(w util.Writer) {
								w.If("v, e := "+encodeMap+"[f]; e", func(w util.Writer) {
									w.Appendf("a = append(a, v)")
								}, nil)
							}).
							If("len(a)>0", func(w util.Writer) {
								w.
									Import("", stringsPackage).
									Append("return []byte(strings.Join(a,\",\"))")
							}, nil)
					} else {
						w.If("v, e := "+encodeMap+"[*s]; e", func(w util.Writer) {
							w.Append("return []byte(v)")
						}, nil)
					}
				}, nil)
			w.Append("return nil")
		}).
		// Decode the type
		FuncWhen(util.Unmarshal, decodeFunc, byteArgs, typeRet, func(w util.Writer) {
			w.
				If("len(b) > 0", func(w util.Writer) {
					if util.BitMap {
						w.
							Import("", stringsPackage).
							Appendf("var a %s", typeName).
							Appendf("found := false").
							Block("for _, s := range strings.Split(string(b),\",\")", "{", "}", func(w util.Writer) {
								w.If("v, e := "+decodeMap+"[s]; e", func(w util.Writer) {
									w.
										Append("a |= v").
										Append("found = true")
								}, nil)
							}).
							Append("return a, found")
					} else {
						w.If("v, e := "+decodeMap+"[string(b)]; e", func(w util.Writer) {
							w.Append("return v, true")
						}, nil)
					}
				}, nil)
			w.Appendf("return %s, false", util.DefaultConstant(constants))
		}).
		//
		// Marshal methods
		//
		FuncWhen(util.Json && util.Marshal, typeDef+"MarshalJSON", nil, byteErrorReturn, func(w util.Writer) {
			if util.BitMap {
				w.
					Import("", jsonPackage).
					Append("var s []string").
					Block("for f := range a.AllSet()", "{", "}", func(w util.Writer) {
						w.If("v, e := "+encodeMap+"[f]; e", func(w util.Writer) {
							w.Appendf("s = append(s, v)")
						}, nil)
					}).
					Block("switch len(s)", "{", "}", func(w util.Writer) {
						w.
							Append("case 0: return []byte(\"null\"), nil").
							Append("case 1: return json.Marshal(&s[0])").
							Append("default: return json.Marshal(s)")
					})
			} else {
				w.If("v, e := "+encodeMap+"[*s]; e", func(w util.Writer) {
					w.Append("return []byte(v)")
				}, nil)
			}
		}).
		FuncWhen(util.Text && util.Marshal, typeDef+"MarshalText", nil, byteErrorReturn, func(w util.Writer) {
			w.
				Appendf("return %s(a), nil", encodeFunc)
		}).
		FuncWhen(util.Yaml && util.Marshal, "(a "+typeName+") MarshalYAML", nil, interfaceErrorReturn, func(w util.Writer) {
			if util.BitMap {
				w.
					Import("", yamlPackage).
					Append("var s []string").
					Block("for f := range a.AllSet()", "{", "}", func(w util.Writer) {
						w.If("v, e := "+encodeMap+"[f]; e", func(w util.Writer) {
							w.Appendf("s = append(s, v)")
						}, nil)
					}).
					Block("switch len(s)", "{", "}", func(w util.Writer) {
						w.
							Append("case 0: return nil, nil").
							Append("case 1: return s[0], nil").
							Append("default: return s, nil")
					})
			} else {
				w.If("v, e := "+encodeMap+"[*s]; e", func(w util.Writer) {
					w.Append("return []byte(v)")
				}, nil)
			}
		}).
		//
		// Unmarshal methods
		//
		FuncWhen(util.Json && util.Unmarshal, typeDef+"UnmarshalJSON", byteArgs, errorReturn, func(w util.Writer) {
			w.
				Append("if string(b) == \"null\" { return nil }").
				Append("var val interface{}").
				Append("if err := json.Unmarshal(b, &val); err != nil { return err }").
				Block("switch v := val.(type)", "{", "}", func(w util.Writer) {
					w.
						Block("case string:", "", "", func(w util.Writer) {
							w.If("f, e := "+decodeMap+"[v]; e", func(w util.Writer) {
								w.Appendf("*a = f")
							}, nil)
						}).
						BlockWhen(util.BitMap, "case []interface{}:", "", "", func(w util.Writer) {
							w.
								Block("for _, elem := range v", "{", "}", func(w util.Writer) {
									w.
										Block("switch s := elem.(type)", "{", "}", func(w util.Writer) {
											w.
												Block("case string:", "", "", func(w util.Writer) {
													w.If("f, e := "+decodeMap+"[s]; e", func(w util.Writer) {
														w.Appendf("*a |= f")
													}, nil)
												}).
												Block("case float64:", "", "", func(w util.Writer) {
													w.Appendf("*a |= %s(s)", typeName)
												}).
												Block("default:", "", "", func(w util.Writer) {
													w.Append(`return fmt.Errorf("unexpected JSON type: %T",v)`)
												})
										})
								})
						}).
						Block("case float64:", "", "", func(w util.Writer) {
							w.Appendf("*a = %s(v)", typeName)
						}).
						Import("", "fmt").
						Block("default:", "", "", func(w util.Writer) {
							w.Append(`return fmt.Errorf("unexpected JSON type: %T",v)`)
						})
				}).
				Append("return nil")
			if util.BitMap {
			} else {
				w.
					Import("", jsonPackage).
					Append("var s string").
					If("err := json.Unmarshal(b, &s); err!= nil", func(w util.Writer) {
						w.Append("return err")
					}, nil).
					If("v, ok := "+decodeFunc+"([]byte(s)); ok", func(w util.Writer) {
						w.Append("*a = v")
					}, nil).
					Append("return nil")
			}
		}).
		FuncWhen(util.Text && util.Unmarshal, typeDef+"UnmarshalText", byteArgs, errorReturn, func(w util.Writer) {
			w.
				If("v, ok := "+decodeFunc+"(b); ok", func(w util.Writer) {
					w.Append("*a = v")
				}, nil).
				Append("return nil")
		}).
		FuncWhen(util.Yaml && util.Unmarshal, typeDef+"UnmarshalYAML", []string{"node *yaml.Node"}, errorReturn, func(w util.Writer) {
			w.
				Import("", yamlPackage).
				If("v, ok := "+decodeFunc+"([]byte(node.Value)); ok", func(w util.Writer) {
					w.Append("*a = v")
				}, nil).
				Append("return nil")
		})

	return nil
}
