package libqbe // import "modernc.org/libqbe"

//TODO in functions like
//
//	function w foo(w %a, l %b)
//
// we must copy the ABI0 FP slots to local %variables on function entry. Some
// renaming will be proably required as well.

import (
	"bytes"
	"fmt"
	"strconv"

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
	allocs    int64 // N from '%.bp. =l alloc N'
	args      int64 // from goabi0.StackLayout
	ast       *parser.CST
	buf       *bytes.Buffer
	fn        *parser.FuncDefNode
	fnIn      []goabi0.Param // from goabi0.StackLayout
	fnOut     []goabi0.Param // from goabi0.StackLayout
	frame     int64          // from goabi0.StackLayout
	isMainFn  bool
	paramMain []goabi0.Param
	paramTLS  *param
	paramVa   *param
	spSlots   int
	stackIn   []goabi0.Slot
	stackOut  []goabi0.Slot
	typeL     *typ
	typePtr   *typ
	typeW     *typ
	vaSlots   int
	wordSize  int64
	wordTag   string
}

func newCnv(ast *parser.CST, wordSize int64) (r *cnv) {
	typePtr := &typ{alignof: wordSize, sizeof: wordSize, len: -1}
	typeW := &typ{alignof: 4, sizeof: 4, len: -1}
	paramArgc := &param{typ: typeW, name: "argc"}
	paramArgv := &param{typ: typePtr, name: "argv"}
	paramTLS := &param{typ: typePtr, name: "tls"}
	wordTag := "l"
	if wordSize == 4 {
		wordTag = "w"
	}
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
		c.def1(v)
	}
	c.w("# allocs=%v vaSlots=%v\n", c.allocs, c.vaSlots)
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
	c.fnIn = c.fnIn[:0]
	c.fnOut = c.fnOut[:0]
	if n.ABIType.IsValid() {
		c.fnOut = append(c.fnOut, &param{typ: c.typeof(n.ABIType)})
	}
	switch nm := string(n.Global.Src()); {
	case n.Export.IsValid() && nm == "$main":
		c.fnIn = append(c.fnIn, c.paramMain...) // tls, argc, argv, ret
	default:
		c.fnIn = append(c.fnIn, c.paramTLS)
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
	c.frame, c.args, c.stackIn, c.stackOut = goabi0.StackLayout(c.wordSize, c.fnIn, c.fnOut)
	for _, v := range n.Blocks {
		c.block1(v)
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
		data := bytes.NewBuffer(nil)
		for _, v := range x.Items {
			switch y := v.(type) {
			case parser.DataItemsNode:
				for _, v := range y.Items {
					switch z := v.(type) {
					case *parser.DataItemStringNode:
						switch z.Type.Ch {
						case parser.B:
							val := z.Val.Src()
							s, err := strconv.Unquote(string(val))
							if err != nil {
								panic(todo("%v: `%s`: %v (%v:)", z.Position(), val, err, origin(1)))
							}

							data.WriteString(s)
						default:
							panic(todo("%v: %#+U (%v:)", z.Position(), z.Type.Ch, origin(1)))
						}
					default:
						panic(todo("%v: %T (%v:)", z.Position(), z, origin(1)))
					}
				}
			default:
				panic(todo("%v: %T (%v:)", y.Position(), y, origin(1)))
			}
		}
		c.w("%s { b", source(x.Linkage, x.Data, x.Global, x.Eq, x.Align, x.Number))
		for i, v := range data.Bytes() {
			if i != 0 && i%16 == 0 {
				c.w("\n")
			}
			c.w(" %v", v)
		}
		c.w(" }")
	default:
		panic(todo("%v: %T (%v:)", n.Position(), x, origin(1)))
	}
}

func (c *cnv) funcDef2(n *parser.FuncDefNode) {
	c.fn = n
	c.isMainFn = false
	switch nm := string(n.Global.Src()); {
	case n.Export.IsValid() && nm == "$main":
		c.isMainFn = true
		c.w("export function w $__qbe_main")
	default:
		c.w("%s", source(n.Export, n.Function, n.Global))
	}
	c.w(".%v.%v() {", c.frame, c.args)
	for i, v := range n.Blocks {
		c.block2(i, v)
	}
	if c.vaSlots != 0 {
		c.w("\n@.defer.")
		c.w("\n\t%%._%s =%[1]s load%[1]s $.fp.tls.0", c.wordTag)
		c.w("\n\tstorel %%._%s, $.sp.0", c.wordTag)
		c.w("\n\tstore%s 0, $.sp.%v", c.wordTag, c.wordSize)
		c.w("\n\tcall $\"modernc·org∕libc·TLSFree\"()")
		c.w("\n\tret")
	}
	c.w("\n}")
}

