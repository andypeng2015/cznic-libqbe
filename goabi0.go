package libqbe // import "modernc.org/libqbe"

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"modernc.org/goabi0"
	"modernc.org/libqbe/internal/parser"
)

const (
	// GoABI0SSAVar is defined as zero for C ABI and non-zero for Go ABI0
	GoABI0SSAVar = "%__qbecc_goabi0"
)

var (
	_ goabi0.Param = (*param)(nil)
	_ goabi0.Slot  = (*slot)(nil)
	_ goabi0.Type  = (*typ)(nil)

	byteGoABI0SSAVar = []byte(GoABI0SSAVar)
)

type param struct {
	goabi0.Type
	name string
}

func (p *param) String() string {
	return fmt.Sprintf("%T{name:%s type:%s}", p, p.name, p.Type)
}

func (p *param) GetType() goabi0.Type {
	return p.Type
}

func (p *param) Name() string {
	return p.name
}

type slot struct {
	goabi0.Param
	offset int64
}

func (s *slot) String() string {
	return fmt.Sprintf("%T{param:%s offset:%v}", s, s.Param, s.offset)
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

func (t *typ) String() string {
	return fmt.Sprintf("%T{align:%v elem:%s fields: %v len:%v sizeof:%v tag:%q }", t, t.alignof, t.elem, t.fields, t.len, t.sizeof, t.tag)
}

func (t *typ) Alignof() int64 {
	return t.alignof
}

func (t *typ) Kind() goabi0.Kind {
	return goabi0.Kindof(t)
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
	aggResult       bool
	allocs          int64 // N from '%.bp. =l alloc N'
	ast             *parser.CST
	buf             *bytes.Buffer
	callFrame       int64
	deferAllocaExit bool
	deferTLSFree    bool
	fn              *stackLayout // For currently compiled func
	nextID          int
	paramMain       []goabi0.Param
	paramTLS        *param
	paramVa         *param
	postCallFree    int
	typeB           *typ
	typeD           *typ
	typeL           *typ
	typePtr         *typ
	typeS           *typ
	typeSB          *typ
	typeSH          *typ
	typeUB          *typ
	typeUH          *typ
	typeW           *typ
	vaSlots         int64
	wordSize        int64
	wordTag         string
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
		paramVa:   &param{Type: typePtr, name: "%__qbe_va_arg"},
		typeB:     &typ{alignof: 1, sizeof: 1, len: -1, tag: "b"},
		typeD:     &typ{alignof: wordSize, sizeof: 8, len: -1, tag: "d"},
		typeL:     &typ{alignof: wordSize, sizeof: 8, len: -1, tag: "l"},
		typePtr:   typePtr,
		typeS:     &typ{alignof: 4, sizeof: 4, len: -1, tag: "s"},
		typeSB:    &typ{alignof: 1, sizeof: 1, len: -1, tag: "sb"},
		typeSH:    &typ{alignof: 2, sizeof: 2, len: -1, tag: "sh"},
		typeUB:    &typ{alignof: 1, sizeof: 1, len: -1, tag: "ub"},
		typeUH:    &typ{alignof: 2, sizeof: 2, len: -1, tag: "uh"},
		typeW:     typeW,
		wordSize:  wordSize,
		wordTag:   wordTag,
	}
}

func (c *cnv) id() (r int) {
	r = c.nextID
	c.nextID++
	return r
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
		c.def(v)
	}
	return c.buf.Bytes(), nil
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
		case parser.SB:
			return c.typeSB
		case parser.SH:
			return c.typeSH
		case parser.UB:
			return c.typeUB
		case parser.UH:
			return c.typeUH
		default:
			return c.typeL // 64b only
		}
	default:
		panic(todo("%T", x))
	}
}

func (c *cnv) def(n parser.Node) {
	switch x := n.(type) {
	case *parser.FuncDefNode:
		c.funcDef(x)
	case *parser.DataDefNode:
		c.dataDef(x)
	case *parser.TypeDefNode:
		c.typeDef(x)
	default:
		panic(todo("%v: %T (%v:)", n.Position(), x, origin(1)))
	}
}

