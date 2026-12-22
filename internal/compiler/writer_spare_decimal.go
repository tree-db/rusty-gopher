package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
)

const bufferedAvailableBufferFeature = "bufio.Writer.AvailableBuffer (live spare byte window)"
const decimalAppendIntFeature = "strconv.AppendInt (decimal int64, live byte slice and pinned growth)"

func (e Emitter) exactBufferedAvailableBuffer(call *ast.CallExpr, f *types.Func) bool {
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "bufio" || f.Name() != "AvailableBuffer" ||
		e.c.pkgs["bufio"] != nil || !e.c.stockScannerBufio || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return false
	}
	sig := f.Type().(*types.Signature)
	writer, ok := f.Pkg().Scope().Lookup("Writer").(*types.TypeName)
	return ok && sig.Recv() != nil && types.Identical(sig.Recv().Type(), types.NewPointer(writer.Type())) &&
		e.readerKind(sig.Recv().Type()) == bufferedWriter &&
		exactCallSignatureTypes(sig, nil, []types.Type{types.NewSlice(types.Typ[types.Uint8])})
}

func (e Emitter) exactDecimalAppendInt(call *ast.CallExpr, f *types.Func) bool {
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "strconv" || f.Name() != "AppendInt" ||
		!e.c.standardLiteralStrconv || e.c.standardImportedFunc(e.p, call) != f ||
		f.Pkg().Scope().Lookup(f.Name()) != f || len(call.Args) != 3 || call.Ellipsis.IsValid() {
		return false
	}
	sig := f.Type().(*types.Signature)
	base := e.p.Info.Types[call.Args[2]].Value
	b := types.NewSlice(types.Typ[types.Uint8])
	return sig.Recv() == nil && base != nil && base.Kind() == constant.Int && base.ExactString() == "10" &&
		exactCallSignatureTypes(sig, []types.Type{b, types.Typ[types.Int64], types.Typ[types.Int]}, []types.Type{b})
}

func (e Emitter) emitDecimalAppendInt(call *ast.CallExpr) string {
	f := e.c.standardImportedFunc(e.p, call)
	if !e.exactDecimalAppendInt(call, f) || e.c.heapProfileName != heapMode || e.c.heapGoRoot == "" {
		e.reject(call, decimalAppendIntFeature+" requires the exact stock call with constant base 10 and the pinned append heap profile")
	}
	if arg := e.decimalAppendIntEffectfulOperand(call); arg != nil {
		e.reject(arg, decimalAppendIntFeature+" requires effect-free value operands; evaluate sibling calls separately")
	}
	e.checkSiblingTrapOrder(call.Args, decimalAppendIntFeature+" arguments mix calls with potentially trapping operands")
	e.c.usesSlice, e.c.usesDecimalAppendInt = true, true
	return "crate::go_slice::append_int_decimal(" + e.eval(call.Args[0], types.NewSlice(types.Typ[types.Uint8])) +
		", " + e.eval(call.Args[1], types.Typ[types.Int64]) + ")"
}

// Go does not order free reads of mutable headers/scalars relative to
// sibling calls. Do not make Rust's left-to-right snapshots observable;
// the exact decimal base is a constant and has no runtime operand.
func (e Emitter) decimalAppendIntEffectfulOperand(call *ast.CallExpr) ast.Expr {
	for _, arg := range call.Args[:2] {
		if e.goOperandOrder(arg).call {
			return arg
		}
	}
	return nil
}

