package marshal

import (
	"fmt"
	"github.com/peter-mount/go-buildtool/util"
)

const (
	errorsPackage        = "errors"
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

	typeDef := "(a *" + typeName + ") "

	decodeMap := util.NewVariable()
	encodeMap := util.NewVariable()

	// common unmarshal method of a string to type
	textUnmarshal := util.NewMethod()

	// variable when in bitmap mode for the "|" when
	//separator := util.NewVariable()

	// private method name, if Yaml && BitMap
	yamlUnmarshal := util.NewMethod()

	// error for unsupported xml modes
	xmlElementUnsupportedError := util.NewVariable()
	xmlAttributeUnsupportedError := util.NewVariable()

	// we need to implement XML methods for any of these three states
	useXml := util.Xml || util.XmlElement || util.XmlAttr

	w := util.GetWriter(pkg)
	imports := w.Imports()

	w.
		Validate(constants).
		Var(decodeMap,
			func(w util.Writer) {
				w.KeyValueSet(
					fmt.Sprintf("%s = map[string]%s", decodeMap, typeName),
					"%q", "%d",
					func(kv util.KeyValues) {
						for _, c := range constants {
							if c.IsPublic() || util.ShowPrivate {
								kv.Add(c.Name, c.Value)
							}
						}
					})
			}).
		Var(encodeMap,
			func(w util.Writer) {
				w.KeyValueSet(
					fmt.Sprintf("%s = map[%s]string", encodeMap, typeName),
					"%d", "%q",
					func(kv util.KeyValues) {
						for _, c := range constants {
							if c.IsPublic() || util.ShowPrivate {
								kv.Add(c.Value, c.Name)
							}
						}
					})
			}).
		Var(xmlElementUnsupportedError,
			func(w util.Writer) {
				w.Appendf("%s= %s.New(\"elements not supported for %s\")",
					xmlElementUnsupportedError,
					imports.Get(errorsPackage), typeName)

			}).
		Var(xmlAttributeUnsupportedError,
			func(w util.Writer) {
				w.Appendf("%s= %s.New(\"xml attributes not supported for %s\")",
					xmlAttributeUnsupportedError,
					imports.Get(errorsPackage), typeName)

			}).
		//
		// Marshal methods
		//
		// JSON
		//
		FuncWhen(
			util.Json && util.Marshal,
			typeDef+"MarshalJSON",
			nil,
			byteErrorReturn,
			func(w util.Writer) {
				if util.BitMap {
					w.
						Append("var s []string").
						Block("for f := range a.AllSet()", "{", "}", func(w util.Writer) {
							w.If("v, e := "+encodeMap.String()+"[f]; e", func(w util.Writer) {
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
						If("v, e := "+encodeMap.String()+"[*a]; e", func(w util.Writer) {
							w.Appendf("return %s.Marshal(v)", imports.Get(jsonPackage))
						}, nil).
						Appendf("return %s.Marshal(nil)", imports.Get(jsonPackage))
				}
			}).
		//
		// Generic Text
		//
		FuncWhen(
			util.Text && util.Marshal,
			typeDef+"MarshalText",
			nil,
			byteErrorReturn,
			func(w util.Writer) {
				w.
					If("a != nil", func(w util.Writer) {
						if util.BitMap {
							w.
								Append("var s []string").
								Block("for f := range a.AllSet()", "{", "}", func(w util.Writer) {
									w.If("v, e := "+encodeMap.String()+"[f]; e", func(w util.Writer) {
										w.Appendf("s = append(s, v)")
									}, nil)
								}).
								If("len(s) > 0", func(w util.Writer) {
									w.Appendf("return []byte(%s.Join(s, \",\")), nil", imports.Get(stringsPackage))
								}, nil)
						} else {
							w.If("v, e := "+encodeMap.String()+"[*a]; e", func(w util.Writer) {
								w.Append("return []byte(v), nil")
							}, nil)
						}
					}, nil)
				w.Append("return []byte{}, nil")
			}).
		//
		// YAML
		//
		FuncWhen(
			util.Yaml && util.Marshal,
			"(a "+typeName+") MarshalYAML",
			nil,
			interfaceErrorReturn,
			func(w util.Writer) {
				if util.BitMap {
					w.
						Append("var s []string").
						Block("for f := range a.AllSet()", "{", "}", func(w util.Writer) {
							w.If("v, e := "+encodeMap.String()+"[f]; e", func(w util.Writer) {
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
					w.If("v, e := "+encodeMap.String()+"[a]; e", func(w util.Writer) {
						w.Append("return v, nil")
					}, nil)
				}
				w.Append("return \"\", nil")
			}).
		//
		// XML
		//
		FuncWhen(
			useXml && util.Marshal,
			"(a "+typeName+") MarshalXML",
			[]string{
				fmt.Sprintf("enc *%s.Encoder", imports.Get(xmlPackage)),
				fmt.Sprintf("start %s.StartElement", imports.Get(xmlPackage)),
			},
			errorReturn,
			func(w util.Writer) {
				switch {
				// neither --xml nor --xml-element defined so prevent the type marshalling as an element
				case !util.XmlElement:
					w.Appendf("return %s", xmlElementUnsupportedError)

				// --bitmap will marshal as zero or more elements, one for each bit set
				case util.BitMap:
					w.
						Block("for f := range a.AllSet()", "{", "}", func(w util.Writer) {
							w.If("v,e := "+encodeMap.String()+"[f]; e", func(w util.Writer) {
								w.If("err := enc.EncodeElement(v, start); err != nil", func(w util.Writer) {
									w.Append("return err")
								}, nil)
							}, nil)
						}).
						Append("return enc.Encode(nil)")

				// Element if a valid value, or none if not valid
				default:
					w.
						If("v, e := "+encodeMap.String()+"[a]; e", func(w util.Writer) {
							w.Append("return enc.EncodeElement(v, start)")
						}, nil).
						Append("return enc.Encode(nil)")
				}
			}).
		//
		// Unmarshal methods
		//
		// Common method to unmarshal a string to type where the string contains multiple constants separated by
		// a separator.
		GenFunc(textUnmarshal, func(w util.Writer) {
			w.Func(
				typeDef+textUnmarshal.String(),
				[]string{"b string"},
				errorReturn,
				func(w util.Writer) {
					if util.BitMap {
						w.
							Block(
								fmt.Sprintf("for _, s := range %s.Split(b,\"|\")", imports.Get("strings")),
								"{", "}", func(w util.Writer) {
									w.If("f, e := "+decodeMap.String()+"[s]; e", func(w util.Writer) {
										w.Appendf("*a |= f")
									}, nil)
								})
					} else {
						w.If("f, e := "+decodeMap.String()+"[b]; e", func(w util.Writer) {
							w.Appendf("*a = f")
						}, nil)
					}
					w.
						RemoveLastBlank().
						Append("return nil")
				})
		}).
		//
		// JSON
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
							w.If("f, e := "+decodeMap.String()+"[v]; e", func(w util.Writer) {
								w.Appendf("*a = f")
							}, nil)
						}).
						CaseWhen(util.BitMap, "[]interface{}", func(w util.Writer) {
							w.Block("for _, elem := range v", "{", "}", func(w util.Writer) {
								w.Switch("s := elem.(type)", func(w util.Writer) {
									w.
										Case("string", func(w util.Writer) {
											w.If("f, e := "+decodeMap.String()+"[s]; e", func(w util.Writer) {
												w.Appendf("*a |= f")
											}, nil)
										}).
										Case("float64", func(w util.Writer) {
											w.Appendf("*a |= %s(s)", typeName)
										}).
										Default(func(w util.Writer) {
											w.Append(`return fmt.Errorf("unexpected JSON type: %T", v)`)
										})
								})
							})
						}).
						Case("float64", func(w util.Writer) {
							w.Appendf("*a = %s(v)", typeName)
						}).
						Default(func(w util.Writer) {
							w.Appendf(`return %s.Errorf("unexpected JSON type: %%T", v)`, imports.Get("fmt"))
						})
				}).
				Append("return nil")
		}).
		//
		// Generic Text
		//
		FuncWhen(util.Text && util.Unmarshal, typeDef+"UnmarshalText", byteArgs, errorReturn, func(w util.Writer) {
			w.Appendf("return a.%s(string(b))", textUnmarshal)
		}).
		//
		// XML elements
		//
		FuncWhen(
			useXml && util.Unmarshal,
			typeDef+"UnmarshalXML",
			[]string{
				fmt.Sprintf("d *%s.Decoder", imports.Get(xmlPackage)),
				fmt.Sprintf("start %s.StartElement", imports.Get(xmlPackage)),
			},
			errorReturn,
			func(w util.Writer) {
				if !util.XmlElement {
					// neither --xml nor --xml-element defined so prevent the type marshalling as an element
					w.Appendf("return %s", xmlElementUnsupportedError)
				} else {
					// This handles util.BitMap and standard options
					w.
						Append("var s string").
						If("err := d.DecodeElement(&s, &start); err != nil",
							func(w util.Writer) {
								w.Append("return err")
							}, nil).
						RemoveLastBlank().
						If("f, e := "+decodeMap.String()+"[s]; e", func(w util.Writer) {
							// --bitmap simply or's the result, otherwise set the result
							if util.BitMap {
								w.Appendf("*a |= f")
							} else {
								w.Appendf("*a = f")
							}
						}, nil).
						RemoveLastBlank().
						Append("return nil")
				}
			}).
		//
		// XML attributes
		//
		FuncWhen(
			useXml && util.Unmarshal,
			typeDef+"UnmarshalXMLAttr",
			[]string{
				fmt.Sprintf("attr %s.Attr", imports.Get(xmlPackage)),
			},
			errorReturn,
			func(w util.Writer) {
				if !util.XmlAttr {
					// neither --xml nor --xml-attr defined so prevent the type marshalling as an attribute
					w.Appendf("return %s", xmlAttributeUnsupportedError)
				} else {
					w.Appendf("return a.%s(attr.Value)", textUnmarshal)
				}
			}).
		//
		// YAML
		//
		FuncWhen(
			util.Yaml && util.Unmarshal,
			typeDef+"UnmarshalYAML",
			[]string{fmt.Sprintf("n *%s.Node", imports.Get(yamlPackage))},
			errorReturn,
			func(w util.Writer) {
				if util.BitMap {
					// When in BitMap mode, this clears the value then calls the helper on this node.
					w.
						Appendf("*a = %s(0)", typeName).
						Appendf("return a.%s(n)", yamlUnmarshal)
				} else {
					// YAML in normal mode just looks up the value.
					w.
						If(fmt.Sprintf("n.Kind == %s.ScalarNode", imports.Get(yamlPackage)),
							func(w util.Writer) {
								w.If("f, e := "+decodeMap.String()+"[n.Value]; e", func(w util.Writer) {
									w.Append("*a = f")
								}, nil)
							}, nil).
						RemoveLastBlank().
						Append("return nil")
				}
			}).
		// YAML helper for BitMode only
		// if a scalar and a valid value then or the value to the result.
		// if a sequence then recurse into each child, so we collect every possible result
		GenFunc(yamlUnmarshal, func(w util.Writer) {
			w.Func(
				typeDef+yamlUnmarshal.String(),
				[]string{fmt.Sprintf("n *%s.Node", imports.Get(yamlPackage))},
				errorReturn,
				func(w util.Writer) {
					w.
						Appendf("if k := n.Kind; k == %s.ScalarNode {", imports.Get(yamlPackage)).
						Indent(func(w util.Writer) {
							w.If("f, e := "+decodeMap.String()+"[n.Value]; e", func(w util.Writer) {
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
						Append("return nil")
				})
		})

	return nil
}
