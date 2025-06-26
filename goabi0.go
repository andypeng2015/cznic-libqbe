package libqbe // import "modernc.org/libqbe"

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"modernc.org/goabi0"
	"modernc.org/libqbe/internal/parser"
)

var (
	_ goabi0.Param = (*param)(nil)
	_ goabi0.Slot  = (*slot)(nil)
	_ goabi0.Type  = (*typ)(nil)
)

type param struct {
	goabi0.Type
	name string
}

func (p *param) Name() string {
	return p.name
}

type slot struct {
	goabi0.Param
	offset int64
}

func (s *slot) Offset() int64 {
	return s.offset
}

type typ struct {
	alignof int64
	elem    goabi0.Type
	fields  []goabi0.Slot
	len     int64
	sizeof  int64

	tag string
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

type stackLayout struct {
	args     int64
	fnIn     []goabi0.Param
	fnOut    []goabi0.Param
	frame    int64
	stackIn  []goabi0.Slot
	stackOut []goabi0.Slot
	typesIn  []*typ
	vaSlots  int64
}

type cnv struct {
	callFrame int64
	allocs    int64 // N from '%.bp. =l alloc N'
	ast       *parser.CST
	buf       *bytes.Buffer
	fn        *stackLayout // For currently compiled func
	paramMain []goabi0.Param
	paramTLS  *param
	paramVa   *param
	typeD     *typ
	typeL     *typ
	typePtr   *typ
	typeS     *typ
	typeW     *typ
	vaSlots   int64
	wordSize  int64
	wordTag   string
}

func newCnv(ast *parser.CST, wordSize int64) (r *cnv) {
	wordTag := "l"
	if wordSize == 4 {
		wordTag = "w"
	}
	typePtr := &typ{alignof: wordSize, sizeof: wordSize, len: -1, tag: wordTag}
	typeW := &typ{alignof: 4, sizeof: 4, len: -1, tag: "w"}
	paramArgc := &param{Type: typeW, name: "%argc"}
	paramArgv := &param{Type: typePtr, name: "%argv"}
	paramTLS := &param{Type: typePtr, name: "%tls"}
	return &cnv{
		ast:       ast,
		buf:       bytes.NewBuffer(nil),
		paramMain: []goabi0.Param{paramTLS, paramArgc, paramArgv},
		paramTLS:  paramTLS,
		paramVa:   &param{Type: typePtr, name: "va_list"},
		typeD:     &typ{alignof: wordSize, sizeof: 8, len: -1, tag: "d"},
		typeL:     &typ{alignof: wordSize, sizeof: 8, len: -1, tag: "l"},
		typePtr:   typePtr,
		typeS:     &typ{alignof: 4, sizeof: 4, len: -1, tag: "s"},
		typeW:     typeW,
		wordSize:  wordSize,
		wordTag:   wordTag,
	}
}

func (c *cnv) w(s string, args ...any) {
	fmt.Fprintf(c.buf, s, args...)
}

func (c *cnv) cnv() (abi0 []byte, err error) {
	defer func() {
		if e := recover(); e != nil {
			if err == nil {
				err = fmt.Errorf("%v", e)
			}
		}
	}()

	for _, v := range c.ast.Defs {
		c.defCollectTypes(v)
	}
	for _, v := range c.ast.Defs {
		c.def(v)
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

func (c *cnv) typeof(t any) *typ {
	switch x := t.(type) {
	case parser.Tok:
		switch x.Ch {
		case parser.W:
			return c.typeW
		case parser.L:
			return c.typeL
		case parser.S:
			return c.typeS
		case parser.D:
			return c.typeD
		default:
			panic(todo("%q", x.Src()))
		}
	default:
		panic(todo("%T", x))
	}
}

//TODO- func (c *cnv) def(n parser.Node) {
//TODO- 	switch x := n.(type) {
//TODO- 	case *parser.FuncDefNode:
//TODO- 		c.funcDef(x)
//TODO- 	case *parser.DataDefNode:
//TODO- 		data := bytes.NewBuffer(nil)
//TODO- 		allZero := true
//TODO- 		var nZeros int64
//TODO- 		for _, v := range x.Items {
//TODO- 			switch y := v.(type) {
//TODO- 			case *parser.DataItemZeroNode:
//TODO- 				n, err := strconv.ParseUint(string(y.Number.Src()), 0, 64)
//TODO- 				if err != nil {
//TODO- 					panic(todo("%v: %T (%v:)", y.Position(), y, origin(1)))
//TODO- 				}
//TODO-
//TODO- 				nZeros += int64(n)
//TODO- 				continue
//TODO- 			}
//TODO-
//TODO- 			allZero = false
//TODO- 			break
//TODO- 		}
//TODO- 		c.w("\n%s { ", source(x.Linkage, x.Data, x.Global, x.Eq, x.Align, x.Number))
//TODO- 		switch {
//TODO- 		case allZero:
//TODO- 			c.w("z %v", nZeros)
//TODO- 		default:
//TODO- 			dataDisabled := false
//TODO- 			for _, v := range x.Items {
//TODO- 				switch y := v.(type) {
//TODO- 				case parser.DataItemsNode:
//TODO- 					for _, v := range y.Items {
//TODO- 						switch z := v.(type) {
//TODO- 						case *parser.DataItemStringNode:
//TODO- 							switch z.Type.Ch {
//TODO- 							case parser.B:
//TODO- 								val := z.Val.Src()
//TODO- 								s, err := strconv.Unquote(string(val))
//TODO- 								if err != nil {
//TODO- 									panic(todo("%v: `%s`: %v (%v:)", z.Position(), val, err, origin(1)))
//TODO- 								}
//TODO-
//TODO- 								data.WriteString(s)
//TODO- 							default:
//TODO- 								panic(todo("%v: %#+U (%v:)", z.Position(), z.Type.Ch, origin(1)))
//TODO- 							}
//TODO- 						case *parser.DataItemGlobalNode:
//TODO- 							dataDisabled = true
//TODO- 							c.w("%s %s", z.Type.Src(), z.Global.Src())
//TODO- 							if z.Plus.IsValid() {
//TODO- 								panic(todo("%v: %T (%v:)", z.Position(), z, origin(1)))
//TODO- 							}
//TODO- 						default:
//TODO- 							panic(todo("%v: %T (%v:)", z.Position(), z, origin(1)))
//TODO- 						}
//TODO- 					}
//TODO- 				case *parser.Tok:
//TODO- 					switch string(y.Src()) {
//TODO- 					case ",":
//TODO- 						c.w(",\n")
//TODO- 					default:
//TODO- 						panic(todo("%v: %q (%v:)", y.Src(), y, origin(1)))
//TODO- 					}
//TODO- 				default:
//TODO- 					panic(todo("%v: %T (%v:)", y.Position(), y, origin(1)))
//TODO- 				}
//TODO- 			}
//TODO- 			if data.Len() != 0 {
//TODO- 				if dataDisabled {
//TODO- 					panic(todo("%v: %T (%v:)", n.Position(), x, origin(1)))
//TODO- 				}
//TODO-
//TODO- 				c.w("b")
//TODO- 				for i, v := range data.Bytes() {
//TODO- 					if i != 0 && i%16 == 0 {
//TODO- 						c.w("\n")
//TODO- 					}
//TODO- 					c.w(" %v", v)
//TODO- 				}
//TODO- 			}
//TODO- 		}
//TODO- 		c.w(" }\n")
//TODO- 	default:
//TODO- 		panic(todo("%v: %T (%v:)", n.Position(), x, origin(1)))
//TODO- 	}
//TODO- }

func (c *cnv) def(n parser.Node) {
	switch x := n.(type) {
	case *parser.FuncDefNode:
		c.funcDef(x)
	case *parser.DataDefNode:
		c.dataDef(x)
	default:
		panic(todo("%v: %T (%v:)", n.Position(), x, origin(1)))
	}
}

//TODO-	// DataDefNode is a CST node for:
//TODO-	//
//TODO-	//	DATADEF :=
//TODO-	//	    ['export' | 'thread' ] 'data' $IDENT '=' ['align' NUMBER]
//TODO-	//	    '{'
//TODO-	//	        ( EXTTY DATAITEM+
//TODO-	//	        | 'z'   NUMBER ),
//TODO-	//	    '}';
//TODO-	type DataDefNode struct {
//TODO-		Linkage Tok
//TODO-		Data    Tok
//TODO-		Global  Tok
//TODO-		Eq      Tok
//TODO-		Align   Tok
//TODO-		Number  Tok
//TODO-		LBrace  Tok
//TODO-		Items   []Node
//TODO-		RBrace  Tok
//TODO-	}

func (c *cnv) dataDef(n *parser.DataDefNode) {
	c.w("\n%s {", source(n.Linkage, n.Data, n.Global, n.Eq, n.Align, n.Number))

	defer c.w(" %s", n.RBrace.Src())

	for _, v := range n.Items {
		switch x := v.(type) {
		case parser.DataItemsNode:
			for _, w := range x.Items {
				switch y := w.(type) {
				case *parser.DataItemStringNode:
					switch y.Type.Ch {
					case parser.B:
						val := string(y.Val.Src())
						s, err := strconv.Unquote(val)
						if err != nil {
							panic(todo("%v: `%s`: %v (%v:)", y.Position(), val, err, origin(1)))
						}

						c.w("b ")
						for i := 0; i < len(s); i++ {
							c.w("%v ", s[i])
						}
					default:
						panic(todo("%q", y.Type.Src()))
					}
				case *parser.DataItemGlobalNode:
					c.w("%s", source(y))
				default:
					panic(todo("%T", y))
				}
			}
		case *parser.DataItemZeroNode:
			c.w("%s", source(x))
		case *parser.Tok:
			c.w("%s", source(x))
		default:
			panic(todo("%T", x))
		}
	}
}

func (c *cnv) typ(n goabi0.Type) string {
	switch {
	case n.Fields() != nil: // Returns a nil slice if not a struct type.
		panic(todo("struct"))
	case n.Len() >= 0: // Returns a negative value if not an array type.
		panic(todo("array"))
	case n.Elem() != nil: // Returns nil if not an array or pointer type.
		switch c.wordSize {
		case 4:
			return "w"
		default:
			return "l"
		}
	default:
		switch n.Sizeof() {
		case 4:
			return "w"
		case 8:
			return "w"
		default:
			panic(todo(""))
		}
	}
}

func (c *cnv) funcDef(n *parser.FuncDefNode) {
	c.vaSlots = 0
	for _, v := range n.Blocks {
		c.block1(v)
	}
	s := source(n.Export, n.Function, n.Global)
	nm := string(n.Global.Src())
	switch {
	case n.Export.IsValid() && nm == "$main":
		c.w("%s", strings.Replace(s, "$main", "$__qbe_main", 1))
	default:
		c.w("%s", s)
	}
	c.fn = c.newStackLayout(n)
	c.w(".%v.%v() {", roundUp(c.fn.frame+c.callFrame, 8), c.fn.args)
	c.w("\n# allocs=%v vaSlots=%v", c.allocs, c.vaSlots)
	c.w("\n#  stackIn=%s", dump(c.fn.stackIn))
	c.w("\n# stackOut=%s", dump(c.fn.stackOut))
	for i, v := range n.Blocks {
		c.block2(i, v)
	}
	if c.vaSlots != 0 {
		c.w("\n@.defer.\n")
		c.w("\t%%._%s =%[1]s load%[1]s $.fp.tls.0\n", c.wordTag)
		c.w("\tstorel %%._%s, $.sp.0\n", c.wordTag)
		c.w("\tstore%s 0, $.sp.%v\n", c.wordTag, c.wordSize)
		c.w("\tcall $\"modernc·org∕libc·TLSFree\"()\n")
		c.w("\tret")
	}
	c.w("\n}")
}

func source(n ...parser.Node) string {
	return parser.NodeSource(n...)
}

func trimSource(n ...parser.Node) string {
	return strings.TrimSpace(parser.NodeSource(n...))
}

func (c *cnv) block1(n *parser.BlockNode) {
	for _, v := range n.Insts {
		c.inst1(v)
	}
}

func (c *cnv) block2(i int, n *parser.BlockNode) {
	c.w("%s", source(n.Label))
	if i == 0 {
		sz := c.allocs
		if c.vaSlots != 0 {
			sz += 8 * int64(c.vaSlots+1)
		}
		if sz != 0 {
			c.w("\n\t%%._%s =%[1]s load%[1]s $.fp.tls.0\n", c.wordTag)
			c.w("\tstorel %%._%s, $.sp.0\n", c.wordTag)
			c.w("\tstore%s %v, $.sp.%v\n", c.wordTag, sz, c.wordSize)
			c.w("\tcall $\"modernc·org∕libc·TLSAlloc\"()\n")
			c.w("\t%%.bp. =%s load%[1]s $.sp.%v", c.wordTag, 2*c.wordSize)
		}
		for i, v := range c.fn.stackIn[1:] { // skip tls at [0]
			c.w("\n\t%%%s =%s load%[2]s $.fp.%[1]s.%[3]v", v.Name()[1:], c.typeTag(c.fn.typesIn[i+1]), v.Offset())
		}
	}
	for _, v := range n.Insts {
		c.inst2(v)
	}
	switch x := n.Jump.(type) {
	case *parser.RetNode:
		switch len(c.fn.fnOut) {
		case 0:
			// ok
		case 1:
			if x.Val == nil {
				break
			}

			//TODO :type
			c.w("\n\t%%._%s =%[1]s copy %s\n", c.typeTag(c.fn.stackOut[0]), source(x.Val))
			c.w("\tstore%s %%._%[1]s, $.fp.ret.%v", c.typeTag(c.fn.stackOut[0]), c.fn.stackOut[0].Offset())
		default:
			panic(todo("", len(c.fn.fnOut)))
		}
		switch {
		case c.vaSlots != 0:
			c.w("\n\tjmp @.defer.")
		default:
			c.w("\n\tret")
		}
	default:
		c.w("\t%s", source(n.Jump))
	}
}

func (c *cnv) typeTag(t goabi0.Type) string {
	switch {
	case t.Fields() != nil:
		panic(todo(""))
	case t.Len() >= 0:
		panic(todo(""))
	case t.Elem() != nil:
		panic(todo(""))
	default:
		if x, ok := t.(*typ); ok && x.tag != "" {
			return x.tag
		}

		switch t.Sizeof() {
		case 4:
			return "w"
		case 8:
			return "l"
		default:
			panic(todo(""))
		}
	}
}

func roundUp(n, to int64) int64 {
	if m := n % to; m != 0 {
		n += to - m
	}
	return n
}

func (c *cnv) inst1(n parser.Node) {
	switch x := n.(type) {
	case *parser.CallNode:
		c.call1(x)
	case *parser.AllocNode:
		switch s := string(x.InstPreambleNode.Dst.Src()); s {
		case "%.bp.":
			if c.allocs != 0 { // Only 1 instance accepted
				panic(todo(""))
			}

			switch y := x.Val.(type) {
			case *parser.Tok:
				num, err := strconv.ParseUint(string(y.Src()), 10, 32)
				if err != nil {
					panic(todo("", err))
				}

				c.allocs = roundUp(int64(num), 8)
			default:
				panic(todo("%T", y))
			}
		default:
			panic(todo(""))
		}
	default:
		// ok
	}
}

func (c *cnv) inst2(n parser.Node) {
	switch x := n.(type) {
	case *parser.CallNode:
		c.call2(x)
	case *parser.AllocNode:
		// skip
	default:
		c.w("%s", source(n))
	}
}

//	CALL := [%IDENT '=' ABITY] 'call' VAL '(' (ARG), ')'

func (c *cnv) call1(n *parser.CallNode) {
	ly := c.newStackLayout(n)
	c.callFrame = max(c.callFrame, ly.frame)
	c.vaSlots = max(c.vaSlots, ly.vaSlots)
}

func (c *cnv) call2(n *parser.CallNode) {
	c.w("\n\t%%._%s =%[1]s load%[1]s $.fp.tls.0", c.wordTag)
	c.w("\n\tstore%s %%._%[1]s, $.sp.0", c.wordTag)
	ly := c.newStackLayout(n)
	seenDots := false
	vaSlot := 0
	for i, v := range n.Args {
		switch x := v.(type) {
		case *parser.RegularArgNode:
			switch {
			case seenDots:
				//TODO :type
				vaSlot++
				c.w("\n\t%%._%s =%[1]s copy %s", trimSource(x.Type), source(x.Val))
				c.w("\n\t%%.va =l add %%.bp., %v", c.allocs+int64(8*vaSlot))
				c.w("\n\tstore%s %%._%[1]s, %%.va", trimSource(x.Type))
			default:
				//TODO :type
				c.w("\n\t%%._%s =%[1]s copy %s", trimSource(x.Type), source(x.Val))
				c.w("\n\tstore%s %%._%[1]s, $.sp.%v", trimSource(x.Type), ly.stackIn[i+1].Offset())
			}
		case *parser.VariadicMarkerNode:
			seenDots = true
			c.w("\n\t%%._l =l add %%.bp., %v", c.allocs+8)
			c.w("\n\tstorel %%._l, $.sp.%v", ly.stackIn[i+1].Offset())
		default:
			panic(todo("%v: %T (%v:)", n.Position(), x, origin(1)))
		}
	}
	if p := n.InstPreambleNode; p.Dst.IsValid() {
		defer func() {
			//TODO :type
			c.w("\t%s load%s $.sp.%v", source(p.Dst, p.Eq, p.Type), p.Type.Src(), ly.stackOut[0].Offset())
		}()
	}
	c.w("\n\t%s%s()", strings.TrimSpace(string(n.Inst.Src())), source(n.Val))
}

func (c *cnv) slots(typ parser.Tok) int {
	if !typ.IsValid() {
		return 0
	}

	switch typ.Ch {
	case parser.W, parser.L, parser.S, parser.D:
		return 1
	default:
		panic(todo("%v: %#U (%v:)", typ.Position(), typ.Ch, origin(1)))
	}
}

func (c *cnv) callArg1(n parser.Node, seenDots *bool, spSlots, vaSlots *int) {
	switch x := n.(type) {
	case *parser.RegularArgNode:
		switch {
		case *seenDots:
			*vaSlots++
		default:
			*spSlots += c.slots(x.Type)
		}
	case *parser.VariadicMarkerNode:
		*spSlots++
		*seenDots = true
	default:
		panic(todo("%v: %T (%v:)", n.Position(), x, origin(1)))
	}
}

type typ0 struct{ goabi0.Type }

func dump0(b *strings.Builder, n any) {
	switch x := n.(type) {
	case []goabi0.Slot:
		b.WriteString("[")
		for i, v := range x {
			if i != 0 {
				b.WriteString(", ")
			}
			dump0(b, v)
		}
		b.WriteString("]")
	case goabi0.Slot:
		fmt.Fprintf(b, "{off=%v name=%v type={", x.Offset(), x.Name())
		dump0(b, typ0{x})
		fmt.Fprintf(b, "}}")
	case typ0:
		switch {
		case x.Fields() != nil: // Returns a nil slice if not a struct type.
			b.WriteString("struct")
		case x.Len() >= 0: // Returns a negative value if not an array type.
			b.WriteString("array")
		case x.Elem() != nil: // Returns nil if not an array or pointer type.
			b.WriteString("pointer to ")
			dump0(b, typ0{x.Elem()})
		default:
			fmt.Fprintf(b, "scalar align=%v size=%v", x.Alignof(), x.Sizeof())
		}
	default:
		panic(todo("%T", x))
	}
}

func dump(n any) string {
	var b strings.Builder
	dump0(&b, n)
	return b.String()
}

func (c *cnv) newStackLayout(n parser.Node) (r *stackLayout) {
	r = &stackLayout{}
	switch x := n.(type) {
	case *parser.FuncDefNode:
		if x.ABIType.IsValid() {
			r.fnOut = append(r.fnOut, &param{Type: c.typeof(x.ABIType)})
		}
		switch nm := string(x.Global.Src()); {
		case x.Export.IsValid() && nm == "$main":
			r.fnIn = append(r.fnIn, c.paramMain...) // tls, argc, argv, ret
		default:
			r.fnIn = append(r.fnIn, c.paramTLS)
			for _, v := range x.Params {
				switch x := v.(type) {
				case *parser.RegularParamNode:
					r.fnIn = append(r.fnIn, &param{Type: c.typeof(x.Type), name: string(x.Local.Src())})
				case *parser.EnvParamNode:
					panic(todo(""))
				case *parser.VariadicMarkerNode:
					r.fnIn = append(r.fnIn, c.paramVa)
				default:
					panic(todo("%T", x))
				}
			}
		}
		for _, v := range r.fnIn {
			t := v.(*param).Type.(*typ)
			r.typesIn = append(r.typesIn, t)
		}
	case *parser.CallNode:
		if p := x.InstPreambleNode; p.Dst.IsValid() {
			r.fnOut = append(r.fnOut, &param{Type: c.typeof(x.InstPreambleNode.Type)})
		}
		r.fnIn = []goabi0.Param{c.paramTLS}
		seenDots := false
		for _, v := range x.Args {
			switch y := v.(type) {
			case *parser.RegularArgNode:
				switch {
				case seenDots:
					r.vaSlots++
				default:
					r.fnIn = append(r.fnIn, &param{Type: c.typeof(y.Type)})
				}
			case *parser.VariadicMarkerNode:
				seenDots = true
				r.fnIn = append(r.fnIn, c.paramVa)
			default:
				panic(todo("%T", y))
			}
		}
	default:
		panic(todo("%T", x))
	}
	r.frame, r.args, r.stackIn, r.stackOut = goabi0.StackLayout(c.wordSize, r.fnIn, r.fnOut)
	return r
}
