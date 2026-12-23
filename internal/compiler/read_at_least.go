package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
	"os"
)

const readAtLeastFeature = "io.ReadAtLeast (typed Reader, byte slice and signed minimum)"
const readAtLeastOrderDiagnostic = "io.ReadAtLeast graph mixes calls with potentially trapping operands"

func (e Emitter) exactReadAtLeast(call *ast.CallExpr, f *types.Func) bool {
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "io" || f.Name() != "ReadAtLeast" ||
		!e.c.stockRegularReadIO || (e.c.standardImportedFunc(e.p, call) != f && e.stockExternalUnitReadObject(call) != f) ||
		f.Pkg().Scope().Lookup(f.Name()) != f || call.Ellipsis.IsValid() || len(call.Args) != 3 {
		return false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Params().Len() != 3 {
		return false
	}
	reader := sig.Params().At(0).Type()
	if e.readerKind(reader) != streamReader {
		return false
	}
	integer := types.Typ[types.Int]
	return exactCallSignatureTypes(sig,
		[]types.Type{reader, types.NewSlice(types.Typ[types.Uint8]), integer},
		[]types.Type{integer, types.Universe.Lookup("error").Type()})
}

func readAtLeastConstInt(p *Package, x ast.Expr) (int64, bool) {
	v := p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(v)
}

// A known window does not certify evaluation of the window expression.
func nativeReadWindowLength(p *Package, window ast.Expr) (int64, bool) {
	if exampleEmptyReadWindow(p, window) {
		return 0, true
	}
	makeCall, ok := ast.Unparen(window).(*ast.CallExpr)
	if !ok || len(makeCall.Args) < 2 || makeCall.Ellipsis.IsValid() {
		return 0, false
	}
	name, ok := ast.Unparen(makeCall.Fun).(*ast.Ident)
	if !ok || p.Info.ObjectOf(name) != types.Universe.Lookup("make") {
		return 0, false
	}
	n, ok := readAtLeastConstInt(p, makeCall.Args[1])
	return n, ok && n >= 0
}

// The call and all its arguments are still evaluated. Only the implicit
// Reader.Read edge is absent for an exact bound that can't enter the loop.
func readAtLeastSkipsReader(p *Package, call *ast.CallExpr) bool {
	if len(call.Args) != 3 {
		return false
	}
	n, known := nativeReadWindowLength(p, call.Args[1])
	if known && n == 0 {
		return true
	}
	min, minKnown := readAtLeastConstInt(p, call.Args[2])
	return minKnown && (min <= 0 || known && n < min)
}

// ReadFull uses the length of the supplied window as its minimum; only
// the exact stock zero-length route can skip its implicit Go Read edge.
func (e Emitter) exactEmptyReadFull(call *ast.CallExpr, f *types.Func) bool {
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "io" || f.Name() != "ReadFull" ||
		!e.c.stockRegularReadIO || e.c.standardImportedFunc(e.p, call) != f ||
		f.Pkg().Scope().Lookup(f.Name()) != f || call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Params().Len() != 2 {
		return false
	}
	reader := sig.Params().At(0).Type()
	if e.readerKind(reader) != streamReader || !exactCallSignatureTypes(sig,
		[]types.Type{reader, types.NewSlice(types.Typ[types.Uint8])},
		[]types.Type{types.Typ[types.Int], types.Universe.Lookup("error").Type()}) {
		return false
	}
	n, known := nativeReadWindowLength(e.p, call.Args[1])
	return known && n == 0
}

func (c *Compiler) collectReadAtLeastOrder() {
	if !c.stockRegularReadIO || c.pkgs["io"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			if e.walkCheckedOrderCalls(file, func(call *ast.CallExpr, f *types.Func) bool {
				return e.exactReadAtLeast(call, f) && !readAtLeastSkipsReader(p, call)
			}) {
				c.readAtLeastCallees = c.checkedOrderCallees(unknownMayReachReadAtLeast)
				return
			}
		}
	}
}

func unknownMayReachReadAtLeast(e Emitter, call *ast.CallExpr, f *types.Func) bool {
	if e.exactReadAtLeast(call, f) {
		return !readAtLeastSkipsReader(e.p, call)
	}
	if e.exactEmptyReadFull(call, f) {
		return false // the checked order walk still visits all operands
	}
	return !e.stockCallCannotReenterGo(call, f)
}

func (e Emitter) readAtLeastOrderOperands(group []ast.Expr) bool {
	return e.c.readAtLeastCallees != nil &&
		e.checkedOrderOperands(group, e.c.readAtLeastCallees, unknownMayReachReadAtLeast)
}

func (c *Compiler) appendReadAtLeast(rt []byte, provided []string) ([]byte, []string) {
	if !c.usesReadAtLeast {
		return rt, provided
	}
	source, err := os.ReadFile(c.pinnedIOPath("io.ReadAtLeast"))
	if err != nil || !isPinnedIOSource(source) {
		fail("stdlib-profile", "io.ReadAtLeast requires pinned Go 1.26.3 io/io.go")
	}
	return append(rt, readAtLeastRuntime...), append(provided, readAtLeastFeature)
}

const readAtLeastRuntime = `
std::thread_local! {
    static SHORT_BUFFER: Rc<Str> = Rc::new(Str::new(b"short buffer"));
}

pub fn short_buffer() -> GError {
    SHORT_BUFFER.with(|e| Some(e.clone()))
}

pub fn read_at_least(r: Reader, buf: Slice<u8>, min: i64) -> ReadResult {
    if buf.len() < min {
        return (0, short_buffer());
    }
    read_until_minimum(r, buf, min)
}
`
