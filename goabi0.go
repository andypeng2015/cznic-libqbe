package libqbe // import "modernc.org/libqbe"

import (
	"bytes"
	"fmt"
	"runtime/debug"

	"modernc.org/goabi0"
	"modernc.org/libqbe/internal/parser"
)

var (
	_ goabi0.Param = (*param)(nil)
	_ goabi0.Slot  = (*slot)(nil)
	_ goabi0.Type  = (*typ)(nil)
)

type param struct {
	*typ
	name string
}

func (p *param) Name() string {
	return p.name
}

type slot struct {
	*param
	offset int64
}

func (s *slot) Offset() int64 {
	return s.offset
}

type typ struct {
	alignof int64
	elem    *typ
	fields  []goabi0.Slot
	len     int64
	sizeof  int64
}

func (t *typ) Alignof() int64 {
	return t.alignof
}

func (t *typ) Elem() goabi0.Type {
	return t.elem
}

func (t *typ) Fields() []goabi0.Slot {
	return t.fields
}

func (t *typ) Len() int64 {
	return t.len
}

func (t *typ) Sizeof() int64 {
	return t.sizeof
}

// amd64GoABI0 converts the QBE ssa produced by [qbecc] in 'qbe' to a form usable
// with the 'amd64_gobi0' target.
//
// [qbecc]: https://pkg.go.dev/modernc.org/qbecc
func amd64GoABI0(wordSize int64, name string, qbe []byte) (abi0 []byte, err error) {
	ast, err := parser.Parse(qbe, name, false)
	if err != nil {
		return nil, err
	}

	return newCnv(ast, wordSize).cnv()
}

type cnv struct {
	args      int64 // from goabi0.StackLayout
	ast       *parser.CST
	buf       *bytes.Buffer
	fnIn      []goabi0.Param // from goabi0.StackLayout
	fnOut     []goabi0.Param // from goabi0.StackLayout
	frame     int64          // from goabi0.StackLayout
	paramMain []goabi0.Param
	paramTLS  *param
	paramVa   *param
	stackIn   []goabi0.Slot
	stackOut  []goabi0.Slot
	typeL     *typ
	typePtr   *typ
	typeW     *typ
	wordSize  int64
}

func newCnv(ast *parser.CST, wordSize int64) (r *cnv) {
	typePtr := &typ{alignof: wordSize, sizeof: wordSize, len: -1}
	typeW := &typ{alignof: 4, sizeof: 4, len: -1}
	paramArgc := &param{typ: typeW, name: "argc"}
	paramArgv := &param{typ: typePtr, name: "argv"}
	paramTLS := &param{typ: typePtr, name: "tls"}
	defer func() {
		trc("r.paramMain=%v.%v", r.paramMain, len(r.paramMain))
	}()
	return &cnv{
		ast:       ast,
		buf:       bytes.NewBuffer(nil),
		paramMain: []goabi0.Param{paramTLS, paramArgc, paramArgv},
		paramTLS:  paramTLS,
		paramVa:   &param{typ: typePtr, name: "va_list"},
		typeL:     &typ{alignof: wordSize, sizeof: 8, len: -1},
		typePtr:   typePtr,
		typeW:     typeW,
		wordSize:  wordSize,
	}
}

func (c *cnv) w(s string, args ...any) {
	fmt.Fprintf(c.buf, s, args...)
}

func (c *cnv) cnv() (abi0 []byte, err error) {
	defer func() {
		if e := recover(); e != nil {
			trc("%v\n%s", e, debug.Stack())
			if err == nil {
				err = fmt.Errorf("%v", e)
			}
		}
	}()

	for _, v := range c.ast.Defs {
		c.defCollectTypes(v)
	}
	for _, v := range c.ast.Defs {
		c.def1(v)
	}
	for _, v := range c.ast.Defs {
		c.def2(v)
	}
	return c.buf.Bytes(), nil
}

func (c *cnv) defCollectTypes(n parser.Node) {
	switch x := n.(type) {
	case
		*parser.DataDefNode,
		*parser.FuncDefNode:

		// ok
	default:
		panic(todo("%v: %T (%v:)", n.Position(), x, origin(1)))
	}
}

func (c *cnv) def1(n parser.Node) {
	switch x := n.(type) {
	case *parser.FuncDefNode:
		c.funcDef1(x)
	case *parser.DataDefNode:
		// ok
	default:
		panic(todo("%v: %T (%v:)", n.Position(), x, origin(1)))
	}
}

