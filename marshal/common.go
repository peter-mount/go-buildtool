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

	typeDef := "(a *" + typeName + ") "

	decodeMap := util.VarName(typeName, "d_m")
	encodeMap := util.VarName(typeName, "e_m")

	// private method name, if Yaml && BitMap
	yamlUnmarshal := util.MethodName("yaml_um")

	w := util.NewWriter(pkg, typeName)
	imports := w.Imports()

	w.
		Validate(constants).
		Var(func(w util.Writer) {
			if util.Unmarshal {
				w.Block(
					fmt.Sprintf("%s = map[string]%s", decodeMap, typeName),
					"{", "}",
					func(w util.Writer) {
						for _, c := range constants {
							if c.IsPublic() || util.ShowPrivate {
								w.Appendf("%q: %d,", c.Name, c.Value)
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
								w.Appendf("%d: %q,", c.Value, c.Name)
							}
						}
					})
			}
		}).
		//
		// Marshal methods
		//
		FuncWhen(util.Json && util.Marshal, typeDef+"MarshalJSON", nil, byteErrorReturn, func(w util.Writer) {
			if util.BitMap {
				w.
					Append("var s []string").
					Block("for f := range a.AllSet()", "{", "}", func(w util.Writer) {
						w.If("v, e := "+encodeMap+"[f]; e", func(w util.Writer) {
							w.Appendf("s = append(s, v)")
						}, nil)
					}).
					Switch("len(s)", func(w util.Writer) {
						w.
							Case("0", func(w util.Writer) {
								w.Append("return []byte(\"null\"), nil")
							}).
							Case("1", func(w util.Writer) {
								w.Appendf("return %s.Marshal(&s[0])", imports.Get(jsonPackage))
							}).
							Default(func(w util.Writer) {
								w.Appendf("return %s.Marshal(s)", imports.Get(jsonPackage))
							})
					})
			} else {
				w.
					If("v, e := "+encodeMap+"[*a]; e", func(w util.Writer) {
						w.Appendf("return %s.Marshal(v)", imports.Get(jsonPackage))
					}, nil).
					Appendf("return %s.Marshal(nil)", imports.Get(jsonPackage))
			}
		}).
		FuncWhen(util.Text && util.Marshal, typeDef+"MarshalText", nil, byteErrorReturn, func(w util.Writer) {
			w.
				If("a != nil", func(w util.Writer) {
					if util.BitMap {
						w.
							Append("var s []string").
							Block("for f := range a.AllSet()", "{", "}", func(w util.Writer) {
								w.If("v, e := "+encodeMap+"[f]; e", func(w util.Writer) {
									w.Appendf("s = append(s, v)")
								}, nil)
							}).
							If("len(s) > 0", func(w util.Writer) {
								w.Appendf("return []byte(%s.Join(s,\",\")), nil", imports.Get(stringsPackage))
							}, nil)
					} else {
						w.If("v, e := "+encodeMap+"[*a]; e", func(w util.Writer) {
							w.Append("return []byte(v), nil")
						}, nil)
					}
				}, nil)
			w.Append("return []byte{}, nil")
		}).
		FuncWhen(util.Yaml && util.Marshal, "(a "+typeName+") MarshalYAML", nil, interfaceErrorReturn, func(w util.Writer) {
			if util.BitMap {
				w.
					Append("var s []string").
					Block("for f := range a.AllSet()", "{", "}", func(w util.Writer) {
						w.If("v, e := "+encodeMap+"[f]; e", func(w util.Writer) {
							w.Appendf("s = append(s, v)")
						}, nil)
					}).
					Switch("len(s)", func(w util.Writer) {
						w.
							Case("0", func(w util.Writer) {
								w.Append("return nil, nil")
							}).
							Case("1", func(w util.Writer) {
								w.Append("return s[0], nil")
							}).
							Default(func(w util.Writer) {
								w.Append("return s, nil")
							})
					})
			} else {
				w.If("v, e := "+encodeMap+"[a]; e", func(w util.Writer) {
					w.Append("return v, nil")
				}, nil)
			}
			w.Append("return \"\", nil")
		}).
		FuncWhen(
			util.XmlElement && util.Marshal,
			"(a "+typeName+") MarshalXML", []string{
				fmt.Sprintf("enc *%s.Encoder", imports.Get(xmlPackage)),
				fmt.Sprintf("start %s.StartElement", imports.Get(xmlPackage)),
			},
			errorReturn,
			func(w util.Writer) {
				if util.BitMap {
					w.Block("for f := range a.AllSet()", "{", "}", func(w util.Writer) {
						w.If("v, e := "+encodeMap+"[f]; e", func(w util.Writer) {
							w.If("err := enc.EncodeElement(v, start); err != nil", func(w util.Writer) {
								w.Append("return err")
							}, nil)
						}, nil)
					})
				} else {
					w.If("v, e := "+encodeMap+"[a]; e", func(w util.Writer) {
						w.Append("return enc.EncodeElement(v, start)")
					}, nil)
				}
				w.Append("return enc.Encode(nil)")
			}).
		//
		// Unmarshal methods
		//
		FuncWhen(util.Json && util.Unmarshal, typeDef+"UnmarshalJSON", byteArgs, errorReturn, func(w util.Writer) {
			w.
				If(
					"string(b) == \"null\"",
					func(w util.Writer) {
						w.Append("return nil")
					},
					nil).
				Append("var val interface{}").
				If(
					fmt.Sprintf("err := %s.Unmarshal(b, &val); err != nil", imports.Get(jsonPackage)),
					func(w util.Writer) {
						w.Append("return err")
					},
					nil).
				Switch("v := val.(type)", func(w util.Writer) {
					w.
						Case("string", func(w util.Writer) {
							w.If("f, e := "+decodeMap+"[v]; e", func(w util.Writer) {
								w.Appendf("*a = f")
							}, nil)
						}).
						CaseWhen(util.BitMap, "[]interface{}", func(w util.Writer) {
							w.Block("for _, elem := range v", "{", "}", func(w util.Writer) {
								w.Switch("s := elem.(type)", func(w util.Writer) {
									w.
										Case("string", func(w util.Writer) {
											w.If("f, e := "+decodeMap+"[s]; e", func(w util.Writer) {
												w.Appendf("*a |= f")
											}, nil)
										}).
										Case("float64", func(w util.Writer) {
											w.Appendf("*a |= %s(s)", typeName)
										}).
										Default(func(w util.Writer) {
											w.Append(`return fmt.Errorf("unexpected JSON type: %T",v)`)
										})
								})
							})
						}).
						Case("float64", func(w util.Writer) {
							w.Appendf("*a = %s(v)", typeName)
						}).
						Default(func(w util.Writer) {
							w.Appendf(`return %s.Errorf("unexpected JSON type: %%T",v)`, imports.Get("fmt"))
						})
				}).
				Append("return nil")
		}).
		FuncWhen(util.Text && util.Unmarshal, typeDef+"UnmarshalText", byteArgs, errorReturn, func(w util.Writer) {
			if util.BitMap {
				w.
					Block(
						fmt.Sprintf("for _, s := range %s.Split(string(b),\"|\")", imports.Get("strings")),
						"{", "}", func(w util.Writer) {
							w.If("f, e := "+decodeMap+"[s]; e", func(w util.Writer) {
								w.Appendf("*a |= f")
							}, nil)
						})
			} else {
				w.If("f, e := "+decodeMap+"[string(b)]; e", func(w util.Writer) {
					w.Appendf("*a = f")
				}, nil)
			}
			w.Append("return nil")
		}).
		FuncWhen(
			util.XmlElement && util.Unmarshal,
			typeDef+"UnmarshalXML",
			[]string{
				fmt.Sprintf("d *%s.Decoder", imports.Get(xmlPackage)),
				fmt.Sprintf("start %s.StartElement", imports.Get(xmlPackage)),
			},
			errorReturn,
			func(w util.Writer) {
				w.
					Append("var s string").
					If("err := d.DecodeElement(&s, &start); err != nil",
						func(w util.Writer) {
							w.Append("return err")
						}, nil).
					RemoveLastBlank().
					If("f, e := "+decodeMap+"[s]; e", func(w util.Writer) {
						if util.BitMap {
							w.Appendf("*a |= f")
						} else {
							w.Appendf("*a = f")
						}
					}, nil).
					RemoveLastBlank().
					Append("return nil")
			}).
		// YAML in normal mode just looks up the value.
		// When in BitMap mode, this clears the value then calls the helper on this node.
		FuncWhen(
			util.Yaml && util.Unmarshal,
			typeDef+"UnmarshalYAML",
			[]string{fmt.Sprintf("n *%s.Node", imports.Get(yamlPackage))},
			errorReturn,
			func(w util.Writer) {
				if util.BitMap {
					w.
						Appendf("*a = %s(0)", typeName).
						Appendf("return a.%s(n)", yamlUnmarshal)
				} else {
					w.
						If(fmt.Sprintf("n.Kind == %s.ScalarNode", imports.Get(yamlPackage)),
							func(w util.Writer) {
								w.If("f, e := "+decodeMap+"[n.Value]; e", func(w util.Writer) {
									w.Append("*a = f")
								}, nil)
							}, nil).
						RemoveLastBlank().
						Append("return nil")
				}
			}).
		// YAML helper for BitMode only
		// if a scalar and a valid value then or the value to the result.
		// if a sequence then recurse into each child so we collect every possible result
		FuncWhen(
			util.Yaml && util.Unmarshal && util.BitMap,
			typeDef+yamlUnmarshal,
			[]string{fmt.Sprintf("n *%s.Node", imports.Get(yamlPackage))},
			errorReturn,
			func(w util.Writer) {
				w.
					Appendf("if k := n.Kind; k == %s.ScalarNode {", imports.Get(yamlPackage)).
					Indent(func(w util.Writer) {
						w.If("f, e := "+decodeMap+"[n.Value]; e", func(w util.Writer) {
							w.Appendf("*a |= f")
						}, nil)
					}).
					RemoveLastBlank().
					Appendf("} else if k == %s.SequenceNode {", imports.Get(yamlPackage)).
					Indent(func(w util.Writer) {
						w.Block("for _, c := range n.Content", "{", "}", func(w util.Writer) {
							w.If(
								fmt.Sprintf("err := a.%s(c); err != nil", yamlUnmarshal),
								func(w util.Writer) {
									w.Appendf("return err")
								}, nil)
						})
					}).
					RemoveLastBlank().
					Append("}"). // close if block
					BlankLine().
					Append("return nil")
			})

	return nil
}
