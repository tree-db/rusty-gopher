package compiler

// Observational receipt for an already admitted ordinary direct discarded
// fmt.Printf with one privately boxed predeclared uint64. This proof does
// not prepare a stock owner, formatter, interface box, runtime, or emitter.
import (
	"bytes"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

type typedIRDirectUnsignedPrintfProof struct {
	p                               *IRProgram
	q                               *typedIRInterfacePlanner
	stock                           *preparedTypedIRStock
	bindings                        *typedIRInstanceBindings
	frame                           *IRFunction
	instance                        *typedIRInstance
	source                          *Package
	canonical                       *types.Func
	sourceCall                      *ast.CallExpr
	qualifier                       *ast.Ident
	operand                         *ast.Ident
	literal                         *ast.BasicLit
	object                          *types.Var
	place                           IRPlace
	call, format, sample, box, pack typedIRNumErrorTupleSite
	pieces                          []typedIRFmtPiece
	dynamic                         *typedIRDynamicType
	dynamicID                       IRTypeID
	dynamicName                     string
	sourceDigest                    string
}

func typedIRDirectUnsignedPrintfValue(p *IRProgram, f *IRFunction, r typedIRNumErrorTupleSite, v IRValueID, span IRSpan, want types.Type) bool {
	if p == nil || f == nil || r.block == 0 || v == 0 || int(v) >= len(f.Values) || span.File == 0 || span.End <= span.Start ||
		len(r.op.Results) != 1 || r.op.Results[0] != v || r.op.Span != span {
		return false
	}
	row := f.Values[v]
	if row.ID != v || row.Type == 0 || row.Type != r.op.Type || int(row.Type) >= len(p.Types) ||
		p.Types[row.Type].ID != row.Type || p.Types[row.Type].Go == nil || row.Span != span ||
		!types.Identical(p.Types[row.Type].Go, want) {
		return false
	}
	return typedIRNumErrorPrintfUses(f, v) == 1
}

func typedIRDirectUnsignedPrintfSource(q *typedIRInterfacePlanner, f *IRFunction, op IRInstr) *typedIRDirectUnsignedPrintfProof {
	// Cheap filter first. No call-site authority from a format string or
	// a projected Rust representation alone.
	if q == nil || f == nil || !typedIRNumErrorTupleDirectCall(op) || len(op.Inputs) != 2 || len(op.Results) != 0 ||
		op.Token != 0 || op.BoundMask != 0 || op.Index != 0 || op.Constant != nil || len(op.CompositeKeys) != 0 {
		return nil
	}
	p, b, s := q.program, q.familyBindings, q.stock
	if q.processStreams != nil || !typedIRLocalErrorOrdinaryProfile(p, b) || !typedIRMathPureOrdinaryCommand(p, p.StockProfile) ||
		p.pureSDKDiagnostic != nil || p.exampleSourceProofMode || p.exampleCapture != nil || p.exampleSourceRoot != nil ||
		p.readableModulePlan != nil || q.inventoryPending || q.nativeReturnBuilding || s == nil ||
		!s.matches(p, q) || s.bindings != b || b.Graph.constantEarlyReturnProgram != p ||
		!b.Graph.constantEarlyReturnOrdinaryGraph() || b.Graph.expanded != len(b.Graph.instances) ||
		f.Symbol == 0 || int(f.Symbol) >= len(p.Symbols) || p.Function(f.Symbol) != f ||
		f.Instance == 0 || b.functions[f.Instance] != f.Symbol || f.Decl == nil || f.Body == nil ||
		f.Decl.Body != f.Body || f.InitOwner || f.ManualAdapter != 0 || f.localResource != nil ||
		f.Receiver != 0 || f.Closure != 0 || len(f.Captures) != 0 || len(f.CapturedCells) != 0 {
		return nil
	}
	for j, x := range b.Graph.instances {
		if x == nil || x.ID != IRInstanceID(j+1) || x.constantEarlyReturn != nil {
			return nil
		}
	}
	src := p.SourcePackage(f.Package)
	owner, _ := p.Symbols[f.Symbol].Object.(*types.Func)
	bound := b.Graph.Instance(f.Instance)
	if src == nil || src.Type == nil || src.Info == nil || owner == nil || owner.Origin() != owner ||
		owner.Pkg() != src.Type || src.Type.Scope().Lookup(owner.Name()) != owner ||
		src.Info.Defs[f.Decl.Name] != owner || f.Decl.Recv != nil || f.Decl.Type.TypeParams != nil ||
		bound == nil || bound.External || bound.InitOwner || bound.Manual != nil || bound.LocalResource != nil ||
		len(bound.Args) != 0 || bound.Decl != f.Decl || bound.Package != src || bound.Origin != owner ||
		bound.Signature == nil || !types.Identical(bound.Signature, owner.Type()) ||
		f.Signature == 0 || int(f.Signature) >= len(p.Types) || !types.Identical(p.Types[f.Signature].Go, owner.Type()) ||
		p.Symbols[f.Symbol].ID != f.Symbol || p.Symbols[f.Symbol].External ||
		p.Symbols[f.Symbol].Kind != IRSymbolFunc || p.Symbols[f.Symbol].Package != f.Package {
		return nil
	}
	// Initial tier has no explicit deferred/concurrent call in this frame.
	// Other valid source frames may keep their existing legacy path.
	for _, blk := range f.Blocks[1:] {
		for _, x := range blk.Instrs {
			switch x.Op {
			case IRDefer, IRGo, IRGoMethod, IRGoClosure, IRGoIndirect, IRRangeFuncCall:
				return nil
			}
		}
	}

	if int(op.Symbol) >= len(p.Symbols) || !p.Symbols[op.Symbol].External || s.checkExternalInstance(op) != nil {
		return nil
	}
	canonical, err := q.actualStockPackage("fmt")
	fn, _ := p.Symbols[op.Symbol].Object.(*types.Func)
	anyType := types.Universe.Lookup("any").Type()
	packType := types.NewSlice(anyType)
	want := types.Typ[types.Uint64]
	if err != nil || canonical == nil || !canonical.Complete() || fn == nil || fn.Pkg() != canonical ||
		canonical.Scope().Lookup("Printf") != fn || fn.Origin() != fn ||
		!irStdSignature(typedIRStockCallableSignature(fn.Type()), true, []types.Type{types.Typ[types.String], packType},
			[]types.Type{types.Typ[types.Int], types.Universe.Lookup("error").Type()}) ||
		op.Type == 0 || int(op.Type) >= len(p.Types) || !types.Identical(p.Types[op.Type].Go, fn.Type()) ||
		!q.standardUses[src.Type][canonical] || !q.ownsStandardImport(src.Type, canonical) {
		return nil
	}
	actual, ok := typedIRNumErrorPrintfSite(f, op)
	if !ok || int(actual.block) >= len(f.Blocks) || f.Blocks[actual.block].ID != actual.block {
		return nil
	}
	var call *ast.CallExpr
	var qualifier *ast.Ident
	matches := 0
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		st, ok := n.(*ast.ExprStmt)
		if !ok {
			return true
		}
		c, ok := ast.Unparen(st.X).(*ast.CallExpr)
		if !ok || p.SpanNode(c) != op.Span || len(c.Args) != 2 || !typedIRNumErrorTupleSourceSelector(src, c, fn) {
			return true
		}
		sel := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if sel.Sel.Name != fn.Name() {
			return true
		}
		id := ast.Unparen(sel.X).(*ast.Ident)
		if !typedIRPrivatePointerLocalLexical(src, id, src.Info.Uses[id]) {
			return true
		}
		ref, yes := b.Graph.Resolve(f.Instance, c.Fun)
		if !yes || ref.Kind != typedIRDirectFunction || ref.Origin != fn || ref.Instance != op.Instance ||
			ref.Signature == nil || !types.Identical(ref.Signature, fn.Type()) {
			return true
		}
		matches++
		call = c
		qualifier = id
		return true
	})
	if matches != 1 || call == nil || op.Span.File != f.File || f.File == 0 || int(f.File) >= len(p.Files) {
		return nil
	}
	// Bind current checked syntax to the exact captured parser bytes.
	// The owning ordinary final emission also reopens its source snapshot;
	// this per-site proof does not run a loader or grant source authority.
	file := p.Files[f.File]
	if file.ID != f.File || file.Package != f.Package || file.AST == nil ||
		p.fileIDs[file.AST] != f.File || len(file.Source) == 0 ||
		p.Compiler.fs.File(file.AST.Pos()) == nil ||
		p.Compiler.fs.File(file.AST.Pos()) != p.Compiler.fs.File(f.Decl.Pos()) ||
		p.Compiler.fs.File(file.AST.Pos()).Size() != len(file.Source) {
		return nil
	}
	if !filepath.IsAbs(file.Physical) || !in(p.Compiler.root, file.Physical) {
		return nil
	}
	actualPath, pathErr := filepath.EvalSymlinks(file.Physical)
	info, statErr := os.Lstat(file.Physical)
	if pathErr != nil || actualPath != file.Physical || statErr != nil || !info.Mode().IsRegular() ||
		info.Size() != int64(len(file.Source)) {
		return nil
	}
	live, readErr := os.ReadFile(actualPath)
	if readErr != nil || !bytes.Equal(live, file.Source) {
		return nil
	}
	rawExact := func(n ast.Node, want string) bool {
		s := p.SpanNode(n)
		return s.File == f.File && s.Start >= 0 && s.End > s.Start && s.End <= len(file.Source) &&
			string(file.Source[s.Start:s.End]) == want
	}
	sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !rawExact(qualifier, qualifier.Name) || !rawExact(sel.Sel, fn.Name()) {
		return nil
	}
	literal, ok := call.Args[0].(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING || !rawExact(literal, literal.Value) {
		return nil
	}
	tv := src.Info.Types[literal]
	literalValue := constant.MakeFromLiteral(literal.Value, token.STRING, 0)
	if tv.Value == nil || tv.Value.Kind() != constant.String || literalValue.Kind() != constant.String ||
		constant.StringVal(literalValue) != constant.StringVal(tv.Value) {
		return nil
	}
	formatText := constant.StringVal(tv.Value)
	if strings.Count(formatText, "%") != 1 || !strings.Contains(formatText, "%d") {
		return nil
	}
	pieces, err := parseTypedIRFmtMode(formatText, 1, false)
	if err != nil {
		return nil
	}
	directives := 0
	for _, piece := range pieces {
		if piece.index >= 0 {
			if piece.index != 0 || piece.spec.verb != 'd' || piece.spec.flags != 0 || piece.spec.width != -1 || piece.spec.precision != -1 {
				return nil
			}
			directives++
		}
	}
	key := typedIRFmtSite{fn: f, format: op.Inputs[0], pack: op.Inputs[1], symbol: op.Symbol}
	saved, ok := q.fmtPieces[key]
	if directives != 1 || !ok || !reflect.DeepEqual(saved, pieces) {
		return nil
	}
	format, ok := typedIRNumErrorTupleResult(f, op.Inputs[0])
	if !ok || format.op.Op != IRConst || !typedIRNumErrorPrintfPlain(format.op) ||
		len(format.op.Inputs) != 0 || len(format.op.Places) != 0 || format.op.Index != 0 || len(format.op.CompositeKeys) != 0 ||
		format.op.Constant == nil || format.op.Constant.Kind() != constant.String ||
		constant.StringVal(format.op.Constant) != formatText ||
		!typedIRDirectUnsignedPrintfValue(p, f, format, op.Inputs[0], p.SpanNode(literal), types.Typ[types.String]) {
		return nil
	}
	pack, ok := typedIRNumErrorTupleResult(f, op.Inputs[1])
	if !ok || pack.op.Op != IRComposite || !typedIRNumErrorPrintfPlain(pack.op) || pack.op.Constant != nil ||
		len(pack.op.Places) != 0 || pack.op.Index != 1 || len(pack.op.Inputs) != 1 || len(pack.op.CompositeKeys) != 1 ||
		len(pack.op.CompositeKeys[0]) != 1 || pack.op.CompositeKeys[0][0] != 0 ||
		!typedIRDirectUnsignedPrintfValue(p, f, pack, op.Inputs[1], actual.op.Span, packType) {
		return nil
	}
	box, ok := typedIRNumErrorTupleResult(f, pack.op.Inputs[0])
	if !ok || box.op.Op != IRBox || !typedIRNumErrorPrintfPlain(box.op) || box.op.Constant != nil ||
		len(box.op.Places) != 0 || box.op.Index != 0 || len(box.op.CompositeKeys) != 0 || len(box.op.Inputs) != 1 ||
		!typedIRDirectUnsignedPrintfValue(p, f, box, pack.op.Inputs[0], actual.op.Span, anyType) {
		return nil
	}
	ident, ok := call.Args[1].(*ast.Ident)
	if !ok || !rawExact(ident, ident.Name) {
		return nil
	}
	obj, _ := src.Info.Uses[ident].(*types.Var)
	if obj == nil || obj.Type() != want || src.Info.TypeOf(ident) != want || obj.Pkg() != src.Type ||
		!typedIRPrivatePointerLocalLexical(src, ident, obj) || obj.Parent() == src.Type.Scope() {
		return nil
	}
	sample, ok := typedIRNumErrorTupleResult(f, box.op.Inputs[0])
	if !ok || sample.op.Op != IRLoad || !typedIRNumErrorPrintfPlain(sample.op) || sample.op.Constant != nil ||
		len(sample.op.Inputs) != 0 || len(sample.op.Places) != 1 || sample.op.Index != 0 || len(sample.op.CompositeKeys) != 0 ||
		!typedIRDirectUnsignedPrintfValue(p, f, sample, box.op.Inputs[0], p.SpanNode(ident), want) {
		return nil
	}
	pid := sample.op.Places[0]
	if pid == 0 || int(pid) >= len(f.Places) {
		return nil
	}
	place := f.Places[pid]
	if place.ID != pid || place.Kind != IRPlaceSymbol || place.Parent != 0 || place.Base != 0 || place.Index != 0 ||
		len(place.Field) != 0 || place.Symbol == 0 || int(place.Symbol) >= len(p.Symbols) ||
		place.Span != sample.op.Span || place.Type != sample.op.Type {
		return nil
	}
	sy := p.Symbols[place.Symbol]
	if sy.ID != place.Symbol || sy.Object != obj || sy.Global || sy.External || sy.Kind != IRSymbolVar ||
		sy.Package != f.Package || sy.Type != place.Type || b.locals[f.Instance][obj] != place.Symbol {
		return nil
	}
	// Already discovered concrete boxed type with exactly zero user method
	// callbacks; never call q.Box (which could mutate the prepared planner).
	var dynamic *typedIRDynamicType
	for _, d := range q.dynamic {
		if d != nil && types.Identical(d.Go, want) {
			if dynamic != nil || d.ID != sample.op.Type || !d.Comparable || len(d.Methods) != 0 || !q.boxed[d.ID] {
				return nil
			}
			dynamic = d
		}
	}
	if dynamic == nil || types.NewMethodSet(want).Len() != 0 {
		return nil
	}
	if format.block != actual.block || sample.block != actual.block || box.block != actual.block || pack.block != actual.block ||
		format.row+1 != sample.row || sample.row+1 != box.row || box.row+1 != pack.row || pack.row+1 != actual.row {
		return nil
	}
	return &typedIRDirectUnsignedPrintfProof{p: p, q: q, stock: s, bindings: b, frame: f, instance: bound, source: src, canonical: fn,
		sourceCall: call, qualifier: qualifier, operand: ident, literal: literal, object: obj, place: place,
		call: actual, format: format, sample: sample, box: box, pack: pack, pieces: append([]typedIRFmtPiece(nil), saved...),
		dynamic: dynamic, dynamicID: dynamic.ID, dynamicName: dynamic.Name, sourceDigest: externalSHA(file.Source)}
}

// The later ordinary emission transaction must rejoin this exact proof
// against the actual full final legacy rows, not trust a saved bool.
func (r *typedIRDirectUnsignedPrintfProof) revalidate() bool {
	if r == nil {
		return false
	}
	now := typedIRDirectUnsignedPrintfSource(r.q, r.frame, r.call.op)
	return now != nil && reflect.DeepEqual(now, r)
}