func (c *cnv) funcDef1(n *parser.FuncDefNode) {
	trc("c.paramMain=%v.%v", c.paramMain, len(c.paramMain))
	c.fnIn = c.fnIn[:0]
	c.fnOut = c.fnOut[:0]
	trc("c.fnIn=%v.%v c.fnOut=%v.%v", c.fnIn, len(c.fnIn), c.fnOut, len(c.fnOut))
	if n.ABIType.IsValid() {
		c.fnOut = append(c.fnOut, &param{typ: c.typeof(n.ABIType)})
	}
	trc("c.fnIn=%v.%v c.fnOut=%v.%v", c.fnIn, len(c.fnIn), c.fnOut, len(c.fnOut))
	switch nm := string(n.Global.Src()); {
	case n.Export.IsValid() && nm == "$main":
		c.fnIn = append(c.fnIn, c.paramMain...) // tls, argc, argv, ret
		trc("c.fnIn=%v.%v c.fnOut=%v.%v", c.fnIn, len(c.fnIn), c.fnOut, len(c.fnOut))
	default:
		c.fnIn = append(c.fnIn, c.paramTLS)
		trc("c.fnIn=%v.%v c.fnOut=%v.%v", c.fnIn, len(c.fnIn), c.fnOut, len(c.fnOut))
		for _, v := range n.Params {
			switch x := v.(type) {
			case *parser.RegularParamNode:
				c.fnIn = append(c.fnIn, &param{typ: c.typeof(x.Type), name: string(x.Local.Src())})
			case *parser.EnvParamNode:
				panic(todo(""))
			case *parser.VariadicMarkerNode:
				c.fnIn = append(c.fnIn, c.paramVa)
			default:
				panic(todo("%T", x))
			}
		}
	}
	trc("c.fnIn=%v.%v c.fnOut=%v.%v", c.fnIn, len(c.fnIn), c.fnOut, len(c.fnOut))
	c.frame, c.args, c.stackIn, c.stackOut = goabi0.StackLayout(c.wordSize, c.fnIn, c.fnOut)
	trc("c.frame=%v c.args=%v c.stackIn=%v c.stackOut=%v", c.frame, c.args, c.stackIn, c.stackOut)
	// panic(todo(""))
	// for _, v := range n.Blocks {
	// 	c.block1(v)
	// }
}

func (c *cnv) typeof(t any) *typ {
	switch x := t.(type) {
	case parser.Tok:
		switch x.Ch {
		case parser.W:
			return c.typeW
		case parser.L:
			return c.typeL
		default:
			panic(todo("%q", x.Src()))
		}
	default:
		panic(todo("%T", x))
	}
}

func (c *cnv) def2(n parser.Node) {
	switch x := n.(type) {
	case *parser.FuncDefNode:
		c.funcDef2(x)
	case *parser.DataDefNode:
		// panic(todo(""))
		// data := bytes.NewBuffer(nil)
		// for _, v := range x.Items {
		// 	switch y := v.(type) {
		// 	case parser.DataItemsNode:
		// 		for _, v := range y.Items {
		// 			switch z := v.(type) {
		// 			case *parser.DataItemStringNode:
		// 				switch z.Type.Ch {
		// 				case parser.B:
		// 					val := z.Val.Src()
		// 					s, err := strconv.Unquote(string(val))
		// 					if err != nil {
		// 						panic(todo("%v: `%s`: %v (%v:)", z.Position(), val, err, origin(1)))
		// 					}

		// 					data.WriteString(s)
		// 				default:
		// 					panic(todo("%v: %#+U (%v:)", z.Position(), z.Type.Ch, origin(1)))
		// 				}
		// 			default:
		// 				panic(todo("%v: %T (%v:)", z.Position(), z, origin(1)))
		// 			}
		// 		}
		// 	default:
		// 		panic(todo("%v: %T (%v:)", y.Position(), y, origin(1)))
		// 	}
		// }
		// c.w("%s { b", source(x.Linkage, x.Data, x.Global, x.Eq, x.Align, x.Number))
		// for i, v := range data.Bytes() {
		// 	if i != 0 && i%16 == 0 {
		// 		c.w("\n")
		// 	}
		// 	c.w(" %v", v)
		// }
		// c.w(" }")
	default:
		panic(todo("%v: %T (%v:)", n.Position(), x, origin(1)))
	}
}

func (c *cnv) funcDef2(n *parser.FuncDefNode) {
	switch nm := string(n.Global.Src()); {
	case n.Export.IsValid() && nm == "$main":
		c.w("export function w $__qbe_main")
	default:
		c.w("%s", source(n.Export, n.Function, n.Global))
	}
	c.w(".%v.%v() {", c.frame, c.args)
	c.w("\n@start\n\tret")
	// panic(todo(""))
	// for i, v := range n.Blocks {
	// 	c.block2(i, v)
	// }
	c.w("\n}")
}

func source(n ...parser.Node) string {
	return parser.NodeSource(n...)
}