func (c *cnv) typeDef(n *parser.TypeDefNode) {
	c.w("\n%s", source(n))
}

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
				case *parser.DataItemConstNode:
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
	switch n.Kind() {
	case goabi0.Struct:
		panic(todo("struct"))
	case goabi0.Array: // Returns a negative value if not an array type.
		panic(todo("array"))
	case goabi0.Pointer: // Returns nil if not an array or pointer type.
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
	c.nextID = 0
	c.allocs = 0
	c.vaSlots = 0
	c.deferAllocaExit = false
	c.deferTLSFree = false
	c.aggResult = strings.HasPrefix(trimSource(n.ABIType), ":")
	for _, v := range n.Blocks {
		c.block1(v)
	}
	s := source(n.Export, n.Function, n.Global)
	s = s[:len(s)-1]
	nm := string(n.Global.Src())
	switch {
	case n.Export.IsValid() && nm == "$\"main\"":
		c.w("%s", strings.Replace(s, "$\"main", "$\"__qbe_main", 1))
	default:
		c.w("%s", s)
	}
	c.fn = c.newStackLayout(n)
	c.w(".%v.%v\"() {", roundUp(c.fn.frame+c.callFrame, 16)+16, c.fn.args)
	// c.w("\n# allocs=%v vaSlots=%v", c.allocs, c.vaSlots)
	// c.w("\n#  stackIn=%s", dump(c.fn.stackIn))
	// c.w("\n# stackOut=%s", dump(c.fn.stackOut))
	for i, v := range n.Blocks {
		c.block2(i, v)
	}
	if c.deferTLSFree || c.deferAllocaExit {
		c.w("\n@.defer.\n")
	}
	if c.deferAllocaExit {
		id := c.id()
		c.w("\t%%._%v =%s load%[2]s $.fp.tls.0\n", id, c.wordTag)
		c.w("\tstorel %%._%v, $.sp.0\n", id)
		c.w("\tcall $\"modernc.org/libc.TLSAllocaExit\"()\n")
	}
	if c.deferTLSFree {
		id := c.id()
		c.w("\t%%._%v =%s load%[2]s $.fp.tls.0\n", id, c.wordTag)
		c.w("\tstorel %%._%v, $.sp.0\n", id)
		c.w("\tstore%s 0, $.sp.%v\n", c.wordTag, c.wordSize)
		c.w("\tcall $\"modernc.org/libc.TLSFree\"()\n")
	}
	if c.deferTLSFree || c.deferAllocaExit {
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
	c.postCallFree = -1
	c.w("%s", source(n.Label))
	if i == 0 {
		sz := c.allocs
		if c.vaSlots != 0 {
			sz += 8 * int64(c.vaSlots+1)
		}
		if sz != 0 {
			c.deferTLSFree = !c.aggResult
			id := c.id()
			c.w("\n\t%%._%v =%s load%[2]s $.fp.tls.0\n", id, c.wordTag)
			c.w("\tstorel %%._%v, $.sp.0\n", id)
			c.w("\tstore%s %v, $.sp.%v\n", c.wordTag, sz, c.wordSize)
			c.w("\tcall $\"modernc.org/libc.TLSAlloc\"()\n")
			c.w("\t%%.bp. =%s load%[1]s $.sp.%v", c.wordTag, 2*c.wordSize)
		}
		if c.deferAllocaExit {
			id := c.id()
			c.w("\n\t%%._%v =%s load%[2]s $.fp.tls.0\n", id, c.wordTag)
			c.w("\tstorel %%._%v, $.sp.0\n", id)
			c.w("\tcall $\"modernc.org/libc.TLSAllocaEntry\"()")
		}
		for i, v := range c.fn.stackIn[1:] { // skip tls at [0]
			switch t := c.fn.typesIn[i+1]; {
			case t.Kind() != goabi0.Scalar:
				c.w("\n\t%%%s =%s load%s $.fp.%[1]s.%[4]v", v.Name()[1:], c.wordTag, c.wordTag, v.Offset())
			default:
				c.w("\n\t%%%s =%s load%s $.fp.%[1]s.%[4]v", v.Name()[1:], c.fixTypeTag(t), c.typeTag(t), v.Offset())
			}
		}
	}
	for i, v := range n.Insts {
		c.inst2(i, v)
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
			id := c.id()
			c.w("\n\t%%._%v =%s copy %s\n", id, c.fixTypeTag(c.fn.stackOut[0]), source(x.Val))
			c.w("\tstore%s %%._%v, $.fp.ret.%v", c.fixSubwordTypeTag(c.fn.stackOut[0]), id, c.fn.stackOut[0].Offset())
		default:
			panic(todo("", len(c.fn.fnOut)))
		}
		switch {
		case c.deferTLSFree || c.deferAllocaExit:
			c.w("\n\tjmp @.defer.")
		default:
			c.w("\n\tret")
		}
	default:
		c.w("\t%s", source(n.Jump))
	}
}

func (c *cnv) fixTypeTag(t goabi0.Type) (r string) {
	switch r = c.typeTag(t); r {
	case "sb", "ub", "sh", "uh":
		return "w"
	}

	return r
}

func (c *cnv) fixSubwordTypeTag(t goabi0.Type) (r string) {
	switch r = c.typeTag(t); r {
	case "sb", "ub":
		return "b"
	case "sh", "uh":
		return "h"
	}

	return r
}

