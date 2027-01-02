package compiler

// Checked direct-index sample ownership after the actual finalized native
// ParseUint provider's source/IR receipt and any already retained native family. Only the ephemeral sampled string
// may move, never the source descriptor, its backing, or a later sample.
// The existing direct-return formal/SSA wrapper theorem remains exact.
import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"strings"
)

type typedIRNativeIndexedStringSample struct {
	p                                                      *IRProgram
	q                                                      *typedIRInterfacePlanner
	b                                                      *typedIRInstanceBindings
	owner                                                  *typedIRNumErrorOwner
	native                                                 *typedIRNativeReturnProof
	receipt                                                *typedIRNativeReturnReceipt
	contract                                               *typedIRNativeReturnedFamilyContract
	provider                                               *typedIRNumErrorReturnFamily
	f                                                      *IRFunction
	src                                                    *Package
	inst                                                   *typedIRInstance
	call                                                   *ast.CallExpr
	index                                                  *ast.IndexExpr
	descriptor                                             ast.Expr
	local                                                  *types.Var
	slot                                                   IRSymbolID
	proc                                                   *typedIRProcessArgs
	procSite                                               typedIRProcessArgsSite
	descriptorLoad, subscript, sample, radix, bits, callOp typedIRNumErrorTupleSite
	symbolPlace, indexPlace                                IRPlace
	value                                                  IRValueID
	sourceDigest                                           string
}

// Exact, actual literal constant row. No opaque conversion or arithmetic
// proof is acquired here. Existing caller argument evaluation stays.
func typedIRNativeSampledStringLiteral(p *IRProgram, f *IRFunction, src *Package, node ast.Expr, v IRValueID, site typedIRNumErrorTupleSite) bool {
	lit, ok := node.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT || v == 0 || int(v) >= len(f.Values) || f.Values[v].ID != v {
		return false
	}
	span := p.SpanNode(lit)
	if span.File != f.File || span.Start < 0 || span.End <= span.Start || span.End > len(p.Files[f.File].Source) || string(p.Files[f.File].Source[span.Start:span.End]) != lit.Value {
		return false
	}
	op := site.op
	tv := src.Info.Types[lit]
	parsed := constant.MakeFromLiteral(lit.Value, token.INT, 0)
	if parsed.Kind() != constant.Int || tv.Value == nil || tv.Value.Kind() != constant.Int || !constant.Compare(parsed, token.EQL, tv.Value) {
		return false
	}
	if tv.Value == nil || tv.Value.Kind() != constant.Int || op.Op != IRConst || !typedIRNumErrorPrintfPlain(op) ||
		len(op.Inputs) != 0 || len(op.Places) != 0 || len(op.Results) != 1 || op.Results[0] != v || op.Index != 0 || len(op.CompositeKeys) != 0 ||
		op.Span != p.SpanNode(lit) || f.Values[v].Span != op.Span || op.Type != f.Values[v].Type ||
		op.Constant == nil || op.Constant.Kind() != constant.Int || !constant.Compare(op.Constant, token.EQL, tv.Value) ||
		!typedIRNumErrorTupleType(p, f, v, types.Typ[types.Int]) || typedIRNumErrorPrintfUses(f, v) != 1 {
		return false
	}
	_, ok = constant.Int64Val(tv.Value)
	return ok
}
func typedIRNativeSampledStringPlaceOnly(f *IRFunction, id IRPlaceID, owner typedIRNumErrorTupleSite) bool {
	if id == 0 || int(id) >= len(f.Places) || f.Places[id].ID != id {
		return false
	}
	refs := 0
	for _, block := range f.Blocks[1:] {
		for j, op := range block.Instrs {
			for _, x := range op.Places {
				if x == id {
					refs++
					if block.ID != owner.block || j != owner.row {
						return false
					}
				}
			}
		}
	}
	if refs != 1 {
		return false
	}
	for _, pl := range f.Places[1:] {
		if pl.Parent == id {
			return false
		}
	}
	return true
}
func typedIRNativeSampledStringExactLoad(p *IRProgram, f *IRFunction, node ast.Expr, v IRValueID, site typedIRNumErrorTupleSite) (IRPlace, bool) {
	bad := func() (IRPlace, bool) { return IRPlace{}, false }
	op := site.op
	if v == 0 || int(v) >= len(f.Values) || f.Values[v].ID != v || op.Op != IRLoad || !typedIRFieldStoreNoExtras(op) ||
		len(op.Inputs) != 0 || len(op.Results) != 1 || op.Results[0] != v || len(op.Places) != 1 ||
		op.Span != p.SpanNode(node) || f.Values[v].Span != op.Span || op.Type == 0 || f.Values[v].Type != op.Type {
		return bad()
	}
	id := op.Places[0]
	if !typedIRNativeSampledStringPlaceOnly(f, id, site) {
		return bad()
	}
	pl := f.Places[id]
	if pl.Type != op.Type || pl.Span != op.Span {
		return bad()
	}
	return pl, true
}