func source(n ...parser.Node) string {
	return parser.NodeSource(n...)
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
			c.w("\n\t%%._%s =%[1]s load%[1]s $.fp.tls.0", c.wordTag)
			c.w("\n\tstorel %%._%s, $.sp.0", c.wordTag)
			c.w("\n\tstore%s %v, $.sp.%v", c.wordTag, sz, c.wordSize)
			c.w("\n\tcall $\"modernc·org∕libc·TLSAlloc\"()")
			c.w("\n\t%%.bp. =%s load%[1]s $.sp.%v", c.wordTag, 2*c.wordSize)
		}
		for _, v := range c.stackIn[1:] { // skip tls at [0]
			c.w("\n\t%%%s =%s load%[2]s $.fp.%[1]s.%[3]v", v.Name(), c.typeTag(v), v.Offset())
		}
	}
	for _, v := range n.Insts {
		c.inst2(v)
	}
	switch x := n.Jump.(type) {
	case *parser.RetNode:
		switch len(c.fnOut) {
		case 1:
			if x.Val == nil {
				c.w("\tret\n")
				break
			}

			//TODO :type
			c.w("\n\t%%._%s =%[1]s copy %s", c.typeTag(c.stackOut[0]), source(x.Val))
			c.w("\n\tstore%s %%._%[1]s, $.fp.ret.%v", c.typeTag(c.stackOut[0]), c.stackOut[0].Offset())
		default:
			panic(todo("", len(c.fnOut)))
		}
		switch {
		case c.vaSlots != 0:
			c.w("\n\tjmp @.defer.")
		default:
			c.w("\n\tret")
		}
	default:
		c.w("%s", source(n.Jump))
	}
}

func (c *cnv) typeTag(t goabi0.Type) string {
	switch {
	case t.Fields() != nil:
		panic(todo(""))
	case t.Len() >= 0:
		panic(todo(""))
	case t.Elem() != nil:
		switch t.Sizeof() {
		case 4:
			return "w"
		case 8:
			return "l"
		default:
			panic(todo("", t.Sizeof()))
		}
	default:
		panic(todo(""))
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
	var spSlots, vaSlots int
	if n.InstPreambleNode.Dst.IsValid() {
		spSlots = c.slots(n.InstPreambleNode.Type)
	} else {
		spSlots = 1 // Assume non-void scalar calee like `int foo()` in C.
	}

	spSlots++ // tls
	seenDots := false
	for _, v := range n.Args {
		c.callArg1(v, &seenDots, &spSlots, &vaSlots)
	}
	c.spSlots = max(c.spSlots, spSlots)
	c.vaSlots = max(c.vaSlots, vaSlots)
}

func (c *cnv) call2(n *parser.CallNode) {
	c.w("\n\t%%._%s =%[1]s load%[1]s $.fp.tls.0", c.wordTag)
	c.w("\n\tstore%s %%._%[1]s, $.sp.0", c.wordTag)
	seenDots := false
	var spSlot, vaSlot int
	for _, v := range n.Args {
		c.callArg2(v, &seenDots, &spSlot, &vaSlot)
	}

	switch p := n.InstPreambleNode; {
	case p.Dst.IsValid():
		c.w("%s", p.Dst.Sep())
		defer func() {
			//TODO :type
			c.w("%s load%s $.sp.%v", source(p.Dst, p.Eq, p.Type), p.Type.Src(), 8*(c.spSlots-1))
		}()
	default:
		c.w("\n\t")
	}
	c.w("%s", n.Inst.Src())
	c.w("%s()", source(n.Val))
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

func (c *cnv) callArg2(n parser.Node, seenDots *bool, spSlot, vaSlot *int) {
	switch x := n.(type) {
	case *parser.RegularArgNode:
		switch {
		case *seenDots:
			//TODO :type
			*vaSlot++
			c.w("\n\t%%._%s =%[1]s copy %s", source(x.Type), source(x.Val))
			c.w("\n\t%%.va =l add %%.bp., %v", c.allocs+int64(8**vaSlot))
			c.w("\n\tstore%s %%._%[1]s, %%.va", source(x.Type))
		default:
			//TODO :type
			*spSlot++
			c.w("\n\t%%._%s =%[1]s copy %s", source(x.Type), source(x.Val))
			c.w("\n\tstore%s %%._%[1]s, $.sp.%v", source(x.Type), 8**spSlot)
		}
	case *parser.VariadicMarkerNode:
		*seenDots = true
		*spSlot++
		c.w("\n\t%%._l =l add %%.bp., %v", c.allocs+8)
		c.w("\n\tstorel %%._l, $.sp.%v", 8**spSlot)
	default:
		panic(todo("%v: %T (%v:)", n.Position(), x, origin(1)))
	}
}