func (c *cnv) fixArgTypeTag(s string) (r string) {
	switch s {
	case "sb", "ub", "sh", "uh":
		return "w"
	}

	if strings.HasPrefix(s, ":") {
		return c.wordTag
	}

	return s
}

func (c *cnv) typeTag(t goabi0.Type) string {
	switch t.Kind() {
	case goabi0.Struct:
		panic(todo(""))
	case goabi0.Array:
		panic(todo(""))
	case goabi0.Pointer:
		panic(todo(""))
	default:
		switch x := t.(type) {
		case *typ:
			return x.tag
		case goabi0.Param:
			return c.typeTag(x.GetType())
		case goabi0.Slot:
			return c.typeTag(x.GetType())
		default:
			panic(todo(""))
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
			c.deferAllocaExit = true
		}
	default:
		// ok
	}
}

func (c *cnv) inst2(inst int, n parser.Node) {
	switch x := n.(type) {
	case *parser.CallNode:
		c.call2(inst, x)
	case *parser.AllocNode:
		switch s := string(x.InstPreambleNode.Dst.Src()); s {
		case "%.bp.":
			// skip
		default:
			id := c.id()
			c.w("\n\t%%._%v =%s load%[2]s $.fp.tls.0\n", id, c.wordTag)
			c.w("\tstorel %%._%v, $.sp.0\n", id)
			c.w("\tstore%s %s, $.sp.%v\n", c.wordTag, trimSource(x.Val), c.wordSize)
			c.w("\tcall $\"modernc.org/libc.Xalloca\"()\n")
			p := x.InstPreambleNode
			c.w("\t%s loadl $.sp.%v", trimSource(p.Dst, p.Eq, p.Type), 2*c.wordSize)
		}
	case *parser.VaStartNode:
		c.w("\n\tstore%s %%__qbe_va_arg, %s", c.wordTag, trimSource(x.Arg))
	case *parser.VaArgNode:
		switch vaList := trimSource(x.Val); {
		case strings.HasPrefix(vaList, "%__qbe_va_list"):
			p := x.InstPreambleNode
			vaArg := vaList // va lists are passed around "naked" in Go ABI0, just the va_arg value.
			dst := trimSource(p.Dst)
			switch {
			case strings.HasPrefix(dst, "%"):
				c.w("\n\t%s =%s load%[2]s %s", dst, source(p.Type), vaArg) // va_list is the vaArg when it's a fn param
			default:
				panic(todo("%q", dst))
			}
			c.w("\n\t%s =%s add %[1]s, 8", vaArg, c.wordTag)
		default:
			p := x.InstPreambleNode
			vaArg := c.id()
			c.w("\n\t%%._%d =%s load%[2]s %s", vaArg, c.wordTag, vaList)
			dst := trimSource(p.Dst)
			switch {
			case strings.HasPrefix(dst, "%"):
				c.w("\n\t%s =%s load%[2]s %%._%d", dst, source(p.Type), vaArg) // va_list[0] is the vaArg
			default:
				panic(todo("%q", dst))
			}
			c.w("\n\t%%._%d =%s add %%._%[1]d, 8", vaArg, c.wordTag)
			c.w("\n\tstore%s %%._%d, %s", c.wordTag, vaArg, vaList)
		}
	case *parser.BlitNode:
		c.w("%s", source(n))
		if inst == c.postCallFree+1 {
			id := c.id()
			c.w("\n\t%%._%v =%s load%[2]s $.fp.tls.0\n", id, c.wordTag)
			c.w("\tstorel %%._%v, $.sp.0\n", id)
			c.w("\tstore%s 0, $.sp.%v\n", c.wordTag, c.wordSize)
			c.w("\tcall $\"modernc.org/libc.TLSFree\"()\n")
		}
	case *parser.CopyNode:
		if bytes.Equal(x.Dst.Src(), byteGoABI0SSAVar) {
			c.w("\n\t%s =w copy 1\n", GoABI0SSAVar)
			break
		}

		c.w("%s", source(n))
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

func (c *cnv) vaCopyToParam(n *parser.CallNode, param string) {
	c.w("\n\t%s =%s load%[2]s %s", param, c.wordTag, trimSource(n.Args[1].(*parser.RegularArgNode).Val))
}

func (c *cnv) vaCopyFromParam(n *parser.CallNode, param string) {
	c.w("\n\tstore%s %s, %s", c.wordTag, param, trimSource(n.Args[0].(*parser.RegularArgNode).Val))
}

func (c *cnv) call2(inst int, n *parser.CallNode) {
	c.postCallFree = -1
	id := c.id()
	c.w("\n\t%%._%v =%s load%[2]s $.fp.tls.0", id, c.wordTag)
	c.w("\n\tstore%s %%._%v, $.sp.0", c.wordTag, id)
	ly := c.newStackLayout(n)
	seenDots := false
	vaSlot := 0
	if val := trimSource(n.Val); val == "$\"modernc.org/libc.Ymemcpy\"" && len(n.Args) == 3 {
		a := strings.Fields(trimSource(n.Args[0]))
		switch arg0 := strings.TrimRight(a[1], ","); {
		case strings.HasPrefix(arg0, "%__qbe_va_list_"):
			c.vaCopyToParam(n, arg0)
			return
		}

		a = strings.Fields(trimSource(n.Args[1]))
		switch arg1 := strings.TrimRight(a[1], ","); {
		case strings.HasPrefix(arg1, "%__qbe_va_list_"):
			c.vaCopyFromParam(n, arg1)
			return
		}

		//TODO va_copy(va_list param1, va_list param2)
	}
	for i, v := range n.Args {
		switch x := v.(type) {
		case *parser.RegularArgNode:
			switch {
			case seenDots:
				//TODO :type
				vaSlot++
				id := c.id()
				id2 := c.id()
				t := c.fixArgTypeTag(trimSource(x.Type))
				c.w("\n\t%%._%d =%s copy %s", id, t, source(x.Val))
				c.w("\n\t%%._%d =l add %%.bp., %v", id2, c.allocs+int64(8*vaSlot))
				c.w("\n\tstore%s %%._%v, %%._%v", t, id, id2)
			default:
				//TODO :type
				id := c.id()
				src := trimSource(x.Val)
				t := c.fixArgTypeTag(trimSource(x.Type))
				c.w("\n\t%%._%d =%s copy %s", id, t, src)
				if strings.HasPrefix(src, "%._va_list") {
					c.w("\n\t%%._%d =%s loadl %%._%[1]d", id, t)
				}
				c.w("\n\tstore%s %%._%v, $.sp.%v", t, id, ly.stackIn[i+1].Offset())
			}
		case *parser.VariadicMarkerNode:
			seenDots = true
			nm := fmt.Sprintf("%%._va_arg%v", c.id())
			c.w("\n\t%s =l add %%.bp., %v", nm, c.allocs+8)
			c.w("\n\tstorel %s, $.sp.%v", nm, ly.stackIn[i+1].Offset())
		default:
			panic(todo("%v: %T (%v:)", n.Position(), x, origin(1)))
		}
	}
	if p := n.InstPreambleNode; p.Dst.IsValid() {
		defer func() {
			t := trimSource(p.Type)
			ft := c.fixArgTypeTag(t)
			if strings.HasPrefix(t, ":") {
				c.postCallFree = inst
				t = "l"
			}
			c.w("\t%s%s load%s $.sp.%v", source(p.Dst, p.Eq), ft, t, ly.stackOut[0].Offset())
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
		switch x.Kind() {
		case goabi0.Struct: // Returns a nil slice if not a struct type.
			b.WriteString("struct")
		case goabi0.Array: // Returns a negative value if not an array type.
			b.WriteString("array")
		case goabi0.Pointer: // Returns nil if not an array or pointer type.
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
		case x.Export.IsValid() && nm == "$\"main\"":
			if len(x.Params) != 2 {
				r.fnIn = append(r.fnIn, c.paramMain...) // tls, argc, argv, ret
				break
			}

			fallthrough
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

var fixInstrL = map[string]bool{
	"ADDL":  true,
	"ANDL":  true,
	"CMPL":  true,
	"DIVL":  true,
	"IMULL": true,
	"MOVL":  true,
	"ORL":   true,
	"SUBL":  true,
	"XORL":  true,
}

func fixAsm(dst io.Writer, src *bytes.Buffer) (err error) {
	sc := bufio.NewScanner(src)
	for sc.Scan() {
		line := sc.Text()
		line = strings.Replace(line, "()(", "(", 1)
		a := strings.Fields(line)
		switch {
		case len(a) >= 2 && fixInstrL[a[0]] && strings.HasPrefix(a[1], "$") && strings.HasSuffix(a[1], ","):
			s := a[1]
			s = s[1:]        // "$"
			s = s[:len(s)-1] // ","
			shift := false
			if strings.HasSuffix(s, ">>32") {
				shift = true
				s = s[:len(s)-len(">>32")]
			}
			n, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				return fmt.Errorf("fixAsm %q: %v", a, err)
			}

			if shift {
				n >>= 32
			}
			n &= math.MaxUint32
			a[1] = fmt.Sprintf("$%v,", n)
			fmt.Fprintf(dst, "\t%s\n", strings.Join(a, " "))
		default:
			fmt.Fprintln(dst, line)
		}

	}
	return sc.Err()
}