// Observational checked actual source/SSA receipt, no runtime alteration.
// The same general ordinary acyclic frame prefilter as the prior caller
// relay is only an independent scope check, not proof of any stock use.
func typedIRNativeIndexedStringSampleFor(e irRustEmitter, call IRInstr) *typedIRNativeIndexedStringSample {
	p, q, f := e.p, e.interfaces, e.fn
	if p == nil || q == nil || f == nil || !typedIRNumErrorTupleDirectCall(call) || call.Token != 0 || call.BoundMask != 0 ||
		call.Index != 0 || call.Constant != nil || len(call.CompositeKeys) != 0 || len(call.Inputs) != 3 || len(call.Results) != 2 ||
		call.Results[0] == 0 || call.Results[1] == 0 || call.Results[0] == call.Results[1] || e.block == 0 || int(e.block) >= len(f.Blocks) ||
		f.Blocks[e.block].ID != e.block || e.instructionIndex < 5 || e.instructionIndex >= len(f.Blocks[e.block].Instrs) ||
		!reflect.DeepEqual(f.Blocks[e.block].Instrs[e.instructionIndex], call) {
		return nil
	}
	src, inst, ok := typedIRCallerStringRelayFrame(e)
	if !ok || src == nil || inst == nil {
		return nil
	}
	o := q.nativeNumError
	if o == nil || o.q != q || o.stockTxn == nil || o.stockTxn != q.stock || o.parse == nil || o.stock == nil ||
		o.box == nil || o.box.Dynamic == nil || o.symbol(call.Symbol) != o.parse || !o.owns(p, src.Type, o.stock) ||
		!q.ownsStandardImport(src.Type, o.stock) || checkTypedIRStockExternalInstance(p, q.familyBindings, call) != nil || o.checkCall(f, call) != nil {
		return nil
	}
	var c *ast.CallExpr
	count := 0
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if x, ok := n.(*ast.CallExpr); ok && p.SpanNode(x) == call.Span {
			c = x
			count++
		}
		return true
	})
	if count != 1 || c == nil || len(c.Args) != 3 || c.Ellipsis.IsValid() || !typedIRNumErrorTupleSourceSelector(src, c, o.parse) {
		return nil
	}
	stmt, _, _ := typedIRCallerStringRelayCallStmt(f, c)
	switch stmt.(type) {
	case *ast.AssignStmt, *ast.ReturnStmt:
	default:
		return nil
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	qualifier, ok := sel.X.(*ast.Ident)
	if !ok {
		return nil
	}
	pkg, ok := src.Info.Uses[qualifier].(*types.PkgName)
	if !ok || pkg.Imported() != o.stock || !typedIRPrivatePointerLocalLexical(src, qualifier, pkg) || !typedIRCallerStringRelayRawIdent(p, qualifier) || !typedIRCallerStringRelayRawIdent(p, sel.Sel) {
		return nil
	}
	edge, ok := q.familyBindings.Graph.Resolve(f.Instance, c.Fun)
	if !ok || edge.Kind != typedIRDirectFunction || edge.Instance != call.Instance || edge.Origin != o.parse ||
		edge.Signature == nil || !types.Identical(edge.Signature, o.parse.Type()) || call.Symbol == 0 || int(call.Symbol) >= len(p.Symbols) || !p.Symbols[call.Symbol].External {
		return nil
	}
	// An admitted native parser may be used only for a nil test or ignored
	// error value; the independent native returned-formatter family is
	// deliberately installed lazily by actual dynamic formatter demand.
	// Require the already finalized parser provider in both cases. Never
	// create a family, add a site or authorize a new error/formatter effect.
	if q.stock.checkExternalInstance(call) != nil || o.revalidatePrepared(q.stock) != nil || q.nativeReturnBuilding || q.inventoryPending {
		return nil
	}
	native := q.nativeReturned
	var receipt *typedIRNativeReturnReceipt
	var contract *typedIRNativeReturnedFamilyContract
	var provider *typedIRNumErrorReturnFamily
	if native != nil {
		if native.q != q || native.bindings != q.familyBindings || native.revalidate(q.stock) != nil {
			return nil
		}
		site := typedIRNativeReturnSite{function: f, result: call.Results[1]}
		receipt = native.sites[site]
		if receipt != nil {
			contract = native.byDeclaration[typedIRNativeReturnDeclaration{fn: o.parse, ordinal: 1}]
			if contract == nil || receipt.site != site || receipt.ordinal != 1 || receipt.source != src.Type || receipt.contract != contract || !reflect.DeepEqual(receipt.actual, call) {
				return nil
			}
			provider, ok = contract.provider.(*typedIRNumErrorReturnFamily)
			if !ok || provider == nil || provider.owner == nil || provider.origin != o.parse || provider.owner.q != q || provider.revalidateProducer(q.stock, src.Type, f, call, 1) != nil {
				return nil
			}
			rc, cc := 0, 0
			for _, x := range native.receipts {
				if x == receipt {
					rc++
				}
			}
			for _, x := range native.contracts {
				if x == contract {
					cc++
				}
			}
			if rc != 1 || cc != 1 {
				return nil
			}
		} else {
			for _, x := range native.receipts {
				if x != nil && x.site == site {
					return nil
				}
			}
		}
	}
	ix, ok := c.Args[0].(*ast.IndexExpr)
	if !ok || !types.Identical(src.Info.TypeOf(ix), types.Typ[types.String]) {
		return nil
	}
	descType, ok := src.Info.TypeOf(ix.X).(*types.Slice)
	if !ok || descType.Elem() != types.Typ[types.String] {
		return nil
	}
	use := typedIRStaticCallablePosition{e.block, e.instructionIndex}
	opAt := func(v IRValueID, row int) (typedIRNumErrorTupleSite, bool) {
		if v == 0 || int(v) >= len(f.Values) || f.Values[v].ID != v {
			return typedIRNumErrorTupleSite{}, false
		}
		x, ok := typedIRNumErrorTupleResult(f, v)
		return x, ok && x.block == e.block && x.row == row && x.op.Span == f.Values[v].Span && len(x.op.Results) == 1 && x.op.Results[0] == v
	}
	value := call.Inputs[0]
	sample, ok := opAt(value, use.index-3)
	if !ok || !typedIRLastUseStringDirectType(e, sample.op.Type) {
		return nil
	}
	indexPlace, ok := typedIRNativeSampledStringExactLoad(p, f, ix, value, sample)
	if !ok || indexPlace.Kind != IRPlaceIndex || indexPlace.Symbol != 0 || indexPlace.Parent != 0 ||
		indexPlace.Base == 0 || indexPlace.Index == 0 || len(indexPlace.Field) != 0 || indexPlace.Base == indexPlace.Index {
		return nil
	}
	if !typedIRLastUseStringSoleOperand(f, value, typedIRStaticCallablePosition{e.block, sample.row}, use, 0) {
		return nil
	}
	descV, idxV := indexPlace.Base, indexPlace.Index
	desc, ok := opAt(descV, use.index-5)
	if !ok || !typedIRNumErrorTupleType(p, f, descV, descType) || typedIRNumErrorPrintfUses(f, descV) != 1 {
		return nil
	}
	symbolPlace, ok := typedIRNativeSampledStringExactLoad(p, f, ix.X, descV, desc)
	if !ok || symbolPlace.Kind != IRPlaceSymbol || symbolPlace.Symbol == 0 || int(symbolPlace.Symbol) >= len(p.Symbols) ||
		symbolPlace.Parent != 0 || symbolPlace.Base != 0 || symbolPlace.Index != 0 || len(symbolPlace.Field) != 0 {
		return nil
	}
	sub, ok := opAt(idxV, use.index-4)
	if !ok || !typedIRNativeSampledStringLiteral(p, f, src, ix.Index, idxV, sub) {
		return nil
	}
	radix, ok := opAt(call.Inputs[1], use.index-2)
	if !ok || !typedIRNativeSampledStringLiteral(p, f, src, c.Args[1], call.Inputs[1], radix) {
		return nil
	}
	bits, ok := opAt(call.Inputs[2], use.index-1)
	if !ok || !typedIRNativeSampledStringLiteral(p, f, src, c.Args[2], call.Inputs[2], bits) {
		return nil
	}
	proof := &typedIRNativeIndexedStringSample{p: p, q: q, b: q.familyBindings, owner: o, native: native, receipt: receipt, contract: contract, provider: provider, f: f, src: src, inst: inst,
		call: c, index: ix, descriptor: ix.X, descriptorLoad: desc, subscript: sub, sample: sample, radix: radix, bits: bits,
		callOp:      typedIRNumErrorTupleSite{block: e.block, row: e.instructionIndex, op: typedIRInterfaceInventoryCloneInstruction(call)},
		symbolPlace: symbolPlace, indexPlace: indexPlace, value: value, sourceDigest: typedIRManualDigest(p.Files[f.File].Source)}
	switch base := ix.X.(type) {
	case *ast.Ident:
		obj, ok := src.Info.Uses[base].(*types.Var)
		sym := p.Symbols[symbolPlace.Symbol]
		if !ok || !types.Identical(obj.Type(), descType) || !typedIRCallerStringRelayRawIdent(p, base) || !typedIRPrivatePointerLocalLexical(src, base, obj) || q.familyBindings.locals[f.Instance][obj] != symbolPlace.Symbol ||
			sym.ID != symbolPlace.Symbol || sym.Object != obj || sym.Kind != IRSymbolVar || sym.Global || sym.External || sym.Package != f.Package || sym.Type != symbolPlace.Type {
			return nil
		}
		seen := 0
		for _, x := range f.Params {
			if x == sym.ID {
				seen++
			}
		}
		for _, x := range f.Locals {
			if x == sym.ID {
				seen++
			}
		}
		if seen != 1 {
			return nil
		}
		proof.local = obj
		proof.slot = symbolPlace.Symbol
	case *ast.SelectorExpr:
		// Never admit a new process descriptor source. Rejoin the exact already
		// retained direct original os.Args owner and its actual sampled load.
		pe := q.stock.processExit
		if pe == nil || pe.transaction != q.stock || pe.internalFlag != nil || pe.args == nil || pe.args.internalFlag != nil || pe.args.transaction != q.stock ||
			pe.revalidate(q.stock) != nil {
			return nil
		}
		proc := pe.args
		if proc.variable == nil {
			return nil
		}
		receiver, ok := base.X.(*ast.Ident)
		if !ok {
			return nil
		}
		imported, ok := src.Info.Uses[receiver].(*types.PkgName)
		if !ok || imported.Imported() != proc.variable.Pkg() || !typedIRPrivatePointerLocalLexical(src, receiver, imported) || !typedIRCallerStringRelayRawIdent(p, receiver) || !typedIRCallerStringRelayRawIdent(p, base.Sel) || !q.ownsStandardImport(src.Type, imported.Imported()) {
			return nil
		}
		if src.Info.Uses[base.Sel] != proc.variable || src.Info.Selections[base] != nil || proc.source[base] != src ||
			proc.spans[p.SpanNode(base)] != base || !typedIRProcessArgsSymbol(p, symbolPlace.Symbol, proc.variable) {
			return nil
		}
		fresh, err := proc.checkLoad(f, desc.op, symbolPlace)
		if err != nil {
			return nil
		}
		fresh.block, fresh.index = desc.block, desc.row
		prior := proc.physical[f][symbolPlace.ID]
		if fresh != prior || prior.result != descV || prior.expr != base || prior.source != src {
			return nil
		}
		proof.proc = proc
		proof.procSite = prior
	default:
		return nil
	}
	return proof
}
func (r *typedIRNativeIndexedStringSample) revalidate(e irRustEmitter) bool {
	if r == nil || e.p != r.p || e.interfaces != r.q || e.fn != r.f {
		return false
	}
	e.block, e.instructionIndex = r.callOp.block, r.callOp.row
	fresh := typedIRNativeIndexedStringSampleFor(e, r.callOp.op)
	return fresh != nil && reflect.DeepEqual(fresh, r)
}