func (c *Compiler) sealWriterSpareProfile(feature, root, name string, sources map[string]string) {
	for path, want := range sources {
		b, err := os.ReadFile(filepath.Join(root, "src", filepath.FromSlash(path)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != want {
			fail("stdlib-profile", feature+" requires original Go 1.26.3 "+path)
		}
	}
	receipt := struct {
		Feature string            `json:"feature"`
		Sources map[string]string `json:"go_source_sha256"`
	}{feature, sources}
	b, err := json.Marshal(receipt)
	if err != nil {
		fail("stdlib-manifest", err.Error())
	}
	c.files[name] = append(b, '\n')
}

func (c *Compiler) checkBufferedAvailableBufferSource() {
	root := filepath.Dir(filepath.Dir(filepath.Dir(c.pinnedIOPath("bufio.Writer.AvailableBuffer"))))
	c.sealWriterSpareProfile(bufferedAvailableBufferFeature, root, "go2rust-buffered-available-buffer.json", map[string]string{
		"bufio/bufio.go": bufferedReadRuneGoSHA,
	})
}

func (c *Compiler) checkDecimalAppendIntSource() {
	c.sealWriterSpareProfile(decimalAppendIntFeature, c.heapGoRoot, "go2rust-decimal-append-int.json", map[string]string{
		"strconv/number.go":        "dda43e8c91d95f9dea0c46b2fec6637e5520cae099e40c5965dca0e41bbaab9e",
		"internal/strconv/itoa.go": "cfda0d39152dc8ad8e2eb0407682c399ea0a321796211e015096fa57b17a35d5",
	})
}

// This is an additional closed captured-output shape, not a bare os.Stdout
// exception. The writer and slice can only follow the typed acquire, edit,
// commit steps below. The user’s source loops and methods are still emitted.
func (e Emitter) planExampleBufferedByteWrites(body *ast.BlockStmt) *ast.SelectorExpr {
	if e.c.heapProfileName != heapMode || !e.c.standardLiteralStrconv || len(body.List) < 3 {
		return nil
	}
	owner, ctor, stdout := e.exactExampleBufferedWriterOwner(body)
	if owner == nil || e.closedBufferedWriterCall(body.List[len(body.List)-1], owner, ctor.Pkg(), "Flush") == nil {
		return nil
	}
	total := 0
	for _, stmt := range body.List[1 : len(body.List)-1] {
		count, ok := e.closedBufferedByteWriteLoop(stmt, owner, ctor.Pkg())
		if !ok || count > 64-total {
			return nil
		}
		total += count
	}
	if total == 0 {
		return nil
	}
	return stdout
}

func straightBufferedCall(stmt ast.Stmt) *ast.CallExpr {
	s, _ := stmt.(*ast.ExprStmt)
	if s == nil {
		return nil
	}
	call, _ := ast.Unparen(s.X).(*ast.CallExpr)
	return call
}

func (e Emitter) stockBufferedWriterMethod(call *ast.CallExpr, owner *types.Var, pkg *types.Package, name string) *types.Func {
	if call == nil || call.Ellipsis.IsValid() {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || bufferedSpareObject(e.p, sel.X) != owner {
		return nil
	}
	m := e.p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 || !types.Identical(m.Recv(), owner.Type()) {
		return nil
	}
	f, _ := m.Obj().(*types.Func)
	if f == nil || f.Name() != name || f.Pkg() != pkg {
		return nil
	}
	return f
}

func (e Emitter) closedBufferedWriterCall(stmt ast.Stmt, owner *types.Var, pkg *types.Package, name string) *ast.CallExpr {
	call := straightBufferedCall(stmt)
	f := e.stockBufferedWriterMethod(call, owner, pkg, name)
	if f == nil {
		return nil
	}
	sig := f.Type().(*types.Signature)
	if name == "Flush" && len(call.Args) == 0 &&
		exactCallSignatureTypes(sig, nil, []types.Type{types.Universe.Lookup("error").Type()}) {
		return call
	}
	if name == "Write" && len(call.Args) == 1 && exactCallSignatureTypes(sig,
		[]types.Type{types.NewSlice(types.Typ[types.Uint8])}, []types.Type{types.Typ[types.Int], types.Universe.Lookup("error").Type()}) {
		return call
	}
	return nil
}

func bufferedSpareObject(p *Package, x ast.Expr) types.Object {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil
	}
	return p.Info.ObjectOf(id)
}

func bufferedSpareAssignment(s ast.Stmt, want token.Token) (*ast.Ident, *ast.CallExpr) {
	a, _ := s.(*ast.AssignStmt)
	if a == nil || a.Tok != want || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	id, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
	call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	return id, call
}

func (e Emitter) closedBufferedByteWriteLoop(stmt ast.Stmt, owner *types.Var, pkg *types.Package) (int, bool) {
	r, _ := stmt.(*ast.RangeStmt)
	if r == nil || r.Tok != token.DEFINE || r.Body == nil || len(r.Body.List) < 3 || len(r.Body.List) > 4 {
		return 0, false
	}
	key, _ := r.Key.(*ast.Ident)
	id, _ := r.Value.(*ast.Ident)
	lit, _ := ast.Unparen(r.X).(*ast.CompositeLit)
	if key == nil || key.Name != "_" || id == nil || id.Name == "_" || lit == nil ||
		!types.Identical(e.p.Info.TypeOf(lit), types.NewSlice(types.Typ[types.Int64])) || len(lit.Elts) > 64 {
		return 0, false
	}
	val := e.p.Info.Defs[id]
	if val == nil || !types.Identical(val.Type(), types.Typ[types.Int64]) {
		return 0, false
	}
	for _, item := range lit.Elts {
		v := e.p.Info.Types[item].Value
		if v == nil || v.Kind() != constant.Int {
			return 0, false
		}
	}
	steps := r.Body.List
	local, take := bufferedSpareAssignment(steps[0], token.DEFINE)
	if local == nil || local.Name == "_" || !e.exactBufferedAvailableBuffer(take, e.stockBufferedWriterMethod(take, owner, pkg, "AvailableBuffer")) {
		return 0, false
	}
	buf := e.p.Info.Defs[local]
	if buf == nil || !types.Identical(buf.Type(), types.NewSlice(types.Typ[types.Uint8])) {
		return 0, false
	}
	lhs, dec := bufferedSpareAssignment(steps[1], token.ASSIGN)
	if lhs == nil || e.p.Info.ObjectOf(lhs) != buf || dec == nil ||
		!e.exactDecimalAppendInt(dec, e.c.standardImportedFunc(e.p, dec)) ||
		bufferedSpareObject(e.p, dec.Args[0]) != buf || bufferedSpareObject(e.p, dec.Args[1]) != val {
		return 0, false
	}
	if len(steps) == 4 {
		lhs, extra := bufferedSpareAssignment(steps[2], token.ASSIGN)
		if lhs == nil || e.p.Info.ObjectOf(lhs) != buf || extra == nil || len(extra.Args) != 2 ||
			extra.Ellipsis.IsValid() || bufferedSpareObject(e.p, extra.Fun) != types.Universe.Lookup("append") ||
			bufferedSpareObject(e.p, extra.Args[0]) != buf {
			return 0, false
		}
		suffix := e.p.Info.Types[extra.Args[1]].Value
		if suffix == nil || suffix.Kind() != constant.Int {
			return 0, false
		}
	}
	write := e.closedBufferedWriterCall(steps[len(steps)-1], owner, pkg, "Write")
	return len(lit.Elts), write != nil && bufferedSpareObject(e.p, write.Args[0]) == buf
}

const bufferedAvailableBufferRuntime = `
impl BufferedWriter {
    pub fn available_buffer(&self) -> Slice<u8> {
        let q = self.0.as_ref().expect("nil *bufio.Writer").borrow();
        view(&q.buf, q.n, q.n)
    }
}
`

const decimalAppendIntRuntime = `
pub fn append_int_decimal(mut dst: Slice<u8>, value: i64) -> Slice<u8> {
    if value < 0 {
        // Go appends this byte first. It may still update the old shared
        // backing even when appending the digits immediately afterward grows.
        dst = dst.append_values(vec![b'-'], 1, false);
    }
    dst.append_values(value.unsigned_abs().to_string().into_bytes(), 1, false)
}
`