// No previous active transaction is inhibited by a new nomination. In this
// first tier a frame with any other selected local physical splice remains
// exactly on that already-proven route. A nominal global plan is not itself
// a veto: the caller passes its actual selected per-frame receipt.
type typedIRNativeIndexedStringEmission struct {
	proof *typedIRNativeIndexedStringSample
	row   typedIRLastUseStringPhysicalRow
}

func prepareTypedIRNativeIndexedStringEmission(e irRustEmitter, owned *typedIRLastUseStringEmission, caller *typedIRCallerStringRelayEmission, scalar *typedIRDirectUnsignedPrintfFrame) *typedIRNativeIndexedStringEmission {
	if !e.ownedStringLastUseEnabled || owned != nil || caller != nil || scalar != nil || e.fn == nil {
		return nil
	}
	var found *typedIRNativeIndexedStringSample
	for _, b := range e.fn.Blocks[1:] {
		for j, i := range b.Instrs {
			if i.Op != IRCall || len(i.Inputs) != 3 {
				continue
			}
			e.block, e.instructionIndex = b.ID, j
			if r := typedIRNativeIndexedStringSampleFor(e, i); r != nil {
				if found != nil {
					return nil
				}
				found = r
			}
		}
	}
	if found == nil {
		return nil
	}
	return &typedIRNativeIndexedStringEmission{proof: found, row: typedIRLastUseStringPhysicalRow{start: -1, end: -1}}
}
func (r *typedIRNativeIndexedStringEmission) record(e irRustEmitter, i IRInstr, start int, x string) error {
	if r == nil {
		return nil
	}
	if r.proof == nil || e.fn != r.proof.f || start < 0 {
		return fmt.Errorf("different native indexed string frame")
	}
	s := r.proof
	if e.block != s.callOp.block || e.instructionIndex != s.callOp.row {
		return nil
	}
	if !e.ownedStringLastUseEnabled || r.row.start != -1 || !reflect.DeepEqual(i, s.callOp.op) || !s.revalidate(e) {
		return fmt.Errorf("different actual native indexed string proof")
	}
	// Keep and independently re-render the complete actual existing native
	// consumer. Only its owned-input clone changes; all output bindings,
	// checked parsing, error construction, ordering and source sampling stay.
	beforeTypes := len(e.p.Types)
	code, handled, err := e.numErrorInstruction(i)
	if err != nil {
		return err
	}
	if !handled || len(e.p.Types) != beforeTypes || x != code+"\n" {
		return fmt.Errorf("different actual native indexed string consumer row")
	}
	needle := "let input=(" + e.value(s.value) + ").clone();"
	replacement := "let input=std::mem::take(&mut " + e.value(s.value) + ");"
	if !strings.HasPrefix(x, "{ let (number,error)={ "+needle) || strings.Count(x, needle) != 1 || !strings.HasSuffix(x, "; }\n") || strings.Contains(x, replacement) {
		return fmt.Errorf("different actual native indexed string consumed input")
	}
	r.row = typedIRLastUseStringPhysicalRow{start: start, end: start + len(x), old: x, new: strings.Replace(x, needle, replacement, 1)}
	return nil
}
func (r *typedIRNativeIndexedStringEmission) finish(e irRustEmitter, raw string) (string, error) {
	if r == nil {
		return raw, nil
	}
	if !e.ownedStringLastUseEnabled || !r.proof.revalidate(e) {
		return "", fmt.Errorf("different final native indexed string proof")
	}
	a := r.row
	if a.start < 0 || a.end <= a.start || a.end > len(raw) || a.old == "" || a.new == "" || a.old == a.new ||
		raw[a.start:a.end] != a.old || strings.Count(raw, a.old) != 1 || strings.Contains(raw, a.new) {
		return "", fmt.Errorf("different final native indexed string row")
	}
	next := raw[:a.start] + a.new + raw[a.end:]
	end := a.start + len(a.new)
	if end > len(next) || next[a.start:end] != a.new || next[:a.start]+a.old+next[end:] != raw {
		return "", fmt.Errorf("native indexed string splice inverse changed other source")
	}
	return next, nil
}
